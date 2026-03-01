package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	TelegramBotToken string
	Headless         bool
	MaxWorkers       int
	Timeout          int
	SlowMo           int
	ChatGPTBaseURL   string
	EmailBaseURL     string
	AutoInstallPW    bool
	DatabasePath     string
}

var App AppConfig

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from system env")
	}

	App = AppConfig{
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		Headless:         getEnvBool("HEADLESS", true),
		MaxWorkers:       getEnvAsInt("MAX_WORKERS", 3),
		Timeout:          getEnvAsInt("TIMEOUT", 60000),
		SlowMo:           getEnvAsInt("SLOW_MO", 1000),
		ChatGPTBaseURL:   getEnv("CHATGPT_BASE_URL", "https://chatgpt.com/"),
		EmailBaseURL:     getEnv("EMAIL_BASE_URL", "https://generator.email/"),
		AutoInstallPW:    getEnvBool("AUTO_INSTALL_PLAYWRIGHT", false),
		DatabasePath:     getEnv("DATABASE_PATH", "./data/accounts.db"),
	}

	if App.MaxWorkers < 1 {
		App.MaxWorkers = 1
	}

	App.ChatGPTBaseURL = ensureTrailingSlash(App.ChatGPTBaseURL)
	App.EmailBaseURL = ensureTrailingSlash(App.EmailBaseURL)
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return defaultVal
}

func ensureTrailingSlash(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return value
	}
	if strings.HasSuffix(trimmed, "/") {
		return trimmed
	}
	return trimmed + "/"
}
