package request

type UpdateLocationRequest struct {
	Lat       float64 `json:"lat" binding:"required"`
	Lng       float64 `json:"lng" binding:"required"`
	IsVisible *bool   `json:"is_visible" binding:"required"`
}

type NearbyUsersRequest struct {
	Lat    float64 `form:"lat" binding:"required"`
	Lng    float64 `form:"lng" binding:"required"`
	Radius float64 `form:"radius,default=2.0" binding:"max=5.0"`
	Scope  string  `form:"scope,default=following" binding:"oneof=following all"`
}
