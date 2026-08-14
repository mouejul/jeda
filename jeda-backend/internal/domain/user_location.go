package domain

import "time"

type UserLocation struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Latitude  float64   `json:"latitude" db:"latitude"`
	Longitude float64   `json:"longitude" db:"longitude"`
	IsVisible bool      `json:"is_visible" db:"is_visible"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
