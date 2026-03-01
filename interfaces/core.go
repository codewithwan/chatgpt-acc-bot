package interfaces

import (
	"chatgpt-account-bot/utils"

	"github.com/playwright-community/playwright-go"
)

type AccountResult struct {
	Success  bool
	Email    string
	Password string
	Name     string
	Dob      string
	Error    string
	Verbose  string
}

type InstanceStats struct {
	TotalAccounts   int64
	SuccessAccounts int64
	FailedAccounts  int64
}

type RequestStats struct {
	TotalRequests   int64
	SuccessRequests int64
	FailedRequests  int64
	RunningRequests int64
}

type AccessUser struct {
	TelegramUserID int64
	Username       string
	Role           string
	AddedByUserID  int64
}

type ProgressReporter func(step string, detail string)

type IEmailService interface {
	GenerateRandomEmail() (string, error)
	GetVerificationCode(email string, maxRetries int, delaySecs int) (string, error)
}

type IBrowserService interface {
	LaunchContext(pw *playwright.Playwright, debug bool) (playwright.BrowserContext, error)
	Cleanup()
	GetStealthScript() string
}

type IAutomationService interface {
	ProcessSignup(page playwright.Page, email, password, name string, birthday utils.Birthday, debug bool, progress ProgressReporter) (bool, error, string)
}

type IAccountService interface {
	CreateAccountWorker(pw *playwright.Playwright, password string, debug bool, progress ProgressReporter) AccountResult
}

type IAccountStore interface {
	SaveResult(batchID string, telegramUserID int64, telegramUsername string, accountIndex int, result AccountResult) error
	IsSetupComplete() (bool, error)
	SetupOwner(userID int64, username string) (bool, error)
	GetOwnerID() (int64, bool, error)
	IsUserAllowed(userID int64) (bool, error)
	AddAllowedUsers(ownerID int64, ownerUsername string, userIDs []int64) ([]int64, []int64, error)
	RemoveAllowedUsers(ownerID int64, userIDs []int64) ([]int64, []int64, error)
	ListAllowedUsers(ownerID int64) ([]AccessUser, error)
	StartBatchRequest(batchID string, telegramUserID int64, telegramUsername string, requestedCount int, debug bool) error
	CompleteBatchRequest(batchID string, successCount int, failedCount int) error
	GetRequestStats() (RequestStats, error)
	GetInstanceStats() (InstanceStats, error)
	GetUserSuccessCount(userID int64) (int64, error)
}
