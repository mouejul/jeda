package response

import "time"

type ContributionResponse struct {
	ID             string          `json:"id"`
	UserID         string          `json:"user_id"`
	PlaceID        string          `json:"place_id"`
	PlaceName      string          `json:"place_name,omitempty"`
	Experience     string          `json:"experience,omitempty"`
	AtmosphereTags []string        `json:"atmosphere_tags,omitempty"`
	Rating         *int            `json:"rating,omitempty"`
	Status         string          `json:"status"`
	Media          []MediaResponse `json:"media,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
}

type ContributionFeedResponse struct {
	ContributionResponse
	UserName     string `json:"user_name"`
	UserPhotoURL string `json:"user_photo_url,omitempty"`
}
