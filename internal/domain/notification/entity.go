package notification

import "time"

type Notification struct {
	ID        string
	UserID    string
	Title     string
	Body      string
	IsRead    bool
	Type      string
	CreatedAt time.Time
}

type UnreadCount struct {
	Count int `json:"count"`
}
