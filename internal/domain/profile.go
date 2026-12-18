package domain

import "time"

type Profile struct {
	UserID      string
	Username    string
	DisplayName *string
	Bio         *string
	AvatarURL   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProfileUpdate replaces the editable fields of a user's profile. A nil DisplayName preserves the current name.
type ProfileUpdate struct {
	Username    string
	DisplayName *string
	Bio         *string
	AvatarURL   *string
}
