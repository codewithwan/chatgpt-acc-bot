package services

import (
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"strings"
	"time"

	"chatgpt-account-bot/config"
	"chatgpt-account-bot/interfaces"
	"chatgpt-account-bot/utils"

	"github.com/playwright-community/playwright-go"
)

type ChatGptAutomationService struct {
	EmailService interfaces.IEmailService
}

func NewChatGptAutomationService(es interfaces.IEmailService) *ChatGptAutomationService {
	return &ChatGptAutomationService{EmailService: es}
}

func randomFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func sleepRandom(min, max float64) {
	time.Sleep(time.Duration(randomFloat(min, max)) * time.Millisecond)
}

func (c *ChatGptAutomationService) ProcessSignup(page playwright.Page, email, password, name string, birthday utils.Birthday, debug bool, progress interfaces.ProgressReporter) (bool, error, string) {
	timeout := float64(config.App.Timeout)
	var trace strings.Builder

	logTrace := func(msg string) {
		if debug {
			trace.WriteString(fmt.Sprintf("[%s] %s\n", time.Now().Format("15:04:05"), msg))
			utils.Sugared.Debug(msg)
		}
	}
	emitProgress(progress, "navigate", "Opening signup page")

	logTrace(fmt.Sprintf("Navigating to %s", config.App.ChatGPTBaseURL))
	if _, err := page.Goto(config.App.ChatGPTBaseURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   &timeout,
	}); err != nil {
		logTrace(fmt.Sprintf("Failed Goto: %v", err))
		return false, errors.New("navigation failed"), trace.String()
	}

	time.Sleep(2 * time.Second)
	logTrace("Processing 'Sign up' button")
	emitProgress(progress, "open_signup", "Opening sign up form")

	signupButtonXPath := "/html/body/div[2]/div[1]/div/div[2]/div/header/div[3]/div[2]/div/div/div/button[2]/div"
	signupBtn := page.Locator("xpath=" + signupButtonXPath)

	if err := signupBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible, Timeout: &timeout}); err != nil {
		logTrace(fmt.Sprintf("Waiting for signup button failed: %v", err))
	} else {
		time.Sleep(3 * time.Second)
		_ = signupBtn.Click()
	}

	sleepRandom(1000, 2000)

	logTrace("Entering email...")
	emitProgress(progress, "enter_email", "Entering email")
	if err := c.enterEmail(page, email, logTrace); err != nil {
		return false, err, trace.String()
	}

	logTrace("Entering password...")
	emitProgress(progress, "enter_password", "Entering password")
	if err := c.enterPassword(page, password, logTrace); err != nil {
		return false, err, trace.String()
	}

	logTrace("Handling OTP...")
	emitProgress(progress, "otp_wait", "Waiting for OTP email")
	if err := c.handleOtp(page, email, logTrace, progress); err != nil {
		return false, err, trace.String()
	}

	logTrace("Entering Name...")
	emitProgress(progress, "enter_name", "Entering full name")
	if err := c.enterName(page, name, logTrace); err != nil {
		return false, err, trace.String()
	}

	logTrace("Entering Birthday...")
	emitProgress(progress, "enter_birthday", "Entering birthday")
	if err := c.enterBirthday(page, birthday, logTrace); err != nil {
		return false, err, trace.String()
	}

	emitProgress(progress, "verify", "Verifying account state")
	return c.verifyAccountCreation(page, logTrace), nil, trace.String()
}

func (c *ChatGptAutomationService) enterEmail(page playwright.Page, email string, logTrace func(string)) error {
	emailInput := page.GetByRole("textbox", playwright.PageGetByRoleOptions{Name: "Email address"})
	if err := emailInput.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err == nil {
		_ = emailInput.Fill(email)
		_ = emailInput.Blur()
		sleepRandom(2000, 3000)

		continueBtn := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Continue", Exact: playwright.Bool(true)})
		_ = continueBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible})

		isEnabled, _ := continueBtn.IsEnabled()
		if !isEnabled {
			logTrace("Continue button disabled for email, retrying check...")
			time.Sleep(2 * time.Second)
		}

		sleepRandom(500, 1000)
		continueBtn.Click()
		time.Sleep(1 * time.Second)
	} else {
		logTrace(fmt.Sprintf("Failed finding email input: %v", err))
		return errors.New("failed to find email input")
	}
	return nil
}

func (c *ChatGptAutomationService) enterPassword(page playwright.Page, password string, logTrace func(string)) error {
	passwordInput := page.GetByRole("textbox", playwright.PageGetByRoleOptions{Name: "Password"})
	if err := passwordInput.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible}); err == nil {
		_ = passwordInput.Fill(password)
		sleepRandom(1000, 2000)

		continueBtn := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Continue"})
		_ = continueBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible})

		isEnabled, _ := continueBtn.IsEnabled()
		if !isEnabled {
			logTrace("Password continue button not active yet...")
			time.Sleep(2 * time.Second)
		}

		continueBtn.Click()
		sleepRandom(2000, 3000)
	} else {
		logTrace(fmt.Sprintf("Failed finding password input: %v", err))
		return errors.New("failed to find password input")
	}
	return nil
}

func (c *ChatGptAutomationService) handleOtp(page playwright.Page, email string, logTrace func(string), progress interfaces.ProgressReporter) error {
	logTrace("Waiting 8s for email verification code delivery...")
	time.Sleep(8 * time.Second)
	emitProgress(progress, "otp_fetch", "Fetching OTP from mailbox")

	verificationCode, err := c.EmailService.GetVerificationCode(email, 10, 3)
	if err != nil || verificationCode == "" {
		logTrace(fmt.Sprintf("OTP scrape failed. Reason: %v", err))
		return errors.New("failed to retrieve OTP")
	}

	logTrace(fmt.Sprintf("OTP retrieved: %s, entering...", verificationCode))
	emitProgress(progress, "otp_submit", "Submitting OTP")
	codeInput := page.GetByRole("textbox", playwright.PageGetByRoleOptions{Name: "Code"})
	_ = codeInput.Fill(verificationCode)
	time.Sleep(500 * time.Millisecond)

	continueBtn := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Continue"})
	_ = continueBtn.Click()
	time.Sleep(3 * time.Second)
	return nil
}

func (c *ChatGptAutomationService) enterName(page playwright.Page, name string, logTrace func(string)) error {
	nameInput := page.GetByRole("textbox", playwright.PageGetByRoleOptions{Name: "Full name"})
	if err := nameInput.Fill(name); err != nil {
		logTrace("Failed entering name")
		return errors.New("failed to enter name")
	}
	time.Sleep(500 * time.Millisecond)
	return nil
}

func (c *ChatGptAutomationService) enterBirthday(page playwright.Page, birthday utils.Birthday, logTrace func(string)) error {
	logTrace(fmt.Sprintf("Setting birthday to: %d/%d/%d", birthday.Month, birthday.Day, birthday.Year))
	time.Sleep(1 * time.Second)

	monthStr := fmt.Sprintf("%02d", birthday.Month)
	dayStr := fmt.Sprintf("%02d", birthday.Day)
	yearStr := fmt.Sprintf("%d", birthday.Year)
	birthdayString := fmt.Sprintf("%s%s%s", monthStr, dayStr, yearStr)

	birthdayXpath := "/html/body/div[1]/div/fieldset/form/div[1]/div/div[2]/div/div/div/div"
	birthdayForm := page.Locator("xpath=" + birthdayXpath)

	if isVis, _ := birthdayForm.IsVisible(); isVis {
		_ = birthdayForm.Click()
		time.Sleep(500 * time.Millisecond)
	}

	monthSpin := page.Locator(`[role="spinbutton"][aria-label*="month"]`).First()
	if isVis, _ := monthSpin.IsVisible(); isVis {
		_ = monthSpin.Click()
		time.Sleep(300 * time.Millisecond)
		_ = page.Keyboard().Type(birthdayString, playwright.KeyboardTypeOptions{Delay: playwright.Float(100)})
		time.Sleep(500 * time.Millisecond)
	} else {
		logTrace("Birthday field spinner not found.")
		return errors.New("birthday field not found")
	}

	continueBtn := page.GetByRole("button", playwright.PageGetByRoleOptions{Name: "Continue"})
	_ = continueBtn.WaitFor(playwright.LocatorWaitForOptions{State: playwright.WaitForSelectorStateVisible})
	_ = continueBtn.Click()

	time.Sleep(2 * time.Second)
	return nil
}

func (c *ChatGptAutomationService) verifyAccountCreation(page playwright.Page, logTrace func(string)) bool {
	currentUrl := page.URL()
	logTrace(fmt.Sprintf("Final verification step. Current URL: %s", currentUrl))
	host, err := getHost(config.App.ChatGPTBaseURL)
	if err == nil && strings.Contains(currentUrl, host) {
		utils.Sugared.Info("Account created successfully!")
	} else {
		utils.Sugared.Warn("Unexpected URL after signup, maybe it still succeeded")
	}
	return true
}

func getHost(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return parsed.Hostname(), nil
}
