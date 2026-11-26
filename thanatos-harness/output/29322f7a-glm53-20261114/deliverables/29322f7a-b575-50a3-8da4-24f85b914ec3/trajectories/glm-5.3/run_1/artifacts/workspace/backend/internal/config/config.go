// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"chhoto-url/internal/fatal"
)

// Version is the server version reported to clients.
const Version = "7.5.0"

// SlugStyle selects how random shortlinks are generated.
type SlugStyle int

const (
	// Pair generates adjective-noun pairs.
	Pair SlugStyle = iota
	// UID generates a random alphanumeric string.
	UID
)

// String returns the name of the style as reported by /api/getconfig.
func (s SlugStyle) String() string {
	if s == UID {
		return "UID"
	}
	return "Pair"
}

// HashAlgorithm selects how the password and API key are compared.
type HashAlgorithm int

const (
	// None compares the secrets verbatim.
	None HashAlgorithm = iota
	// Argon2 verifies against a PHC-formatted Argon2 hash.
	Argon2
)

// Config is the fully parsed server configuration. The "Has" fields mirror
// Rust's Option: an empty string is a valid value whenever Some.
type Config struct {
	ListenAddress          string
	Port                   int
	DBLocation             string
	CacheControlHeader     string
	DisableFrontend        bool
	SiteURL                string
	HasSiteURL             bool
	PublicMode             bool
	PublicModeExpiryDelay  int64
	HasPublicModeDelay     bool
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
	FrontendPageSize       int
}

// envValue models the result of std::env::var: whether the variable was
// present and whether the value was valid UTF-8 (Rust's NotUnicode error).
type envValue struct {
	value   string
	present bool
	unicode bool
}

// readEnv reads one environment variable.
func readEnv(name string) envValue {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return envValue{}
	}
	return envValue{value: raw, present: true, unicode: utf8.ValidString(raw)}
}

// lookup reads the new variable name, falling back to the legacy name only
// when the new one is not present, and reports a NotUnicode result as an
// error (the original propagates it instead of falling back).
func lookup(newName, oldName string) (string, bool, bool) {
	res := readEnv(newName)
	if !res.present {
		res = readEnv(oldName)
	}
	return res.value, res.present, res.unicode
}

// boolExact reports whether the variable is set and equals want exactly.
func boolExact(newName, oldName, want string) bool {
	value, present, unicode := lookup(newName, oldName)
	return present && unicode && value == want
}

// boolTrimmed reports whether the variable, after trimming, equals want.
func boolTrimmed(newName, oldName, want string) bool {
	value, present, unicode := lookup(newName, oldName)
	return present && unicode && strings.TrimSpace(value) == want
}

// optionalTrimmed returns the trimmed value when set, non-empty and valid.
func optionalTrimmed(newName, oldName string) (string, bool) {
	value, present, unicode := lookup(newName, oldName)
	if !present || !unicode {
		return "", false
	}
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", false
	}
	return trimmed, true
}

// stripQuotes reproduces the original's quote handling: a value starting
// with a double quote loses its first and last character, a value starting
// with a single quote only when the last character is also a single quote.
func stripQuotes(value string) string {
	if value == "" {
		return value
	}
	first := value[0]
	if first == '"' {
		if len(value) <= 2 {
			return ""
		}
		return value[1 : len(value)-1]
	}
	if first == '\'' {
		if len(value) >= 2 && value[len(value)-1] == '\'' {
			if len(value) == 2 {
				return ""
			}
			return value[1 : len(value)-1]
		}
	}
	return value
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

// getDBLocation resolves the database path, migrating the legacy location.
func getDBLocation() string {
	if value, present, unicode := lookup("CHHOTO_DB_URL", "db_url"); present && unicode {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}

	legacyLocation := "/urls.sqlite"
	newLocation := "/data/urls.sqlite"
	if err := os.MkdirAll("/data", 0o755); err != nil {
		panic("Unable to create database directory!")
	}
	legacyExists := fileExists(legacyLocation)
	newExists := fileExists(newLocation)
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
		if err := os.Rename(legacyLocation, bakLocation); err != nil {
			fmt.Fprintf(os.Stderr, "WARN unable to rename the legacy database: %v\n", err)
		}
	case legacyExists && newExists:
		fmt.Fprintf(os.Stderr, "WARN found databases at both %s and %s. Using %s.\n", legacyLocation, newLocation, newLocation)
	case !legacyExists && !newExists:
		fmt.Fprintln(os.Stderr, "INFO no existing database was found. Will create a new one.")
	default:
		if fileExists(bakLocation) {
			fmt.Fprintf(os.Stderr, "WARN a leftover backup file exists at %s. You might want to delete it.\n", bakLocation)
		}
	}
	return newLocation
}

func isAlphanumeric(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			return false
		}
	}
	return len(s) > 0
}

// Read parses the whole configuration. Invalid mandatory values terminate
// the process with status 134, like the original's aborting panic.
func Read() *Config {
	conf := &Config{}

	conf.DBLocation = getDBLocation()

	if value, ok := optionalTrimmed("CHHOTO_LISTEN_ADDRESS", "listen_address"); ok {
		conf.ListenAddress = value
	} else {
		conf.ListenAddress = "0.0.0.0"
	}

	portValue, present, unicode := lookup("CHHOTO_LISTEN_PORT", "port")
	if !present || !unicode {
		portValue = "4567"
	}
	port, err := strconv.ParseUint(portValue, 10, 16)
	if err != nil {
		fatal.Panic("src/config.rs:150:10", "Supplied port is not an integer: %v", err)
	}
	conf.Port = int(port)

	if value, ok := optionalTrimmed("CHHOTO_CACHE_CONTROL_HEADER", "cache_control_header"); ok {
		conf.CacheControlHeader = value
	}

	conf.DisableFrontend = boolTrimmed("CHHOTO_DISABLE_FRONTEND", "disable_frontend", "True")

	apiValue, present, unicode := lookup("CHHOTO_API_KEY", "api_key")
	conf.HasAPIKey = present && unicode
	conf.APIKey = apiValue

	conf.PublicMode = boolExact("CHHOTO_PUBLIC_MODE", "public_mode", "Enable")
	if value, present, unicode := lookup("CHHOTO_PUBLIC_MODE_EXPIRY_DELAY", "public_mode_expiry_delay"); present && unicode {
		if delay, err := strconv.ParseInt(value, 10, 64); err == nil && delay > 0 {
			conf.PublicModeExpiryDelay = delay
			conf.HasPublicModeDelay = true
		}
	}

	conf.UseTempRedirect = boolExact("CHHOTO_REDIRECT_METHOD", "redirect_method", "TEMPORARY")

	conf.AllowedProtocols = []string{"http", "https", "ftp", "magnet"}
	if extra := readEnv("CHHOTO_EXTRA_PROTOCOLS"); extra.present && extra.unicode {
		for _, protocol := range strings.FieldsFunc(extra.value, func(r rune) bool { return r == ',' || r == ' ' }) {
			if protocol == "" {
				continue
			}
			if isAlphanumeric(protocol) {
				conf.AllowedProtocols = append(conf.AllowedProtocols, protocol)
			} else {
				fmt.Fprintf(os.Stderr, "WARN skipping malformed protocol: %s.\n", protocol)
			}
		}
	}

	password, present, unicode := lookup("CHHOTO_PASSWORD", "password")
	if present && unicode && strings.TrimSpace(password) != "" {
		conf.Password = password
		conf.HasPassword = true
	}

	if value, present, unicode := lookup("CHHOTO_HASH_ALGORITHM", "hash_algorithm"); present && unicode && strings.TrimSpace(value) == "Argon2" {
		conf.HashAlgorithm = Argon2
	}

	if value, ok := optionalTrimmed("CHHOTO_SITE_URL", "site_url"); ok {
		conf.SiteURL = stripQuotes(value)
		conf.HasSiteURL = true
	}

	if value, present, unicode := lookup("CHHOTO_SLUG_LENGTH", "slug_length"); present && unicode {
		if length, err := strconv.ParseUint(value, 10, 64); err == nil && length >= 4 {
			conf.SlugLength = int(length)
		}
	}
	if conf.SlugLength == 0 {
		conf.SlugLength = 8
	}

	conf.TryLongerSlug = boolTrimmed("CHHOTO_TRY_LONGER_SLUG", "try_longer_slug", "True")

	if value, present, unicode := lookup("CHHOTO_SLUG_STYLE", "slug_style"); present && unicode && strings.TrimSpace(value) == "UID" {
		conf.SlugStyle = UID
	}

	conf.AllowCapitalLetters = boolTrimmed("CHHOTO_ALLOW_CAPITAL_LETTERS", "allow_capital_letters", "True")
	conf.UseWALMode = boolTrimmed("CHHOTO_SQLITE_USE_WAL_MODE", "use_wal_mode", "True")
	conf.EnsureACID = !boolTrimmed("CHHOTO_SQLITE_ENSURE_ACID", "ensure_acid", "False")

	if value, ok := optionalTrimmed("CHHOTO_CUSTOM_LANDING_DIRECTORY", "custom_landing_directory"); ok {
		conf.CustomLandingDirectory = value
		conf.HasCustomLanding = true
	}

	if value := readEnv("CHHOTO_FRONTEND_PAGE_SIZE"); value.present && value.unicode {
		if size, err := strconv.ParseUint(value.value, 10, 16); err == nil && size >= 1 {
			conf.FrontendPageSize = int(size)
		}
	}
	if conf.FrontendPageSize == 0 {
		conf.FrontendPageSize = 10
	}

	return conf
}
