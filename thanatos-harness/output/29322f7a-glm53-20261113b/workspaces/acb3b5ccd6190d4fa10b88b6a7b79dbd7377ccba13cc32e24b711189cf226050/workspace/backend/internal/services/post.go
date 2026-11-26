// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"chhoto-url/internal/auth"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/jsonx"
	"chhoto-url/internal/session"
)

// addLinks answers POST /api/new: one link, or a batch of them, inserted under
// the authentication the request carries.
func (s *Server) addLinks(req *httpx.Request) *httpx.Response {
	// The body is extracted before the authentication, the order the argument
	// list of the original's handler fixes.
	body, err := req.Body.ReadString()
	if err != nil {
		return payloadError(err)
	}
	result, apiResult := s.checkAuth(req)

	switch result {
	case auth.ValidAPIKey:
		return s.addLinksAPI(body)
	case auth.InvalidAPIKey:
		return httpx.NewJSON(401, apiResult.Marshal())
	case auth.ValidSession:
		return s.addLinksCookie(body, false)
	default:
		if s.Conf.PublicMode {
			return s.addLinksCookie(body, true)
		}
		return httpx.NewText(401, "Not logged in!")
	}
}

// payloadError turns a payload error into the reply actix produces.
func payloadError(err error) *httpx.Response {
	if err == httpx.ErrPayloadTooLarge {
		resp := httpx.NewPlain(413, err.Error())
		resp.Truncated = true
		return resp
	}
	if err == httpx.ErrIncomplete {
		return httpx.NewPlain(400, err.Error())
	}
	if err == httpx.ErrInvalidUTF8 {
		return httpx.NewPlain(400, "Can not decode body")
	}
	resp := httpx.NewPlain(400, "")
	return resp
}

// addLinksAPI answers an authenticated batch: the single link as one object,
// the batch as an array.
func (s *Server) addLinksAPI(body string) *httpx.Response {
	replies, single, err := s.addLinksHelper(body, false)
	if err != nil {
		return httpx.NewJSON(400, jsonError(err))
	}
	if single {
		return s.addLinkReply(replies[0], true)
	}
	out := make([]string, 0, len(replies))
	for _, reply := range replies {
		out = append(out, s.renderAddLinkResponse(reply))
	}
	return httpx.NewJSON(200, "["+join(out, ",")+"]")
}

// addLinksCookie answers a session or public mode insertion, which reports the
// plain short URL instead of JSON.
func (s *Server) addLinksCookie(body string, publicMode bool) *httpx.Response {
	replies, _, err := s.addLinksHelper(body, publicMode)
	if err != nil {
		return httpx.NewText(409, err.Reason)
	}
	reply := replies[0]
	switch {
	case reply.err == nil:
		return httpx.NewText(201, reply.shortlink)
	case reply.err.Client:
		return httpx.NewText(409, reply.err.Reason)
	default:
		return httpx.NewText(500, serverErrorRes)
	}
}

// addLinkReply builds the reply for a single link inserted through the API,
// with the status the outcome carries.
func (s *Server) addLinkReply(reply addLinkReply, single bool) *httpx.Response {
	status := 200
	if reply.err != nil {
		switch {
		case reply.err.Client:
			status = 400
		default:
			status = 500
		}
		return httpx.NewJSON(status, jsonError(reply.err))
	}
	var sb builder
	sb.raw(`{"success":true,"error":false,"shorturl":`)
	sb.raw(jsonx.Quote(siteURLText(s.Conf, reply.shortlink)))
	sb.raw(`,"expiry_time":`)
	sb.int(reply.expiryTime)
	sb.raw("}")
	return httpx.NewJSON(status, sb.String())
}

// renderAddLinkResponse renders one element of a batch reply.
func (s *Server) renderAddLinkResponse(reply addLinkReply) string {
	if reply.err != nil {
		return jsonError(reply.err)
	}
	var sb builder
	sb.raw(`{"success":true,"error":false,"shorturl":`)
	sb.raw(jsonx.Quote(siteURLText(s.Conf, reply.shortlink)))
	sb.raw(`,"expiry_time":`)
	sb.int(reply.expiryTime)
	sb.raw("}")
	return sb.String()
}

// expand answers POST /api/expand: the row of a single shortlink.
func (s *Server) expand(req *httpx.Request) *httpx.Response {
	body, err := req.Body.ReadString()
	if err != nil {
		return payloadError(err)
	}
	result, apiResult := s.checkAuth(req)
	switch result {
	case auth.ValidAPIKey:
		row, findErr := s.DB.FindURL(body)
		if findErr != nil {
			return httpx.NewJSON(400, jsonError(asChhotoError(findErr)))
		}
		r := fromDBRow(row)
		r.shortlink = ""
		var sb builder
		sb.raw(`{"success":true,"error":false,"longurl":`)
		sb.raw(jsonx.Quote(r.longlink))
		sb.raw(`,"hits":`)
		sb.int(r.hits)
		sb.raw(`,"expiry_time":`)
		sb.int(r.expiry)
		sb.raw(`,"notes":`)
		sb.raw(jsonx.Quote(r.notes))
		sb.raw("}")
		return httpx.NewJSON(200, sb.String())
	case auth.ValidSession:
		return httpx.NewJSON(401, `{"success":false,"error":true,"reason":"This route needs API auth."}`)
	default:
		return httpx.NewJSON(401, apiResult.Marshal())
	}
}

// login answers POST /api/login, storing the session token when the password
// matches. The body is read before the authentication is weighed, because the
// extractors of the original run together and the body is always drained.
func (s *Server) login(req *httpx.Request) *httpx.Response {
	body, err := req.Body.ReadString()
	if err != nil {
		return payloadError(err)
	}
	result, _ := s.checkAuth(req)
	if result == auth.ValidSession {
		return httpx.NewNoContentType(200, "Already authorized.")
	}
	authorized := auth.VerifyPassword(body, s.Conf)
	if s.Conf.APIKey != nil {
		if authorized != nil && !*authorized {
			return httpx.NewJSON(401, `{"success":false,"error":true,"reason":"Wrong password!"}`)
		}
		if req.Session != nil {
			req.Session.Insert(session.TokenKey, auth.GenTokenText())
		}
		return httpx.NewJSON(200, `{"success":true,"error":false,"reason":"Correct password!"}`)
	}
	if authorized != nil && !*authorized {
		return httpx.NewText(401, "Wrong password!")
	}
	if req.Session != nil {
		req.Session.Insert(session.TokenKey, auth.GenTokenText())
	}
	return httpx.NewText(200, "Correct password!")
}

// int appends an integer to the document.
func (b *builder) int(n int64) {
	b.raw(itoa(n))
}
