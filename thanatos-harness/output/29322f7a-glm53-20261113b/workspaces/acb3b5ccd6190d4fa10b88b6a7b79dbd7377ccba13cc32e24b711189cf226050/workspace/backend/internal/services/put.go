// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"chhoto-url/internal/auth"
	"chhoto-url/internal/httpx"
)

// editLink answers PUT /api/edit: it replaces the long link of a shortlink and
// optionally resets its hit counter and expiry.
func (s *Server) editLink(req *httpx.Request) *httpx.Response {
	body, err := req.Body.ReadString()
	if err != nil {
		return payloadError(err)
	}
	result, apiResult := s.checkAuth(req)
	switch result {
	case auth.ValidAPIKey, auth.ValidSession:
		return s.editLinkHelper(body, req)
	default:
		return httpx.NewJSON(401, apiResult.Marshal())
	}
}

// editLinkHelper checks the request and applies the edit, mirroring
// edit_link_helper of the original.
func (s *Server) editLinkHelper(body string, req *httpx.Request) *httpx.Response {
	chunks, ok := parseEditURLRequest(body)
	if !ok {
		return httpx.NewJSON(400, jsonError(clientError("Malformed request!")))
	}
	if !isShortlinkValid(chunks.shortlink, s.Conf.AllowCapitalLetters) {
		return httpx.NewJSON(400, jsonError(clientError("Invalid shortlink!")))
	}
	if !isLonglinkValid(chunks.longlink, s.Conf.AllowedProtocols) {
		return httpx.NewJSON(400, jsonError(clientError("Invalid longlink!")))
	}
	if !isNoteValid(chunks.notes) {
		return httpx.NewJSON(400, jsonError(clientError("Invalid notes!")))
	}
	expiryTime := chunks.expiryTime
	if expiryTime != nil && *expiryTime <= 0 {
		expiryTime = nil
	}
	notes := chunks.notes
	if notes != nil && *notes == "" {
		notes = nil
	}
	if chunks.resetHits && s.Hits != nil {
		s.Hits.Reset(chunks.shortlink)
	}
	updated := s.DB.EditLink(chunks.shortlink, chunks.longlink, chunks.resetHits, expiryTime, notes)
	if !updated {
		return httpx.NewJSON(400, jsonError(clientError("The shortlink was not found, and could not be edited.")))
	}
	return httpx.NewJSON(201, `{"success":true,"error":false,"reason":"Edit was successful."}`)
}
