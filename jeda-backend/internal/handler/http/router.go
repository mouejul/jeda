package http

import (
	"github.com/gin-gonic/gin"
	"jeda-backend/internal/middleware"
)

type Handlers struct {
	Auth         *AuthHandler
	Place        *PlaceHandler
	Contribution *ContributionHandler
	Journey      *JourneyHandler
	Follow       *FollowHandler
	LostReport   *LostReportHandler
	Radar        *RadarHandler
	Media        *MediaHandler
	RadarWS      gin.HandlerFunc
}

type Middlewares struct {
	JWTSecret string
}

func SetupRouter(handlers *Handlers, mw *Middlewares) *gin.Engine {
	r := gin.New()

	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.ErrorHandler())
	
	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api/v1")
	{
		api.GET("/places", handlers.Place.GetNearby)
		api.GET("/places/:id", handlers.Place.GetByID)
		
		api.GET("/categories", func(c *gin.Context) { c.JSON(200, gin.H{"data": []string{}}) })
		api.GET("/contributions/feed", handlers.Contribution.GetFeed)
		api.GET("/lost-reports", handlers.LostReport.List)

		auth := api.Group("/auth")
		auth.Use(middleware.RateLimit())
		{
			auth.POST("/register", handlers.Auth.Register)
			auth.POST("/login", handlers.Auth.Login)
			auth.POST("/refresh", handlers.Auth.Refresh)
		}

		protected := api.Group("")
		protected.Use(middleware.RequireAuth(mw.JWTSecret))
		{
			protected.POST("/contributions", middleware.RateLimit(), handlers.Contribution.Submit)
			
			journeys := protected.Group("/journeys")
			{
				journeys.GET("", handlers.Journey.List)
				journeys.POST("", middleware.RateLimit(), handlers.Journey.Create)
				journeys.GET("/:id", handlers.Journey.GetByID)
				journeys.PUT("/:id", middleware.RateLimit(), handlers.Journey.Update)
				journeys.DELETE("/:id", handlers.Journey.Delete)
			}

			users := protected.Group("/users")
			{
				users.POST("/:id/follow", middleware.RateLimit(), handlers.Follow.Follow)
				users.DELETE("/:id/follow", handlers.Follow.Unfollow)
			}

			lost := protected.Group("/lost-reports")
			{
				lost.POST("", middleware.RateLimit(), handlers.LostReport.Create)
				lost.PATCH("/:id/status", handlers.LostReport.UpdateStatus)
			}

			protected.POST("/media/presign", middleware.RateLimit(), handlers.Media.Presign)
			
			loc := protected.Group("/user-locations")
			{
				loc.POST("", middleware.RateLimit(), handlers.Radar.UpdateLocation)
				loc.GET("/nearby", handlers.Radar.GetNearby)
			}

			protected.GET("/ws/radar", handlers.RadarWS)

			protected.GET("/notifications", func(c *gin.Context) { c.JSON(200, gin.H{"data": []string{}}) })
			protected.PATCH("/notifications/:id/read", func(c *gin.Context) { c.JSON(200, gin.H{}) })

			admin := protected.Group("/admin")
			admin.Use(middleware.RequireAdmin())
			{
				admin.PATCH("/contributions/:id/verify", handlers.Contribution.Verify)
			}
		}
	}

	return r
}
