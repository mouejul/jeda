package request

type CreateLostReportRequest struct {
	ItemName        string      `json:"item_name" binding:"required,min=2,max=150"`
	Category        string      `json:"category,omitempty"`
	LastSeenPlaceID *string     `json:"last_seen_place_id,omitempty"`
	Description     string      `json:"description,omitempty" binding:"max=1000"`
	Media           []MediaItem `json:"media"`
}

type UpdateLostReportStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=found closed"`
}
