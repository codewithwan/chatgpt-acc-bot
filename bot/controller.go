package bot

import (
	"fmt"

	"chatgpt-account-bot/errors"
	"chatgpt-account-bot/interfaces"
	"chatgpt-account-bot/services"

	"github.com/playwright-community/playwright-go"
	tele "gopkg.in/telebot.v3"
)

type BotController struct {
	bot            *tele.Bot
	accountService interfaces.IAccountService
	accountStore   interfaces.IAccountStore
	pw             *playwright.Playwright
}

func NewBotController(b *tele.Bot, pw *playwright.Playwright, store interfaces.IAccountStore) *BotController {
	return &BotController{
		bot:            b,
		pw:             pw,
		accountService: services.NewAccountService(),
		accountStore:   store,
	}
}

func (ctrl *BotController) RegisterRoutes() {
	ctrl.bot.Handle("/start", ctrl.StartHandler)
	ctrl.bot.Handle("/setup", ctrl.SetupHandler)
	ctrl.bot.Handle("/status", ctrl.StatusHandler)
	ctrl.bot.Handle("/help", ctrl.HelpHandler)
	ctrl.bot.Handle("/create", ctrl.CreateHandler)
	ctrl.bot.Handle("/add-user", ctrl.AddUserHandler)
	ctrl.bot.Handle("/remove-user", ctrl.RemoveUserHandler)
	ctrl.bot.Handle("/list-user", ctrl.ListUserHandler)
}

func (ctrl *BotController) sendError(c tele.Context, err *errors.AppError) error {
	return c.Send(fmt.Sprintf("❌ <b>[ERROR]</b> %s", err.Message), tele.ModeHTML)
}
