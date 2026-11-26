// Package static provides a middleware that serves static files.
//
// It replaces App.Static and the filesystem middleware of Fiber v2, which both
// built the file server into the router. Serving files is a middleware concern
// in v3:
//
//	app.Get("/*", static.New("./public"))
//	app.Use("/assets", static.New("./public"))
package static

import (
	"strconv"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/valyala/fasthttp"
)

// New creates a handler that serves the files below root.
//
// root is interpreted relative to the working directory of the process unless
// Config.FS is set, in which case it is interpreted inside that file system.
// A single file can be served by pointing root at it.
func New(root string, cfg ...Config) fiber.Handler {
	config := configDefault(cfg...)

	var cacheControlValue string
	if config.MaxAge > 0 {
		cacheControlValue = "public, max-age=" + strconv.Itoa(config.MaxAge)
	}

	var once sync.Once
	var fileHandler fasthttp.RequestHandler

	return func(c fiber.Ctx) error {
		// Don't execute middleware if Next returns true
		if config.Next != nil && config.Next(c) {
			return c.Next()
		}

		// We only serve static assets on GET and HEAD requests
		method := c.Method()
		if method != fiber.MethodGet && method != fiber.MethodHead {
			return c.Next()
		}

		once.Do(func() {
			fs := &fasthttp.FS{
				Root:                   root,
				FS:                     config.FS,
				AllowEmptyRoot:         true,
				GenerateIndexPages:     config.Browse,
				AcceptByteRange:        config.ByteRange,
				Compress:               config.Compress,
				CompressedFileSuffixes: c.App().Config().CompressedFileSuffixes,
				CacheDuration:          config.CacheDuration,
				SkipCache:              config.CacheDuration < 0,
				IndexNames:             config.IndexNames,
				PathNotFound: func(fctx *fasthttp.RequestCtx) {
					fctx.Response.SetStatusCode(fiber.StatusNotFound)
				},
			}

			fileHandler = fs.NewRequestHandler()
		})

		// Rewrite the request URI to the path of the file inside root, and
		// restore it afterwards so that the following handlers still see the
		// path the client asked for.
		originalURL := utils.CopyString(c.OriginalURL())
		defer c.Request().SetRequestURI(originalURL)
		c.Request().SetRequestURI(filePath(c))

		// Without compression fasthttp must not pick a compressed variant
		if !config.Compress {
			c.Request().Header.Del(fiber.HeaderAcceptEncoding)
		}

		status := c.Response().StatusCode()
		fileHandler(c.RequestCtx())
		fsStatus := c.Response().StatusCode()

		// The file does not exist; hand the request over
		if fsStatus == fiber.StatusNotFound && status != fiber.StatusNotFound {
			// Reset the response so that the next handler starts from a clean
			// slate
			c.Response().SetStatusCode(fiber.StatusOK)
			c.Response().SetBodyString("")
			c.Response().Header.SetContentType("")

			if config.NotFoundHandler != nil {
				return config.NotFoundHandler(c)
			}

			return c.Next()
		}

		if config.Download {
			c.Attachment()
		}

		if cacheControlValue != "" && fsStatus != fiber.StatusForbidden {
			c.Response().Header.Set(fiber.HeaderCacheControl, cacheControlValue)
		}

		if config.ModifyResponse != nil {
			return config.ModifyResponse(c)
		}

		return nil
	}
}

// filePath returns the path of the requested file relative to the root of the
// file server. It is the request path with the prefix the middleware is
// mounted under removed.
func filePath(c fiber.Ctx) string {
	// A wildcard route already captured the remainder of the path
	if wildcard := c.Params("*"); wildcard != "" {
		return "/" + strings.TrimPrefix(wildcard, "/")
	}

	prefix := c.Route().Path
	// Cut parameters and wildcards off the route path, what is left is the
	// constant prefix the middleware is mounted under.
	if i := strings.IndexAny(prefix, "*:+"); i != -1 {
		prefix = prefix[:i]
	}
	prefix = strings.TrimSuffix(prefix, "/")

	path := c.Path()
	if len(prefix) > 0 && len(path) >= len(prefix) {
		path = path[len(prefix):]
	}

	return "/" + strings.TrimPrefix(path, "/")
}
