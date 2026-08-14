package domain

import "time"

type PlaceStatus string

const (
	PlaceStatusPending  PlaceStatus = "pending"
	PlaceStatusApproved PlaceStatus = "approved"
	PlaceStatusRejected PlaceStatus = "rejected"
)

type Place struct {
	ID          string      `json:"id" db:"id"`
	CategoryID  string      `json:"category_id" db:"category_id"`
	Name        string      `json:"name" db:"name"`
	Description string      `json:"description" db:"description"`
	Address     string      `json:"address" db:"address"`
	Latitude    float64     `json:"latitude" db:"latitude"`
	Longitude   float64     `json:"longitude" db:"longitude"`
	Rating      float64     `json:"rating" db:"rating"`
	Status      PlaceStatus `json:"status" db:"status"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
}
