package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type AuthConfig struct {
	Email        string        `yaml:"email"`
	Password     string        `yaml:"password"`
	SessionPath  string        `yaml:"session_path"`
	TwoFATimeout time.Duration `yaml:"twofa_timeout"`
}

type Authenticator struct {
	config AuthConfig
	repo   storage.Repository
}

func NewAuthenticator(config AuthConfig, repo storage.Repository) *Authenticator {
	return &Authenticator{
		config: config,
		repo:   repo,
	}
}

func (a *Authenticator) Login(page *rod.Page) error {
	// Check for existing session
	if a.trySessionRestore(page) {
		return nil
	}

	// Navigate to LinkedIn
	page.MustNavigate("https://www.linkedin.com/login")
	page.MustWaitLoad()

	// Human-like delay
	stealth.RandomSleep(2, 5)

	// Enter email with human typing
	emailInput := page.MustElement("#username")
	stealth.HumanClick(page, emailInput)
	stealth.HumanType(page, a.config.Email)

	// Small delay between fields
	stealth.RandomSleep(1, 3)

	// Enter password
	passwordInput := page.MustElement("#password")
	stealth.HumanClick(page, passwordInput)
	stealth.HumanType(page, a.config.Password)

	// Another human pause
	stealth.RandomSleep(1, 2)

	// Click login button
	loginBtn := page.MustElement("button[type='submit']")
	stealth.HumanClick(page, loginBtn)

	// Wait for navigation or security checks
	return a.handlePostLogin(page)
}

func (a *Authenticator) trySessionRestore(page *rod.Page) bool {
	if a.config.SessionPath == "" {
		return false
	}

	if _, err := os.Stat(a.config.SessionPath); os.IsNotExist(err) {
		return false
	}

	data, err := os.ReadFile(a.config.SessionPath)
	if err != nil {
		return false
	}

	var cookies []*proto.NetworkCookie
	if err := json.Unmarshal(data, &cookies); err != nil {
		return false
	}

	// FIXED: Restore all cookies at once
	if len(cookies) > 0 {
		page.MustSetCookies(cookies...)
	}

	// Test session validity
	page.MustNavigate("https://www.linkedin.com/feed")
	page.MustWaitLoad()

	// Check if we're logged in
	if !page.MustHas(".global-nav__me-photo") {
		return false
	}

	return true
}

func (a *Authenticator) handlePostLogin(page *rod.Page) error {
	ctx, cancel := context.WithTimeout(context.Background(), a.config.TwoFATimeout)
	defer cancel()

	// Monitor for security challenges
	securityCheck := make(chan bool, 1)

	go func() {
		page.MustWaitLoad()

		// Check for 2FA
		if page.MustHas("#input__email_verification_pin") {
			fmt.Println("2FA detected. Please check your email.")
			// Wait for manual input or implement 2FA automation
			page.MustWaitStable()
		}

		// Check for CAPTCHA
		if page.MustHas(".captcha") {
			fmt.Println("CAPTCHA detected. Manual intervention required.")
			// Could integrate with CAPTCHA solving service
		}

		securityCheck <- true
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("login timeout")
	case <-securityCheck:
		// Save session
		a.saveSession(page)
		return nil
	}
}

func (a *Authenticator) saveSession(page *rod.Page) error {
	if a.config.SessionPath == "" {
		return nil
	}

	cookies, err := page.Cookies([]string{".linkedin.com"})
	if err != nil {
		return err
	}

	data, err := json.Marshal(cookies)
	if err != nil {
		return err
	}

	return os.WriteFile(a.config.SessionPath, data, 0600)
}
