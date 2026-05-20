package banner

import "time"

type Banner struct {
	ID        string
	ImageURL  string
	Title     string
	Subtitle  *string
	CtaLabel  *string
	CtaRoute  *string
	ExpiresAt *time.Time
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ActiveBanner struct {
	ID        string     `json:"id"`
	ImageURL  string     `json:"imageUrl"`
	Title     string     `json:"title"`
	Subtitle  *string    `json:"subtitle"`
	CtaLabel  *string    `json:"ctaLabel"`
	CtaRoute  *string    `json:"ctaRoute"`
	ExpiresAt *time.Time `json:"expiresAt"`
}
