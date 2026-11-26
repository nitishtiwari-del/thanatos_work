package static

import (
	"io/fs"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Config defines the config for the static middleware.
type Config struct {
	// Next defines a function to skip this middleware when returned true.
	//
	// Optional. Default: nil
	Next func(c fiber.Ctx) bool

	// FS is the file system to serve the static files from.
	// You can use interfaces compatible with fs.FS like embed.FS, os.DirFS etc.
	//
	// Optional. Default: nil
	FS fs.FS

	// ModifyResponse defines a function that allows you to alter the response.
	//
	// Optional. Default: nil
	ModifyResponse fiber.Handler

	// NotFoundHandler defines a function to handle requests for files that do
	// not exist. When it is nil the request is passed on to the next handler.
	//
	// Optional. Default: nil
	NotFoundHandler fiber.Handler

	// IndexNames is the list of index files to look for in a directory.
	//
	// Optional. Default: []string{"index.html"}
	IndexNames []string

	// Expiration duration for inactive file handlers.
	// Use a negative time.Duration to disable it.
	//
	// Optional. Default: 10 * time.Second
	CacheDuration time.Duration

	// The value for the Cache-Control HTTP-header that is set on the file response.
	// MaxAge is defined in seconds.
	//
	// Optional. Default: 0
	MaxAge int

	// When set to true, the server tries minimizing CPU usage by caching compressed files.
	//
	// Optional. Default: false
	Compress bool

	// When set to true, enables byte range requests.
	//
	// Optional. Default: false
	ByteRange bool

	// When set to true, enables directory browsing.
	//
	// Optional. Default: false
	Browse bool

	// When set to true, enables direct download.
	//
	// Optional. Default: false
	Download bool
}

// ConfigDefault is the default config.
var ConfigDefault = Config{
	IndexNames:    []string{"index.html"},
	CacheDuration: 10 * time.Second,
}

// configDefault returns the config to use, filling in the defaults for
// everything the caller left blank.
func configDefault(config ...Config) Config {
	if len(config) < 1 {
		return ConfigDefault
	}

	cfg := config[0]

	if len(cfg.IndexNames) == 0 {
		cfg.IndexNames = ConfigDefault.IndexNames
	}
	if cfg.CacheDuration == 0 {
		cfg.CacheDuration = ConfigDefault.CacheDuration
	}

	return cfg
}
