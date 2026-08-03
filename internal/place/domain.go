package place

import (
	"context"
	"time"

	"github.com/google/uuid"
)


// Coordinate represents a geographic point
type Coordinate struct {
	Lng float64 `json:"lng"`
	Lat float64 `json:"lat"`
}

// Place represents a physical location in the city
type Place struct {
	ID            uuid.UUID  `json:"id"`
	ContributorID uuid.UUID  `json:"contributor_id"`
	Name          string     `json:"name"`
	Description   string     `json:"description"`
	VibeCategory  string     `json:"vibe_category"`
	Coordinate    Coordinate `json:"coordinate"`
	EstimatedCost float64    `json:"estimated_cost"`
	MediaURLs     []string   `json:"media_urls"`
	CreatedAt     time.Time  `json:"created_at"`
}

// FetchPlacesParams holds the parameters for finding nearby places
type FetchPlacesParams struct {
	Lat      float64
	Lng      float64
	RadiusKm float64
	Category string // Optional
}

// PlaceRepository represent the place's repository contract
type PlaceRepository interface {
	Create(ctx context.Context, place *Place) error
	FetchNearby(ctx context.Context, params FetchPlacesParams) ([]Place, error)
	GetByID(ctx context.Context, id uuid.UUID) (Place, error)
}

// PlaceUsecase represent the place's usecase contract
type PlaceUsecase interface {
	Create(ctx context.Context, place *Place) error
	FetchNearby(ctx context.Context, params FetchPlacesParams) ([]Place, error)
	GetByID(ctx context.Context, id uuid.UUID) (Place, error)
}
