package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/authentication/internal/metrics"
)

// Observe counts and times each request by its route's pattern, never its
// path, so an id in the address adds no series; a path no route matched
// is "unmatched".
func Observe(router string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		method := c.Request.Method
		metrics.HTTPRequests.WithLabelValues(router, method, route, strconv.Itoa(c.Writer.Status())).Inc()
		metrics.HTTPDuration.WithLabelValues(router, method, route).Observe(time.Since(start).Seconds())
	}
}
