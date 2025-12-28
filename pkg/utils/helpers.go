package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// InitLogger initializes structured logging
func InitLogger(level string) *log.Logger {
	logLevels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}

	selectedLevel := logLevels[strings.ToLower(level)]
	if selectedLevel == 0 {
		selectedLevel = 1 // Default to info
	}

	return log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)
}

// LogWithContext creates a log entry with context
func LogWithContext(logger *log.Logger, level, message string, context map[string]interface{}) {
	contextJSON, _ := json.Marshal(context)
	logger.Printf("[%s] %s | Context: %s", strings.ToUpper(level), message, string(contextJSON))
}

// ValidateEmail checks if email is valid
func ValidateEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// EnsureDir ensures a directory exists
func EnsureDir(dirPath string) error {
	return os.MkdirAll(dirPath, 0755)
}

// ReadFile reads a file and returns its contents
func ReadFile(filePath string) ([]byte, error) {
	return os.ReadFile(filePath)
}

// WriteFile writes data to a file
func WriteFile(filePath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(filePath)
	if err := EnsureDir(dir); err != nil {
		return err
	}
	return os.WriteFile(filePath, data, perm)
}

// FileExists checks if a file exists
func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

// GenerateRandomString generates a random string of specified length
func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// ParseDuration safely parses a duration string
func ParseDuration(durationStr string) (time.Duration, error) {
	if durationStr == "" {
		return 0, nil
	}
	return time.ParseDuration(durationStr)
}

// FormatDuration formats duration for display
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.0fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.0fm", d.Minutes())
	}
	return fmt.Sprintf("%.1fh", d.Hours())
}

// TruncateString truncates a string to max length
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength-3] + "..."
}

// ExtractDomain extracts domain from URL
func ExtractDomain(url string) string {
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "www.")
	if idx := strings.Index(url, "/"); idx != -1 {
		return url[:idx]
	}
	return url
}

// SafeSplit splits string with length check
func SafeSplit(s string, sep string, n int) []string {
	parts := strings.SplitN(s, sep, n)
	if len(parts) < n {
		// Pad with empty strings
		for i := len(parts); i < n; i++ {
			parts = append(parts, "")
		}
	}
	return parts
}

// Retry executes a function with retry logic
func Retry(attempts int, delay time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		if i < attempts-1 {
			time.Sleep(delay)
			delay *= 2 // Exponential backoff
		}
	}
	return fmt.Errorf("after %d attempts, last error: %v", attempts, err)
}

// MapToString converts map to string for logging
func MapToString(m map[string]interface{}) string {
	bytes, err := json.Marshal(m)
	if err != nil {
		return fmt.Sprintf("%v", m)
	}
	return string(bytes)
}

// CleanString removes extra whitespace
func CleanString(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

// ParseTimeRange parses time range string
func ParseTimeRange(timeStr string) (start, end time.Time, err error) {
	parts := strings.Split(timeStr, "-")
	if len(parts) != 2 {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid time range format")
	}

	layout := "15:04"
	start, err = time.Parse(layout, strings.TrimSpace(parts[0]))
	if err != nil {
		return
	}
	end, err = time.Parse(layout, strings.TrimSpace(parts[1]))
	return
}

// IsInTimeRange checks if current time is within range
func IsInTimeRange(start, end time.Time) bool {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	checkTime := time.Date(today.Year(), today.Month(), today.Day(),
		start.Hour(), start.Minute(), 0, 0, today.Location())
	endTime := time.Date(today.Year(), today.Month(), today.Day(),
		end.Hour(), end.Minute(), 0, 0, today.Location())

	return now.After(checkTime) && now.Before(endTime)
}
