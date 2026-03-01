package bot

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"chatgpt-account-bot/config"
	"chatgpt-account-bot/errors"
	"chatgpt-account-bot/interfaces"
	"chatgpt-account-bot/utils"
	"chatgpt-account-bot/validators"

	"github.com/google/uuid"
	tele "gopkg.in/telebot.v3"
)

func (ctrl *BotController) CreateHandler(c tele.Context) error {
	setupComplete, err := ctrl.accountStore.IsSetupComplete()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed reading setup status"))
	}
	if !setupComplete {
		return ctrl.sendError(c, errors.NewValidationError("Instance not setup yet. Run /setup first."))
	}

	allowed, err := ctrl.accountStore.IsUserAllowed(c.Sender().ID)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed checking user access"))
	}
	if !allowed {
		return ctrl.sendError(c, errors.NewProcessError("You are not allowed to run this bot."))
	}

	args := c.Args()
	if len(args) < 1 {
		return ctrl.sendError(c, errors.NewValidationError("Missing required format. Use: /create [password] [count]"))
	}

	password := args[0]
	if err := validators.ValidatePassword(password); err != nil {
		return ctrl.sendError(c, err)
	}

	count := 1
	debug := false
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--debug" || arg == "debug" {
			debug = true
			continue
		}

		parsedCount, atoiErr := strconv.Atoi(arg)
		if atoiErr == nil {
			if err := validators.ValidateCount(parsedCount); err != nil {
				return ctrl.sendError(c, err)
			}
			count = parsedCount
		}
	}

	workers := config.App.MaxWorkers
	if workers > count {
		workers = count
	}

	batchID := uuid.New().String()[:8]
	if err := ctrl.accountStore.StartBatchRequest(batchID, c.Sender().ID, c.Sender().Username, count, debug); err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed creating request record"))
	}

	utils.Sugared.Infof("Client %s (%d) enqueued %d tasks (debug: %v)", c.Sender().Username, c.Sender().ID, count, debug)

	msg, err := c.Bot().Send(c.Recipient(), fmt.Sprintf("⚡ <b>[SYSTEM] Dispatching Workers...</b>\n\nBatch: <code>%s</code>\nQueueing %d instances with %d concurrent worker(s).", batchID, count, workers), tele.ModeHTML)
	if err != nil {
		return err
	}

	go ctrl.processAccounts(c, msg, batchID, password, count, debug)
	return nil
}

func (ctrl *BotController) processAccounts(c tele.Context, statusMsg *tele.Message, batchID string, password string, count int, debug bool) {
	type workerEvent struct {
		index  int
		detail string
		result *interfaces.AccountResult
	}
	type accountState struct {
		state  string
		detail string
	}

	maxWorkers := config.App.MaxWorkers
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	if maxWorkers > count {
		maxWorkers = count
	}

	var successes []interfaces.AccountResult
	var errorsList []string
	var debugLogs []string

	states := make([]accountState, count)
	for i := range states {
		states[i] = accountState{state: "queued", detail: "Waiting in queue"}
	}

	sem := make(chan struct{}, maxWorkers)
	events := make(chan workerEvent, count*20)
	var wg sync.WaitGroup

	for i := 0; i < count; i++ {
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			events <- workerEvent{index: idx, detail: "Waiting for worker slot"}

			sem <- struct{}{}
			defer func() { <-sem }()

			progress := func(_ string, detail string) {
				events <- workerEvent{index: idx, detail: detail}
			}

			result := ctrl.accountService.CreateAccountWorker(ctrl.pw, password, debug, progress)
			events <- workerEvent{index: idx, result: &result}
		}()
	}

	go func() {
		wg.Wait()
		close(events)
	}()

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	frameIdx := 0
	completed := 0
	lastUpdate := time.Time{}

	renderStatus := func(force bool) {
		if !force && time.Since(lastUpdate) < 700*time.Millisecond {
			return
		}

		running := 0
		failed := 0
		for _, st := range states {
			if st.state == "running" {
				running++
			}
			if st.state == "failed" {
				failed++
			}
		}

		var b strings.Builder
		b.WriteString(fmt.Sprintf("⚙️ <b>[SYSTEM] Batch %s in progress</b>\n", batchID))
		b.WriteString(fmt.Sprintf("Workers: <b>%d</b> | Done: <b>%d/%d</b> | Running: <b>%d</b> | Failed: <b>%d</b>\n\n", maxWorkers, completed, count, running, failed))

		for i, st := range states {
			detail := utils.EscapeHTML(st.detail)
			switch st.state {
			case "success":
				b.WriteString(fmt.Sprintf("%d. ✅ %s\n", i+1, detail))
			case "failed":
				b.WriteString(fmt.Sprintf("%d. ❌ %s\n", i+1, detail))
			case "running":
				b.WriteString(fmt.Sprintf("%d. %s %s\n", i+1, frames[frameIdx%len(frames)], detail))
			default:
				b.WriteString(fmt.Sprintf("%d. ⏸️ %s\n", i+1, detail))
			}
		}

		frameIdx++
		lastUpdate = time.Now()
		_, _ = ctrl.bot.Edit(statusMsg, b.String(), tele.ModeHTML)
	}

	for event := range events {
		if event.result != nil {
			completed++
			res := *event.result
			if res.Success {
				successes = append(successes, res)
				states[event.index] = accountState{state: "success", detail: fmt.Sprintf("Account created: %s", res.Email)}
			} else {
				errorsList = append(errorsList, res.Error)
				shortErr := res.Error
				if len(shortErr) > 120 {
					shortErr = shortErr[:120] + "..."
				}
				states[event.index] = accountState{state: "failed", detail: shortErr}
			}

			if debug && res.Verbose != "" {
				debugLogs = append(debugLogs, fmt.Sprintf("Account %d Trail:\n%s", event.index+1, res.Verbose))
			}

			if err := ctrl.accountStore.SaveResult(batchID, c.Sender().ID, c.Sender().Username, event.index+1, res); err != nil {
				errorsList = append(errorsList, "database save failed")
				utils.Sugared.Warnf("Failed saving account result: %v", err)
			}

			renderStatus(true)
			continue
		}

		if event.detail == "" {
			continue
		}
		states[event.index] = accountState{state: "running", detail: event.detail}
		renderStatus(false)
	}

	_ = ctrl.accountStore.CompleteBatchRequest(batchID, len(successes), len(errorsList))
	renderStatus(true)

	summary := fmt.Sprintf("🎉 <b>[SYSTEM] Batch %s completed</b>\n\n✅ <b>[SUCCESS] (%d/%d):</b>\n", batchID, len(successes), count)
	if len(successes) > 0 {
		for i, acc := range successes {
			summary += fmt.Sprintf("<b>%d.</b> <code>%s</code>\n", i+1, acc.Email)
			summary += fmt.Sprintf("   🔑 Pass: <code>%s</code>\n", acc.Password)
			summary += fmt.Sprintf("   👤 Name: <code>%s</code>\n", acc.Name)
			summary += fmt.Sprintf("   🎂 DOB : <code>%s</code>\n", acc.Dob)
			summary += "\n"
		}
	} else {
		summary += "<i>No accounts created in this batch.</i>\n\n"
	}

	if len(errorsList) > 0 {
		summary += fmt.Sprintf("❌ <b>[FAILED] (%d):</b>\n", len(errorsList))
		for _, errStr := range errorsList {
			shortErr := errStr
			if len(shortErr) > 80 {
				shortErr = shortErr[:80] + "..."
			}
			summary += fmt.Sprintf("- <code>%s</code>\n", utils.EscapeHTML(shortErr))
		}
	}

	_, _ = ctrl.bot.Edit(statusMsg, summary, tele.ModeHTML)

	if debug && len(debugLogs) > 0 {
		for _, dbg := range debugLogs {
			safeDbg := utils.EscapeHTML(dbg)
			if len(safeDbg) > 4000 {
				safeDbg = safeDbg[:3900] + "...\n[Truncated]"
			}
			_, _ = c.Bot().Send(c.Recipient(), fmt.Sprintf("<b>🛠️ [DEBUG] Trace Stack:</b>\n<pre>%s</pre>", safeDbg), tele.ModeHTML)
		}
	}
}
