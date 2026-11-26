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
)

// Version of the server, mirroring the Cargo package version of the original.
const Version = "7.5.0"

// GitCommit is the short hash of the commit the server was built from, when the
// build provides one, and empty otherwise. It turns the version of a build into
// a development one, the way the original's CARGO_GIT_COMMIT does.
var GitCommit = ""

// VersionString returns the version the server reports: the plain version, or
// a development version with the commit hash when the build provided one.
func VersionString() string {
	if strings.TrimSpace(GitCommit) != "" {
		return Version + "-dev+" + GitCommit
	}
	return Version
}

// SlugStyle selects how random short links are generated.
type SlugStyle int

const (
	// PairSlug uses an adjective-noun pair (the default).
	PairSlug SlugStyle = iota
	// UIDSlug uses a random alphanumeric identifier.
	UIDSlug
)

// String renders the slug style the way /api/getconfig reports it.
func (s SlugStyle) String() string {
	if s == UIDSlug {
		return "UID"
	}
	return "Pair"
}

// HashAlgorithm selects how the password and the API key are verified.
type HashAlgorithm int

const (
	// PlainHash compares the provided secret verbatim.
	PlainHash HashAlgorithm = iota
	// Argon2Hash verifies a PHC formatted Argon2 hash.
	Argon2Hash
)

// Config stores every setting read from the environment.
type Config struct {
	ListenAddress       string
	Port                uint16
	DBLocation          string
	CacheControlHeader  *string
	DisableFrontend     bool
	SiteURL             *string
	PublicMode          bool
	PublicModeExpiry    *int64
	UseTempRedirect     bool
	AllowedProtocols    []string
	Password            *string
	HashAlgorithm       HashAlgorithm
	APIKey              *string
	SlugStyle           SlugStyle
	SlugLength          int
	TryLongerSlug       bool
	AllowCapitalLetters bool
	CustomLanding       *string
	UseWALMode          bool
	EnsureAcid          bool
	FrontendPageSize    uint16
}

// readEnv reads the new variable name and falls back to the legacy one, the way
// read_config_wrapper does in the original.
func readEnv(newName, oldName string) (string, bool) {
	if v, ok := os.LookupEnv(newName); ok {
		return v, true
	}
	if v, ok := os.LookupEnv(oldName); ok {
		log.Printf("Variable %s was not found, falling back to reading variable %s.", newName, oldName)
		log.Printf("Please consider updating your configs.")
		return v, true
	}
	return "", false
}

// getDBLocation resolves the database path, migrating the legacy /urls.sqlite
// location to /data/urls.sqlite when no explicit location is configured.
func getDBLocation() string {
	if v, ok := readEnv("CHHOTO_DB_URL", "db_url"); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			log.Printf("Custom database location was provided.")
			return trimmed
		}
	}

	const legacyLocation, newLocation = "/urls.sqlite", "/data/urls.sqlite"
	if err := os.MkdirAll(filepath.Dir(newLocation), 0o755); err != nil {
		panic("Unable to create database directory!")
	}
	legacyExists := pathExists(legacyLocation)
	newExists := pathExists(newLocation)
	bakLocation := legacyLocation + ".bak"

	switch {
	case legacyExists && !newExists:
		tmpLocation := newLocation + ".tmp"
		if err := copyFile(legacyLocation, tmpLocation); err != nil {
			panic("Unable to copy database to new location!")
		}
		if err := os.Rename(tmpLocation, newLocation); err != nil {
			panic("Unable to rename the new database.")
		}
		log.Printf("Migrated database from %s to %s.", legacyLocation, newLocation)
		if err := os.Rename(legacyLocation, bakLocation); err != nil {
			log.Printf("Unable to rename the legacy database: %v", err)
		} else {
			log.Printf("Kept a backup of the legacy database at %s.", bakLocation)
		}
	case legacyExists && newExists:
		log.Printf("Found databases at both %s and %s. Using %s.", legacyLocation, newLocation, newLocation)
		log.Printf("Verify that the legacy database is no longer needed, then remove %s.", legacyLocation)
	case !legacyExists && !newExists:
		log.Printf("No existing database was found. Will create a new one.")
	default:
		if pathExists(bakLocation) {
			log.Printf("A leftover backup file exists at %s. You might want to delete it.", bakLocation)
		}
		log.Printf("Existing database found at %s.", newLocation)
	}
	return newLocation
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// parsePort mirrors the original's u16::from_str followed by an expect on failure.
func parsePort(v string) uint16 {
	n, err := strconv.ParseUint(v, 10, 16)
	if err != nil {
		panic("Supplied port is not an integer")
	}
	return uint16(n)
}

// Read collects the configuration. Any environment variable the original
// refuses to start without causes a panic here as well.
func Read() *Config {
	dbLocation := getDBLocation()
	log.Printf("Database Location is set to: %s", dbLocation)

	listenAddress := "0.0.0.0"
	if v, ok := readEnv("CHHOTO_LISTEN_ADDRESS", "listen_address"); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			listenAddress = trimmed
		}
	}
	log.Printf("Listening address is set to %s.", listenAddress)

	port := uint16(4567)
	if v, ok := readEnv("CHHOTO_LISTEN_PORT", "port"); ok {
		port = parsePort(v)
	}
	log.Printf("Listening port is set to %d.", port)

	var cacheControlHeader *string
	if v, ok := readEnv("CHHOTO_CACHE_CONTROL_HEADER", "cache_control_header"); ok {
		log.Printf("Using \"%s\" as Cache-Control header.", v)
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			cacheControlHeader = &trimmed
		}
	}

	disableFrontend := false
	if v, ok := readEnv("CHHOTO_DISABLE_FRONTEND", "disable_frontend"); ok {
		disableFrontend = strings.TrimSpace(v) == "True"
	}
	if disableFrontend {
		log.Printf("Frontend is disabled.")
	}

	apiKey, hasAPIKey := readEnv("CHHOTO_API_KEY", "api_key")
	if hasAPIKey {
		// The original only warns here; the score of the key is not observable.
		log.Printf("An API key was provided.")
	}

	publicMode := false
	if v, ok := readEnv("CHHOTO_PUBLIC_MODE", "public_mode"); ok {
		publicMode = v == "Enable"
	}
	var publicModeExpiry *int64
	if v, ok := readEnv("CHHOTO_PUBLIC_MODE_EXPIRY_DELAY", "public_mode_expiry_delay"); ok {
		if d, err := strconv.ParseInt(v, 10, 64); err == nil && d > 0 {
			publicModeExpiry = &d
		}
	}
	if publicMode && publicModeExpiry != nil {
		log.Printf("Enabling public mode with an enforced expiry delay of %d seconds.", *publicModeExpiry)
	}

	useTempRedirect := false
	if v, ok := readEnv("CHHOTO_REDIRECT_METHOD", "redirect_method"); ok {
		useTempRedirect = v == "TEMPORARY"
	}

	allowedProtocols := []string{"http", "https", "ftp", "magnet"}
	if protocols, ok := os.LookupEnv("CHHOTO_EXTRA_PROTOCOLS"); ok {
		for _, protocol := range strings.FieldsFunc(protocols, func(r rune) bool { return r == ',' || r == ' ' }) {
			if protocol == "" {
				continue
			}
			if isAlphanumeric(protocol) {
				allowedProtocols = append(allowedProtocols, protocol)
			} else {
				log.Printf("Skipping malformed protocol: %s.", protocol)
			}
		}
	}
	log.Printf("Allowed protocols: %v.", allowedProtocols)

	var password *string
	if v, ok := readEnv("CHHOTO_PASSWORD", "password"); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			password = &trimmed
		}
	}
	if password == nil {
		log.Printf("No password was provided. The API will be accessible to the public.")
	}

	hashAlgorithm := PlainHash
	if v, ok := readEnv("CHHOTO_HASH_ALGORITHM", "hash_algorithm"); ok {
		if strings.TrimSpace(v) == "Argon2" {
			log.Printf("Will use Argon2 hashes for password verification.")
			hashAlgorithm = Argon2Hash
		}
	}

	// The site URL may be encapsulated in quotes; the original strips the first
	// and the last character when the value starts with a double quote, or when
	// it both starts and ends with a single quote.
	var siteURL *string
	if v, ok := readEnv("CHHOTO_SITE_URL", "site_url"); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			provided := trimmed
			runes := []rune(provided)
			var first, last rune
			if len(runes) > 0 {
				first = runes[0]
				last = runes[len(runes)-1]
			}
			inner := ""
			if len(runes) > 1 {
				inner = string(runes[1 : len(runes)-1])
			}
			if first == '"' || (first == '\'' && first == last) {
				log.Printf("The CHHOTO_SITE_URL environment variable is encapsulated by quotes. Automatically adjusting to: %s", inner)
				siteURL = &inner
			} else {
				log.Printf("Configured Site URL is: %s", provided)
				siteURL = &provided
			}
		}
	}
	if siteURL == nil {
		log.Printf("The CHHOTO_SITE_URL environment variable is not configured. Using http://localhost by default.")
		protocol := "http"
		if port == 443 {
			protocol = "https"
		}
		portText := ""
		if port != 80 && port != 443 {
			portText = fmt.Sprintf(":%d", port)
		}
		log.Printf("Public URL is: %s://localhost%s.", protocol, portText)
	}

	slugLength := 8
	if v, ok := readEnv("CHHOTO_SLUG_LENGTH", "slug_length"); ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 4 {
			slugLength = n
		}
	}
	tryLongerSlug := false
	if v, ok := readEnv("CHHOTO_TRY_LONGER_SLUG", "try_longer_slug"); ok {
		tryLongerSlug = strings.TrimSpace(v) == "True"
	}
	slugStyle := PairSlug
	if v, ok := readEnv("CHHOTO_SLUG_STYLE", "slug_style"); ok {
		if strings.TrimSpace(v) == "UID" {
			log.Printf("Using UID slugs with length %d.", slugLength)
			if tryLongerSlug {
				log.Printf("Will retry with a longer slug upon collision.")
			}
			slugStyle = UIDSlug
		} else {
			log.Printf("Using adjective-noun pair slugs.")
		}
	} else {
		log.Printf("Using adjective-noun pair slugs.")
	}

	allowCapitalLetters := false
	if v, ok := readEnv("CHHOTO_ALLOW_CAPITAL_LETTERS", "allow_capital_letters"); ok {
		allowCapitalLetters = strings.TrimSpace(v) == "True"
	}
	if allowCapitalLetters {
		log.Printf("Capital letters will be allowed in links.")
	} else {
		log.Printf("Capital letters won't be allowed in links.")
	}

	useWALMode := false
	if v, ok := readEnv("CHHOTO_SQLITE_USE_WAL_MODE", "use_wal_mode"); ok {
		useWALMode = strings.TrimSpace(v) == "True"
	}
	ensureAcid := true
	if v, ok := readEnv("CHHOTO_SQLITE_ENSURE_ACID", "ensure_acid"); ok {
		ensureAcid = strings.TrimSpace(v) != "False"
	}

	var customLanding *string
	if v, ok := readEnv("CHHOTO_CUSTOM_LANDING_DIRECTORY", "custom_landing_directory"); ok {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			customLanding = &trimmed
			log.Printf("Custom landing directory is set to %s.", trimmed)
			log.Printf("The dashboard will be available at /admin/manage/")
		}
	}

	frontendPageSize := uint16(10)
	if v, ok := os.LookupEnv("CHHOTO_FRONTEND_PAGE_SIZE"); ok {
		if n, err := strconv.ParseUint(v, 10, 16); err == nil && n >= 1 {
			frontendPageSize = uint16(n)
			log.Printf("Frontend page size is set to %d.", frontendPageSize)
		}
	}

	conf := &Config{
		ListenAddress:       listenAddress,
		Port:                port,
		DBLocation:          dbLocation,
		CacheControlHeader:  cacheControlHeader,
		DisableFrontend:     disableFrontend,
		SiteURL:             siteURL,
		PublicMode:          publicMode,
		PublicModeExpiry:    publicModeExpiry,
		UseTempRedirect:     useTempRedirect,
		AllowedProtocols:    allowedProtocols,
		Password:            password,
		HashAlgorithm:       hashAlgorithm,
		SlugStyle:           slugStyle,
		SlugLength:          slugLength,
		TryLongerSlug:       tryLongerSlug,
		AllowCapitalLetters: allowCapitalLetters,
		CustomLanding:       customLanding,
		UseWALMode:          useWALMode,
		EnsureAcid:          ensureAcid,
		FrontendPageSize:    frontendPageSize,
	}
	if hasAPIKey {
		key := apiKey
		conf.APIKey = &key
	}
	return conf
}

func isAlphanumeric(s string) bool {
	for _, r := range s {
		if !unicodeIsAlphanumeric(r) {
			return false
		}
	}
	return true
}

// unicodeIsAlphanumeric mirrors Rust's char::is_alphanumeric, which the original
// uses to validate extra protocol names.
func unicodeIsAlphanumeric(r rune) bool {
	return unicodeIsLetter(r) || unicodeIsDigit(r)
}
