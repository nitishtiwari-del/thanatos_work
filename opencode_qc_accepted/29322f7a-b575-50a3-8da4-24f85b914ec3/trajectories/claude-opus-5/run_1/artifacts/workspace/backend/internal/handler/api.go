// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"fmt"
	"log"

	"github.com/SinTan1729/chhoto-url/backend/internal/auth"
	"github.com/SinTan1729/chhoto-url/backend/internal/config"
	"github.com/SinTan1729/chhoto-url/backend/internal/database"
	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// serverErrorAdd is reported when adding a link fails inside the server.
const serverErrorAdd = "Something went wrong when adding the link."

// authJSON renders an authentication result as its JSON body.
func authJSON(result auth.Result) []byte {
	return mustEncodeJSON(jsonResponse{
		Success: result.Success,
		Error:   result.Error,
		Reason:  result.Reason,
	})
}

// errorJSON renders a failed API call.
func errorJSON(reason string) []byte {
	return mustEncodeJSON(jsonResponse{Success: false, Error: true, Reason: reason})
}

// version reports the running version. Deprecated in favour of /api/getconfig.
func (a *App) version(_ *ctx) *httpd.Response {
	return httpd.Text(200, "text/plain", "Chhoto URL v"+config.Version)
}

// siteURL reports the configured site URL. Deprecated in favour of
// /api/getconfig.
func (a *App) siteURL(_ *ctx) *httpd.Response {
	if a.cfg.HasSiteURL {
		return httpd.Text(200, "text/plain", a.cfg.SiteURL)
	}
	return httpd.Text(200, "text/plain", "unset")
}

// whoami reports the role of the requesting user.
func (a *App) whoami(c *ctx) *httpd.Response {
	actingUser := "nobody"
	switch c.auth.Kind {
	case auth.ValidAPIKey, auth.ValidSession:
		actingUser = "admin"
	default:
		if a.cfg.PublicMode {
			actingUser = "public"
		}
	}
	return httpd.Text(200, "text/plain", actingUser)
}

// getConfig reports the parts of the configuration the frontend needs.
func (a *App) getConfig(c *ctx) *httpd.Response {
	switch c.auth.Kind {
	case auth.ValidSession, auth.ValidAPIKey:
		return httpd.JSON(200, a.backendConfigJSON())
	default:
		if a.cfg.PublicMode {
			return httpd.JSON(200, a.backendConfigJSON())
		}
		return httpd.JSON(401, authJSON(c.auth))
	}
}

func (a *App) backendConfigJSON() []byte {
	var siteURL *string
	if a.cfg.HasSiteURL {
		url := a.cfg.SiteURL
		siteURL = &url
	}
	return mustEncodeJSON(backendConfig{
		Version:               config.Version,
		SiteURL:               siteURL,
		AllowCapitalLetters:   a.cfg.AllowCapitalLetters,
		PublicMode:            a.cfg.PublicMode,
		PublicModeExpiryDelay: a.cfg.PublicModeExpiryDelay,
		AllowedProtocols:      a.cfg.AllowedProtocols,
		SlugStyle:             a.cfg.SlugStyle.String(),
		SlugLength:            a.cfg.SlugLength,
		TryLongerSlug:         a.cfg.TryLongerSlug,
		FrontendPageSize:      a.cfg.FrontendPageSize,
	})
}

// getAll returns all the active links.
func (a *App) getAll(c *ctx) *httpd.Response {
	// the query extractor runs before the handler, so it is checked first
	params, resp := parseQuery(c.req.RawQuery)
	if resp != nil {
		return resp
	}
	switch c.auth.Kind {
	case auth.None:
		return httpd.Text(401, "text/plain", "Unauthorized")
	case auth.InvalidAPIKey:
		return httpd.Text(401, "text/plain", c.auth.Reason)
	}
	body, err := a.getAllHelper(params)
	if err != nil {
		if err.Server {
			return httpd.Text(500, "text/plain",
				"Something went wrong while loading the links.")
		}
		return httpd.Text(400, "text/plain", err.Reason)
	}
	return httpd.JSON(200, body)
}

// getAllHelper validates the pagination parameters and fetches the links.
func (a *App) getAllHelper(params getReqParams) ([]byte, *database.Error) {
	if params.PageAfter != nil && *params.PageAfter == "" {
		return nil, database.ClientError("Invalid page_after was supplied!")
	}
	if params.PageNo != nil && *params.PageNo <= 0 {
		return nil, database.ClientError("Invalid page_no was supplied!")
	}
	pageSize := params.PageSize
	if pageSize != nil && *pageSize <= 0 {
		pageSize = nil
	}
	var filter *string
	if params.Filter != nil {
		normalized, ok := normalizeFilter(*params.Filter)
		if !ok {
			return nil, database.ClientError("Invalid filter was supplied!")
		}
		filter = &normalized
	}
	links := a.db.GetAll(params.PageAfter, params.PageNo, pageSize, filter)
	body, err := encodeJSON(links)
	if err != nil {
		log.Printf("ERROR Failure during creation of json from db columns: %v", err)
		return nil, database.ServerError()
	}
	return body, nil
}

// expand returns the details of a single shortlink.
func (a *App) expand(c *ctx) *httpd.Response {
	// the body extractor runs before the handler, so it is read either way
	shortlink, resp := requestBody(c.req)
	if resp != nil {
		return resp
	}
	switch c.auth.Kind {
	case auth.ValidAPIKey:
		row, err := a.db.FindURL(shortlink)
		if err != nil {
			if err.Server {
				return httpd.JSON(400, errorJSON(serverErrorAdd))
			}
			return httpd.JSON(400, errorJSON(err.Reason))
		}
		return httpd.JSON(200, mustEncodeJSON(linkInfo{
			Success:    true,
			Error:      false,
			Longurl:    row.Longlink,
			Hits:       row.Hits,
			ExpiryTime: row.ExpiryTime,
			Notes:      row.Notes,
		}))
	case auth.ValidSession:
		return httpd.JSON(401, errorJSON("This route needs API auth."))
	default:
		return httpd.JSON(401, authJSON(c.auth))
	}
}

// login starts a session for a correct password.
func (a *App) login(c *ctx) *httpd.Response {
	// the body extractor runs before the handler, so it is read either way
	password, resp := requestBody(c.req)
	if resp != nil {
		return resp
	}
	if c.auth.Kind == auth.ValidSession {
		return httpd.Text(200, "", "Already authorized.")
	}
	authorized, configured := auth.VerifyPassword(password, a.cfg)
	if a.cfg.HasAPIKey {
		if configured && !authorized {
			log.Printf("WARN  Failed login attempt!")
			return httpd.JSON(401, errorJSON("Wrong password!"))
		}
		// no password set on the server side means everyone may log in
		c.session.Insert(auth.SessionKey, auth.NewToken())
		log.Printf("INFO  Successful login.")
		return httpd.JSON(200, mustEncodeJSON(jsonResponse{
			Success: true, Error: false, Reason: "Correct password!"}))
	}
	// keep this route backwards compatible
	if configured && !authorized {
		log.Printf("WARN  Failed login attempt!")
		return httpd.Text(401, "text/plain", "Wrong password!")
	}
	c.session.Insert(auth.SessionKey, auth.NewToken())
	log.Printf("INFO  Successful login.")
	return httpd.Text(200, "text/plain", "Correct password!")
}

// logout ends a session.
func (a *App) logout(c *ctx) *httpd.Response {
	if c.session.Remove(auth.SessionKey) {
		log.Printf("INFO  Successful logout.")
		return httpd.Text(200, "text/plain", "Logged out!")
	}
	return httpd.Text(401, "text/plain", "You don't seem to be logged in.")
}

// deleteLink removes a shortlink.
func (a *App) deleteLink(c *ctx) *httpd.Response {
	shortlink := c.param
	switch c.auth.Kind {
	case auth.ValidAPIKey:
		err := a.deleteLinkHelper(shortlink)
		switch {
		case err == nil:
			return httpd.JSON(200, mustEncodeJSON(jsonResponse{
				Success: true, Error: false, Reason: "Deleted " + shortlink}))
		case err.Server:
			return httpd.JSON(500, errorJSON("Something went wrong when deleting the link."))
		default:
			return httpd.JSON(404, errorJSON(err.Reason))
		}
	case auth.InvalidAPIKey:
		return httpd.JSON(401, authJSON(c.auth))
	case auth.ValidSession:
		// keeps backwards compatibility with password authentication
		if a.deleteLinkHelper(shortlink) == nil {
			return httpd.Text(200, "text/plain", "Deleted "+shortlink)
		}
		return httpd.Text(404, "text/plain", "Not found!")
	default:
		return httpd.Text(401, "", "Not logged in!")
	}
}

// deleteLinkHelper validates a shortlink before deleting it.
func (a *App) deleteLinkHelper(shortlink string) *database.Error {
	if !isShortlinkValid(shortlink, a.cfg.AllowCapitalLetters) {
		return database.ClientError("The shortlink is invalid.")
	}
	return a.db.DeleteLink(shortlink)
}

// editLink changes an existing shortlink.
func (a *App) editLink(c *ctx) *httpd.Response {
	// the body extractor runs before the handler, so it is read either way
	body, resp := requestBody(c.req)
	if resp != nil {
		return resp
	}
	switch c.auth.Kind {
	case auth.ValidAPIKey, auth.ValidSession:
		err := a.editLinkHelper(body)
		switch {
		case err == nil:
			return httpd.JSON(201, mustEncodeJSON(jsonResponse{
				Success: true, Error: false, Reason: "Edit was successful."}))
		case err.Server:
			return httpd.JSON(500, errorJSON("Something went wrong when editing the link."))
		default:
			return httpd.JSON(400, errorJSON(err.Reason))
		}
	default:
		return httpd.JSON(401, authJSON(c.auth))
	}
}

// editLinkHelper validates an edit request and applies it.
func (a *App) editLinkHelper(body string) *database.Error {
	var req editURLRequest
	if err := decodeJSON([]byte(body), &req, editURLRequestFields); err != nil {
		return database.ClientError("Malformed request!")
	}
	shortlink, okShort := decodeString(req.Shortlink, false)
	longlink, okLong := decodeString(req.Longlink, false)
	resetHits, okReset := decodeBool(req.ResetHits)
	if !okShort || !okLong || !okReset {
		return database.ClientError("Malformed request!")
	}
	switch {
	case !isShortlinkValid(shortlink, a.cfg.AllowCapitalLetters):
		return database.ClientError("Invalid shortlink!")
	case !isLonglinkValid(longlink, a.cfg.AllowedProtocols):
		return database.ClientError("Invalid longlink!")
	case !isNoteValid(req.Notes):
		return database.ClientError("Invalid notes!")
	}
	expiry := req.ExpiryTime
	if expiry != nil && *expiry <= 0 {
		expiry = nil
	}
	notes := req.Notes
	if notes != nil && *notes == "" {
		notes = nil
	}
	changed, err := a.db.EditLink(shortlink, longlink, resetHits, expiry, notes, a.hits)
	switch {
	case err != nil:
		return database.ServerError()
	case changed == 0:
		return database.ClientError("The shortlink was not found, and could not be edited.")
	default:
		return nil
	}
}

// addLinks creates one or more shortlinks.
func (a *App) addLinks(c *ctx) *httpd.Response {
	// the body extractor runs before the handler, so it is read either way
	body, resp := requestBody(c.req)
	if resp != nil {
		return resp
	}
	switch c.auth.Kind {
	case auth.ValidAPIKey:
		results, single, err := a.addLinksHelper(body, false)
		if err != nil {
			status, response := a.addLinkResponse(database.IndexedResult{Err: err})
			return httpd.JSON(status, mustEncodeJSON(response))
		}
		if single {
			status, response := a.addLinkResponse(results[0])
			return httpd.JSON(status, mustEncodeJSON(response))
		}
		responses := make([]any, 0, len(results))
		for _, result := range results {
			_, response := a.addLinkResponse(result)
			responses = append(responses, response)
		}
		return httpd.JSON(200, mustEncodeJSON(responses))
	case auth.InvalidAPIKey:
		return httpd.JSON(401, authJSON(c.auth))
	case auth.ValidSession:
		return a.addLinksCookie(body, false)
	default:
		if a.cfg.PublicMode {
			return a.addLinksCookie(body, true)
		}
		return httpd.Text(401, "text/plain", "Not logged in!")
	}
}

// addLinksCookie answers the session and public mode variants, which reply in
// plain text for backwards compatibility.
func (a *App) addLinksCookie(body string, publicMode bool) *httpd.Response {
	results, _, err := a.addLinksHelper(body, publicMode)
	result := database.IndexedResult{Err: database.ServerError()}
	switch {
	case err != nil:
		result = database.IndexedResult{Err: err}
	case len(results) > 0:
		result = results[0]
	}
	switch {
	case result.Err == nil:
		return httpd.Text(201, "text/plain", result.Link)
	case result.Err.Server:
		return httpd.Text(500, "text/plain", serverErrorAdd)
	default:
		return httpd.Text(409, "text/plain", result.Err.Reason)
	}
}

// addLinkResponse renders one result of an API key request.
func (a *App) addLinkResponse(result database.IndexedResult) (int, any) {
	if result.Err == nil {
		base := config.LocalBaseURL(a.cfg.Port)
		if a.cfg.HasSiteURL {
			base = a.cfg.SiteURL
		}
		return 200, createdURL{
			Success:    true,
			Error:      false,
			Shorturl:   fmt.Sprintf("%s/%s", base, result.Link),
			ExpiryTime: result.Expiry,
		}
	}
	if result.Err.Server {
		return 500, jsonResponse{Success: false, Error: true, Reason: serverErrorAdd}
	}
	return 400, jsonResponse{Success: false, Error: true, Reason: result.Err.Reason}
}
