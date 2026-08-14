package response

import "time"

type JourneyListResponse struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	ScheduledDate *time.Time `json:"scheduled_date,omitempty"`
	Status        string     `json:"status"`
	StopCount     int        `json:"stop_count"`
	CreatedAt     time.Time  `json:"created_at"`
}

type JourneyDetailResponse struct {
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	ScheduledDate *time.Time            `json:"scheduled_date,omitempty"`
	Status        string                `json:"status"`
	Stops         []JourneyStopResponse `json:"stops"`
	CreatedAt     time.Time             `json:"created_at"`
}

type JourneyStopResponse struct {
	PlaceID   string  `json:"place_id"`
	PlaceName string  `json:"place_name,omitempty"`
	Address   string  `json:"address,omitempty"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Sequence  int     `json:"sequence"`
	Notes     string  `json:"notes,omitempty"`
}
