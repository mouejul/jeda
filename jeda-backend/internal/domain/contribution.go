package domain

import (
	"time"

	"github.com/lib/pq"
)

type ContributionStatus string

const (
	ContributionStatusPending  ContributionStatus = "pending"
	ContributionStatusApproved ContributionStatus = "approved"
	ContributionStatusRejected ContributionStatus = "rejected"
)

type Contribution struct {
	ID             string             `json:"id" db:"id"`
	UserID         string             `json:"user_id" db:"user_id"`
	PlaceID        string             `json:"place_id" db:"place_id"`
	Experience     string             `json:"experience" db:"review"`
	AtmosphereTags pq.StringArray     `json:"atmosphere_tags" db:"atmosphere_tags"`
	Rating         *int               `json:"rating" db:"rating"`
	Status         ContributionStatus `json:"status" db:"status"`
	CreatedAt      time.Time          `json:"created_at" db:"created_at"`
}

type ContributionMedia struct {
	ID             string `json:"id" db:"id"`
	ContributionID string `json:"contribution_id" db:"contribution_id"`
	MediaType      string `json:"media_type" db:"media_type"`
	MediaURL       string `json:"media_url" db:"media_url"`
	SortOrder      int    `json:"sort_order" db:"sort_order"`
}
