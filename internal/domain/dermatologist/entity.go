package dermatologist

import "time"

type Dermatologist struct {
	ID              string
	Name            string
	Specialization  string
	Rating          float64
	ReviewCount     int
	AvatarURL       *string
	IsOnline        bool
	YearsExperience int
	ConsultationFee float64
	Currency        string
	DeletedAt       *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Featured struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Specialization  string  `json:"specialization"`
	Rating          float64 `json:"rating"`
	ReviewCount     int     `json:"reviewCount"`
	AvatarURL       *string `json:"avatarUrl"`
	IsOnline        bool    `json:"isOnline"`
	YearsExperience int     `json:"yearsExperience"`
	ConsultationFee float64 `json:"consultationFee"`
	Currency        string  `json:"currency"`
}
