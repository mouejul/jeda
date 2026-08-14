package request

import "time"

type CreateJourneyRequest struct {
	Name          string      `json:"name" binding:"required,min=3,max=150"`
	Description   string      `json:"description,omitempty" binding:"max=500"`
	ScheduledDate *time.Time  `json:"scheduled_date,omitempty"`
	Stops         []StopItem  `json:"stops" binding:"required,min=1,max=10,dive"`
}

type StopItem struct {
	PlaceID  string `json:"place_id" binding:"required"`
	Sequence int    `json:"sequence" binding:"required,min=1"`
	Notes    string `json:"notes,omitempty"`
}
