package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/joho/godotenv"
)

// Config holds all configuration settings
type Config struct {
	LinkedInEmail    string
	LinkedInPassword string
	Headless         bool
	Timeout          time.Duration
	DailyLimit       int
	SearchKeywords   []string
	SearchLocations  []string
}

// LinkedInAutomation is the main automation controller
type LinkedInAutomation struct {
	config  *Config
	browser *rod.Browser
	page    *rod.Page
	ctx     context.Context
	cancel  context.CancelFunc
	logger  *log.Logger
	stats   *Stats
}

// Stats tracks automation statistics
type Stats struct {
	ConnectionsSent int
	MessagesSent    int
	ProfilesVisited int
	StartTime       time.Time
	LastAction      time.Time
}

func main() {
	fmt.Println("==========================================")
	fmt.Println("   LinkedIn Automation - Professional     ")
	fmt.Println("==========================================")

	// Setup logging
	logger := log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime|log.Lshortfile)

	// Load configuration
	config, err := loadConfig()
	if err != nil {
		logger.Fatal("Failed to load config:", err)
	}

	// Initialize automation
	automation := NewLinkedInAutomation(config, logger)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	// Run automation in goroutine
	done := make(chan bool)
	go func() {
		defer close(done)
		if err := automation.Run(); err != nil {
			logger.Printf("Automation error: %v", err)
		}
	}()

	// Wait for shutdown signal or completion
	select {
	case <-sigChan:
		fmt.Println("\n\n⚠️  Shutdown signal received. Cleaning up...")
		automation.Cleanup()
	case <-done:
		fmt.Println("\n\n✅ Automation completed successfully")
	}

	// Print final stats
	automation.PrintStats()
}

// NewLinkedInAutomation creates a new automation instance
func NewLinkedInAutomation(config *Config, logger *log.Logger) *LinkedInAutomation {
	ctx, cancel := context.WithCancel(context.Background())

	return &LinkedInAutomation{
		config: config,
		ctx:    ctx,
		cancel: cancel,
		logger: logger,
		stats: &Stats{
			StartTime:  time.Now(),
			LastAction: time.Now(),
		},
	}
}

// loadConfig loads configuration from environment and defaults
func loadConfig() (*Config, error) {
	// Load .env file if exists
	godotenv.Load()

	email := os.Getenv("LINKEDIN_EMAIL")
	password := os.Getenv("LINKEDIN_PASSWORD")

	if email == "" || password == "" {
		return nil, fmt.Errorf("LINKEDIN_EMAIL and LINKEDIN_PASSWORD must be set in .env file")
	}

	return &Config{
		LinkedInEmail:    email,
		LinkedInPassword: password,
		Headless:         false, // Set to true for headless operation
		Timeout:          15 * time.Minute,
		DailyLimit:       50,
		SearchKeywords:   []string{"software engineer", "developer", "backend"},
		SearchLocations:  []string{"United States", "Remote", "Canada"},
	}, nil
}

// Run starts the automation process
func (la *LinkedInAutomation) Run() error {
	la.logger.Println("🚀 Starting LinkedIn automation...")

	// Launch browser
	if err := la.launchBrowser(); err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}
	defer la.browser.Close()

	// Create new page
	page, err := la.browser.Page(proto.TargetCreateTarget{})
	if err != nil {
		return fmt.Errorf("failed to create page: %w", err)
	}
	la.page = page

	// Set page settings
	la.page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:             1920,
		Height:            1080,
		DeviceScaleFactor: 1,
		Mobile:            false,
	})

	// Login to LinkedIn
	if err := la.login(); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	la.logger.Println("✅ Login successful")
	la.humanDelay(5, 10)

	// Main automation loop
	for {
		// Check if we've reached daily limit
		if la.stats.ConnectionsSent >= la.config.DailyLimit {
			la.logger.Printf("📊 Daily limit reached (%d connections)", la.config.DailyLimit)
			break
		}

		// Check if we should operate based on time
		if !la.shouldOperate() {
			la.logger.Println("💤 Outside operating hours, waiting...")
			time.Sleep(30 * time.Minute)
			continue
		}

		// Perform search and connection tasks
		if err := la.performSearchAndConnect(); err != nil {
			la.logger.Printf("⚠️ Search/connect error: %v", err)
			la.humanDelay(2, 5)
			continue
		}

		// Take a break between cycles
		la.logger.Println("☕ Taking a break...")
		la.humanDelay(10, 20)
	}

	return nil
}

// launchBrowser starts the browser with stealth configurations
func (la *LinkedInAutomation) launchBrowser() error {
	la.logger.Println("🌐 Launching browser with stealth configuration...")

	// Configure launcher with stealth options
	l := launcher.New().
		Headless(la.config.Headless).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-dev-shm-usage").
		Set("no-sandbox").
		Set("disable-web-security", "false").
		Set("disable-features", "IsolateOrigins,site-per-process").
		Set("disable-site-isolation-trials", "false")

	// Set random viewport to avoid fingerprinting
	width := 1366 + rand.Intn(600)
	height := 768 + rand.Intn(400)
	l.Set("window-size", fmt.Sprintf("%d,%d", width, height))

	// Get browser URL
	url := l.MustLaunch()

	// Connect to browser
	la.browser = rod.New().
		ControlURL(url).
		Timeout(la.config.Timeout).
		MustConnect()

	// Add stealth JavaScript to page
	la.browser.MustIgnoreCertErrors(true)

	la.logger.Printf("✅ Browser launched (Viewport: %dx%d)", width, height)
	return nil
}

// login handles LinkedIn authentication
func (la *LinkedInAutomation) login() error {
	la.logger.Println("🔐 Logging into LinkedIn...")

	// Navigate to login page
	err := la.page.Navigate("https://www.linkedin.com/login")
	if err != nil {
		return fmt.Errorf("failed to navigate to login: %w", err)
	}

	// Wait for page to load
	la.page.MustWaitLoad()
	la.humanDelay(3, 5)

	// Check if already logged in
	if la.isLoggedIn() {
		la.logger.Println("ℹ️ Already logged in")
		return nil
	}

	// Fill login form
	la.logger.Println("   📝 Filling login credentials...")

	// Type email with human-like behavior
	if err := la.humanType("#username", la.config.LinkedInEmail); err != nil {
		return fmt.Errorf("failed to type email: %w", err)
	}

	la.humanDelay(1, 3)

	// Type password
	if err := la.humanType("#password", la.config.LinkedInPassword); err != nil {
		return fmt.Errorf("failed to type password: %w", err)
	}

	la.humanDelay(1, 3)

	// Click submit
	submitBtn, err := la.page.Element("button[type='submit']")
	if err != nil {
		// Try alternative selector
		submitBtn, err = la.page.Element("button[data-litms-control-urn='login-submit']")
		if err != nil {
			return fmt.Errorf("submit button not found: %w", err)
		}
	}

	// Click with human-like mouse movement
	if err := la.humanClick(submitBtn); err != nil {
		return fmt.Errorf("failed to click submit: %w", err)
	}

	// Wait for login to complete
	la.page.MustWaitLoad()
	la.humanDelay(5, 8)

	// Check for security verification
	if la.isSecurityCheckRequired() {
		la.logger.Println("⚠️ Security verification required")
		la.handleSecurityVerification()
	}

	// Verify login was successful
	if !la.isLoggedIn() {
		return fmt.Errorf("login verification failed")
	}

	return nil
}

// isLoggedIn checks if user is logged in
func (la *LinkedInAutomation) isLoggedIn() bool {
	// Check for logged-in indicators
	indicators := []string{
		"nav.global-nav",
		"[data-test-global-nav-header]",
		"feed-shared-update-v2",
		"#global-nav",
	}

	for _, selector := range indicators {
		if _, err := la.page.Element(selector); err == nil {
			return true
		}
	}

	// Check page title
	title, err := la.page.Title()
	if err == nil {
		return strings.Contains(title, "LinkedIn") &&
			!strings.Contains(strings.ToLower(title), "login") &&
			!strings.Contains(strings.ToLower(title), "sign in")
	}

	return false
}

// isSecurityCheckRequired checks if security verification is needed
func (la *LinkedInAutomation) isSecurityCheckRequired() bool {
	title, err := la.page.Title()
	if err != nil {
		return false
	}

	securityIndicators := []string{
		"Security Verification",
		"Verify",
		"Checkpoint",
		"Challenge",
		"2FA",
	}

	for _, indicator := range securityIndicators {
		if strings.Contains(title, indicator) {
			return true
		}
	}

	return false
}

// handleSecurityVerification handles security checks
func (la *LinkedInAutomation) handleSecurityVerification() {
	la.logger.Println("🛡️ Security verification detected")
	la.logger.Println("   Please complete the verification manually in the browser")
	la.logger.Println("   You have 2 minutes to complete...")

	// Wait for manual verification
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Second)

		if !la.isSecurityCheckRequired() && la.isLoggedIn() {
			la.logger.Println("✅ Security verification completed")
			return
		}
	}

	la.logger.Println("⏰ Security verification timeout")
}

// performSearchAndConnect performs search and sends connection requests
func (la *LinkedInAutomation) performSearchAndConnect() error {
	la.logger.Println("🔍 Performing search...")

	// Navigate to search page
	searchURL := "https://www.linkedin.com/search/results/people/"
	err := la.page.Navigate(searchURL)
	if err != nil {
		return fmt.Errorf("failed to navigate to search: %w", err)
	}

	la.page.MustWaitLoad()
	la.humanDelay(4, 7)

	// Apply search filters
	if err := la.applySearchFilters(); err != nil {
		la.logger.Printf("⚠️ Failed to apply filters: %v", err)
	}

	// Scroll to load more results
	la.scrollRandomly()

	// Find connect buttons
	la.logger.Println("🤝 Looking for connection opportunities...")

	// Get all potential connect buttons
	connectButtons, err := la.page.Elements("button[aria-label*='Connect']")
	if err != nil {
		return fmt.Errorf("no connect buttons found: %w", err)
	}

	la.logger.Printf("   Found %d potential connections", len(connectButtons))

	// Process connect buttons
	processed := 0
	for i, btn := range connectButtons {
		if la.stats.ConnectionsSent >= la.config.DailyLimit {
			break
		}

		// Skip every few to appear more natural
		if i%3 == 0 {
			continue
		}

		// Scroll button into view
		btn.MustScrollIntoView()
		la.humanDelay(1, 2)

		// Check if button is still "Connect" (not pending)
		text, err := btn.Text()
		if err == nil && strings.Contains(text, "Connect") {
			// Click connect
			if err := la.humanClick(btn); err != nil {
				la.logger.Printf("⚠️ Failed to click connect button: %v", err)
				continue
			}

			la.humanDelay(1, 2)

			// Check if send button appears (for adding note)
			sendBtn, err := la.page.Element("button[aria-label='Send']")
			if err == nil {
				// Add personalized note
				if err := la.addConnectionNote(); err != nil {
					la.logger.Printf("⚠️ Failed to add note: %v", err)
				}

				// Send connection
				if err := la.humanClick(sendBtn); err != nil {
					la.logger.Printf("⚠️ Failed to send connection: %v", err)
					continue
				}

				la.stats.ConnectionsSent++
				la.stats.LastAction = time.Now()
				processed++

				la.logger.Printf("✅ Connection %d/%d sent", la.stats.ConnectionsSent, la.config.DailyLimit)

				// Random delay between connections
				delay := 15 + rand.Intn(30)
				la.logger.Printf("   ⏳ Waiting %d seconds before next...", delay)
				time.Sleep(time.Duration(delay) * time.Second)
			}
		}

		// Process only a few at a time
		if processed >= 5 {
			break
		}
	}

	return nil
}

// applySearchFilters applies search filters
func (la *LinkedInAutomation) applySearchFilters() error {
	// This is a simplified version - LinkedIn's search UI changes frequently
	// You may need to adjust selectors based on current LinkedIn interface

	la.logger.Println("   🔎 Applying search filters...")

	// Wait for filters to load
	la.humanDelay(2, 4)

	// Add filters based on config
	for _, keyword := range la.config.SearchKeywords {
		// Implementation depends on LinkedIn's current search interface
		// You might need to click on filter buttons and fill inputs
	}

	return nil
}

// addConnectionNote adds a personalized note to connection request
func (la *LinkedInAutomation) addConnectionNote() error {
	// Find note textarea
	noteArea, err := la.page.Element("textarea[name='message']")
	if err != nil {
		return err
	}

	// Generate personalized note
	note := generatePersonalizedNote()

	// Type note with human-like behavior
	return la.humanTypeElement(noteArea, note)
}

// generatePersonalizedNote creates a connection note
func generatePersonalizedNote() string {
	notes := []string{
		"Hi, I came across your profile and was impressed with your experience. I'd like to connect and learn from your insights in the industry.",
		"Hello, I noticed we share similar professional interests. I'd appreciate connecting to exchange ideas and opportunities.",
		"Hi there, I'm expanding my professional network in our field and would be glad to connect with you.",
		"Hello, I admire your professional background and would like to add you to my network.",
		"Hi, I believe we could mutually benefit from connecting given our shared professional focus.",
	}

	return notes[rand.Intn(len(notes))]
}

// STEALTH FUNCTIONS - Anti-bot detection techniques

// humanDelay adds randomized delays between actions
func (la *LinkedInAutomation) humanDelay(min, max int) {
	delay := time.Duration(min+rand.Intn(max-min)) * time.Second
	la.logger.Printf("   ⏳ Human delay: %v", delay)
	time.Sleep(delay)
}

// humanType types text with human-like imperfections
func (la *LinkedInAutomation) humanType(selector, text string) error {
	elem, err := la.page.Element(selector)
	if err != nil {
		return err
	}
	return la.humanTypeElement(elem, text)
}

// humanTypeElement types into element with human-like behavior
func (la *LinkedInAutomation) humanTypeElement(elem *rod.Element, text string) error {
	// Click on element first
	if err := la.humanClick(elem); err != nil {
		return err
	}

	la.humanDelay(1, 2)

	// Type with variable speed and occasional errors
	for _, ch := range text {
		// Random typing delay
		delay := 50 + rand.Intn(150) // 50-200ms between keystrokes
		time.Sleep(time.Duration(delay) * time.Millisecond)

		// Occasional typo (5% chance)
		if rand.Intn(100) < 5 {
			wrongChar := string(rune(ch + 1))
			elem.MustInput(wrongChar)
			time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
			elem.MustPress(input.Backspace)
			time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)
		}

		// Type character
		elem.MustInput(string(ch))
	}

	return nil
}

// humanClick performs human-like mouse movement and click
func (la *LinkedInAutomation) humanClick(elem *rod.Element) error {
	// Get element position
	box, err := elem.Shape()
	if err != nil {
		return err
	}

	// Calculate click position (center with slight randomness)
	centerX := box.X + box.Width/2
	centerY := box.Y + box.Height/2

	// Add randomness to click position
	centerX += float64(rand.Intn(10) - 5)
	centerY += float64(rand.Intn(10) - 5)

	// Move mouse with Bézier-like curve (simplified)
	la.page.Mouse.MustMove(centerX, centerY)

	// Small random delay before click
	time.Sleep(time.Duration(100+rand.Intn(300)) * time.Millisecond)

	// Click
	elem.MustClick()

	return nil
}

// scrollRandomly performs human-like scrolling
func (la *LinkedInAutomation) scrollRandomly() {
	la.logger.Println("   🖱️ Simulating human scrolling...")

	scrolls := 3 + rand.Intn(5)
	for i := 0; i < scrolls; i++ {
		// Random scroll distance and speed
		distance := 300 + rand.Intn(700)
		la.page.Mouse.MustScroll(0, float64(distance), 5)

		// Random pause between scrolls
		pause := 1 + rand.Intn(3)
		time.Sleep(time.Duration(pause) * time.Second)

		// Occasionally scroll back a bit
		if rand.Intn(10) < 3 {
			la.page.Mouse.MustScroll(0, float64(-distance/3), 3)
			time.Sleep(time.Duration(500+rand.Intn(1000)) * time.Millisecond)
		}
	}
}

// shouldOperate checks if we should operate based on time
func (la *LinkedInAutomation) shouldOperate() bool {
	now := time.Now()
	hour := now.Hour()
	weekday := now.Weekday()

	// Only operate on weekdays
	if weekday == time.Saturday || weekday == time.Sunday {
		return false
	}

	// Only during business hours (9 AM - 6 PM)
	return hour >= 9 && hour <= 18
}

// PrintStats displays automation statistics
func (la *LinkedInAutomation) PrintStats() {
	fmt.Println("\n📊 AUTOMATION STATISTICS")
	fmt.Println("========================")
	fmt.Printf("Start Time:      %s\n", la.stats.StartTime.Format("2006-01-02 15:04:05"))
	fmt.Printf("Duration:        %v\n", time.Since(la.stats.StartTime).Round(time.Minute))
	fmt.Printf("Connections Sent: %d/%d\n", la.stats.ConnectionsSent, la.config.DailyLimit)
	fmt.Printf("Last Action:     %s\n", la.stats.LastAction.Format("15:04:05"))
	fmt.Println("========================")
}

// Cleanup performs cleanup operations
func (la *LinkedInAutomation) Cleanup() {
	if la.cancel != nil {
		la.cancel()
	}

	if la.browser != nil {
		la.browser.Close()
	}

	la.logger.Println("✅ Cleanup completed")
}

// Additional helper function for mouse hovering
func (la *LinkedInAutomation) randomHover() {
	// Randomly hover over elements to simulate human behavior
	selectors := []string{
		"a",
		"button",
		"div[class*='feed']",
		"li[class*='item']",
	}

	if rand.Intn(10) < 4 { // 40% chance to hover
		selector := selectors[rand.Intn(len(selectors))]
		if elems, err := la.page.Elements(selector); err == nil && len(elems) > 0 {
			elem := elems[rand.Intn(len(elems))]
			if box, err := elem.Shape(); err == nil {
				x := box.X + float64(rand.Intn(int(box.Width)))
				y := box.Y + float64(rand.Intn(int(box.Height)))
				la.page.Mouse.MustMove(x, y)
				time.Sleep(time.Duration(500+rand.Intn(1500)) * time.Millisecond)
			}
		}
	}
}
