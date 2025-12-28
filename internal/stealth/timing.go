package stealth

import (
	"math/rand"
	"time"

	"linkedin-automation/config"
)

// RandomDelay returns a random duration between min and max
func RandomDelay(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	diff := max - min
	return min + time.Duration(rand.Int63n(int64(diff)))
}

// RandomSleep sleeps for a random duration between min and max seconds
func RandomSleep(min, max int) {
	if min >= max {
		time.Sleep(time.Duration(min) * time.Second)
		return
	}
	delay := min + rand.Intn(max-min+1)
	time.Sleep(time.Duration(delay) * time.Second)
}

// RandomInt returns a random integer between min and max
func RandomInt(min, max int) int {
	if min >= max {
		return min
	}
	return min + rand.Intn(max-min+1)
}

// RandomFloat returns a random float between 0 and 1
func RandomFloat() float64 {
	return rand.Float64()
}

// ShouldOperateNow checks if current time is within operating hours
func ShouldOperateNow(behavior config.BehaviorConfig) bool {
	now := time.Now()
	currentHour := now.Hour()

	// If no operating hours defined, operate anytime
	if len(behavior.OperatingHours) == 0 {
		return true
	}

	for _, hours := range behavior.OperatingHours {
		startHour, startMin := parseTime(hours.Start)
		endHour, endMin := parseTime(hours.End)

		currentMin := now.Minute()
		currentTotal := currentHour*60 + currentMin
		startTotal := startHour*60 + startMin
		endTotal := endHour*60 + endMin

		if currentTotal >= startTotal && currentTotal <= endTotal {
			return true
		}
	}

	return false
}

func parseTime(timeStr string) (hour, minute int) {
	if len(timeStr) != 5 || timeStr[2] != ':' {
		return 9, 0 // Default to 9:00
	}

	hour = int(timeStr[0]-'0')*10 + int(timeStr[1]-'0')
	minute = int(timeStr[3]-'0')*10 + int(timeStr[4]-'0')
	return
}

// NaturalScrollDelay calculates delay for natural scrolling behavior
func NaturalScrollDelay(scrollDistance, speed int) time.Duration {
	// Longer scrolls have longer delays
	baseDelay := 50 + scrollDistance/100

	// Add random variation
	variation := rand.Intn(30) - 15

	// Adjust for speed (faster scrolling = shorter delay)
	speedFactor := 100 - speed
	delayMs := baseDelay + variation + speedFactor/10

	if delayMs < 10 {
		delayMs = 10
	}

	return time.Millisecond * time.Duration(delayMs)
}

// ExponentialBackoff calculates delay for retry operations
func ExponentialBackoff(attempt int, baseDelay time.Duration) time.Duration {
	// Exponential backoff with jitter
	delay := baseDelay * time.Duration(1<<uint(attempt))
	jitter := time.Duration(rand.Int63n(int64(delay / 2)))
	return delay + jitter
}
