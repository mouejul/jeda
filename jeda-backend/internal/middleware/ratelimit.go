package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"jeda-backend/pkg/apperror"
)

type rateLimiter struct {
	sync.Mutex
	tokens int
	last   time.Time
}

var (
	clients sync.Map
)

func RateLimit() gin.HandlerFunc {
	const (
		maxTokens = 60
		rate      = time.Minute
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		v, _ := clients.LoadOrStore(ip, &rateLimiter{
			tokens: maxTokens,
			last:   time.Now(),
		})
		limiter := v.(*rateLimiter)

		limiter.Lock()
		defer limiter.Unlock()

		now := time.Now()
		elapsed := now.Sub(limiter.last)
		
		// Replenish tokens
		newTokens := int(elapsed.Minutes() * float64(maxTokens))
		if newTokens > 0 {
			limiter.tokens += newTokens
			if limiter.tokens > maxTokens {
				limiter.tokens = maxTokens
			}
			limiter.last = now
		}

		if limiter.tokens > 0 {
			limiter.tokens--
			c.Next()
		} else {
			c.Error(apperror.Validation("Too many requests"))
			c.Abort()
		}
	}
}
