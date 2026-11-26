// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package urlx reproduces the parts of the Rust url crate the original relies
// on for longlink validation: whether the value parses as an absolute URL and
// what its (lower-cased) scheme is.
package urlx

import "strings"

// specialSchemes are the schemes the WHATWG URL standard treats specially.
var specialSchemes = map[string]bool{
	"http": true, "https": true, "ws": true, "wss": true, "ftp": true, "file": true,
}

// Parse extracts the lower-cased scheme of raw, reporting whether the value
// parses as an absolute URL the way the url crate does. The authority of
// special schemes is validated (non-empty host, no forbidden host code points,
// a numeric port below 65536); everything else is as lenient as the original.
func Parse(raw string) (string, bool) {
	input := trimC0Space(raw)
	input = removeASCIITabOrNewline(input)
	i := 0
	if i >= len(input) || !isAlpha(input[i]) {
		return "", false
	}
	for i < len(input) && isSchemeChar(input[i]) {
		i++
	}
	if i >= len(input) || input[i] != ':' {
		return "", false
	}
	scheme := strings.ToLower(input[:i])
	rest := input[i+1:]

	if !specialSchemes[scheme] {
		// Non-special schemes accept opaque paths and, optionally, an
		// authority which may be empty; nothing further is rejected.
		return scheme, true
	}

	// The url crate rewrites backslashes as slashes for special schemes.
	rest = strings.ReplaceAll(rest, "\\", "/")
	// Any number of leading slashes is skipped before the authority.
	rest = strings.TrimLeft(rest, "/")
	authority := rest
	if idx := strings.IndexAny(rest, "/?#"); idx >= 0 {
		authority = rest[:idx]
	}
	if scheme == "file" {
		// A file host may be empty; irrelevant for the protocol check.
		return scheme, true
	}
	if authority == "" {
		return "", false
	}
	hostPort := authority
	if at := strings.LastIndex(hostPort, "@"); at >= 0 {
		hostPort = hostPort[at+1:]
	}
	host, port, hasPort := cutPort(hostPort)
	if host == "" {
		return "", false
	}
	if !validHost(host) {
		return "", false
	}
	if hasPort && port != "" {
		if !allDigits(port) {
			return "", false
		}
		n, ok := parseNumber(port, 10)
		if !ok || n > 65535 {
			return "", false
		}
	}
	return scheme, true
}

// Allowed reports whether link parses and its scheme is in allowedProtocols.
// The comparison is case-insensitive because the url crate lower-cases the
// scheme while parsing.
func Allowed(link string, allowedProtocols []string) bool {
	scheme, ok := Parse(link)
	if !ok {
		return false
	}
	for _, p := range allowedProtocols {
		if scheme == strings.ToLower(p) {
			return true
		}
	}
	return false
}

// trimC0Space removes leading and trailing C0 control characters and spaces.
func trimC0Space(s string) string {
	start := 0
	for start < len(s) && s[start] <= ' ' {
		start++
	}
	end := len(s)
	for end > start && s[end-1] <= ' ' {
		end--
	}
	return s[start:end]
}

// removeASCIITabOrNewline strips tabs and line feeds anywhere in the input,
// as the WHATWG parser does.
func removeASCIITabOrNewline(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\t', '\n', '\r':
		default:
			sb.WriteByte(s[i])
		}
	}
	return sb.String()
}

// cutPort splits a host from its port, honouring IPv6 brackets.
func cutPort(hostPort string) (host, port string, hasPort bool) {
	if strings.HasPrefix(hostPort, "[") {
		end := strings.LastIndex(hostPort, "]")
		if end < 0 {
			return hostPort, "", false
		}
		if end+1 < len(hostPort) && hostPort[end+1] == ':' {
			return hostPort[:end+1], hostPort[end+2:], true
		}
		return hostPort, "", false
	}
	if idx := strings.LastIndex(hostPort, ":"); idx >= 0 {
		return hostPort[:idx], hostPort[idx+1:], true
	}
	return hostPort, "", false
}

// validHost checks the host the way the WHATWG parser does: IPv6 in brackets
// must be a valid address, other hosts must not contain forbidden code points,
// must not contain invalid percent-sequences and must not be an invalid IPv4
// shorthand.
func validHost(host string) bool {
	if strings.HasPrefix(host, "[") {
		if !strings.HasSuffix(host, "]") {
			return false
		}
		return validIPv6(host[1 : len(host)-1])
	}
	for i := 0; i < len(host); i++ {
		if forbiddenHostByte(host[i]) {
			return false
		}
	}
	if !validPercentEncoding(host) {
		return false
	}
	return validHostEnding(host)
}

// forbiddenHostByte reports whether c is a forbidden host code point. The
// double quote, backtick and braces are notable for being allowed; the
// backslash never reaches here because it was rewritten to a slash.
func forbiddenHostByte(c byte) bool {
	switch c {
	case 0, ' ', '#', '/', ':', '<', '>', '?', '@', '[', '\\', ']', '^', '|':
		return true
	}
	return false
}

func validPercentEncoding(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			continue
		}
		if i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2]) {
			return false
		}
	}
	return true
}

// validHostEnding rejects hosts whose last label looks like a number but is
// not a valid IPv4 address, e.g. "1.2.3.4.5" or "999.1.1.1".
func validHostEnding(host string) bool {
	last := host[strings.LastIndex(host, ".")+1:]
	if last == "" || !looksNumeric(last) {
		return true
	}
	return validIPv4(host)
}

func looksNumeric(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		return allHex(s[2:])
	}
	return allDigits(s)
}

// validIPv4 implements the WHATWG IPv4 parser: one to four parts, decimal,
// octal (leading 0) or hexadecimal (0x prefix), with the last part limited so
// that the total fits in 32 bits.
func validIPv4(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return false
	}
	for i, p := range parts {
		if p == "" {
			return false
		}
		base := 10
		if strings.HasPrefix(p, "0x") || strings.HasPrefix(p, "0X") {
			base, p = 16, p[2:]
			if p == "" {
				return false
			}
		} else if len(p) > 1 && p[0] == '0' {
			base, p = 8, p[1:]
		}
		if p == "" || !allDigitsBase(p, base) {
			return false
		}
		n, ok := parseNumber(p, base)
		if !ok {
			return false
		}
		limit := int64(255)
		if i == len(parts)-1 && len(parts) > 1 {
			limit = int64(1)<<(8*(4-len(parts)+1)) - 1
		}
		if n > limit {
			return false
		}
	}
	return true
}

// validIPv6 checks a bracketed IPv6 literal (without the brackets).
func validIPv6(s string) bool {
	if s == "" {
		return false
	}
	parts := strings.Split(s, ":")
	compressed := false
	for i, p := range parts {
		if p == "" {
			if len(parts) == 1 {
				return false
			}
			if i != 0 && i != len(parts)-1 {
				if compressed {
					return false
				}
				compressed = true
			}
			continue
		}
		if len(p) > 4 || !allHex(p) {
			// An IPv4 tail is allowed as the last part.
			if i == len(parts)-1 && validIPv4(p) {
				continue
			}
			return false
		}
	}
	if compressed {
		return true
	}
	return len(parts) == 8
}

func allDigits(s string) bool {
	return allDigitsBase(s, 10)
}

func allDigitsBase(s string, base int) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if digitValue(s[i]) >= base {
			return false
		}
	}
	return true
}

func allHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHex(s[i]) {
			return false
		}
	}
	return true
}

func isHex(c byte) bool {
	return digitValue(c) < 16
}

func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return 99
	}
}

func parseNumber(s string, base int) (int64, bool) {
	var n int64
	for i := 0; i < len(s); i++ {
		v := int64(digitValue(s[i]))
		if v >= int64(base) {
			return 0, false
		}
		if n > (1<<62)/int64(base) {
			return 0, false
		}
		n = n*int64(base) + v
	}
	return n, true
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isSchemeChar(c byte) bool {
	return isAlpha(c) || (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'
}
