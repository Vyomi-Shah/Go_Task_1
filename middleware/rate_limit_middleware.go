package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"realm1-task-api/ratelimit"
)

func RateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	limiter := ratelimit.NewSlidingWindow(limit, window)
	return func(c *gin.Context) {
		key := c.ClientIP() + "|" + c.FullPath()
		if c.FullPath() == "" {
			key = c.ClientIP() + "|" + c.Request.URL.Path
		}

		allowed, retryAfter := limiter.Allow(key)
		if !allowed {
			seconds := int(retryAfter.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Rate limit exceeded. Try again later.",
				"data":    nil,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
