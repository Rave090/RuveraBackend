package user

import "time"

type Role string

const (
	RoleUser          Role = "user"
	RoleVendor        Role = "vendor"
	RoleDermatologist Role = "dermatologist"
)

type User struct {
	ID                     string
	Email                  string
	DisplayName            string
	Role                   Role
	AvatarURL              *string
	PasswordHash           string
	HasCompletedOnboarding bool
	DeletedAt              *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type Profile struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	DisplayName string  `json:"displayName"`
	Role        Role    `json:"role"`
	AvatarURL   *string `json:"avatarUrl"`
}

type HomeProfile struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	Email                  string  `json:"email"`
	AvatarURL              *string `json:"avatarUrl"`
	Role                   Role    `json:"role"`
	HasCompletedOnboarding bool    `json:"hasCompletedOnboarding"`
}

func (u *User) ToProfile() Profile {
	return Profile{
		ID:          u.ID,
		Email:       u.Email,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		AvatarURL:   u.AvatarURL,
	}
}

func (u *User) ToHomeProfile() HomeProfile {
	return HomeProfile{
		ID:                     u.ID,
		Name:                   u.DisplayName,
		Email:                  u.Email,
		AvatarURL:              u.AvatarURL,
		Role:                   u.Role,
		HasCompletedOnboarding: u.HasCompletedOnboarding,
	}
}
