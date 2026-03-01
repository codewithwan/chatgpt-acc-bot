package bot

import (
	"fmt"
	"strings"

	"chatgpt-account-bot/config"
	"chatgpt-account-bot/errors"
	"chatgpt-account-bot/utils"

	tele "gopkg.in/telebot.v3"
)

func (ctrl *BotController) StartHandler(c tele.Context) error {
	setupComplete, err := ctrl.accountStore.IsSetupComplete()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed loading setup status"))
	}

	stats, err := ctrl.accountStore.GetInstanceStats()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed loading instance stats"))
	}

	mySuccess, err := ctrl.accountStore.GetUserSuccessCount(c.Sender().ID)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed loading user stats"))
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("<b>ChatGPT Auto-Creator</b>\n\nHi, %s\n\n", utils.EscapeHTML(c.Sender().FirstName)))
	b.WriteString("<b>Instance Stats</b>\n")
	b.WriteString(fmt.Sprintf("- Total Generated: <b>%d</b>\n", stats.TotalAccounts))
	b.WriteString(fmt.Sprintf("- Success: <b>%d</b>\n", stats.SuccessAccounts))
	b.WriteString(fmt.Sprintf("- Failed: <b>%d</b>\n", stats.FailedAccounts))
	b.WriteString(fmt.Sprintf("- Your Success: <b>%d</b>\n", mySuccess))
	b.WriteString(fmt.Sprintf("- Your Telegram ID: <code>%d</code>\n\n", c.Sender().ID))

	if !setupComplete {
		b.WriteString("<b>Setup Required</b>\n")
		b.WriteString("Run <code>/setup</code> to claim owner access.\n")
		return c.Send(b.String(), tele.ModeHTML)
	}

	allowed, err := ctrl.accountStore.IsUserAllowed(c.Sender().ID)
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed checking user access"))
	}

	if allowed {
		b.WriteString("<b>Access</b>\nYou can run <code>/create</code> and <code>/status</code>.\n")
	} else {
		b.WriteString("<b>Access</b>\nYou are not allowed yet. Ask owner to run <code>/add-user your_id</code>.\n")
	}

	return c.Send(b.String(), tele.ModeHTML)
}

func (ctrl *BotController) StatusHandler(c tele.Context) error {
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
		return ctrl.sendError(c, errors.NewProcessError("You are not allowed to see status."))
	}

	requestStats, err := ctrl.accountStore.GetRequestStats()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed reading request stats"))
	}

	instanceStats, err := ctrl.accountStore.GetInstanceStats()
	if err != nil {
		return ctrl.sendError(c, errors.NewProcessError("Failed reading account stats"))
	}

	message := fmt.Sprintf(`<b>Instance Status</b>

<b>Request Layer</b>
- Total Requests: <b>%d</b>
- Success Requests: <b>%d</b>
- Failed Requests: <b>%d</b>
- Running Requests: <b>%d</b>

<b>Account Layer</b>
- Total Accounts: <b>%d</b>
- Success Accounts: <b>%d</b>
- Failed Accounts: <b>%d</b>

<b>Runtime</b>
- Max Workers: <b>%d</b>
- Email Base URL: <code>%s</code>`,
		requestStats.TotalRequests,
		requestStats.SuccessRequests,
		requestStats.FailedRequests,
		requestStats.RunningRequests,
		instanceStats.TotalAccounts,
		instanceStats.SuccessAccounts,
		instanceStats.FailedAccounts,
		config.App.MaxWorkers,
		utils.EscapeHTML(config.App.EmailBaseURL),
	)

	return c.Send(message, tele.ModeHTML)
}

func (ctrl *BotController) HelpHandler(c tele.Context) error {
	helpMsg := `<b>Command Documentation</b>

<b>/setup</b>
Claim owner access for first-time deployment.

<b>/status</b>
Show request and account statistics.

<b>/add-user id1,id2</b>
Owner only. Add allowed Telegram user IDs.

<b>/remove-user id1,id2</b>
Owner only. Remove allowed users.

<b>/list-user</b>
Owner only. List all allowed users.

<b>/create password count [--debug]</b>
- password: minimum 12 chars
- count: max 5

Examples:
<code>/add-user 12345,67890</code>
<code>/remove-user 67890</code>
<code>/create VeryStrongPass!123 2 --debug</code>`
	return c.Send(helpMsg, tele.ModeHTML)
}
