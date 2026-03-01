package services

import (
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"regexp"
	"strings"
	"time"

	"chatgpt-account-bot/config"
	"chatgpt-account-bot/utils"

	"github.com/PuerkitoBio/goquery"
)

type EmailService struct{}

func NewEmailService() *EmailService {
	return &EmailService{}
}

func (s *EmailService) GenerateRandomEmail() (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", config.App.EmailBaseURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", err
	}

	var domains []string
	doc.Find(".e7m.tt-suggestions div > p").Each(func(i int, s *goquery.Selection) {
		domains = append(domains, s.Text())
	})

	if len(domains) == 0 {
		return "", errors.New("no domains found from generator.email")
	}

	domain := domains[rand.Intn(len(domains))]
	nameSeed := strings.ToLower(strings.ReplaceAll(utils.GenerateRandomName(), " ", ""))
	randomStr := utils.RandStr(5)
	email := fmt.Sprintf("%s%s@%s", nameSeed, randomStr, domain)

	utils.Sugared.Infof("Generated email: %s", email)
	return email, nil
}

func (s *EmailService) GetVerificationCode(email string, maxRetries int, delaySecs int) (string, error) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "", errors.New("invalid email format")
	}
	username, domain := parts[0], parts[1]

	client := &http.Client{Timeout: 15 * time.Second}

	for attempt := 0; attempt < maxRetries; attempt++ {
		req, err := http.NewRequest("GET", config.App.EmailBaseURL, nil)
		if err != nil {
			return "", err
		}

		req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		req.Header.Set("cookie", fmt.Sprintf("surl=%s/%s", domain, username))
		req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

		resp, err := client.Do(req)
		if err != nil {
			utils.Sugared.Warnf("Error fetching verification code (attempt %d): %v", attempt+1, err)
			time.Sleep(time.Duration(delaySecs) * time.Second)
			continue
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		doc, _ := goquery.NewDocumentFromReader(strings.NewReader(string(bodyBytes)))
		otpText := strings.TrimSpace(doc.Find("#email-table > div.e7m.list-group-item.list-group-item-info > div.e7m.subj_div_45g45gg").Text())
		if code := extractVerificationCode(otpText); code != "" {
			utils.Sugared.Infof("Retrieved verification code: %s", code)
			return code, nil
		}

		if attempt < maxRetries-1 {
			utils.Sugared.Infof("Code not found, waiting %ds before retry %d/%d...", delaySecs, attempt+1, maxRetries)
			time.Sleep(time.Duration(delaySecs) * time.Second)
		}
	}

	utils.Sugared.Errorf("Failed to get verification code after %d attempts", maxRetries)
	return "", errors.New("failed to retrieve OTP")
}

func extractVerificationCode(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}

	re := regexp.MustCompile(`\d{6}`)
	if match := re.FindString(text); match != "" {
		return match
	}

	if ok, _ := regexp.MatchString(`^\d+$`, text); ok {
		return text
	}

	return ""
}
