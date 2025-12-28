package stealth

import (
	"fmt"
	"math/rand"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// BrowserFingerprint configures browser properties to mask automation
type BrowserFingerprint struct {
	UserAgents []string
	Viewports  []Viewport
	Languages  []string
	Timezones  []string
	Platform   string
}

type Viewport struct {
	Width  int
	Height int
}

type StealthConfig struct {
	BrowserWSEndpoint string     `yaml:"browser_ws_endpoint"`
	UserAgents        []string   `yaml:"user_agents"`
	Viewports         []Viewport `yaml:"viewports"`
	EnableMouseMove   bool       `yaml:"enable_mouse_move"`
	EnableTyping      bool       `yaml:"enable_typing"`
	EnableScrolling   bool       `yaml:"enable_scrolling"`
}

func ApplyFingerprint(page *rod.Page, cfg StealthConfig) error {
	// Randomize user agent
	if len(cfg.UserAgents) > 0 {
		ua := cfg.UserAgents[rand.Intn(len(cfg.UserAgents))]
		err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
			UserAgent: ua,
		})
		if err != nil {
			return err
		}
	}

	// Randomize viewport
	if len(cfg.Viewports) > 0 {
		viewport := cfg.Viewports[rand.Intn(len(cfg.Viewports))]
		page.MustSetViewport(viewport.Width, viewport.Height, 1, false)
	}

	// Set random language
	languages := []string{"en-US", "en-GB", "en", "en-CA"}
	if len(languages) > 0 {
		lang := languages[rand.Intn(len(languages))]
		page.MustEval(fmt.Sprintf(`() => {
			Object.defineProperty(navigator, 'language', {
				get: () => '%s'
			});
			Object.defineProperty(navigator, 'languages', {
				get: () => ['%s', 'en-US', 'en']
			});
		}`, lang, lang))
	}

	// Set random timezone
	timezones := []string{"America/New_York", "America/Chicago", "America/Denver", "America/Los_Angeles", "Europe/London"}
	if len(timezones) > 0 {
		tz := timezones[rand.Intn(len(timezones))]
		page.MustEval(fmt.Sprintf(`() => {
			Object.defineProperty(Intl.DateTimeFormat.prototype, 'resolvedOptions', {
				get: () => () => ({
					timeZone: '%s'
				})
			});
		}`, tz))
	}

	// Disable webdriver flag
	page.MustEval(`() => {
		Object.defineProperty(navigator, 'webdriver', {
			get: () => false
		});
		
		// Override chrome runtime
		window.chrome = {
			runtime: {},
			loadTimes: function() {},
			csi: function() {},
			app: {}
		};
		
		// Remove automation traces
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);
	}`)

	// Mask WebGL fingerprint
	page.MustEval(`() => {
		const getParameter = WebGLRenderingContext.prototype.getParameter;
		WebGLRenderingContext.prototype.getParameter = function(parameter) {
			if (parameter === 37445) {
				return 'Intel Inc.';
			}
			if (parameter === 37446) {
				return 'Intel Iris OpenGL Engine';
			}
			return getParameter.call(this, parameter);
		};
	}`)

	// Randomize screen resolution
	page.MustEval(fmt.Sprintf(`() => {
		Object.defineProperty(screen, 'width', {
			get: () => %d
		});
		Object.defineProperty(screen, 'height', {
			get: () => %d
		});
		Object.defineProperty(screen, 'availWidth', {
			get: () => %d
		});
		Object.defineProperty(screen, 'availHeight', {
			get: () => %d
		});
		Object.defineProperty(screen, 'colorDepth', {
			get: () => 24
		});
		Object.defineProperty(screen, 'pixelDepth', {
			get: () => 24
		});
	}`, 1920, 1080, 1920, 1040))

	return nil
}

func CreateStealthBrowser(cfg StealthConfig) (*rod.Browser, error) {
	// If a remote browser endpoint is provided, connect to it
	if cfg.BrowserWSEndpoint != "" {
		browser := rod.New().ControlURL(cfg.BrowserWSEndpoint)
		err := browser.Connect()
		if err != nil {
			return nil, err
		}
		return browser, nil
	}

	// Otherwise, launch a local browser with stealth options
	// Create a launcher with stealth arguments
	l := launcher.New().
		Headless(false).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-features", "IsolateOrigins,site-per-process").
		Set("disable-ipc-flooding-protection").
		Set("disable-renderer-backgrounding").
		Set("disable-background-timer-throttling").
		Set("disable-backgrounding-occluded-windows").
		Set("disable-breakpad").
		Set("disable-component-update").
		Set("disable-domain-reliability").
		Set("disable-sync").
		Set("disable-client-side-phishing-detection").
		Set("disable-default-apps").
		Set("disable-dev-shm-usage").
		NoSandbox(true).
		Set("no-default-browser-check", "").
		Set("no-first-run", "").
		Set("password-store", "basic").
		Set("use-mock-keychain", "").
		Set("disable-web-security", "").
		Set("disable-features", "site-per-process").
		Set("disable-site-isolation-trials", "").
		Set("metrics-recording-only", "").
		Set("safebrowsing-disable-auto-update", "").
		Set("ignore-certificate-errors", "").
		Set("ignore-ssl-errors", "").
		Set("disable-gpu", "").
		Set("disable-software-rasterizer", "").
		Set("disable-dev-tools", "")

	// Launch the browser
	url, err := l.Launch()
	if err != nil {
		return nil, err
	}

	// Connect to the browser
	browser := rod.New().ControlURL(url)
	err = browser.Connect()
	if err != nil {
		return nil, err
	}

	return browser, nil
}

// Alternative simpler version if you just want basic browser
func CreateBasicBrowser() *rod.Browser {
	// Simple browser creation without complex stealth args
	browser := rod.New().MustConnect()
	return browser
}
