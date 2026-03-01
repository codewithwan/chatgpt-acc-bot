package services

import (
	"chatgpt-account-bot/interfaces"
	"chatgpt-account-bot/utils"
	"fmt"

	"github.com/playwright-community/playwright-go"
)

type AccountService struct {
	EmailService      interfaces.IEmailService
	AutomationService interfaces.IAutomationService
}

func NewAccountService() interfaces.IAccountService {
	es := NewEmailService()
	as := NewChatGptAutomationService(es)
	return &AccountService{
		EmailService:      es,
		AutomationService: as,
	}
}

func (s *AccountService) CreateAccountWorker(pw *playwright.Playwright, password string, debug bool, progress interfaces.ProgressReporter) interfaces.AccountResult {
	emitProgress(progress, "worker_init", "Initializing worker")

	var browserService interfaces.IBrowserService = NewBrowserService()
	defer browserService.Cleanup()

	emitProgress(progress, "email_generate", "Generating temporary email")
	email, err := s.EmailService.GenerateRandomEmail()
	if err != nil {
		return interfaces.AccountResult{Success: false, Error: err.Error()}
	}

	emitProgress(progress, "identity_generate", "Generating identity profile")
	name := utils.GenerateRandomName()
	birthday := utils.GenerateRandomBirthday()

	utils.Sugared.Infof("Creating account: %s", email)

	emitProgress(progress, "browser_launch", "Launching browser context")
	context, err := browserService.LaunchContext(pw, debug)
	if err != nil {
		return interfaces.AccountResult{Success: false, Error: err.Error()}
	}

	pages := context.Pages()
	var page playwright.Page
	if len(pages) > 0 {
		page = pages[0]
	} else {
		page, _ = context.NewPage()
	}

	_ = page.AddInitScript(playwright.Script{Content: playwright.String(browserService.GetStealthScript())})

	success, err, verboseTrace := s.AutomationService.ProcessSignup(page, email, password, name, birthday, debug, progress)
	if success {
		dobString := fmt.Sprintf("%02d/%02d/%d", birthday.Month, birthday.Day, birthday.Year)
		emitProgress(progress, "worker_success", "Account created successfully")
		return interfaces.AccountResult{
			Success:  true,
			Email:    email,
			Password: password,
			Name:     name,
			Dob:      dobString,
			Verbose:  verboseTrace,
		}
	}

	errName := "unknown error"
	if err != nil {
		errName = err.Error()
	}
	emitProgress(progress, "worker_failed", "Account creation failed")

	return interfaces.AccountResult{Success: false, Error: errName, Verbose: verboseTrace}
}

func emitProgress(progress interfaces.ProgressReporter, step string, detail string) {
	if progress == nil {
		return
	}
	progress(step, detail)
}
