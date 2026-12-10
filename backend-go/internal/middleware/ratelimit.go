package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	count   int
	resetAt time.Time
}

var (
	rlMu      sync.Mutex
	rlBuckets = map[string]*bucket{}
)

// RateLimit returns a middleware allowing at most `max` requests per `window`
// per client IP. Intended for auth endpoints to slow brute-force attempts.
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		rlMu.Lock()
		b, ok := rlBuckets[ip]
		now := time.Now()
		if !ok || now.After(b.resetAt) {
			b = &bucket{count: 0, resetAt: now.Add(window)}
			rlBuckets[ip] = b
		}
		b.count++
		allowed := b.count <= max
		rlMu.Unlock()
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many requests. Please try again later.",
				"data":    nil,
			})
			return
		}
		c.Next()
	}
}
