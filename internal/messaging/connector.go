package messaging

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"

	"github.com/go-rod/rod"
)

type MessagingConfig struct {
	DailyLimit         int               `yaml:"daily_limit"`
	ConnectionTemplate string            `yaml:"connection_template"`
	FollowUpTemplate   string            `yaml:"followup_template"`
	Templates          map[string]string `yaml:"templates"`
	MinDelay           time.Duration     `yaml:"min_delay"`
	MaxDelay           time.Duration     `yaml:"max_delay"`
}

type Connector struct {
	config MessagingConfig
	repo   storage.Repository
}

func NewConnector(config MessagingConfig, repo storage.Repository) *Connector {
	return &Connector{
		config: config,
		repo:   repo,
	}
}

func (c *Connector) SendRequest(page *rod.Page, profile storage.Profile) error {
	// Navigate to profile
	page.MustNavigate(profile.URL)
	page.MustWaitLoad()

	// Check if Connect button exists
	if !page.MustHas(".pv-top-card-v2-ctas") {
		return fmt.Errorf("connect button not found")
	}

	// Find and click Connect button
	connectBtn := page.MustElementR("button", "Connect")
	if connectBtn == nil {
		connectBtn = page.MustElement(".artdeco-button--primary")
	}

	if connectBtn == nil {
		return fmt.Errorf("connect button not found")
	}

	// Human-like click
	stealth.HumanClick(page, connectBtn)

	// Wait for connection modal
	page.MustWaitStable()
	time.Sleep(1 * time.Second)

	// Check if note option is available
	if page.MustHas(".artdeco-modal") {
		// Click "Add a note"
		addNoteBtn := page.MustElementR("button", "Add a note")
		if addNoteBtn != nil {
			stealth.HumanClick(page, addNoteBtn)
			time.Sleep(500 * time.Millisecond)

			// Fill in personalized note
			noteTextarea := page.MustElement("textarea[name='message']")
			if noteTextarea != nil {
				personalizedNote := c.generatePersonalizedNote(profile)
				stealth.HumanType(page, personalizedNote)

				// Small delay before sending
				stealth.RandomSleep(1, 2)

				// Click send button
				sendBtn := page.MustElementR("button", "Send")
				if sendBtn != nil {
					stealth.HumanClick(page, sendBtn)
				}
			}
		} else {
			// Just send connection without note
			sendBtn := page.MustElementR("button", "Send")
			if sendBtn != nil {
				stealth.HumanClick(page, sendBtn)
			}
		}
	}

	// Wait for confirmation
	page.MustWaitStable()
	time.Sleep(2 * time.Second)

	// Save connection attempt
	connection := storage.Connection{
		ProfileID:  profile.ID,
		Status:     "pending",
		Note:       c.generatePersonalizedNote(profile),
		SentAt:     time.Now(),
		ProfileURL: profile.URL,
	}

	if err := c.repo.SaveConnection(connection); err != nil {
		return fmt.Errorf("failed to save connection: %w", err)
	}

	// Update profile status
	profile.ConnectionSent = time.Now()
	if err := c.repo.SaveProfile(profile); err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}

	return nil
}

func (c *Connector) generatePersonalizedNote(profile storage.Profile) string {
	note := c.config.ConnectionTemplate
	if note == "" {
		note = "Hi {name}, I came across your profile and was impressed by your experience. I'd love to connect and learn from your expertise."
	}

	// Replace template variables
	note = strings.ReplaceAll(note, "{name}", strings.Split(profile.Name, " ")[0])
	note = strings.ReplaceAll(note, "{company}", profile.Company)
	note = strings.ReplaceAll(note, "{title}", profile.Title)
	note = strings.ReplaceAll(note, "{location}", profile.Location)

	// Ensure note is within LinkedIn's character limit (300 chars)
	if len(note) > 300 {
		note = note[:297] + "..."
	}

	return note
}

func (c *Connector) HasReachedDailyLimit() bool {
	connections, err := c.repo.GetSentConnectionsToday()
	if err != nil {
		return true // Fail safe
	}

	return len(connections) >= c.config.DailyLimit
}

func (c *Connector) GetTodayConnectionCount() (int, error) {
	connections, err := c.repo.GetSentConnectionsToday()
	if err != nil {
		return 0, err
	}
	return len(connections), nil
}
