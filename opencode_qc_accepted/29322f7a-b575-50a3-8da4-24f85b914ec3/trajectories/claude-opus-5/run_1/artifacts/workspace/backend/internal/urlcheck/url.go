// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package urlcheck validates long links the way the WHATWG URL parser used by
// the original server does, and reports their scheme.
package urlcheck

import (
	"net"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// specialSchemes are the schemes the URL standard treats specially: they need a
// valid host.
var specialSchemes = map[string]bool{
	"ftp":   true,
	"file":  true,
	"http":  true,
	"https": true,
	"ws":    true,
	"wss":   true,
}

// idnaProfile converts unicode domains to ASCII with the leniency the URL
// standard asks for.
var idnaProfile = idna.New(
	idna.MapForLookup(),
	idna.StrictDomainName(false),
	idna.CheckHyphens(false),
	idna.VerifyDNSLength(false),
	idna.Transitional(false),
)

// Scheme parses a URL and returns its lowercased scheme. It reports false when
// the URL cannot be parsed at all.
func Scheme(link string) (string, bool) {
	rest := strings.Trim(link, "\x00\x01\x02\x03\x04\x05\x06\a\b\t\n\v\f\r"+
		"\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f ")
	rest = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, rest)

	scheme, after, ok := cutScheme(rest)
	if !ok {
		return "", false
	}
	if specialSchemes[scheme] {
		after = strings.TrimLeft(after, "/\\")
		if scheme == "file" {
			// file URLs may have an empty host
			return scheme, true
		}
		if !validAuthority(authorityOf(after), false) {
			return "", false
		}
		return scheme, true
	}
	if strings.HasPrefix(after, "//") {
		if !validAuthority(authorityOf(after[2:]), true) {
			return "", false
		}
	}
	// any other remainder is an opaque path, which always parses
	return scheme, true
}

// cutScheme splits a URL into its scheme and the rest.
func cutScheme(link string) (string, string, bool) {
	for i := 0; i < len(link); i++ {
		c := link[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
			continue
		case c >= '0' && c <= '9', c == '+', c == '-', c == '.':
			if i == 0 {
				return "", "", false
			}
			continue
		case c == ':':
			if i == 0 {
				return "", "", false
			}
			return strings.ToLower(link[:i]), link[i+1:], true
		}
		return "", "", false
	}
	return "", "", false
}

// authorityOf returns the authority part of the remainder of a URL.
func authorityOf(rest string) string {
	if i := strings.IndexAny(rest, "/?#\\"); i >= 0 {
		return rest[:i]
	}
	return rest
}

// validAuthority checks the userinfo, host and port of an authority. Opaque
// hosts, used by non-special schemes, may be empty and are not IDNA mapped.
func validAuthority(authority string, opaque bool) bool {
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		authority = authority[i+1:]
	}
	host, port := authority, ""
	if strings.HasPrefix(host, "[") {
		end := strings.IndexByte(host, ']')
		if end < 0 {
			return false
		}
		if net.ParseIP(host[1:end]) == nil || !strings.Contains(host[1:end], ":") {
			return false
		}
		rest := host[end+1:]
		if rest != "" {
			if rest[0] != ':' {
				return false
			}
			port = rest[1:]
		}
		return validPort(port)
	}
	if i := strings.LastIndexByte(host, ':'); i >= 0 {
		host, port = host[:i], host[i+1:]
	}
	if !validPort(port) {
		return false
	}
	if host == "" {
		return opaque
	}
	if opaque {
		return !hasForbiddenHostChar(host, true)
	}
	decoded, ok := percentDecode(host)
	if !ok {
		return false
	}
	if !utf8.ValidString(decoded) {
		return false
	}
	ascii, err := idnaProfile.ToASCII(decoded)
	if err != nil || ascii == "" {
		return false
	}
	if hasForbiddenHostChar(ascii, false) {
		return false
	}
	return validIPv4Ending(ascii)
}

func validPort(port string) bool {
	if port == "" {
		return true
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(port)
	return err == nil && n <= 65535
}

// hasForbiddenHostChar reports whether a host contains a code point that is not
// allowed in it.
func hasForbiddenHostChar(host string, opaque bool) bool {
	const forbidden = "\x00\t\n\r #/:<>?@[\\]^|"
	if strings.ContainsAny(host, forbidden) || strings.Contains(host, " ") {
		return true
	}
	if !opaque && strings.Contains(host, "%") {
		return true
	}
	return false
}

// validIPv4Ending applies the URL standard's IPv4 parser to hosts that end in
// a number.
func validIPv4Ending(host string) bool {
	parts := strings.Split(strings.TrimSuffix(host, "."), ".")
	last := parts[len(parts)-1]
	if !isNumericPart(last) {
		return true
	}
	if len(parts) > 4 {
		return false
	}
	for i, part := range parts {
		value, ok := parseIPv4Part(part)
		if !ok {
			return false
		}
		if i < len(parts)-1 && value > 255 {
			return false
		}
		if i == len(parts)-1 {
			limit := uint64(1) << (8 * (5 - uint(len(parts))))
			if value >= limit {
				return false
			}
		}
	}
	return true
}

func isNumericPart(part string) bool {
	if part == "" {
		return false
	}
	if _, ok := parseIPv4Part(part); !ok {
		return false
	}
	return true
}

// parseIPv4Part parses one dotted part, honouring hex and octal prefixes.
func parseIPv4Part(part string) (uint64, bool) {
	base := 10
	body := part
	switch {
	case strings.HasPrefix(strings.ToLower(body), "0x"):
		base = 16
		body = body[2:]
		if body == "" {
			return 0, true
		}
	case len(body) > 1 && body[0] == '0':
		base = 8
		body = body[1:]
	}
	n, err := strconv.ParseUint(body, base, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

// percentDecode decodes the percent escapes in a host.
func percentDecode(s string) (string, bool) {
	if !strings.Contains(s, "%") {
		return s, true
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			sb.WriteByte(s[i])
			continue
		}
		if i+2 >= len(s) {
			sb.WriteByte(s[i])
			continue
		}
		hi, ok1 := hexValue(s[i+1])
		lo, ok2 := hexValue(s[i+2])
		if !ok1 || !ok2 {
			sb.WriteByte(s[i])
			continue
		}
		sb.WriteByte(hi<<4 | lo)
		i += 2
	}
	return sb.String(), true
}

func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
