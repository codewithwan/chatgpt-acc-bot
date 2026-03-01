package test

import (
	"testing"

	"chatgpt-account-bot/services"
)

func TestEmailServiceInvalidEmailFormat(t *testing.T) {
	service := services.NewEmailService()
	if _, err := service.GetVerificationCode("invalid-format", 1, 1); err == nil {
		t.Fatal("expected invalid email format error")
	}
}
