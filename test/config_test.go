package test

import (
	"testing"

	"chatgpt-account-bot/config"
)

func TestLoadConfigNormalizesURLsAndDefaults(t *testing.T) {
	t.Setenv("CHATGPT_BASE_URL", "https://example.com")
	t.Setenv("EMAIL_BASE_URL", "https://mail.example.com")
	t.Setenv("AUTO_INSTALL_PLAYWRIGHT", "")

	config.LoadConfig()

	if config.App.ChatGPTBaseURL != "https://example.com/" {
		t.Fatalf("unexpected CHATGPT_BASE_URL: %s", config.App.ChatGPTBaseURL)
	}
	if config.App.EmailBaseURL != "https://mail.example.com/" {
		t.Fatalf("unexpected EMAIL_BASE_URL: %s", config.App.EmailBaseURL)
	}
	if config.App.AutoInstallPW {
		t.Fatal("expected AUTO_INSTALL_PLAYWRIGHT default false")
	}
}
