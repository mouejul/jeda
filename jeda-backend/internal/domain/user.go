package domain

import "time"

type User struct {
	ID              string    `json:"id" db:"id"`
	Name            string    `json:"name" db:"username"`
	Email           string    `json:"email" db:"email"`
	PasswordHash    string    `json:"-" db:"password_hash"`
	Role            string    `json:"role" db:"role"`
	ProfilePhotoURL string    `json:"profile_photo_url" db:"profile_photo_url"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}
