// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"strings"
)

// isLonglinkValid reports whether the longlink parses as a URL with an
// allowed scheme, mirroring the reference's Url::parse based check.
//
// The reference (the url crate) accepts a URL only when it has a scheme,
// and special schemes (http, https, ws, wss, ftp, file) require a host. The
// scheme is lower-cased before comparison, so mixed case is accepted.
func isLonglinkValid(link string, allowedProtocols []string) bool {
	scheme, rest, ok := splitScheme(link)
	if !ok {
		return false
	}
	switch scheme {
	case "http", "https", "ws", "wss", "ftp":
		// Special schemes require a non-empty, valid host.
		if !strings.HasPrefix(rest, "//") {
			return false
		}
		authority := rest[2:]
		if end := strings.IndexAny(authority, "/?#"); end >= 0 {
			authority = authority[:end]
		}
		if !hasValidHost(authority) {
			return false
		}
	case "file":
		// file: URLs do not need a host.
	default:
		// Non-special scheme: no further validation.
		_ = rest
	}
	for _, allowed := range allowedProtocols {
		if scheme == allowed {
			return true
		}
	}
	return false
}

// splitScheme extracts the lower-cased scheme and the remainder of a URL.
// It returns ok=false when there is no valid scheme.
func splitScheme(link string) (string, string, bool) {
	if link == "" {
		return "", "", false
	}
	for i := 0; i < len(link); i++ {
		c := link[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if i == 0 {
				return "", "", false
			}
		case c == ':':
			if i == 0 {
				return "", "", false
			}
			return strings.ToLower(link[:i]), link[i+1:], true
		default:
			return "", "", false
		}
	}
	return "", "", false
}

// hasValidHost reports whether the authority is a non-empty valid host (a
// registered name, IPv4 or IPv6 address, with an optional port).
func hasValidHost(authority string) bool {
	authority = trimFragmentAndQuery(authority)
	if authority == "" {
		return false
	}
	// userinfo
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = authority[at+1:]
	}
	if authority == "" {
		return false
	}
	host := authority
	if strings.HasPrefix(host, "[") {
		// IPv6 literal: find the closing bracket, then an optional port.
		end := strings.IndexByte(host, ']')
		if end < 0 {
			return false
		}
		if end+1 < len(host) {
			if host[end+1] != ':' {
				return false
			}
			return validPort(host[end+2:])
		}
		return true
	}
	if colon := strings.LastIndexByte(host, ':'); colon >= 0 {
		if !validPort(host[colon+1:]) {
			return false
		}
		host = host[:colon]
	}
	if host == "" {
		return false
	}
	return validHostChars(host)
}

// trimFragmentAndQuery removes ?query and #fragment parts of a string.
func trimFragmentAndQuery(s string) string {
	if idx := strings.IndexAny(s, "?#"); idx >= 0 {
		return s[:idx]
	}
	return s
}

// validPort reports whether p is a valid port (empty or 0..65535).
func validPort(p string) bool {
	if p == "" {
		return true
	}
	if len(p) > 5 {
		return false
	}
	value := 0
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c < '0' || c > '9' {
			return false
		}
		value = value*10 + int(c-'0')
	}
	return value <= 65535
}

// validHostChars reports whether the host contains only allowed characters.
// The reference percent-decodes nothing here and forbids spaces and
// forbidden code points.
func validHostChars(host string) bool {
	for i := 0; i < len(host); i++ {
		c := host[i]
		if c <= ' ' || c >= 0x7f {
			return false
		}
		switch c {
		case 0, '\t', '\n', '\r', '#', '/', ':', '<', '>', '?', '@', '[', '\\', ']', '^', '|':
			return false
		}
	}
	return true
}

// isShortlinkValid reports whether the shortlink contains only allowed
// characters: ASCII alphanumerics, '_' and '-', plus capitals when allowed.
func isShortlinkValid(link string, allowCapitalLetters bool) bool {
	for i := 0; i < len(link); i++ {
		c := link[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_', c == '-':
		case c >= 'A' && c <= 'Z':
			if !allowCapitalLetters {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// isNoteValid reports whether a note contains only printable ASCII and
// spaces; a missing note is always valid.
func isNoteValid(note *string) bool {
	if note == nil {
		return true
	}
	for _, r := range *note {
		if r < 0x20 || r > 0x7e {
			if r != ' ' {
				return false
			}
		}
	}
	return true
}

// normalizeFilter prepares a filter for the FTS query, mirroring
// normalize_filter: non-alphanumeric runs collapse to one space, the result
// must be longer than two characters, and any invalid character rejects it.
func normalizeFilter(link string) (string, bool) {
	if len(link) < 3 {
		return "", false
	}
	var out strings.Builder
	lastWasSep := true
	for _, c := range link {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			out.WriteRune(c)
			lastWasSep = false
		case isASCIIPunct(c) || c == ' ':
			if !lastWasSep {
				out.WriteByte(' ')
				lastWasSep = true
			}
		default:
			return "", false
		}
	}
	result := strings.TrimRight(out.String(), " ")
	if len(result) < 3 {
		return "", false
	}
	return result, true
}

// isASCIIPunct reports whether r is an ASCII punctuation character, the
// Rust is_ascii_punctuation equivalent.
func isASCIIPunct(r rune) bool {
	switch {
	case r >= '!' && r <= '/':
		return true
	case r >= ':' && r <= '@':
		return true
	case r >= '[' && r <= '`':
		return true
	case r >= '{' && r <= '~':
		return true
	}
	return false
}
