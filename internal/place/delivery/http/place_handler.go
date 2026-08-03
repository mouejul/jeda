package http

import (
	"net/http"
	"strconv"

	"jeda-backend/internal/place"

	"github.com/gin-gonic/gin"
)

type PlaceHandler struct {
	PlaceUsecase place.PlaceUsecase
}

func NewPlaceHandler(r *gin.Engine, us place.PlaceUsecase) {
	handler := &PlaceHandler{
		PlaceUsecase: us,
	}

	v1 := r.Group("/api/v1")
	{
		v1.POST("/places", handler.Create)
		v1.GET("/places", handler.FetchNearby)
	}
}

func (h *PlaceHandler) Create(c *gin.Context) {
	var place place.Place
	if err := c.ShouldBindJSON(&place); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "fail",
			"message": err.Error(),
		})
		return
	}

	// In a real application, ContributorID is usually set from the authenticated user's JWT
	// extracted via middleware into the gin.Context. We assume it's passed in JSON for now.

	if err := h.PlaceUsecase.Create(c.Request.Context(), &place); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data": gin.H{
			"place": place,
		},
	})
}

func (h *PlaceHandler) FetchNearby(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.Query("radius_km")
	category := c.Query("category")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "invalid or missing lat"})
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "fail", "message": "invalid or missing lng"})
		return
	}

	// If radius_km is missing or invalid, it becomes 0, and usecase logic defaults it to 5km
	radius, _ := strconv.ParseFloat(radiusStr, 64)

	params := place.FetchPlacesParams{
		Lat:      lat,
		Lng:      lng,
		RadiusKm: radius,
		Category: category,
	}

	places, err := h.PlaceUsecase.FetchNearby(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
		return
	}

	// Return empty array instead of null for better frontend handling
	if places == nil {
		places = []place.Place{}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"places": places,
		},
	})
}
