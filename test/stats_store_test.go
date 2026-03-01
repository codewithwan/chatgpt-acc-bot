package test

import (
	"testing"

	"chatgpt-account-bot/interfaces"
	"chatgpt-account-bot/store"
)

func TestRequestAndAccountStats(t *testing.T) {
	accountStore, err := store.NewAccountStore("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("failed to init account store: %v", err)
	}

	if _, err := accountStore.SetupOwner(1001, "owner"); err != nil {
		t.Fatalf("failed setup owner: %v", err)
	}

	if err := accountStore.StartBatchRequest("batch-a", 1001, "owner", 2, false); err != nil {
		t.Fatalf("failed start batch a: %v", err)
	}
	if err := accountStore.StartBatchRequest("batch-b", 1001, "owner", 1, true); err != nil {
		t.Fatalf("failed start batch b: %v", err)
	}
	if err := accountStore.CompleteBatchRequest("batch-a", 2, 0); err != nil {
		t.Fatalf("failed complete batch a: %v", err)
	}
	if err := accountStore.CompleteBatchRequest("batch-b", 0, 1); err != nil {
		t.Fatalf("failed complete batch b: %v", err)
	}

	okResult := interfaces.AccountResult{Success: true, Email: "ok@example.com"}
	failedResult := interfaces.AccountResult{Success: false, Error: "otp failed"}
	if err := accountStore.SaveResult("batch-a", 1001, "owner", 1, okResult); err != nil {
		t.Fatalf("failed saving result 1: %v", err)
	}
	if err := accountStore.SaveResult("batch-b", 1001, "owner", 2, failedResult); err != nil {
		t.Fatalf("failed saving result 2: %v", err)
	}

	requestStats, err := accountStore.GetRequestStats()
	if err != nil {
		t.Fatalf("failed reading request stats: %v", err)
	}
	if requestStats.TotalRequests != 2 || requestStats.SuccessRequests != 1 || requestStats.FailedRequests != 1 {
		t.Fatalf("unexpected request stats: %#v", requestStats)
	}

	instanceStats, err := accountStore.GetInstanceStats()
	if err != nil {
		t.Fatalf("failed reading instance stats: %v", err)
	}
	if instanceStats.TotalAccounts != 2 || instanceStats.SuccessAccounts != 1 || instanceStats.FailedAccounts != 1 {
		t.Fatalf("unexpected account stats: %#v", instanceStats)
	}
}
