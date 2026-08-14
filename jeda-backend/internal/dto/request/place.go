package request

type NearbyPlacesRequest struct {
	Lat        float64  `form:"lat" binding:"required"`
	Lng        float64  `form:"lng" binding:"required"`
	Radius     float64  `form:"radius,default=5.0" binding:"max=20.0"`
	CategoryID string   `form:"category_id,omitempty"`
	Tags       []string `form:"tags,omitempty"`
}
