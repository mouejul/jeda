package response

type NearbyUserResponse struct {
	UserID          string  `json:"user_id"`
	Name            string  `json:"name"`
	ProfilePhotoURL string  `json:"profile_photo_url,omitempty"`
	DistanceM       float64 `json:"distance_m"`
}
