// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"chhoto-url/internal/auth"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/session"
)

// logout answers DELETE /api/logout by dropping the session.
func (s *Server) logout(req *httpx.Request) *httpx.Response {
	if req.Session == nil {
		return httpx.NewText(401, "You don't seem to be logged in.")
	}
	if !req.Session.Remove(session.TokenKey) {
		return httpx.NewText(401, "You don't seem to be logged in.")
	}
	return httpx.NewText(200, "Logged out!")
}

// deleteLink answers DELETE /api/del/{shortlink}.
func (s *Server) deleteLink(req *httpx.Request) *httpx.Response {
	result, apiResult := s.checkAuth(req)
	switch result {
	case auth.ValidAPIKey:
		if err := s.deleteLinkHelper(req.Param); err != nil {
			if err.Client {
				return httpx.NewJSON(404, jsonError(err))
			}
			return httpx.NewJSON(500, jsonError(err))
		}
		return httpx.NewJSON(200, `{"success":true,"error":false,"reason":"Deleted `+req.Param+`"}`)
	case auth.InvalidAPIKey:
		return httpx.NewJSON(401, apiResult.Marshal())
	case auth.ValidSession:
		if err := s.deleteLinkHelper(req.Param); err == nil {
			return httpx.NewText(200, "Deleted "+req.Param)
		}
		return httpx.NewText(404, "Not found!")
	default:
		return httpx.NewNoContentType(401, "Not logged in!")
	}
}

// deleteLinkHelper validates the shortlink and deletes it, mirroring
// delete_link_helper of the original.
func (s *Server) deleteLinkHelper(shortlink string) *chhotoError {
	if !isShortlinkValid(shortlink, s.Conf.AllowCapitalLetters) {
		return clientError("The shortlink is invalid.")
	}
	if !s.DB.DeleteLink(shortlink) {
		return clientError("The shortlink was not found, and could not be deleted.")
	}
	return nil
}
