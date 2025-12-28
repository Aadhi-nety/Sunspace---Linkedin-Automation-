package storage

import "time"

type Profile struct {
	ID             int
	Name           string
	Headline       string
	Location       string
	URL            string
	Company        string
	Title          string
	Searched       time.Time
	Connected      bool
	ConnectionSent time.Time
	FollowUpSent   bool
	FollowUpSentAt time.Time
	CreatedAt      time.Time
}

type Connection struct {
	ID             int
	ProfileID      int
	ProfileURL     string
	ProfileName    string
	Company        string
	Title          string
	Status         string // "pending", "accepted", "rejected", "ignored"
	Note           string
	SentAt         time.Time
	AcceptedAt     time.Time
	FollowUpSent   bool
	FollowUpSentAt time.Time
}

type Message struct {
	ID           int
	ConnectionID int
	Content      string
	SentAt       time.Time
	Read         bool
	IsResponse   bool
}

type ActivityLog struct {
	ID        int
	Action    string
	Target    string
	Success   bool
	Error     string
	Timestamp time.Time
}
