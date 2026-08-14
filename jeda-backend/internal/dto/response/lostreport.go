package response

import "time"

type LostReportResponse struct {
	ID              string          `json:"id"`
	UserID          string          `json:"user_id"`
	ItemName        string          `json:"item_name"`
	Category        string          `json:"category,omitempty"`
	LastSeenPlaceID *string         `json:"last_seen_place_id,omitempty"`
	Description     string          `json:"description,omitempty"`
	Status          string          `json:"status"`
	Media           []MediaResponse `json:"media,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}
