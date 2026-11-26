// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package auth decides whether a request may use the API, either through an
// API key header or through a cookie session.
package auth

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/SinTan1729/chhoto-url/backend/internal/config"
	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// Kind is the authentication state of a request.
type Kind int

const (
	// None means the request carries no usable authentication.
	None Kind = iota
	// ValidAPIKey means a correct API key was presented.
	ValidAPIKey
	// ValidSession means a valid session cookie was presented.
	ValidSession
	// InvalidAPIKey means an API key was presented but rejected.
	InvalidAPIKey
)

// tokenText is the fixed part of the session token.
const tokenText = "chhoto-url-auth"

// SessionKey is the name of the session entry holding the auth token.
const SessionKey = "chhoto-url-auth"

// tokenLifetime is how long a session token stays valid.
const tokenLifetime = 604800 // 7 days

// Result is the authentication outcome together with the JSON body the
// original server reports for it.
type Result struct {
	Kind    Kind
	Success bool
	Error   bool
	Reason  string
}

// Check works out how a request is authenticated.
func Check(req *httpd.Request, cfg *config.Config, session *Session) Result {
	apiResult := checkAPIKey(req, cfg)
	if apiResult.Success {
		return Result{Kind: ValidAPIKey, Success: true, Reason: apiResult.Reason}
	}
	if apiResult.Error {
		apiResult.Kind = InvalidAPIKey
		return apiResult
	}
	if sessionValid(session, cfg) {
		return Result{Kind: ValidSession, Reason: apiResult.Reason}
	}
	apiResult.Kind = None
	return apiResult
}

// headerValue returns the first X-API-Key header that is valid ASCII, which is
// all the original server can read.
func headerValue(req *httpd.Request) (string, bool) {
	v, ok := req.Header.Get("X-API-Key")
	if !ok {
		return "", false
	}
	for i := 0; i < len(v); i++ {
		if v[i] > 0x7F {
			return "", false
		}
	}
	return v, true
}

// checkAPIKey validates the API key header against the configuration.
func checkAPIKey(req *httpd.Request, cfg *config.Config) Result {
	header, hasHeader := headerValue(req)
	if cfg.HasAPIKey {
		if hasHeader {
			if keyValid(header, cfg) {
				return Result{Success: true, Reason: "Correct API key."}
			}
			return Result{Error: true, Reason: "API validation failed."}
		}
		// the web interface logs in without the header, so this is not an error
		return Result{Reason: "No valid authentication."}
	}
	if hasHeader {
		return Result{Error: true, Reason: "API validation failed."}
	}
	return Result{Reason: "No valid authentication."}
}

// keyValid compares a presented key with the configured one.
func keyValid(key string, cfg *config.Config) bool {
	if !cfg.HasAPIKey {
		log.Printf("WARN  API was accessed with API key validation but no API key was configured.")
		return false
	}
	authorized := false
	switch cfg.HashAlgorithm {
	case config.HashArgon2:
		authorized = VerifyArgon2(cfg.APIKey, key)
	default:
		authorized = cfg.APIKey == key
	}
	if !authorized {
		log.Printf("WARN  Incorrect API key was provided.")
	}
	return authorized
}

// VerifyPassword checks a password against the configured one, returning
// whether a password is configured at all.
func VerifyPassword(password string, cfg *config.Config) (ok bool, configured bool) {
	if !cfg.HasPassword {
		return false, false
	}
	if cfg.HashAlgorithm == config.HashArgon2 {
		return VerifyArgon2(cfg.Password, password), true
	}
	return cfg.Password == password, true
}

// sessionValid reports whether the request's session authenticates it.
func sessionValid(session *Session, cfg *config.Config) bool {
	// without a configured password everyone is an admin
	if !cfg.HasPassword {
		return true
	}
	if session == nil {
		return false
	}
	token, ok := session.Get(SessionKey)
	if !ok {
		return false
	}
	return tokenValid(token)
}

// tokenValid checks the token's text and expiry.
func tokenValid(token string) bool {
	parts := strings.Split(token, ";")
	if len(parts) < 2 {
		return false
	}
	expiry, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		expiry = 0
	}
	return parts[0] == tokenText && uint64(time.Now().Unix()) < expiry
}

// NewToken builds a session token valid for seven days.
func NewToken() string {
	return tokenText + ";" + strconv.FormatInt(time.Now().Unix()+tokenLifetime, 10)
}
