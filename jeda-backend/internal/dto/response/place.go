package response

import "time"

type PlaceResponse struct {
	ID             string    `json:"id"`
	CategoryID     string    `json:"category_id"`
	CategoryName   string    `json:"category_name,omitempty"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	Address        string    `json:"address,omitempty"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	Rating         float64   `json:"rating"`
	DistanceKm     float64   `json:"distance_km,omitempty"`
	AtmosphereTags []string  `json:"atmosphere_tags,omitempty"`
	MediaURLs      []string  `json:"media_urls,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type PlaceDetailResponse struct {
	PlaceResponse
	Contributions []ContributionShortResponse `json:"contributions,omitempty"`
}

type ContributionShortResponse struct {
	ID         string `json:"id"`
	Experience string `json:"experience"`
	Rating     *int   `json:"rating,omitempty"`
}
