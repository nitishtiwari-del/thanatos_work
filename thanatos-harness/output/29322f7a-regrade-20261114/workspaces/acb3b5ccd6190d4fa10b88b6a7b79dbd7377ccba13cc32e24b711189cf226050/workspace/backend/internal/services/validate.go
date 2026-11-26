// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"strconv"
	"strings"

	"chhoto-url/internal/config"
	"chhoto-url/internal/files"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/urlx"
)

// isShortlinkValid mirrors the original's check: only ASCII digits, lower case
// letters, the underscore and the hyphen are allowed, plus capitals when the
// configuration permits them. An empty link is valid, which is how a request
// without a shortlink reaches the random slug path.
func isShortlinkValid(link string, allowCapitalLetters bool) bool {
	for _, r := range link {
		if isASCIIAlnum(r) {
			continue
		}
		if r == '_' || r == '-' {
			continue
		}
		if allowCapitalLetters && isASCIICapital(r) {
			continue
		}
		return false
	}
	return true
}

// isASCIIAlnum reports whether the rune is an ASCII digit or lower case letter.
func isASCIIAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
}

// isASCIICapital reports whether the rune is an ASCII upper case letter.
func isASCIICapital(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

// isLonglinkValid checks the link against the allowed protocols, parsing it
// exactly the way the url crate does.
func isLonglinkValid(link string, allowedProtocols []string) bool {
	scheme, ok := urlx.Parse(link)
	if !ok {
		return false
	}
	for _, p := range allowedProtocols {
		if p == scheme {
			return true
		}
	}
	return false
}

// isNoteValid reports whether the notes hold printable ASCII only; a missing
// note is valid.
func isNoteValid(note *string) bool {
	if note == nil {
		return true
	}
	for _, r := range *note {
		if !isASCIIGraphic(r) && r != ' ' {
			return false
		}
	}
	return true
}

// isASCIIGraphic reports whether the rune is a printable ASCII character.
func isASCIIGraphic(r rune) bool {
	return r > ' ' && r <= '~'
}

// normalizeFilter folds the filter the way the original does: alphanumeric
// characters are kept, ASCII punctuation and spaces become single spaces, and
// anything else rejects the filter. A filter shorter than three characters is
// rejected as well.
func normalizeFilter(link string) (string, bool) {
	if len(link) < 3 {
		return "", false
	}
	var out strings.Builder
	out.Grow(len(link))
	lastWasSep := true
	for _, r := range link {
		switch {
		case isASCIIAlnum(r) || isASCIICapital(r):
			out.WriteRune(r)
			lastWasSep = false
		case isASCIIPunct(r) || r == ' ':
			if !lastWasSep {
				out.WriteByte(' ')
				lastWasSep = true
			}
		default:
			return "", false
		}
	}
	s := strings.TrimRight(out.String(), " ")
	if len(s) <= 2 {
		return "", false
	}
	return s, true
}

// isASCIIPunct reports whether the rune is an ASCII punctuation character,
// using the same ranges Rust's is_ascii_punctuation does.
func isASCIIPunct(r rune) bool {
	return r >= '!' && r <= '/' || r >= ':' && r <= '@' || r >= '[' && r <= '`' || r >= '{' && r <= '~'
}

// error404 is the default service: the 404 page of the frontend, served as a
// file with the status the caller sees.
func (s *Server) error404(req *httpx.Request) *httpx.Response {
	return files.ServeNamedFile(req, "./frontend/static/404.html", 404)
}

// siteURLText builds the short URL of a new link the way the original does:
// the configured site URL if there is one, otherwise a localhost URL with the
// port the server listens on.
func siteURLText(conf *config.Config, shortlink string) string {
	if conf.SiteURL != nil {
		return *conf.SiteURL + "/" + shortlink
	}
	protocol := "http"
	if conf.Port == 443 {
		protocol = "https"
	}
	portText := ""
	if conf.Port != 80 && conf.Port != 443 {
		portText = ":" + strconv.Itoa(int(conf.Port))
	}
	return protocol + "://localhost" + portText + "/" + shortlink
}
