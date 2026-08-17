package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"sync/atomic"
)

var requestSequence uint64

func SafeHTTP() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = fmt.Sprintf("studio-%d", atomic.AddUint64(&requestSequence, 1))
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}
