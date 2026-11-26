// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package auth decides whether a request is authenticated with an API key or
// a session, and issues session tokens for the login flow.
package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"chhoto-url/internal/config"
	"chhoto-url/internal/jsonx"
	"chhoto-url/internal/session"
)

// JSONResponse is the reply of the API key check, serialised the way the
// original does.
type JSONResponse struct {
	Success bool
	Error   bool
	Reason  string
}

// Marshal renders the response the way serde serialises the struct.
func (j JSONResponse) Marshal() string {
	var sb strings.Builder
	sb.WriteString(`{"success":`)
	sb.WriteString(strconv.FormatBool(j.Success))
	sb.WriteString(`,"error":`)
	sb.WriteString(strconv.FormatBool(j.Error))
	sb.WriteString(`,"reason":`)
	sb.WriteString(jsonx.Quote(j.Reason))
	sb.WriteString("}")
	return sb.String()
}

// Result of the authentication of a request.
type Result int

const (
	// ValidAPIKey means the X-API-Key header matched.
	ValidAPIKey Result = iota
	// InvalidAPIKey means an API key was configured and a header was sent
	// but did not match.
	InvalidAPIKey
	// ValidSession means the session cookie holds a valid token.
	ValidSession
	// None means no valid authentication was presented.
	None
)

// apiOK mirrors is_api_ok of the original, producing the reply a client sees
// when the API key does not check out.
func apiOK(reqHeader string, headerPresent bool, conf *config.Config) JSONResponse {
	hasKey := conf.APIKey != nil

	switch {
	case hasKey && headerPresent:
		// The header is compared whenever it is present, an empty value too:
		// it simply does not match the configured key.
		if isKeyValid(reqHeader, conf) {
			return JSONResponse{Success: true, Reason: "Correct API key."}
		}
		return JSONResponse{Success: false, Error: true, Reason: "API validation failed."}
	case !hasKey && headerPresent:
		return JSONResponse{Success: false, Error: true, Reason: "API validation failed."}
	default:
		// No header: the web interface may still log in, the JSON is not shown.
		return JSONResponse{Success: false, Error: false, Reason: "No valid authentication."}
	}
}

// isKeyValid verifies the key against the configured API key.
func isKeyValid(key string, conf *config.Config) bool {
	if conf.APIKey == nil {
		return false
	}
	if conf.HashAlgorithm == config.Argon2Hash {
		return verifyArgon2(*conf.APIKey, key)
	}
	return *conf.APIKey == key
}

// VerifyPassword checks a login password against the configuration.
func VerifyPassword(password string, conf *config.Config) *bool {
	if conf.Password == nil {
		return nil
	}
	if conf.HashAlgorithm == config.Argon2Hash {
		valid := verifyArgon2(*conf.Password, password)
		return &valid
	}
	valid := *conf.Password == password
	return &valid
}

// Check inspects a request and classifies its authentication.
func Check(apiKeyHeader string, headerPresent bool, sessToken string, hasSessionCookie bool, conf *config.Config) (Result, JSONResponse) {
	apiResult := apiOK(apiKeyHeader, headerPresent, conf)
	if apiResult.Success {
		return ValidAPIKey, apiResult
	}
	if apiResult.Error {
		return InvalidAPIKey, apiResult
	}
	if isSessionValid(sessToken, hasSessionCookie, conf) {
		return ValidSession, apiResult
	}
	return None, apiResult
}

// isSessionValid validates the session token the way the original does: the
// server is public when no password is configured, and the token must carry
// the expected text and an unexpired timestamp.
func isSessionValid(token string, hasSession bool, conf *config.Config) bool {
	if conf.Password == nil {
		return true
	}
	if !hasSession {
		return false
	}
	return isTokenValid(token)
}

// isTokenValid checks the token format and its expiry.
func isTokenValid(token string) bool {
	parts := strings.Split(token, ";")
	if len(parts) < 2 {
		return false
	}
	expiry, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		expiry = 0
	}
	return parts[0] == session.TokenKey && time.Now().Unix() < int64(expiry)
}

// GenTokenText issues a new session token, valid for seven days.
func GenTokenText() string {
	return fmt.Sprintf("%s;%d", session.TokenKey, time.Now().Unix()+604800)
}

// GenKey generates a random key, used only in the startup warning.
func GenKey() string {
	var b [64]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
