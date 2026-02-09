package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/theanh2906/go-backend/internal/config"
)

type visitor struct {
	lastSeen time.Time
	count    int
}

var (
	visitors = make(map[string]*visitor)
	mu       sync.RWMutex
)

func RateLimit(cfg config.RateLimitConfig) gin.HandlerFunc {
	// Cleanup goroutine
	go cleanupVisitors()

	return func(c *gin.Context) {
		if !cfg.Enabled {
			c.Next()
			return
		}

		ip := c.ClientIP()
		mu.Lock()
		v, exists := visitors[ip]

		if !exists {
			visitors[ip] = &visitor{
				lastSeen: time.Now(),
				count:    1,
			}
			mu.Unlock()
			c.Next()
			return
		}

		// Reset counter if last request was more than 1 minute ago
		if time.Since(v.lastSeen) > time.Minute {
			v.count = 1
			v.lastSeen = time.Now()
			mu.Unlock()
			c.Next()
			return
		}

		// Check if limit exceeded
		if v.count >= cfg.RequestsPerMinute {
			mu.Unlock()
			c.Header("X-RateLimit-Limit", string(rune(cfg.RequestsPerMinute)))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", string(rune(v.lastSeen.Add(time.Minute).Unix())))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		v.count++
		v.lastSeen = time.Now()
		mu.Unlock()

		c.Header("X-RateLimit-Limit", string(rune(cfg.RequestsPerMinute)))
		c.Header("X-RateLimit-Remaining", string(rune(cfg.RequestsPerMinute-v.count)))
		c.Next()
	}
}

func cleanupVisitors() {
	for {
		time.Sleep(time.Minute)
		mu.Lock()
		for ip, v := range visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(visitors, ip)
			}
		}
		mu.Unlock()
	}
}
