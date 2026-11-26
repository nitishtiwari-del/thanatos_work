package app_gin

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// cacheWithRevalidation adds caching and revalidation headers to the responses
// that are rendered after the middleware chain has returned.
func cacheWithRevalidation() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Call the next handler
		c.Next()

		header := c.Writer.Header()

		// Set Cache-Control header to enable caching and revalidation with a maximum age of 120 seconds
		header.Set("Cache-Control", "no-cache, max-age=120, must-revalidate")

		// Set Expires header to a future time to indicate the expiration time
		expiresTime := time.Now().Add(120 * time.Second)
		header.Set("Expires", expiresTime.UTC().Format(http.TimeFormat))

		// Set Last-Modified header to the current time
		header.Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
	}
}
