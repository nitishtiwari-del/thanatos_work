// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"strconv"

	"chhoto-url/internal/auth"
	"chhoto-url/internal/config"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/jsonx"
)

// getall answers GET /api/all: every active link, in the page the query asks
// for and filtered the way the request wants. The query is read before the
// authentication is weighed, because a broken query fails the extractor the
// authentication never does.
func (s *Server) getall(req *httpx.Request) *httpx.Response {
	params, err := parseGetReqParams(req.Query)
	if err != nil {
		return httpx.NewPlain(400, "Query deserialize error: "+err.Error())
	}
	result, apiResult := s.checkAuth(req)
	switch result {
	case auth.None:
		return httpx.NewText(401, "Unauthorized")
	case auth.InvalidAPIKey:
		return httpx.NewText(401, apiResult.Reason)
	}
	body, chhotoErr := s.getallHelper(params)
	switch {
	case chhotoErr == nil:
		return httpx.NewJSON(200, body)
	case chhotoErr.Client:
		return httpx.NewText(400, chhotoErr.Reason)
	default:
		return httpx.NewText(500, "Something went wrong while loading the links.")
	}
}

// getallHelper validates the parameters and reads the links, mirroring
// getall_helper of the original.
func (s *Server) getallHelper(params *getReqParams) (string, *chhotoError) {
	if params.pageAfter != nil && *params.pageAfter == "" {
		return "", clientError("Invalid page_after was supplied!")
	}
	if params.pageNo != nil && *params.pageNo <= 0 {
		return "", clientError("Invalid page_no was supplied!")
	}
	pageSize := params.pageSize
	if pageSize != nil && *pageSize <= 0 {
		pageSize = nil
	}
	filter := params.filter
	if filter != nil {
		normalized, ok := normalizeFilter(*filter)
		if !ok {
			return "", clientError("Invalid filter was supplied!")
		}
		filter = &normalized
	}
	dbRows := s.DB.GetAll(params.pageAfter, params.pageNo, pageSize, filter)
	rows := make([]dbRow, 0, len(dbRows))
	for _, r := range dbRows {
		rows = append(rows, fromDBRow(r))
	}
	return renderRows(rows), nil
}

// renderRows serialises the links the way serde renders the vector of rows.
func renderRows(rows []dbRow) string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.marshal())
	}
	return "[" + join(out, ",") + "]"
}

// join concatenates the parts, avoiding the strings import here.
func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for _, p := range parts[1:] {
		out += sep + p
	}
	return out
}

// siteurl answers GET /api/siteurl, a deprecated route kept for compatibility.
func (s *Server) siteurl(req *httpx.Request) *httpx.Response {
	if s.Conf.SiteURL != nil {
		return httpx.NewText(200, *s.Conf.SiteURL)
	}
	return httpx.NewText(200, "unset")
}

// version answers GET /api/version, also deprecated.
func (s *Server) version(req *httpx.Request) *httpx.Response {
	return httpx.NewText(200, "Chhoto URL v"+config.VersionString())
}

// whoami answers GET /api/whoami with the role the request acts as.
func (s *Server) whoami(req *httpx.Request) *httpx.Response {
	result, _ := s.checkAuth(req)
	actingUser := "nobody"
	switch result {
	case auth.ValidAPIKey, auth.ValidSession:
		actingUser = "admin"
	default:
		if s.Conf.PublicMode {
			actingUser = "public"
		}
	}
	return httpx.NewText(200, actingUser)
}

// getconfig answers GET /api/getconfig with the running configuration.
func (s *Server) getconfig(req *httpx.Request) *httpx.Response {
	result, apiResult := s.checkAuth(req)
	ok := func() *httpx.Response {
		return httpx.NewJSON(200, s.renderBackendConfig())
	}
	switch result {
	case auth.ValidAPIKey, auth.ValidSession:
		return ok()
	default:
		if s.Conf.PublicMode {
			return ok()
		}
		return httpx.NewJSON(401, apiResult.Marshal())
	}
}

// renderBackendConfig builds the JSON the original's BackendConfig produces,
// field by field in the order serde writes them.
func (s *Server) renderBackendConfig() string {
	publicModeExpiry := int64(0)
	if s.Conf.PublicModeExpiry != nil {
		publicModeExpiry = *s.Conf.PublicModeExpiry
	}
	var sb builder
	sb.raw(`{"version":`)
	sb.raw(jsonx.Quote(config.VersionString()))
	sb.raw(`,"site_url":`)
	if s.Conf.SiteURL != nil {
		sb.raw(jsonx.Quote(*s.Conf.SiteURL))
	} else {
		sb.raw("null")
	}
	sb.raw(`,"allow_capital_letters":`)
	sb.raw(strconv.FormatBool(s.Conf.AllowCapitalLetters))
	sb.raw(`,"public_mode":`)
	sb.raw(strconv.FormatBool(s.Conf.PublicMode))
	sb.raw(`,"public_mode_expiry_delay":`)
	sb.raw(strconv.FormatInt(publicModeExpiry, 10))
	sb.raw(`,"allowed_protocols":[`)
	for i, p := range s.Conf.AllowedProtocols {
		if i > 0 {
			sb.raw(",")
		}
		sb.raw(jsonx.Quote(p))
	}
	sb.raw(`],"slug_style":`)
	sb.raw(jsonx.Quote(s.Conf.SlugStyle.String()))
	sb.raw(`,"slug_length":`)
	sb.raw(strconv.Itoa(s.Conf.SlugLength))
	sb.raw(`,"try_longer_slug":`)
	sb.raw(strconv.FormatBool(s.Conf.TryLongerSlug))
	sb.raw(`,"frontend_page_size":`)
	sb.raw(strconv.FormatUint(uint64(s.Conf.FrontendPageSize), 10))
	sb.raw("}")
	return sb.String()
}

// builder accumulates a JSON document.
type builder struct{ data []byte }

func (b *builder) raw(s string) { b.data = append(b.data, s...) }

// String returns the accumulated document.
func (b *builder) String() string { return string(b.data) }

// linkHandler answers GET /{shortlink}: it resolves the link and answers with
// a redirect, or with the 404 page.
func (s *Server) linkHandler(req *httpx.Request) *httpx.Response {
	longlink, ok := s.DB.FindLink(req.Param)
	if !ok {
		return s.error404(req)
	}
	if s.Hits != nil {
		s.Hits.Add(req.Param)
	}
	// The redirect the original answers with is permanent by default and
	// temporary when configured so, which actix spells 308 and 307.
	status := 308
	if s.Conf.UseTempRedirect {
		status = 307
	}
	resp := httpx.NewResponse(status, nil)
	resp.SetHeader("location", longlink)
	return resp
}
