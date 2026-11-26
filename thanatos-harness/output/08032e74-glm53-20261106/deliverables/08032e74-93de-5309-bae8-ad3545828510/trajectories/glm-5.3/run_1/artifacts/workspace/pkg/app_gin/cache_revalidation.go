package app_gin

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

// recoverMiddleware recovers from panics anywhere in the chain and hands the
// control to the central error handler, so the server keeps serving.
func (e *Engine) recoverMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				if r == http.ErrAbortHandler {
					panic(r)
				}

				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("%v", r)
				}

				stack := make([]byte, 4<<10)
				length := runtime.Stack(stack, false)
				log.Printf("[PANIC RECOVER] %v %s\n", err, stack[:length])

				errorHandler(err, c)
			}
		}()

		c.Next()
	}
}

// cacheWithRevalidation sets the cache revalidation headers on the way back out
// of the middleware chain, so they reach the client only when the response has
// not been written yet: they are on the responses the error handler renders
// after the chain returned (unknown route, wrong method) and not on the
// responses written inside the chain.
func cacheWithRevalidation(c *gin.Context) {
	c.Next()

	// Set the Cache-Control header to enable caching and revalidation with a
	// maximum age of 120 seconds.
	c.Writer.Header().Set("Cache-Control", "no-cache, max-age=120, must-revalidate")

	// Set the Expires header to a future time to indicate the expiration time.
	expiresTime := time.Now().Add(120 * time.Second)
	c.Writer.Header().Set("Expires", expiresTime.UTC().Format(http.TimeFormat))

	// Set the Last-Modified header to the current time.
	c.Writer.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
}
