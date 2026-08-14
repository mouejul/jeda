package request

type MediaItem struct {
	MediaType string `json:"media_type"`
	MediaURL  string `json:"media_url"`
}

type CreateContributionRequest struct {
	PlaceID        string      `json:"place_id,omitempty"`
	PlaceName      string      `json:"place_name" binding:"required_without=PlaceID"`
	CategoryID     string      `json:"category_id" binding:"required_without=PlaceID"`
	Address        string      `json:"address,omitempty"`
	Latitude       float64     `json:"latitude" binding:"required_without=PlaceID"`
	Longitude      float64     `json:"longitude" binding:"required_without=PlaceID"`
	Experience     string      `json:"experience,omitempty" binding:"max=2000"`
	AtmosphereTags []string    `json:"atmosphere_tags,omitempty" binding:"max=3"`
	Rating         *int        `json:"rating,omitempty" binding:"omitempty,min=1,max=5"`
	Media          []MediaItem `json:"media"`
}
