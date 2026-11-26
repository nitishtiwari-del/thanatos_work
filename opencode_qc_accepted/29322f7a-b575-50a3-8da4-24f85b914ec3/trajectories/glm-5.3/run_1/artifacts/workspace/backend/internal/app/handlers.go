// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"errors"
	"strings"
	"unicode/utf8"

	"chhoto-url/internal/config"
	"chhoto-url/internal/database"
	"chhoto-url/internal/httpx"
)

// getall handles GET /api/all.
func (a *App) getAll(r *request) *response {
	// The query string is deserialized before the authentication check,
	// because the extractor runs first.
	pageAfter, pageNo, pageSize, filter, err := parseQuery(r.http.RawQuery)
	if err != nil {
		return &response{http: httpx.Bytes(400, "text/plain; charset=utf-8", []byte("Query deserialize error: "+err.Error()))}
	}

	switch r.auth.kind {
	case authNone:
		return plainText(401, "Unauthorized")
	case authInvalidAPIKey:
		return plainText(401, r.auth.result.reason)
	}

	if pageAfter != nil && *pageAfter == "" {
		return plainText(400, "Invalid page_after was supplied!")
	}
	if pageNo != nil && *pageNo <= 0 {
		return plainText(400, "Invalid page_no was supplied!")
	}
	// A page size of zero or less falls back to the default size, like the
	// reference filters it out.
	if pageSize != nil && *pageSize <= 0 {
		pageSize = nil
	}
	var normalizedFilter *string
	if filter != nil {
		normalized, ok := normalizeFilter(*filter)
		if !ok {
			return plainText(400, "Invalid filter was supplied!")
		}
		normalizedFilter = &normalized
	}

	rows := database.GetAll(a.reader, pageAfter, pageNo, pageSize, normalizedFilter)
	items := make([]jsonOut, 0, len(rows))
	for _, row := range rows {
		items = append(items, linkObjectOut(row))
	}
	return jsonResponse(200, outArray{items: items})
}

// siteURL handles GET /api/siteurl.
func (a *App) siteURL(r *request) *response {
	if a.conf.HasSiteURL {
		return plainText(200, a.conf.SiteURL)
	}
	return plainText(200, "unset")
}

// whoami handles GET /api/whoami.
func (a *App) whoami(r *request) *response {
	switch r.auth.kind {
	case authValidAPIKey, authValidSession:
		return plainText(200, "admin")
	default:
		if a.conf.PublicMode {
			return plainText(200, "public")
		}
		return plainText(200, "nobody")
	}
}

// getConfig handles GET /api/getconfig.
func (a *App) getConfig(r *request) *response {
	okResponse := func() *response {
		var siteURL jsonOut = jsonNullValue
		if a.conf.HasSiteURL {
			siteURL = jsonStr(a.conf.SiteURL)
		}
		protocols := make([]jsonOut, 0, len(a.conf.AllowedProtocols))
		for _, p := range a.conf.AllowedProtocols {
			protocols = append(protocols, jsonStr(p))
		}
		return jsonResponse(200, objectOut(
			"version", jsonStr(config.Version),
			"site_url", siteURL,
			"allow_capital_letters", jsonBoolv(a.conf.AllowCapitalLetters),
			"public_mode", jsonBoolv(a.conf.PublicMode),
			"public_mode_expiry_delay", jsonInt(a.conf.PublicModeExpiryDelay),
			"allowed_protocols", outArray{items: protocols},
			"slug_style", jsonStr(a.conf.SlugStyle.String()),
			"slug_length", jsonInt(int64(a.conf.SlugLength)),
			"try_longer_slug", jsonBoolv(a.conf.TryLongerSlug),
			"frontend_page_size", jsonInt(int64(a.conf.FrontendPageSize)),
		))
	}
	switch r.auth.kind {
	case authValidSession, authValidAPIKey:
		return okResponse()
	default:
		if a.conf.PublicMode {
			return okResponse()
		}
		return jsonResponse(401, jsonResult(r.auth.result.success, r.auth.result.err, r.auth.result.reason))
	}
}

// linkHandler handles GET /{shortlink}.
func (a *App) linkHandler(r *request, shortlink string) *response {
	// The path parameter is fully percent-decoded; invalid UTF-8 becomes
	// U+FFFD like Rust's lossy conversion.
	shortlink = decodeLossy(shortlink)
	if longlink, ok := database.FindAndAddHit(a.reader, shortlink, a.hits); ok {
		status := 308
		if a.conf.UseTempRedirect {
			status = 307
		}
		resp := &response{http: httpx.NewResponse(status)}
		resp.http.Header.Add("location", longlink)
		resp.http.Body = httpx.EmptyBody()
		return resp
	}
	return a.error404(r)
}

// expand handles POST /api/expand.
func (a *App) expand(r *request) *response {
	switch r.auth.kind {
	case authValidAPIKey:
		body, errResp := readBody(r)
		if errResp != nil {
			return errResp
		}
		row, err := database.FindURL(a.reader, body)
		if err != nil {
			if _, ok := err.(*database.ClientError); ok {
				return jsonResponse(400, jsonResult(false, true, err.Error()))
			}
			return jsonResponse(400, jsonResult(false, true, "Something went wrong when adding the link."))
		}
		return jsonResponse(200, objectOut(
			"success", jsonBoolv(true),
			"error", jsonBoolv(false),
			"longurl", jsonStr(row.Longlink),
			"hits", jsonInt(row.Hits),
			"expiry_time", jsonInt(row.ExpiryTime),
			"notes", jsonStr(row.Notes),
		))
	case authValidSession:
		return jsonResponse(401, jsonResult(false, true, "This route needs API auth."))
	default:
		return jsonResponse(401, jsonResult(r.auth.result.success, r.auth.result.err, r.auth.result.reason))
	}
}

// login handles POST /api/login.
func (a *App) login(r *request) *response {
	if r.auth.kind == authValidSession {
		return &response{http: httpx.PlainText(200, "Already authorized.")}
	}

	body, errResp := readBody(r)
	if errResp != nil {
		return errResp
	}

	// The password check, when one is configured.
	var authorized *bool
	if a.conf.HasPassword {
		valid := false
		switch a.conf.HashAlgorithm {
		case config.Argon2:
			valid = verifyArgon2(a.conf.Password, body)
		default:
			valid = a.conf.Password == body
		}
		authorized = &valid
	}

	if a.conf.HasAPIKey {
		if authorized != nil && !*authorized {
			return jsonResponse(401, jsonResult(false, true, "Wrong password!"))
		}
		r.session.insert("chhoto-url-auth", genTokenText())
		return jsonResponse(200, jsonResult(true, false, "Correct password!"))
	}
	if authorized != nil && !*authorized {
		return plainText(401, "Wrong password!")
	}
	r.session.insert("chhoto-url-auth", genTokenText())
	return plainText(200, "Correct password!")
}

// logout handles DELETE /api/logout.
func (a *App) logout(r *request) *response {
	if r.session.remove("chhoto-url-auth") {
		return plainText(200, "Logged out!")
	}
	return plainText(401, "You don't seem to be logged in.")
}

// deleteLink handles DELETE /api/del/{shortlink}.
func (a *App) deleteLink(r *request) *response {
	shortlink := decodeLossy(strings.TrimPrefix(r.http.Path, "/api/del/"))
	switch r.auth.kind {
	case authValidAPIKey:
		if !isShortlinkValid(shortlink, a.conf.AllowCapitalLetters) {
			return jsonResponse(404, jsonResult(false, true, "The shortlink is invalid."))
		}
		if err := database.DeleteLink(a.db, shortlink); err != nil {
			if _, ok := err.(*database.ClientError); ok {
				return jsonResponse(404, jsonResult(false, true, err.Error()))
			}
			return jsonResponse(500, jsonResult(false, true, "Something went wrong when deleting the link."))
		}
		return jsonResponse(200, jsonResult(true, false, "Deleted "+shortlink))
	case authValidSession:
		if !isShortlinkValid(shortlink, a.conf.AllowCapitalLetters) {
			return plainText(404, "Not found!")
		}
		if err := database.DeleteLink(a.db, shortlink); err != nil {
			return plainText(404, "Not found!")
		}
		return plainText(200, "Deleted "+shortlink)
	case authInvalidAPIKey:
		return jsonResponse(401, jsonResult(r.auth.result.success, r.auth.result.err, r.auth.result.reason))
	default:
		return &response{http: httpx.PlainText(401, "Not logged in!")}
	}
}

// editLink handles PUT /api/edit.
func (a *App) editLink(r *request) *response {
	switch r.auth.kind {
	case authValidAPIKey, authValidSession:
	default:
		return jsonResponse(401, jsonResult(r.auth.result.success, r.auth.result.err, r.auth.result.reason))
	}

	body, errResp := readBody(r)
	if errResp != nil {
		return errResp
	}

	shortlink, longlink, resetHits, expiryTime, notes, ok := parseEditRequest(body)
	if !ok {
		return jsonResponse(400, jsonResult(false, true, "Malformed request!"))
	}
	if !isShortlinkValid(shortlink, a.conf.AllowCapitalLetters) {
		return jsonResponse(400, jsonResult(false, true, "Invalid shortlink!"))
	}
	if !isLonglinkValid(longlink, a.conf.AllowedProtocols) {
		return jsonResponse(400, jsonResult(false, true, "Invalid longlink!"))
	}
	if !isNoteValid(notes) {
		return jsonResponse(400, jsonResult(false, true, "Invalid notes!"))
	}

	rows, err := database.EditLink(a.db, shortlink, longlink, resetHits, expiryTime, notes, a.hits)
	if err != nil {
		return jsonResponse(500, jsonResult(false, true, "Something went wrong when editing the link."))
	}
	if rows == 0 {
		return jsonResponse(400, jsonResult(false, true, "The shortlink was not found, and could not be edited."))
	}
	return jsonResponse(201, jsonResult(true, false, "Edit was successful."))
}

// parseEditRequest decodes the edit request body, reporting whether every
// required field had the right type.
func parseEditRequest(body string) (shortlink, longlink string, resetHits bool, expiryTime *int64, notes *string, ok bool) {
	tok, err := parseJSONBody(body)
	if err != nil || tok.kind != jsonObject {
		return "", "", false, nil, nil, false
	}
	shortTok, ok1 := tok.field("shortlink")
	longTok, ok2 := tok.field("longlink")
	resetTok, ok3 := tok.field("reset_hits")
	if !ok1 || !ok2 || !ok3 {
		return "", "", false, nil, nil, false
	}
	if shortTok.kind != jsonString || longTok.kind != jsonString || resetTok.kind != jsonBool {
		return "", "", false, nil, nil, false
	}
	if expTok, has := tok.field("expiry_time"); has {
		if expTok.kind != jsonNumber || expTok.isFloat {
			return "", "", false, nil, nil, false
		}
		v := expTok.num
		expiryTime = &v
	}
	if notesTok, has := tok.field("notes"); has {
		if notesTok.kind != jsonString {
			return "", "", false, nil, nil, false
		}
		v := notesTok.str
		notes = &v
	}
	return shortTok.str, longTok.str, resetTok.b, expiryTime, notes, true
}

// addLinks handles POST /api/new.
func (a *App) addLinks(r *request) *response {
	body, errResp := readBody(r)
	if errResp != nil {
		return errResp
	}

	switch r.auth.kind {
	case authValidAPIKey:
		replies, single, err := a.addLinksHelper(body, false)
		if err != nil {
			return jsonResponse(err.status, jsonResult(false, true, err.reason))
		}
		if single {
			return jsonResponse(replyStatus(replies[0]), addLinkReply(replies[0], a.conf))
		}
		items := make([]jsonOut, 0, len(replies))
		for _, reply := range replies {
			items = append(items, addLinkReply(reply, a.conf))
		}
		return jsonResponse(200, outArray{items: items})
	case authValidSession:
		return a.cookieResponse(body, false)
	case authInvalidAPIKey:
		return jsonResponse(401, jsonResult(r.auth.result.success, r.auth.result.err, r.auth.result.reason))
	default:
		if a.conf.PublicMode {
			return a.cookieResponse(body, true)
		}
		return plainText(401, "Not logged in!")
	}
}

// addLinkError is a failure of the whole /api/new request.
type addLinkError struct {
	status int
	reason string
}

func (e *addLinkError) Error() string { return e.reason }

// cookieResponse builds the reply used for session and public mode.
func (a *App) cookieResponse(body string, usingPublicMode bool) *response {
	replies, _, err := a.addLinksHelper(body, usingPublicMode)
	if err != nil {
		return plainText(err.status, err.reason)
	}
	first := replies[0]
	if first.reason != "" {
		return plainText(409, first.reason)
	}
	return plainText(201, first.shortlink)
}

// replyStatus maps a single insertion result to the status the reference
// reports for it.
func replyStatus(reply addLinkReplyValue) int {
	if reply.reason == "" {
		return 200
	}
	if reply.server {
		return 500
	}
	return 400
}

// addLinkReply renders one result the way the API key path does.
func addLinkReply(reply addLinkReplyValue, conf *config.Config) jsonOut {
	if reply.reason == "" {
		return objectOut(
			"success", jsonBoolv(true),
			"error", jsonBoolv(false),
			"shorturl", jsonStr(formatShortURL(reply.shortlink, reply.expiryTime, conf)),
			"expiry_time", jsonInt(reply.expiryTime),
		)
	}
	return jsonResult(false, true, reply.reason)
}

// formatShortURL builds the URL returned for a new link.
func formatShortURL(shortlink string, expiryTime int64, conf *config.Config) string {
	if conf.HasSiteURL {
		return conf.SiteURL + "/" + shortlink
	}
	protocol := "http"
	if conf.Port == 443 {
		protocol = "https"
	}
	portText := ""
	if conf.Port != 80 && conf.Port != 443 {
		portText = ":" + itoa(int64(conf.Port))
	}
	return protocol + "://localhost" + portText + "/" + shortlink
}

// addLinkReplyValue is one insertion result.
type addLinkReplyValue struct {
	shortlink  string
	expiryTime int64
	reason     string
	server     bool
}

// indexed pairs a link with its position in the request.
type indexed struct {
	index int
	req   newURLRequest
}

// addLinksHelper mirrors add_links_helper: it validates the request,
// inserts the links and returns one result per input, in order.
func (a *App) addLinksHelper(body string, usingPublicMode bool) ([]addLinkReplyValue, bool, *addLinkError) {
	tok, err := parseJSONBody(body)
	if err != nil {
		return nil, false, &addLinkError{status: 400, reason: "Invalid request!"}
	}
	single := tok.kind == jsonObject
	var requests []newURLRequest
	if single {
		requests = []newURLRequest{{}}
		if !parseNewRequest(tok, &requests[0]) {
			return nil, false, &addLinkError{status: 400, reason: "Invalid request!"}
		}
	} else if tok.kind == jsonArray {
		if len(tok.arr) == 0 {
			return nil, false, &addLinkError{status: 400, reason: "An empty array of links was provided!"}
		}
		requests = make([]newURLRequest, len(tok.arr))
		for i := range tok.arr {
			if !parseNewRequest(&tok.arr[i], &requests[i]) {
				return nil, false, &addLinkError{status: 400, reason: "Invalid request!"}
			}
		}
	} else {
		return nil, false, &addLinkError{status: 400, reason: "Invalid request!"}
	}

	output := make([]addLinkReplyValue, len(requests))
	for i := range output {
		output[i] = addLinkReplyValue{reason: serverErrorText, server: true}
	}

	var withShortlinks, withoutShortlinks []indexed
	for i, req := range requests {
		req = cleanNewRequest(req, usingPublicMode, a.conf)
		requests[i] = req
		switch {
		case !isShortlinkValid(req.shortlink, a.conf.AllowCapitalLetters):
			output[i] = addLinkReplyValue{reason: "Invalid shortlink!"}
		case !isLonglinkValid(req.longlink, a.conf.AllowedProtocols):
			output[i] = addLinkReplyValue{reason: "Invalid longlink!"}
		case !isNoteValid(req.notes):
			output[i] = addLinkReplyValue{reason: "Invalid notes!"}
		case req.shortlink == "":
			withoutShortlinks = append(withoutShortlinks, indexed{i, req})
		default:
			withShortlinks = append(withShortlinks, indexed{i, req})
		}
	}

	toIndexed := func(items []indexed, retry bool) []database.IndexedRequest {
		out := make([]database.IndexedRequest, 0, len(items))
		for _, item := range items {
			shortlink := item.req.shortlink
			if shortlink == "" {
				shortlink = genLink(a.conf.SlugStyle, a.conf.SlugLength, a.conf.AllowCapitalLetters, retry)
			}
			out = append(out, database.IndexedRequest{Index: item.index, Req: database.NewURLRequest{
				Shortlink:   shortlink,
				Longlink:    item.req.longlink,
				ExpiryDelay: item.req.expiryDelay,
				Notes:       item.req.notes,
			}})
		}
		return out
	}

	results, _ := database.AddLinks(a.db, toIndexed(withShortlinks, false), false)
	applyAddResults(output, results)

	// Links without a shortlink get a generated one, with a longer retry
	// when the generated one collided.
	first, rejected := database.AddLinks(a.db, toIndexed(withoutShortlinks, false), true)
	for _, item := range first {
		if item.Res.IsServer {
			continue
		}
		if item.Res.Reason == "" {
			output[item.Index] = addLinkReplyValue{shortlink: item.Res.Shortlink, expiryTime: item.Res.ExpiryTime}
		}
	}
	if len(rejected) > 0 {
		retried, _ := database.AddLinks(a.db, toIndexed(rejectedItems(rejected), true), false)
		applyAddResults(output, retried)
	}

	return output, single, nil
}

// rejectedItems adapts the database's rejected list for regeneration.
func rejectedItems(rejected []database.IndexedRequest) []indexed {
	out := make([]indexed, 0, len(rejected))
	for _, item := range rejected {
		out = append(out, indexed{index: item.Index, req: newURLRequest{
			shortlink:   "",
			longlink:    item.Req.Longlink,
			expiryDelay: item.Req.ExpiryDelay,
			notes:       item.Req.Notes,
		}})
	}
	return out
}

// applyAddResults copies the database results into the output array.
func applyAddResults(output []addLinkReplyValue, results []database.IndexedResult) {
	for _, item := range results {
		if item.Res.IsServer {
			output[item.Index] = addLinkReplyValue{reason: serverErrorText, server: true}
			continue
		}
		if item.Res.Reason != "" {
			output[item.Index] = addLinkReplyValue{reason: item.Res.Reason}
			continue
		}
		output[item.Index] = addLinkReplyValue{shortlink: item.Res.Shortlink, expiryTime: item.Res.ExpiryTime}
	}
}

// serverErrorText is the reason the reference reports for internal errors.
const serverErrorText = "Something went wrong when adding the link."

// newURLRequest is one link of an /api/new request.
type newURLRequest struct {
	shortlink   string
	longlink    string
	expiryDelay *int64
	notes       *string
}

// parseNewRequest decodes one link object, reporting whether the required
// fields were present with the right types.
func parseNewRequest(tok *jsonToken, out *newURLRequest) bool {
	if tok.kind != jsonObject {
		return false
	}
	longTok, ok := tok.field("longlink")
	if !ok || longTok.kind != jsonString {
		return false
	}
	out.longlink = longTok.str
	if shortTok, has := tok.field("shortlink"); has {
		if shortTok.kind != jsonString {
			return false
		}
		out.shortlink = shortTok.str
	}
	if expTok, has := tok.field("expiry_delay"); has {
		if expTok.kind == jsonNull {
			out.expiryDelay = nil
		} else if expTok.kind != jsonNumber || expTok.isFloat {
			return false
		} else {
			v := expTok.num
			out.expiryDelay = &v
		}
	}
	if notesTok, has := tok.field("notes"); has {
		if notesTok.kind == jsonNull {
			out.notes = nil
		} else if notesTok.kind != jsonString {
			return false
		} else {
			v := notesTok.str
			out.notes = &v
		}
	}
	return true
}

// cleanNewRequest clamps the expiry delay and drops empty notes, mirroring
// the reference's clean_req closure.
func cleanNewRequest(req newURLRequest, usingPublicMode bool, conf *config.Config) newURLRequest {
	if req.expiryDelay != nil {
		delay := *req.expiryDelay
		if delay < 0 {
			delay = 0
		}
		if delay > 157784760 {
			delay = 157784760
		}
		if delay > 0 {
			req.expiryDelay = &delay
		} else {
			req.expiryDelay = nil
		}
	}
	if usingPublicMode && conf.HasPublicModeDelay {
		delay := conf.PublicModeExpiryDelay
		if req.expiryDelay != nil && *req.expiryDelay < delay {
			delay = *req.expiryDelay
		}
		req.expiryDelay = &delay
	}
	if req.notes != nil && *req.notes == "" {
		req.notes = nil
	}
	return req
}

// decodeLossy fully percent-decodes a path parameter, replacing invalid
// UTF-8 with U+FFFD like Rust's String::from_utf8_lossy.
func decodeLossy(s string) string {
	decoded := percentDecode(s)
	if utf8.ValidString(decoded) {
		return decoded
	}
	return strings.ToValidUTF8(decoded, "\uFFFD")
}

// jsonResponse builds a JSON response, like the reference's .json().
func jsonResponse(status int, v jsonOut) *response {
	return &response{http: httpx.Bytes(status, "application/json", serializeJSON(v))}
}

// readBody reads the request payload the way the reference's string
// extractor does: the Content-Type header decides the encoding, the
// payload is framed and size limited, and the result is decoded.
func readBody(r *request) (string, *response) {
	decode, errResp := requestDecoder(r.http)
	if errResp != nil {
		return "", errResp
	}
	data, err := r.http.Body.ReadAll()
	if err != nil {
		return "", bodyErrorResponse(err)
	}
	body, ok := decode(data)
	if !ok {
		return "", bodyErrorResponse(nil)
	}
	return body, nil
}

// bodyErrorResponse answers a payload the handler could not read, with the
// status and message the reference reports for that failure.
func bodyErrorResponse(err error) *response {
	switch {
	case errors.Is(err, httpx.ErrPayloadTooLarge):
		return &response{http: httpx.Bytes(413, "text/plain; charset=utf-8", []byte(httpx.PayloadLimitError))}
	case errors.Is(err, httpx.ErrPayloadIncomplete):
		return &response{http: httpx.Bytes(400, "text/plain; charset=utf-8", []byte(httpx.PayloadIncompleteError))}
	default:
		return &response{http: httpx.Bytes(400, "text/plain; charset=utf-8", []byte(httpx.EncodingError))}
	}
}
