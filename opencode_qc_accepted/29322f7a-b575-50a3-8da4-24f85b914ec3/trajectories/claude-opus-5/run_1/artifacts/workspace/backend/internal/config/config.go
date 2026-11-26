// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// Version is the released version of the server.
const Version = "7.5.0"

// SlugStyle selects the shape of auto generated shortlinks.
type SlugStyle int

const (
	// SlugPair uses adjective-name pairs.
	SlugPair SlugStyle = iota
	// SlugUID uses random character slugs.
	SlugUID
)

// String renders the style the way the config API reports it.
func (s SlugStyle) String() string {
	if s == SlugUID {
		return "UID"
	}
	return "Pair"
}

// HashAlgorithm selects how passwords and API keys are verified.
type HashAlgorithm int

const (
	// HashNone compares secrets in plaintext.
	HashNone HashAlgorithm = iota
	// HashArgon2 verifies secrets against Argon2 PHC hashes.
	HashArgon2
)

// Config holds every configuration value read from the environment.
type Config struct {
	ListenAddress          string
	Port                   uint16
	DBLocation             string
	CacheControlHeader     string
	HasCacheControlHeader  bool
	DisableFrontend        bool
	SiteURL                string
	HasSiteURL             bool
	PublicMode             bool
	PublicModeExpiryDelay  int64
	HasPublicModeExpiry    bool
	UseTempRedirect        bool
	AllowedProtocols       []string
	Password               string
	HasPassword            bool
	HashAlgorithm          HashAlgorithm
	APIKey                 string
	HasAPIKey              bool
	SlugStyle              SlugStyle
	SlugLength             int
	TryLongerSlug          bool
	AllowCapitalLetters    bool
	CustomLandingDirectory string
	HasCustomLanding       bool
	UseWALMode             bool
	EnsureACID             bool
	FrontendPageSize       uint16
}

// legacyNames maps the current variable names to the ones used before the
// configuration was renamed. The old names keep working.
var legacyNames = map[string]string{
	"CHHOTO_DB_URL":                   "db_url",
	"CHHOTO_LISTEN_ADDRESS":           "listen_address",
	"CHHOTO_LISTEN_PORT":              "port",
	"CHHOTO_CACHE_CONTROL_HEADER":     "cache_control_header",
	"CHHOTO_DISABLE_FRONTEND":         "disable_frontend",
	"CHHOTO_API_KEY":                  "api_key",
	"CHHOTO_PUBLIC_MODE":              "public_mode",
	"CHHOTO_PUBLIC_MODE_EXPIRY_DELAY": "public_mode_expiry_delay",
	"CHHOTO_REDIRECT_METHOD":          "redirect_method",
	"CHHOTO_PASSWORD":                 "password",
	"CHHOTO_HASH_ALGORITHM":           "hash_algorithm",
	"CHHOTO_SITE_URL":                 "site_url",
	"CHHOTO_SLUG_LENGTH":              "slug_length",
	"CHHOTO_TRY_LONGER_SLUG":          "try_longer_slug",
	"CHHOTO_SLUG_STYLE":               "slug_style",
	"CHHOTO_ALLOW_CAPITAL_LETTERS":    "allow_capital_letters",
	"CHHOTO_SQLITE_USE_WAL_MODE":      "use_wal_mode",
	"CHHOTO_SQLITE_ENSURE_ACID":       "ensure_acid",
	"CHHOTO_CUSTOM_LANDING_DIRECTORY": "custom_landing_directory",
}

// lookup reads a variable, falling back to its legacy name.
func lookup(name string) (string, bool) {
	if v, ok := os.LookupEnv(name); ok {
		return v, true
	}
	if old, ok := legacyNames[name]; ok {
		if v, ok := os.LookupEnv(old); ok {
			log.Printf("WARN  Variable %s was not found, falling back to reading variable %s.", name, old)
			log.Printf("WARN  Please consider updating your configs.")
			return v, true
		}
	}
	return "", false
}

// trimmedNonEmpty reads a variable and trims it, reporting whether a non-empty
// value was found.
func trimmedNonEmpty(name string) (string, bool) {
	v, ok := lookup(name)
	if !ok {
		return "", false
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	return v, true
}

// trimmedEquals reports whether a variable's trimmed value equals want.
func trimmedEquals(name, want string) bool {
	v, ok := lookup(name)
	return ok && strings.TrimSpace(v) == want
}

// dbLocation returns the database path, migrating a legacy database if needed.
func dbLocation() string {
	if url, ok := trimmedNonEmpty("CHHOTO_DB_URL"); ok {
		log.Printf("INFO  Custom database location was provided.")
		return url
	}

	const legacyLocation = "/urls.sqlite"
	const newLocation = "/data/urls.sqlite"
	if err := os.MkdirAll(filepath.Dir(newLocation), 0o777); err != nil {
		panic(fmt.Sprintf("Unable to create database directory!: %v", err))
	}
	legacyExists := fileExists(legacyLocation)
	newExists := fileExists(newLocation)
	bakLocation := legacyLocation + ".bak"

	switch {
	case legacyExists && !newExists:
		tmpLocation := newLocation + ".tmp"
		if err := copyFile(legacyLocation, tmpLocation); err != nil {
			panic(fmt.Sprintf("Unable to copy database to new location!: %v", err))
		}
		if err := os.Rename(tmpLocation, newLocation); err != nil {
			panic(fmt.Sprintf("Unable to rename the new database.: %v", err))
		}
		log.Printf("INFO  Migrated database from %s to %s.", legacyLocation, newLocation)
		if err := os.Rename(legacyLocation, bakLocation); err != nil {
			log.Printf("WARN  Unable to rename the legacy database: %v", err)
		} else {
			log.Printf("INFO  Kept a backup of the legacy database at %s.", bakLocation)
		}
	case legacyExists && newExists:
		log.Printf("WARN  Found databases at both %s and %s. Using %s.",
			legacyLocation, newLocation, newLocation)
		log.Printf("WARN  Verify that the legacy database is no longer needed, then remove %s.",
			legacyLocation)
	case !legacyExists && !newExists:
		log.Printf("INFO  No existing database was found. Will create a new one.")
	default:
		if fileExists(bakLocation) {
			log.Printf("WARN  A leftover backup file exists at %s. You might want to delete it.", bakLocation)
		}
		log.Printf("INFO  Existing database found at %s.", newLocation)
	}
	return newLocation
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// Read reads the configuration from the environment. It panics for values that
// stop the server from starting, exactly like the original server does.
func Read() Config {
	var c Config
	c.DBLocation = dbLocation()
	log.Printf("INFO  Database Location is set to: %s", c.DBLocation)

	c.ListenAddress = "0.0.0.0"
	if addr, ok := trimmedNonEmpty("CHHOTO_LISTEN_ADDRESS"); ok {
		c.ListenAddress = addr
	}
	log.Printf("INFO  Listening address is set to %s.", c.ListenAddress)

	portStr := "4567"
	if v, ok := lookup("CHHOTO_LISTEN_PORT"); ok {
		portStr = v
	}
	port, err := parseRustUint(portStr, 16)
	if err != nil {
		panic("Supplied port is not an integer")
	}
	c.Port = uint16(port)
	log.Printf("INFO  Listening port is set to %d.", c.Port)

	if v, ok := lookup("CHHOTO_CACHE_CONTROL_HEADER"); ok {
		log.Printf("INFO  Using %q as Cache-Control header.", v)
		if h := strings.TrimSpace(v); h != "" {
			c.CacheControlHeader = h
			c.HasCacheControlHeader = true
		}
	}

	c.DisableFrontend = trimmedEquals("CHHOTO_DISABLE_FRONTEND", "True")
	if c.DisableFrontend {
		log.Printf("INFO  Frontend is disabled.")
	}

	if key, ok := lookup("CHHOTO_API_KEY"); ok {
		c.APIKey = key
		c.HasAPIKey = true
		if !isSecureKey(key) {
			log.Printf("WARN  API key is insecure! Please change it. Current key is: %s."+
				" Generated secure key which you may use: %s", key, GenKey())
		} else {
			log.Printf("INFO  Secure API key was provided.")
		}
	}

	if v, ok := lookup("CHHOTO_PUBLIC_MODE"); ok && v == "Enable" {
		c.PublicMode = true
	}
	if v, ok := lookup("CHHOTO_PUBLIC_MODE_EXPIRY_DELAY"); ok {
		if n, err := parseRustInt(v); err == nil && n > 0 {
			c.PublicModeExpiryDelay = n
			c.HasPublicModeExpiry = true
		}
	}
	if c.PublicMode {
		if c.HasPublicModeExpiry {
			log.Printf("INFO  Enabling public mode with an enforced expiry delay of %d seconds.",
				c.PublicModeExpiryDelay)
		} else {
			log.Printf("INFO  Enabling public mode with no enforced expiry delay.")
		}
	}

	if v, ok := lookup("CHHOTO_REDIRECT_METHOD"); ok && v == "TEMPORARY" {
		c.UseTempRedirect = true
	}
	if c.UseTempRedirect {
		log.Printf("INFO  Using Temporary redirection.")
	} else {
		log.Printf("INFO  Using Permanent redirection (default).")
	}

	c.AllowedProtocols = []string{"http", "https", "ftp", "magnet"}
	if protocols, ok := os.LookupEnv("CHHOTO_EXTRA_PROTOCOLS"); ok {
		for _, protocol := range strings.FieldsFunc(protocols, func(r rune) bool {
			return r == ',' || r == ' '
		}) {
			if isAlphanumeric(protocol) {
				c.AllowedProtocols = append(c.AllowedProtocols, protocol)
			} else {
				log.Printf("WARN  Skipping malformed protocol: %s.", protocol)
			}
		}
	}
	log.Printf("INFO  Allowed protocols: %v", c.AllowedProtocols)

	if v, ok := lookup("CHHOTO_PASSWORD"); ok && strings.TrimSpace(v) != "" {
		c.Password = v
		c.HasPassword = true
	}
	if !c.HasPassword {
		log.Printf("WARN  No password was provided. The API will be accessible to the public.")
	}

	if trimmedEquals("CHHOTO_HASH_ALGORITHM", "Argon2") {
		log.Printf("INFO  Will use Argon2 hashes for password verification.")
		c.HashAlgorithm = HashArgon2
	}

	if provided, ok := trimmedNonEmpty("CHHOTO_SITE_URL"); ok {
		runes := []rune(provided)
		first, last := runes[0], runes[len(runes)-1]
		if first == '"' || (first == '\'' && first == last) {
			url := ""
			if len(runes) > 1 {
				url = string(runes[1 : len(runes)-1])
			}
			log.Printf("WARN  The CHHOTO_SITE_URL environment variable is encapsulated by"+
				" quotes. Automatically adjusting to: %s", url)
			c.SiteURL = url
		} else {
			log.Printf("INFO  Configured Site URL is: %s", provided)
			c.SiteURL = provided
		}
		c.HasSiteURL = true
	} else {
		log.Printf("WARN  The CHHOTO_SITE_URL environment variable is not configured." +
			" Using http://localhost by default.")
		log.Printf("INFO  Public URL is: %s.", LocalBaseURL(c.Port))
	}

	c.SlugLength = 8
	if v, ok := lookup("CHHOTO_SLUG_LENGTH"); ok {
		if n, err := parseRustUint(v, 64); err == nil && n >= 4 {
			c.SlugLength = int(n)
		}
	}
	c.TryLongerSlug = trimmedEquals("CHHOTO_TRY_LONGER_SLUG", "True")
	if trimmedEquals("CHHOTO_SLUG_STYLE", "UID") {
		c.SlugStyle = SlugUID
		log.Printf("INFO  Using UID slugs with length %d.", c.SlugLength)
		if c.TryLongerSlug {
			log.Printf("INFO  Will retry with a longer slug upon collision.")
		}
	} else {
		log.Printf("INFO  Using adjective-noun pair slugs.")
	}

	c.AllowCapitalLetters = trimmedEquals("CHHOTO_ALLOW_CAPITAL_LETTERS", "True")
	if c.AllowCapitalLetters {
		log.Printf("INFO  Capital letters will be allowed in links.")
	} else {
		log.Printf("INFO  Capital letters won't be allowed in links.")
	}

	c.UseWALMode = trimmedEquals("CHHOTO_SQLITE_USE_WAL_MODE", "True")
	if c.UseWALMode {
		log.Printf("INFO  Using WAL journaling mode for database.")
	} else {
		log.Printf("WARN  Using DELETE journaling mode for database. WAL mode is recommended.")
	}
	c.EnsureACID = !trimmedEquals("CHHOTO_SQLITE_ENSURE_ACID", "False")
	if c.EnsureACID {
		synchronous := "EXTRA"
		if c.UseWALMode {
			synchronous = "FULL"
		}
		log.Printf("INFO  Ensuring ACID compliance, using synchronous pragma: %s.", synchronous)
	} else {
		synchronous := "FULL"
		if c.UseWALMode {
			synchronous = "NORMAL"
		}
		log.Printf("INFO  Not ensuring ACID compliance, using synchronous pragma: %s.", synchronous)
	}

	if dir, ok := trimmedNonEmpty("CHHOTO_CUSTOM_LANDING_DIRECTORY"); ok {
		c.CustomLandingDirectory = dir
		c.HasCustomLanding = true
		log.Printf("INFO  Custom landing directory is set to %s.", dir)
		log.Printf("INFO  The dashboard will be available at /admin/manage/")
	}

	c.FrontendPageSize = 10
	if v, ok := os.LookupEnv("CHHOTO_FRONTEND_PAGE_SIZE"); ok {
		if n, err := parseRustUint(v, 16); err == nil && n >= 1 {
			c.FrontendPageSize = uint16(n)
			log.Printf("INFO  Frontend page size is set to %d.", c.FrontendPageSize)
		}
	}

	return c
}

// LocalBaseURL builds the fallback base URL used when no site URL is set.
func LocalBaseURL(port uint16) string {
	protocol := "http"
	if port == 443 {
		protocol = "https"
	}
	portText := fmt.Sprintf(":%d", port)
	if port == 80 || port == 443 {
		portText = ""
	}
	return protocol + "://localhost" + portText
}

// parseRustUint parses an unsigned integer the way Rust's parse() does: an
// optional plus sign followed by decimal digits only.
func parseRustUint(s string, bits int) (uint64, error) {
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	body := s
	if body[0] == '+' {
		body = body[1:]
	}
	if body == "" {
		return 0, strconv.ErrSyntax
	}
	for i := 0; i < len(body); i++ {
		if body[i] < '0' || body[i] > '9' {
			return 0, strconv.ErrSyntax
		}
	}
	return strconv.ParseUint(body, 10, bits)
}

// parseRustInt parses a signed integer the way Rust's parse() does.
func parseRustInt(s string) (int64, error) {
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	body := s
	neg := false
	switch body[0] {
	case '+':
		body = body[1:]
	case '-':
		neg = true
		body = body[1:]
	}
	if body == "" {
		return 0, strconv.ErrSyntax
	}
	for i := 0; i < len(body); i++ {
		if body[i] < '0' || body[i] > '9' {
			return 0, strconv.ErrSyntax
		}
	}
	if neg {
		body = "-" + body
	}
	return strconv.ParseInt(body, 10, 64)
}

func isAlphanumeric(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
