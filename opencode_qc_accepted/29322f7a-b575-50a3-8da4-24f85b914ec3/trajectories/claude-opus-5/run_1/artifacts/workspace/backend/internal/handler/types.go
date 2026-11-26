// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import "encoding/json"

// jsonResponse reports success or failure of an API call.
type jsonResponse struct {
	Success bool   `json:"success"`
	Error   bool   `json:"error"`
	Reason  string `json:"reason"`
}

// backendConfig is the configuration the frontend is told about.
type backendConfig struct {
	Version               string   `json:"version"`
	SiteURL               *string  `json:"site_url"`
	AllowCapitalLetters   bool     `json:"allow_capital_letters"`
	PublicMode            bool     `json:"public_mode"`
	PublicModeExpiryDelay int64    `json:"public_mode_expiry_delay"`
	AllowedProtocols      []string `json:"allowed_protocols"`
	SlugStyle             string   `json:"slug_style"`
	SlugLength            int      `json:"slug_length"`
	TryLongerSlug         bool     `json:"try_longer_slug"`
	FrontendPageSize      uint16   `json:"frontend_page_size"`
}

// createdURL is returned after a shortlink was created, so that API clients do
// not have to build the URL themselves.
type createdURL struct {
	Success    bool   `json:"success"`
	Error      bool   `json:"error"`
	Shorturl   string `json:"shorturl"`
	ExpiryTime int64  `json:"expiry_time"`
}

// linkInfo describes a single shortlink.
type linkInfo struct {
	Success    bool   `json:"success"`
	Error      bool   `json:"error"`
	Longurl    string `json:"longurl"`
	Hits       int64  `json:"hits"`
	ExpiryTime int64  `json:"expiry_time"`
	Notes      string `json:"notes"`
}

// newURLRequest is a request to create a shortlink. The mandatory fields are
// kept raw so that a null can be told apart from a missing field: the original
// server's deserializer refuses a null for them.
type newURLRequest struct {
	Shortlink   json.RawMessage `json:"shortlink"`
	Longlink    json.RawMessage `json:"longlink"`
	ExpiryDelay *int64          `json:"expiry_delay"`
	Notes       *string         `json:"notes"`
}

// newURLRequestFields are the fields the deserializer knows about.
var newURLRequestFields = map[string]bool{
	"shortlink": true, "longlink": true, "expiry_delay": true, "notes": true,
}

// editURLRequest is a request to change an existing shortlink.
type editURLRequest struct {
	Shortlink  json.RawMessage `json:"shortlink"`
	Longlink   json.RawMessage `json:"longlink"`
	ResetHits  json.RawMessage `json:"reset_hits"`
	ExpiryTime *int64          `json:"expiry_time"`
	Notes      *string         `json:"notes"`
}

// editURLRequestFields are the fields the deserializer knows about.
var editURLRequestFields = map[string]bool{
	"shortlink": true, "longlink": true, "reset_hits": true,
	"expiry_time": true, "notes": true,
}

// getReqParams holds the query parameters of /api/all.
type getReqParams struct {
	PageAfter *string
	PageNo    *int64
	PageSize  *int64
	Filter    *string
}
