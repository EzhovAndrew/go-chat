package domain

import "time"

// UserProfile represents a user's profile information
type UserProfile struct {
	UserID    UserID
	Nickname  string
	Bio       string
	AvatarURL string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ProfileCreate represents data for creating a new user profile
type ProfileCreate struct {
	Nickname  string
	Bio       string
	AvatarURL string
}

// ProfileUpdate represents fields to update in a user profile
// Pointer fields indicate optional updates (nil = no change)
type ProfileUpdate struct {
	Nickname  *string
	Bio       *string
	AvatarURL *string
}
