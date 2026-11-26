// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"chhoto-url/internal/database"
	"chhoto-url/internal/jsonx"
)

// newURLRequest is one link of a POST /api/new body.
type newURLRequest struct {
	shortlink   string
	longlink    string
	expiryDelay *int64
	notes       *string
}

// editURLRequest is the body of PUT /api/edit.
type editURLRequest struct {
	shortlink  string
	longlink   string
	resetHits  bool
	expiryTime *int64
	notes      *string
}

// addLinkReply is the outcome for one link of a batch: either the stored
// shortlink with its expiry, or the error that stopped it.
type addLinkReply struct {
	shortlink  string
	expiryTime int64
	err        *chhotoError
}

// addLinksHelper checks the request and inserts the links, mirroring
// add_links_helper of the original. The boolean tells whether the body held a
// single link rather than an array.
func (s *Server) addLinksHelper(body string, usingPublicMode bool) ([]addLinkReply, bool, *chhotoError) {
	requests, single, err := parseOneOrMany(body)
	if err != nil {
		return nil, false, clientError("Invalid request!")
	}
	if len(requests) == 0 {
		return nil, false, clientError("An empty array of links was provided!")
	}

	allowCapitals := s.Conf.AllowCapitalLetters

	replies := make([]addLinkReply, len(requests))
	for i := range replies {
		replies[i] = addLinkReply{err: serverError}
	}
	var withShortlinks, withoutShortlinks []int
	for i, req := range requests {
		req = s.cleanRequest(req, usingPublicMode)
		switch {
		case !isShortlinkValid(req.shortlink, allowCapitals):
			replies[i] = addLinkReply{err: clientError("Invalid shortlink!")}
		case !isLonglinkValid(req.longlink, s.Conf.AllowedProtocols):
			replies[i] = addLinkReply{err: clientError("Invalid longlink!")}
		case !isNoteValid(req.notes):
			replies[i] = addLinkReply{err: clientError("Invalid notes!")}
		case req.shortlink == "":
			withoutShortlinks = append(withoutShortlinks, i)
		default:
			withShortlinks = append(withShortlinks, i)
		}
		requests[i] = req
	}

	// The links that named their shortlink are inserted as they are.
	if len(withShortlinks) > 0 {
		inserted, _ := s.DB.AddLinks(pick(requests, withShortlinks), false)
		for k, i := range withShortlinks {
			replies[i] = replyOf(inserted[k])
		}
	}

	// The rest get a random slug; a collision is retried with a longer one.
	if len(withoutShortlinks) > 0 {
		first := make([]database.LinkRequest, len(withoutShortlinks))
		for k, i := range withoutShortlinks {
			first[k] = withLink(newRequestToLinkRequest(requests[i]), s.genLink(false))
		}
		successful, rejected := s.DB.AddLinks(first, true)
		for k, i := range withoutShortlinks {
			if successful[k].Err == nil {
				replies[i] = replyOf(successful[k])
			}
		}
		if len(rejected) > 0 {
			second := make([]database.LinkRequest, len(rejected))
			for k, req := range rejected {
				second[k] = withLink(req, s.genLink(true))
			}
			retried, _ := s.DB.AddLinks(second, false)
			for k := range rejected {
				replies[withoutShortlinks[rejected[k].Index]] = replyOf(retried[k])
			}
		}
	}
	return replies, single, nil
}

// cleanRequest applies the expiry and note rules the original enforces before
// inserting: the delay is clamped to five years, public mode caps it further,
// and empty notes are dropped.
func (s *Server) cleanRequest(req newURLRequest, usingPublicMode bool) newURLRequest {
	if req.expiryDelay != nil {
		delay := *req.expiryDelay
		if delay < 0 {
			delay = 0
		}
		if delay > clampMax {
			delay = clampMax
		}
		if delay == 0 {
			req.expiryDelay = nil
		} else {
			req.expiryDelay = &delay
		}
	}
	if usingPublicMode && s.Conf.PublicModeExpiry != nil {
		limit := *s.Conf.PublicModeExpiry
		if req.expiryDelay == nil {
			req.expiryDelay = &limit
		} else if *req.expiryDelay > limit {
			req.expiryDelay = &limit
		}
	}
	if req.notes != nil && *req.notes == "" {
		req.notes = nil
	}
	return req
}

// pick selects the requests the indices name, in order.
func pick(requests []newURLRequest, indices []int) []database.LinkRequest {
	out := make([]database.LinkRequest, len(indices))
	for k, i := range indices {
		out[k] = newRequestToLinkRequest(requests[i])
	}
	return out
}

// newRequestToLinkRequest converts a parsed request into the insert the
// database expects.
func newRequestToLinkRequest(req newURLRequest) database.LinkRequest {
	return database.LinkRequest{
		Shortlink:   req.shortlink,
		Longlink:    req.longlink,
		ExpiryDelay: req.expiryDelay,
		Notes:       req.notes,
	}
}

// withLink returns the insert with a new shortlink.
func withLink(req database.LinkRequest, shortlink string) database.LinkRequest {
	req.Shortlink = shortlink
	return req
}

// replyOf converts a database result into a reply.
func replyOf(res database.AddLinkResult) addLinkReply {
	if res.Err != nil {
		return addLinkReply{err: asChhotoError(res.Err)}
	}
	return addLinkReply{shortlink: res.Shortlink, expiryTime: res.ExpiryTime}
}

// invalidRequest is the error every unparsable body carries.
var invalidRequest = clientError("Invalid request!")

// parseOneOrMany decodes the body the way the untagged OneOrMany enum does: a
// single object first, then an array of them, and anything else fails.
func parseOneOrMany(body string) ([]newURLRequest, bool, *chhotoError) {
	value, err := jsonx.Parse(body)
	if err != nil {
		return nil, false, invalidRequest
	}
	if value.Kind == jsonx.KindObject {
		req, reqErr := parseNewURLRequest(value)
		if reqErr != nil {
			return nil, false, reqErr
		}
		return []newURLRequest{req}, true, nil
	}
	if value.Kind == jsonx.KindArray {
		out := make([]newURLRequest, 0, len(value.Arr))
		for _, item := range value.Arr {
			req, reqErr := parseNewURLRequest(item)
			if reqErr != nil {
				return nil, false, reqErr
			}
			out = append(out, req)
		}
		return out, false, nil
	}
	return nil, false, invalidRequest
}

// parseNewURLRequest decodes one link, the way serde deserialises the struct:
// the shortlink defaults to an empty string, the longlink is required, and the
// optional fields accept null.
func parseNewURLRequest(value jsonx.Value) (newURLRequest, *chhotoError) {
	if value.Kind != jsonx.KindObject {
		return newURLRequest{}, invalidRequest
	}
	req := newURLRequest{}
	seen := map[string]bool{}
	for _, member := range value.Obj {
		if seen[member.Key] {
			return newURLRequest{}, invalidRequest
		}
		seen[member.Key] = true
		switch member.Key {
		case "shortlink":
			if member.Val.Kind != jsonx.KindString {
				return newURLRequest{}, invalidRequest
			}
			req.shortlink = member.Val.Str
		case "longlink":
			if member.Val.Kind != jsonx.KindString {
				return newURLRequest{}, invalidRequest
			}
			req.longlink = member.Val.Str
		case "expiry_delay":
			n, err := parseOptionalInt(member.Val)
			if err != nil {
				return newURLRequest{}, invalidRequest
			}
			req.expiryDelay = n
		case "notes":
			if member.Val.Kind == jsonx.KindNull {
				continue
			}
			if member.Val.Kind != jsonx.KindString {
				return newURLRequest{}, invalidRequest
			}
			s := member.Val.Str
			req.notes = &s
		}
	}
	if !seen["longlink"] {
		return newURLRequest{}, invalidRequest
	}
	return req, nil
}

// parseOptionalInt reads an optional integer field: null or absence is nil.
func parseOptionalInt(value jsonx.Value) (*int64, *chhotoError) {
	if value.Kind == jsonx.KindNull {
		return nil, nil
	}
	if value.Kind != jsonx.KindNumber || !value.IsInt {
		return nil, invalidRequest
	}
	n := value.Int
	return &n, nil
}

// parseEditURLRequest decodes the body of PUT /api/edit, whose fields except the
// expiry and the notes are required.
func parseEditURLRequest(body string) (editURLRequest, bool) {
	value, err := jsonx.Parse(body)
	if err != nil || value.Kind != jsonx.KindObject {
		return editURLRequest{}, false
	}
	req := editURLRequest{}
	seen := map[string]bool{}
	for _, member := range value.Obj {
		if seen[member.Key] {
			return editURLRequest{}, false
		}
		seen[member.Key] = true
		switch member.Key {
		case "shortlink":
			if member.Val.Kind != jsonx.KindString {
				return editURLRequest{}, false
			}
			req.shortlink = member.Val.Str
		case "longlink":
			if member.Val.Kind != jsonx.KindString {
				return editURLRequest{}, false
			}
			req.longlink = member.Val.Str
		case "reset_hits":
			if member.Val.Kind != jsonx.KindBool {
				return editURLRequest{}, false
			}
			req.resetHits = member.Val.Bool
		case "expiry_time":
			n, nErr := parseOptionalInt(member.Val)
			if nErr != nil {
				return editURLRequest{}, false
			}
			req.expiryTime = n
		case "notes":
			if member.Val.Kind == jsonx.KindNull {
				continue
			}
			if member.Val.Kind != jsonx.KindString {
				return editURLRequest{}, false
			}
			s := member.Val.Str
			req.notes = &s
		}
	}
	if !seen["shortlink"] || !seen["longlink"] || !seen["reset_hits"] {
		return editURLRequest{}, false
	}
	return req, true
}

// itoa renders an integer without pulling strconv into the JSON builders.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	var digits [20]byte
	pos := len(digits)
	unsigned := uint64(n)
	if negative {
		unsigned = uint64(-(n + 1)) + 1
	}
	for unsigned > 0 {
		pos--
		digits[pos] = byte('0' + unsigned%10)
		unsigned /= 10
	}
	if negative {
		pos--
		digits[pos] = '-'
	}
	return string(digits[pos:])
}

// clampMax is the largest delay a link may carry, five years in seconds.
const clampMax = 157784760
