// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/SinTan1729/chhoto-url/backend/internal/database"
	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// maxExpiryDelay is the longest expiry delay accepted, five years.
const maxExpiryDelay int64 = 157_784_760

// linkHandler resolves a shortlink and redirects to its long link.
func (a *App) linkHandler(c *ctx) *httpd.Response {
	longlink, found := a.db.FindAndAddHit(c.param, a.hits)
	if !found {
		return a.notFound(c.req)
	}
	status := 308
	if a.cfg.UseTempRedirect {
		status = 307
	}
	resp := httpd.NewResponse(status)
	if validHeaderValue(longlink) {
		resp.Header.Add("location", longlink)
	}
	return resp
}

// validHeaderValue reports whether a string can be sent as a header value.
func validHeaderValue(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c == 0x7F || (c < 0x20 && c != '\t') {
			return false
		}
	}
	return true
}

// addLinksHelper validates a creation request and stores the links. It reports
// whether the request was for a single link.
func (a *App) addLinksHelper(body string, usingPublicMode bool) (
	[]database.IndexedResult, bool, *database.Error) {
	requests, single, ok := parseNewURLRequests(body)
	if !ok {
		return nil, false, database.ClientError("Invalid request!")
	}
	if len(requests) == 0 {
		return nil, false, database.ClientError("An empty array of links was provided!")
	}

	output := make([]database.IndexedResult, len(requests))
	for i := range output {
		output[i] = database.IndexedResult{Index: i, Err: database.ServerError()}
	}
	var withShortlinks, withoutShortlinks []database.IndexedRequest
	for i, request := range requests {
		request = a.cleanRequest(request, usingPublicMode)
		switch {
		case !isShortlinkValid(request.Shortlink, a.cfg.AllowCapitalLetters):
			output[i].Err = database.ClientError("Invalid shortlink!")
		case !isLonglinkValid(request.Longlink, a.cfg.AllowedProtocols):
			output[i].Err = database.ClientError("Invalid longlink!")
		case !isNoteValid(request.Notes):
			output[i].Err = database.ClientError("Invalid notes!")
		case request.Shortlink == "":
			withoutShortlinks = append(withoutShortlinks,
				database.IndexedRequest{Index: i, Request: request})
		default:
			withShortlinks = append(withShortlinks,
				database.IndexedRequest{Index: i, Request: request})
		}
	}

	results, _ := a.db.AddLinks(withShortlinks, false)
	for _, result := range results {
		output[result.Index] = result
	}

	generated := make([]database.IndexedRequest, 0, len(withoutShortlinks))
	for _, request := range withoutShortlinks {
		request.Request.Shortlink = a.generateShortlink(false)
		generated = append(generated, request)
	}
	successful, rejected := a.db.AddLinks(generated, true)
	for _, result := range successful {
		if result.Err == nil {
			output[result.Index] = result
		}
	}
	retries := make([]database.IndexedRequest, 0, len(rejected))
	for _, request := range rejected {
		request.Request.Shortlink = a.generateShortlink(true)
		retries = append(retries, request)
	}
	results, _ = a.db.AddLinks(retries, false)
	for _, result := range results {
		output[result.Index] = result
	}

	return output, single, nil
}

// generateShortlink makes up a shortlink, optionally using the longer form kept
// for retries after a collision.
func (a *App) generateShortlink(retry bool) string {
	return genLink(a.cfg.SlugStyle, a.cfg.SlugLength, a.cfg.AllowCapitalLetters,
		retry && a.cfg.TryLongerSlug)
}

// cleanRequest clamps the expiry delay and drops empty notes.
func (a *App) cleanRequest(request database.LinkRequest, usingPublicMode bool) database.LinkRequest {
	var delay *int64
	if request.ExpiryDelay != nil {
		clamped := min(max(*request.ExpiryDelay, 0), maxExpiryDelay)
		if clamped > 0 {
			delay = &clamped
		}
	}
	if usingPublicMode && a.cfg.HasPublicModeExpiry {
		enforced := a.cfg.PublicModeExpiryDelay
		if delay != nil {
			enforced = min(*delay, enforced)
		}
		delay = &enforced
	}
	request.ExpiryDelay = delay
	if request.Notes != nil && *request.Notes == "" {
		request.Notes = nil
	}
	return request
}

// parseNewURLRequests decodes either a single link request or an array of them.
func parseNewURLRequests(body string) ([]database.LinkRequest, bool, bool) {
	trimmed := strings.TrimLeft(body, " \t\r\n")
	if strings.HasPrefix(trimmed, "[") {
		var items []newURLRequest
		if err := decodeJSON([]byte(body), &items, newURLRequestFields); err != nil {
			return nil, false, false
		}
		requests := make([]database.LinkRequest, 0, len(items))
		for _, item := range items {
			request, ok := item.toLinkRequest()
			if !ok {
				return nil, false, false
			}
			requests = append(requests, request)
		}
		return requests, false, true
	}
	var item newURLRequest
	if err := decodeJSON([]byte(body), &item, newURLRequestFields); err != nil {
		return nil, false, false
	}
	request, ok := item.toLinkRequest()
	if !ok {
		return nil, false, false
	}
	return []database.LinkRequest{request}, true, true
}

// toLinkRequest converts a decoded request, checking the required fields.
func (r newURLRequest) toLinkRequest() (database.LinkRequest, bool) {
	longlink, ok := decodeString(r.Longlink, false)
	if !ok {
		return database.LinkRequest{}, false
	}
	shortlink, ok := decodeString(r.Shortlink, true)
	if !ok {
		return database.LinkRequest{}, false
	}
	return database.LinkRequest{
		Shortlink:   shortlink,
		Longlink:    longlink,
		ExpiryDelay: r.ExpiryDelay,
		Notes:       r.Notes,
	}, true
}

// decodeString reads a mandatory string field. A missing field is only accepted
// when it has a default; a null is never accepted.
func decodeString(raw json.RawMessage, optional bool) (string, bool) {
	if raw == nil {
		return "", optional
	}
	var value string
	if isJSONNull(raw) || json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

// decodeBool reads a mandatory boolean field.
func decodeBool(raw json.RawMessage) (bool, bool) {
	if raw == nil {
		return false, false
	}
	var value bool
	if isJSONNull(raw) || json.Unmarshal(raw, &value) != nil {
		return false, false
	}
	return value, true
}

// isJSONNull reports whether a raw value is the JSON null literal, which the
// mandatory fields do not accept.
func isJSONNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

// parseQuery deserialises the query parameters of /api/all, reporting the same
// errors the original's query extractor does.
func parseQuery(raw string) (getReqParams, *httpd.Response) {
	var params getReqParams
	seen := map[string]bool{}
	queryError := func(message string) *httpd.Response {
		return httpd.Text(400, "text/plain; charset=utf-8",
			"Query deserialize error: "+message)
	}
	if raw == "" {
		return params, nil
	}
	for _, pair := range strings.Split(raw, "&") {
		if pair == "" {
			continue
		}
		rawKey, rawValue, _ := strings.Cut(pair, "=")
		key := decodeQueryPart(rawKey)
		value := decodeQueryPart(rawValue)
		switch key {
		case "page_after", "page_no", "page_size", "filter":
			if seen[key] {
				return params, queryError("duplicate field `" + key + "`")
			}
			seen[key] = true
		default:
			continue
		}
		switch key {
		case "page_after":
			stored := value
			params.PageAfter = &stored
		case "filter":
			stored := value
			params.Filter = &stored
		case "page_no", "page_size":
			number, err := parseQueryInt(value)
			if err != "" {
				return params, queryError(err)
			}
			if key == "page_no" {
				params.PageNo = &number
			} else {
				params.PageSize = &number
			}
		}
	}
	return params, nil
}

// parseQueryInt parses an integer query value, returning the message the
// original reports for a bad value.
func parseQueryInt(value string) (int64, string) {
	if value == "" {
		return 0, "cannot parse integer from empty string"
	}
	body := value
	if body[0] == '+' || body[0] == '-' {
		body = body[1:]
	}
	if body == "" {
		return 0, "invalid digit found in string"
	}
	for i := 0; i < len(body); i++ {
		if body[i] < '0' || body[i] > '9' {
			return 0, "invalid digit found in string"
		}
	}
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		if value[0] == '-' {
			return 0, "number too small to fit in target type"
		}
		return 0, "number too large to fit in target type"
	}
	return number, ""
}

// decodeQueryPart decodes one key or value of a query string.
func decodeQueryPart(part string) string {
	var out []byte
	for i := 0; i < len(part); i++ {
		switch {
		case part[i] == '+':
			out = append(out, ' ')
		case part[i] == '%' && i+2 < len(part):
			hi, ok1 := hexValue(part[i+1])
			lo, ok2 := hexValue(part[i+2])
			if ok1 && ok2 {
				out = append(out, hi<<4|lo)
				i += 2
			} else {
				out = append(out, part[i])
			}
		default:
			out = append(out, part[i])
		}
	}
	return strings.ToValidUTF8(string(out), "\uFFFD")
}
