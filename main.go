package main

import (
	"time"

	"chatgpt-account-bot/bot"
	"chatgpt-account-bot/config"
	"chatgpt-account-bot/store"
	"chatgpt-account-bot/utils"

	"github.com/playwright-community/playwright-go"
	tele "gopkg.in/telebot.v3"
)

func main() {
	utils.InitLogger()
	defer utils.SyncLogger()

	config.LoadConfig()

	if config.App.TelegramBotToken == "" {
		utils.Sugared.Fatal("TELEGRAM_BOT_TOKEN is required in .env or system environment variables")
	}

	if config.App.AutoInstallPW {
		installPlaywright()
	} else {
		utils.Sugared.Info("Skipping Playwright install (AUTO_INSTALL_PLAYWRIGHT=false)")
	}

	accountStore, err := store.NewAccountStore(config.App.DatabasePath)
	if err != nil {
		utils.Sugared.Fatalf("Failed to initialize database: %v", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		utils.Sugared.Fatalf("Could not start playwright: %v", err)
	}
	defer pw.Stop()

	pref := tele.Settings{
		Token:  config.App.TelegramBotToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		utils.Sugared.Fatalf("Failed to start bot: %v", err)
		return
	}

	botCtrl := bot.NewBotController(b, pw, accountStore)
	botCtrl.RegisterRoutes()

	utils.Sugared.Info("Bot started!")
	b.Start()
}

func installPlaywright() {
	utils.Sugared.Info("Ensuring Playwright and Firefox are installed...")
	if err := playwright.Install(&playwright.RunOptions{
		Browsers: []string{"firefox"},
	}); err != nil {
		utils.Sugared.Fatalf("Failed to install Playwright browsers: %v", err)
	}
}
