package services

import (
	"chatgpt-account-bot/utils"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"chatgpt-account-bot/config"

	browser "github.com/EDDYCJY/fake-useragent"
	"github.com/google/uuid"
	"github.com/playwright-community/playwright-go"
)

type BrowserService struct {
	TempDir string
	Context playwright.BrowserContext
	Browser playwright.Browser
	Pw      *playwright.Playwright
}

const defaultPlaywrightWSEndpoint = "ws://playwright:3000/"

func NewBrowserService() *BrowserService {
	return &BrowserService{}
}

func (b *BrowserService) LaunchContext(pw *playwright.Playwright, debug bool) (playwright.BrowserContext, error) {
	b.Pw = pw
	userAgent := browser.Firefox()

	headers := map[string]string{
		"Accept":                    "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8",
		"Accept-Language":           "en-US,en;q=0.5",
		"Accept-Encoding":           "gzip, deflate, br",
		"Connection":                "keep-alive",
		"Upgrade-Insecure-Requests": "1",
		"Sec-Fetch-Dest":            "document",
		"Sec-Fetch-Mode":            "navigate",
		"Sec-Fetch-Site":            "none",
		"Sec-Fetch-User":            "?1",
		"Cache-Control":             "max-age=0",
	}

	firefoxUserPrefs := map[string]interface{}{
		"dom.webdriver.enabled":  false,
		"useAutomationExtension": false,
		"marionette.enabled":     false,
	}

	deviceScale := float64(0.9)
	timeout := float64(config.App.Timeout)
	connectTimeout := float64(config.App.Timeout)

	connectedBrowser, err := pw.Firefox.Connect(defaultPlaywrightWSEndpoint, playwright.BrowserTypeConnectOptions{
		Timeout: &connectTimeout,
	})
	if err == nil {

		ctx, err := connectedBrowser.NewContext(playwright.BrowserNewContextOptions{
			Viewport:          &playwright.Size{Width: 1366, Height: 768},
			UserAgent:         playwright.String(userAgent),
			Locale:            playwright.String("en-US"),
			TimezoneId:        playwright.String("America/New_York"),
			DeviceScaleFactor: &deviceScale,
			HasTouch:          playwright.Bool(false),
			IsMobile:          playwright.Bool(false),
			IgnoreHttpsErrors: playwright.Bool(true),
			BypassCSP:         playwright.Bool(true),
			ExtraHttpHeaders:  headers,
		})
		if err != nil {
			_ = connectedBrowser.Close()
			return nil, fmt.Errorf("failed creating remote browser context: %w", err)
		}

		b.Browser = connectedBrowser
		b.Context = ctx
		return ctx, nil
	} else {
		utils.Sugared.Warnf("Remote Playwright connect failed, falling back to local: %v", err)
	}

	uniqueID := uuid.New().String()[:8]
	timestamp := time.Now().UnixMilli()
	b.TempDir = filepath.Join(os.TempDir(), fmt.Sprintf("chatgpt_browser_%d_%s_", timestamp, uniqueID))

	if err := os.MkdirAll(b.TempDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}

	opts := playwright.BrowserTypeLaunchPersistentContextOptions{
		Headless:          playwright.Bool(config.App.Headless),
		Viewport:          &playwright.Size{Width: 1366, Height: 768},
		UserAgent:         playwright.String(userAgent),
		Locale:            playwright.String("en-US"),
		TimezoneId:        playwright.String("America/New_York"),
		DeviceScaleFactor: &deviceScale,
		HasTouch:          playwright.Bool(false),
		IsMobile:          playwright.Bool(false),
		IgnoreHttpsErrors: playwright.Bool(true),
		BypassCSP:         playwright.Bool(true),
		ExtraHttpHeaders:  headers,
		FirefoxUserPrefs:  firefoxUserPrefs,
		Timeout:           &timeout,
	}

	context, err := pw.Firefox.LaunchPersistentContext(b.TempDir, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to launch persistent context: %w", err)
	}

	if debug {
		context.OnRequest(func(request playwright.Request) {
			// fmt.Printf(">> Request: %s %s\n", request.Method(), request.URL())
		})
	}

	b.Context = context
	return context, nil
}

func (b *BrowserService) Cleanup() {
	if b.Context != nil {
		_ = b.Context.Close()
	}
	if b.Browser != nil {
		_ = b.Browser.Close()
	}
	if b.TempDir != "" {
		go func() {
			time.Sleep(1 * time.Second)
			os.RemoveAll(b.TempDir)
		}()
	}
}

func (b *BrowserService) GetStealthScript() string {
	return `
		(function() {
			Object.defineProperty(navigator, 'webdriver', {
				get: () => undefined,
				configurable: true
			});
			Object.defineProperty(navigator, 'plugins', {
				get: () => ({ length: 0, item: () => null, namedItem: () => null, refresh: () => {} }),
				configurable: true
			});
			Object.defineProperty(navigator, 'languages', {
				get: () => ['en-US', 'en'],
				configurable: true
			});
			const originalQuery = window.navigator.permissions.query;
			if (originalQuery) {
				window.navigator.permissions.query = (parameters) => (
					parameters.name === 'notifications' ?
						Promise.resolve({ state: Notification.permission }) :
						originalQuery(parameters)
				);
			}
			delete window.cdc_adoQpoasnfa76pfcZLmcfl_Array;
			delete window.cdc_adoQpoasnfa76pfcZLmcfl_Promise;
			delete window.cdc_adoQpoasnfa76pfcZLmcfl_Symbol;
			
			delete navigator.__marionette;
			delete navigator.__fxdriver;
			delete navigator._driver;
			delete navigator._selenium;
		})();
	`
}
