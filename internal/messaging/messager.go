package messaging

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/internal/stealth"
	"linkedin-automation/internal/storage"

	"github.com/go-rod/rod"
)

type Messager struct {
	config MessagingConfig
	repo   storage.Repository
}

func NewMessager(config MessagingConfig, repo storage.Repository) *Messager {
	return &Messager{
		config: config,
		repo:   repo,
	}
}

func (m *Messager) ProcessNewConnections(page *rod.Page) error {
	// Navigate to My Network page
	page.MustNavigate("https://www.linkedin.com/mynetwork/invite-connect/connections/")
	page.MustWaitLoad()

	// Scroll to load all connections
	m.scrollConnections(page)

	// Get new connections from database that haven't been messaged
	newConnections, err := m.repo.GetNewConnections()
	if err != nil {
		return fmt.Errorf("failed to get new connections: %w", err)
	}

	// Send follow-up messages
	for _, connection := range newConnections {
		if err := m.sendFollowUpMessage(page, connection); err != nil {
			// Log error but continue with others
			fmt.Printf("Failed to send follow-up to %s: %v\n", connection.ProfileName, err)
			continue
		}

		// Human-like delay between messages - FIXED: Convert duration to seconds
		stealth.RandomSleep(int(m.config.MinDelay.Seconds()), int(m.config.MaxDelay.Seconds()))
	}

	return nil
}

func (m *Messager) scrollConnections(page *rod.Page) {
	scrollHeight := page.MustEval("() => document.body.scrollHeight").Int()
	viewportHeight := page.MustEval("() => window.innerHeight").Int()

	currentPos := 0
	for currentPos < scrollHeight {
		// Variable scroll speed
		scrollAmount := stealth.RandomInt(200, 500)

		page.MustEval(fmt.Sprintf("() => window.scrollTo(0, %d)", currentPos))
		currentPos += scrollAmount

		// Random pause
		if stealth.RandomFloat() < 0.2 {
			stealth.RandomSleep(0, 1)
		}

		// Check if we need to load more content
		if currentPos > scrollHeight-viewportHeight {
			time.Sleep(2 * time.Second)
			newHeight := page.MustEval("() => document.body.scrollHeight").Int()
			if newHeight > scrollHeight {
				scrollHeight = newHeight
			}
		}
	}
}

func (m *Messager) sendFollowUpMessage(page *rod.Page, connection storage.Connection) error {
	// Navigate to messaging page for this connection
	messageURL := fmt.Sprintf("https://www.linkedin.com/messaging/compose/?recipient=%s", connection.ProfileID)
	page.MustNavigate(messageURL)
	page.MustWaitLoad()

	// Check if message input is available
	if !page.MustHas(".msg-form__contenteditable") {
		return fmt.Errorf("message input not found")
	}

	// Find message input
	msgInput := page.MustElement(".msg-form__contenteditable")
	if msgInput == nil {
		return fmt.Errorf("message input not found")
	}

	// Click on input
	stealth.HumanClick(page, msgInput)

	// Type follow-up message
	followUpMessage := m.generateFollowUpMessage(connection)
	stealth.HumanType(page, followUpMessage)

	// Small delay before sending
	stealth.RandomSleep(1, 2)

	// Click send button
	sendBtn := page.MustElement(".msg-form__send-button")
	if sendBtn != nil {
		stealth.HumanClick(page, sendBtn)
	}

	// Wait for send confirmation
	page.MustWaitStable()
	time.Sleep(2 * time.Second)

	// Save message record
	message := storage.Message{
		ConnectionID: connection.ID,
		Content:      followUpMessage,
		SentAt:       time.Now(),
		Read:         false,
	}

	if err := m.repo.SaveMessage(message); err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	// Update connection status in database
	// Note: You'll need to add an UpdateConnection method to your repository
	// connection.FollowUpSent = true
	// connection.FollowUpSentAt = time.Now()

	return nil
}

func (m *Messager) generateFollowUpMessage(connection storage.Connection) string {
	message := m.config.FollowUpTemplate
	if message == "" {
		message = "Hi {name}, thanks for connecting! I look forward to seeing your posts and learning from your experience."
	}

	// Replace template variables
	message = strings.ReplaceAll(message, "{name}", strings.Split(connection.ProfileName, " ")[0])
	message = strings.ReplaceAll(message, "{company}", connection.Company)
	message = strings.ReplaceAll(message, "{title}", connection.Title)

	// Keep message concise
	if len(message) > 500 {
		message = message[:497] + "..."
	}

	return message
}

func (m *Messager) CheckForResponse(page *rod.Page, connectionID int) (bool, error) {
	// Navigate to conversation
	conversationURL := fmt.Sprintf("https://www.linkedin.com/messaging/thread/%d/", connectionID)
	page.MustNavigate(conversationURL)
	page.MustWaitLoad()

	// Check for new messages
	newMessages := page.MustElements(".msg-s-event-listitem--incoming")
	if len(newMessages) > 0 {
		// Parse the latest message
		latestMessage := newMessages[len(newMessages)-1]
		content, _ := latestMessage.Text()

		// Save response
		response := storage.Message{
			ConnectionID: connectionID,
			Content:      content,
			SentAt:       time.Now(),
			Read:         true,
			IsResponse:   true,
		}

		if err := m.repo.SaveMessage(response); err != nil {
			return false, fmt.Errorf("failed to save response: %w", err)
		}

		return true, nil
	}

	return false, nil
}
