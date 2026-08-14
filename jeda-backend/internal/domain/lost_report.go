package domain

import "time"

type LostReportStatus string

const (
	LostReportStatusOpen   LostReportStatus = "open"
	LostReportStatusFound  LostReportStatus = "found"
	LostReportStatusClosed LostReportStatus = "closed"
)

type LostReport struct {
	ID               string           `json:"id" db:"id"`
	UserID           string           `json:"user_id" db:"user_id"`
	ItemName         string           `json:"item_name" db:"item_name"`
	Category         string           `json:"category" db:"category"`
	LastSeenPlaceID  *string          `json:"last_seen_place_id" db:"last_seen_place_id"`
	Description      string           `json:"description" db:"description"`
	Status           LostReportStatus `json:"status" db:"status"`
	CreatedAt        time.Time        `json:"created_at" db:"created_at"`
}

type LostReportMedia struct {
	ID           string `json:"id" db:"id"`
	LostReportID string `json:"lost_report_id" db:"report_id"`
	MediaType    string `json:"media_type" db:"media_type"`
	MediaURL     string `json:"media_url" db:"media_url"`
}
