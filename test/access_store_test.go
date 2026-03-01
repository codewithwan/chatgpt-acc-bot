package test

import (
	"testing"

	"chatgpt-account-bot/store"
)

func TestOwnerAndAccessManagement(t *testing.T) {
	rawStore, err := store.NewAccountStore("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to init account store: %v", err)
	}

	setupComplete, err := rawStore.IsSetupComplete()
	if err != nil {
		t.Fatalf("failed checking setup: %v", err)
	}
	if setupComplete {
		t.Fatal("expected setup to be incomplete")
	}

	created, err := rawStore.SetupOwner(1001, "owner")
	if err != nil {
		t.Fatalf("failed setup owner: %v", err)
	}
	if !created {
		t.Fatal("expected owner to be created")
	}

	created, err = rawStore.SetupOwner(2002, "intruder")
	if err != nil {
		t.Fatalf("second setup should not fail: %v", err)
	}
	if created {
		t.Fatal("expected second setup to be ignored")
	}

	allowed, err := rawStore.IsUserAllowed(1001)
	if err != nil {
		t.Fatalf("failed checking owner access: %v", err)
	}
	if !allowed {
		t.Fatal("owner should be allowed")
	}

	added, skipped, err := rawStore.AddAllowedUsers(1001, "owner", []int64{2002, 3003, 2002})
	if err != nil {
		t.Fatalf("failed adding users: %v", err)
	}
	if len(added) != 2 || len(skipped) != 0 {
		t.Fatalf("unexpected add result: %d/%d", len(added), len(skipped))
	}

	users, err := rawStore.ListAllowedUsers(1001)
	if err != nil {
		t.Fatalf("failed listing users: %v", err)
	}
	if len(users) != 3 {
		t.Fatalf("expected 3 users (owner + 2), got %d", len(users))
	}

	removed, skipped, err := rawStore.RemoveAllowedUsers(1001, []int64{2002, 5555})
	if err != nil {
		t.Fatalf("failed removing users: %v", err)
	}
	if len(removed) != 1 || len(skipped) != 1 {
		t.Fatalf("unexpected remove result: %d/%d", len(removed), len(skipped))
	}
}
