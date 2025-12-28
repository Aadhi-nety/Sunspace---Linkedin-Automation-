package auth

import (
	"time"

	"github.com/go-rod/rod/lib/proto"
)

type Session struct {
	Cookies    []*proto.NetworkCookie
	UserAgent  string
	ExpiresAt  time.Time
	CreatedAt  time.Time
	LastUsedAt time.Time
}

func NewSession(cookies []*proto.NetworkCookie, userAgent string) *Session {
	return &Session{
		Cookies:    cookies,
		UserAgent:  userAgent,
		ExpiresAt:  time.Now().Add(24 * time.Hour),
		CreatedAt:  time.Now(),
		LastUsedAt: time.Now(),
	}
}

func (s *Session) IsValid() bool {
	return time.Now().Before(s.ExpiresAt) && len(s.Cookies) > 0
}

func (s *Session) Refresh() {
	s.LastUsedAt = time.Now()
	// LinkedIn sessions typically last 24 hours
	s.ExpiresAt = time.Now().Add(24 * time.Hour)
}

func (s *Session) HasRequiredCookies() bool {
	requiredCookies := []string{
		"li_at",
		"JSESSIONID",
		"bcookie",
		"lang",
		"lidc",
	}

	cookieMap := make(map[string]bool)
	for _, cookie := range s.Cookies {
		cookieMap[cookie.Name] = true
	}

	for _, required := range requiredCookies {
		if !cookieMap[required] {
			return false
		}
	}

	return true
}
