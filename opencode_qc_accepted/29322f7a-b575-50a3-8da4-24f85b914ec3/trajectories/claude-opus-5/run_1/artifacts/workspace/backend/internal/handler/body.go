// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"

	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// requestBody reads the request body as text, reporting the same errors the
// original server's body extractor does.
func requestBody(req *httpd.Request) (string, *httpd.Response) {
	charset := ""
	if ct, ok := req.Header.Get("Content-Type"); ok {
		params, valid := parseMediaType(ct)
		if !valid {
			return "", httpd.Text(400, "text/plain; charset=utf-8", "could not parse content type")
		}
		charset = params
	}
	decoder := func(body []byte) (string, bool) {
		if !utf8.Valid(body) {
			return "", false
		}
		return string(body), true
	}
	if charset != "" && !strings.EqualFold(charset, "utf-8") {
		enc, err := htmlindex.Get(charset)
		if err != nil {
			return "", httpd.Text(400, "text/plain; charset=utf-8", "unknown content encoding")
		}
		name, err := htmlindex.Name(enc)
		if err == nil && name == "utf-8" {
			// a label for UTF-8 under another name
		} else {
			decoder = func(body []byte) (string, bool) {
				decoded, err := enc.NewDecoder().Bytes(body)
				if err != nil || strings.ContainsRune(string(decoded), utf8.RuneError) {
					return "", false
				}
				return string(decoded), true
			}
		}
	}

	body, err := req.Body()
	if err != nil {
		return "", httpd.PayloadResponse(err)
	}
	text, ok := decoder(body)
	if !ok {
		return "", httpd.Text(400, "text/plain; charset=utf-8", "Can not decode body")
	}
	return text, nil
}

// parseMediaType validates a content type and returns its charset parameter.
func parseMediaType(value string) (charset string, valid bool) {
	mediaType, rest, _ := strings.Cut(value, ";")
	typ, sub, ok := strings.Cut(strings.TrimSpace(mediaType), "/")
	if !ok || !isMimeToken(typ) || !isMimeToken(sub) {
		return "", false
	}
	for rest != "" {
		var param string
		param, rest, _ = strings.Cut(rest, ";")
		param = strings.TrimSpace(param)
		if param == "" {
			continue
		}
		name, val, ok := strings.Cut(param, "=")
		if !ok {
			return "", false
		}
		name = strings.TrimSpace(name)
		val = strings.TrimSpace(val)
		if len(val) >= 2 && strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
			val = val[1 : len(val)-1]
		}
		if !isMimeToken(name) {
			return "", false
		}
		if strings.EqualFold(name, "charset") {
			charset = val
		}
	}
	return charset, true
}

// isMimeToken reports whether s is a valid media type token.
func isMimeToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			continue
		}
		switch c {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			continue
		}
		return false
	}
	return true
}
