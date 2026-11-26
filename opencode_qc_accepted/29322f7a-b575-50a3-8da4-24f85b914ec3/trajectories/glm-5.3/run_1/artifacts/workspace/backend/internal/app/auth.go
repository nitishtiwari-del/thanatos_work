// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"chhoto-url/internal/config"
)

// authKind classifies how a request was authenticated.
type authKind int

const (
	// authNone is an unauthenticated request (API key not configured, or
	// not supplied at all).
	authNone authKind = iota
	// authValidAPIKey is a request with a valid API key.
	authValidAPIKey
	// authInvalidAPIKey is a request with a wrong API key.
	authInvalidAPIKey
	// authValidSession is a request with a logged-in session.
	authValidSession
)

// apiCheckResult describes the API key check.
type apiCheckResult struct {
	success bool
	err     bool
	reason  string
}

// checkAPIKey mirrors is_api_ok: it validates the X-API-Key header.
func checkAPIKey(req *request, conf *config.Config) apiCheckResult {
	header := req.http.Header.Get("x-api-key")
	headerPresent := header != ""
	if conf.HasAPIKey {
		if headerPresent {
			if isKeyValid(header, conf) {
				return apiCheckResult{success: true, reason: "Correct API key."}
			}
			return apiCheckResult{err: true, reason: "API validation failed."}
		}
		// The header may be absent when the user logs in through the web
		// interface; further checks happen in the handlers.
		return apiCheckResult{reason: "No valid authentication."}
	}
	if headerPresent {
		return apiCheckResult{err: true, reason: "API validation failed."}
	}
	return apiCheckResult{reason: "No valid authentication."}
}

// isKeyValid mirrors is_key_valid.
func isKeyValid(key string, conf *config.Config) bool {
	if !conf.HasAPIKey {
		return false
	}
	switch conf.HashAlgorithm {
	case config.Argon2:
		return verifyArgon2(conf.APIKey, key)
	default:
		return conf.APIKey == key
	}
}

// isSessionValid mirrors is_session_valid: without a password configured,
// every request counts as logged in.
func isSessionValid(s *session, conf *config.Config) bool {
	if !conf.HasPassword {
		return true
	}
	if token, ok := s.get("chhoto-url-auth"); ok {
		return isTokenValid(token)
	}
	return false
}

// auth is the resolved authentication state of a request.
type auth struct {
	kind authKind
	// result is the API check result, used for 401 replies.
	result apiCheckResult
}

// authorize resolves the authentication state of a request.
func (a *App) authorize(req *request, s *session) auth {
	apiResult := checkAPIKey(req, a.conf)
	if apiResult.success {
		return auth{kind: authValidAPIKey}
	}
	if apiResult.err {
		return auth{kind: authInvalidAPIKey, result: apiResult}
	}
	if isSessionValid(s, a.conf) {
		return auth{kind: authValidSession}
	}
	return auth{kind: authNone, result: apiResult}
}
