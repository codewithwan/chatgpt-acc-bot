package test

import (
	"testing"

	"chatgpt-account-bot/validators"
)

func TestValidatePasswordAndCount(t *testing.T) {
	if err := validators.ValidatePassword("short"); err == nil {
		t.Fatal("expected password validation error")
	}
	if err := validators.ValidatePassword("VeryStrong123!"); err != nil {
		t.Fatalf("expected valid password, got: %v", err)
	}

	if err := validators.ValidateCount(0); err == nil {
		t.Fatal("expected count validation error for 0")
	}
	if err := validators.ValidateCount(6); err == nil {
		t.Fatal("expected count validation error for >5")
	}
	if err := validators.ValidateCount(3); err != nil {
		t.Fatalf("expected valid count, got: %v", err)
	}
}
