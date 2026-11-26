// Package jsurl parses URLs the way JavaScript's WHATWG URL does, for the
// schemes the original servers use: special schemes with an authority, and
// opaque paths for the rest.
package jsurl

import (
	"fmt"
	"strconv"
	"strings"
)

// URL is a parsed URL.
type URL struct {
	Scheme   string
	Username string
	Password string
	Host     string // without brackets, percent-decoded
	Port     string // empty when the scheme default or none
	Path     string // with a leading slash for special schemes
	Query    string // without the question mark
	Fragment string // without the hash
	Opaque   bool   // true for non-special schemes with an opaque path
}

var specialSchemes = map[string]string{
	"http": "80", "https": "443", "ws": "80", "wss": "443", "ftp": "21", "file": "",
}

// ParseURL parses an absolute URL, failing the way new URL does without a
// base.
func ParseURL(input string) (*URL, error) {
	return Parse(input, nil)
}

// MustParseURL parses and panics on failure; for literal patterns in tests.
func MustParseURL(input string) *URL {
	u, err := ParseURL(input)
	if err != nil {
		panic("jsurl: " + err.Error())
	}
	return u
}

// Parse parses input, resolving it against base when it is relative the way
// new URL(input, base) does.
func Parse(input string, base *URL) (*URL, error) {
	s := strings.TrimFunc(input, func(r rune) bool {
		return r <= ' ' || r == 0x7f
	})
	scheme, rest, hasScheme := splitScheme(s)
	if base != nil && !hasScheme {
		return resolveRelative(s, base)
	}
	if !hasScheme {
		return nil, fmt.Errorf("Invalid URL: %s", input)
	}
	if defPort, special := specialSchemes[scheme]; special {
		return parseSpecial(scheme, defPort, rest, s)
	}
	// A non-special scheme: everything after the colon stays, as an opaque
	// path unless it also starts with "//"; its host is opaque, so IPv4 and
	// IPv6 literals stay as written.
	if strings.HasPrefix(rest, "//") {
		return parseOpaqueAuthority(scheme, rest[2:], s)
	}
	u := &URL{Scheme: scheme, Opaque: true, Path: rest}
	if i := strings.IndexAny(rest, "#"); i >= 0 {
		u.Path = rest[:i]
		u.Fragment = rest[i+1:]
	}
	return u, nil
}

// splitScheme finds a leading scheme, returning it without its colon.
func splitScheme(s string) (scheme, rest string, ok bool) {
	if len(s) == 0 || !isSchemeStart(s[0]) {
		return "", s, false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if isSchemeChar(c) {
			continue
		}
		if c == ':' {
			return strings.ToLower(s[:i]), s[i+1:], true
		}
		return "", s, false
	}
	return "", s, false
}

func isSchemeStart(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isSchemeChar(c byte) bool {
	return isSchemeStart(c) || c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'
}

// parseSpecial parses a special scheme's "//authority/path" form.
func parseSpecial(scheme, defPort, rest, original string) (*URL, error) {
	return parseAuthority(scheme, defPort, true, rest, original)
}

// parseOpaqueAuthority parses a non-special scheme's authority, whose host
// stays as written.
func parseOpaqueAuthority(scheme, rest, original string) (*URL, error) {
	return parseAuthority(scheme, "", false, rest, original)
}

func parseAuthority(scheme, defPort string, special bool, rest, original string) (*URL, error) {
	rest = strings.TrimLeft(rest, "/")
	// The authority runs to the first '/', '?' or '#'.
	end := len(rest)
	cut := strings.IndexAny(rest, "/?#")
	if cut >= 0 {
		end = cut
	}
	authority := rest[:end]
	remainder := rest[end:]
	u := &URL{Scheme: scheme}
	userInfo, hostport := splitLast(authority, "@")
	if userInfo != "" || strings.Contains(authority, "@") {
		user, pass, _ := strings.Cut(userInfo, ":")
		u.Username, u.Password = user, pass
	}
	host, port, err := splitHostPort(hostport)
	if err != nil {
		return nil, fmt.Errorf("Invalid URL: %s", original)
	}
	if scheme != "file" && host == "" {
		return nil, fmt.Errorf("Invalid URL: %s", original)
	}
	if host != "" && special {
		normalized, err := normalizeHost(host)
		if err != nil {
			return nil, fmt.Errorf("Invalid URL: %s", original)
		}
		host = normalized
	}
	u.Host = host
	if port != "" && !(defPort != "" && port == defPort) {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("Invalid URL: %s", original)
		}
		u.Port = port
	}
	path := remainder
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		after := path[i:]
		path = path[:i]
		if j := strings.Index(after, "#"); j >= 0 {
			if after[0] == '?' {
				u.Query = after[1:j]
			}
			u.Fragment = after[j+1:]
		} else if after[0] == '?' {
			u.Query = after[1:]
		}
	}
	if path == "" {
		path = "/"
	}
	u.Path = removeDotSegments(path)
	return u, nil
}

// splitLast splits at the last occurrence of sep.
func splitLast(s, sep string) (before, after string) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return "", s
	}
	return s[:i], s[i+len(sep):]
}

// parseIpv4Number parses one part of an IPv4 literal the way the WHATWG
// parser does: 0x-prefixed hex, zero-prefixed octal, otherwise decimal.
func parseIpv4Number(s string) (uint64, bool) {
	if s == "" {
		return 0, false
	}
	base := 10
	switch {
	case strings.HasPrefix(s, "0x"), strings.HasPrefix(s, "0X"):
		s = s[2:]
		base = 16
	case len(s) > 1 && s[0] == '0':
		s = s[1:]
		base = 8
	}
	if s == "" {
		return 0, false
	}
	var value uint64
	for i := 0; i < len(s); i++ {
		c := s[i]
		var digit int
		switch {
		case c >= '0' && c <= '9':
			digit = int(c - '0')
		case base == 16 && c >= 'a' && c <= 'f':
			digit = int(c-'a') + 10
		case base == 16 && c >= 'A' && c <= 'F':
			digit = int(c-'A') + 10
		default:
			return 0, false
		}
		if digit >= base {
			return 0, false
		}
		value = value*uint64(base) + uint64(digit)
		if value > 1<<32 {
			return 0, false
		}
	}
	return value, true
}

// endsInNumber reports whether a host's last component looks like an IPv4
// number: all decimal digits, or 0x-prefixed hex. The WHATWG parser then
// requires the whole host to parse as an IPv4 literal.
func endsInNumber(host string) bool {
	parts := strings.Split(host, ".")
	if parts[len(parts)-1] == "" {
		if len(parts) == 1 {
			return false
		}
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	if last == "" {
		return false
	}
	if isDigits(last) {
		return true
	}
	if len(last) > 2 && (strings.HasPrefix(last, "0x") || strings.HasPrefix(last, "0X")) {
		for i := 2; i < len(last); i++ {
			if !isHexDigit(last[i]) {
				return false
			}
		}
		return true
	}
	return false
}

// parseIpv4 parses an IPv4 literal, allowing one to four parts.
func parseIpv4(host string) (uint32, bool) {
	parts := strings.Split(host, ".")
	if parts[len(parts)-1] == "" {
		if len(parts) > 1 {
			parts = parts[:len(parts)-1]
		}
	}
	if len(parts) == 0 || len(parts) > 4 {
		return 0, false
	}
	numbers := make([]uint64, 0, len(parts))
	for _, part := range parts {
		value, ok := parseIpv4Number(part)
		if !ok {
			return 0, false
		}
		numbers = append(numbers, value)
	}
	for _, n := range numbers[:len(numbers)-1] {
		if n > 255 {
			return 0, false
		}
	}
	limit := uint64(1) << (uint(5-len(numbers)) * 8)
	if numbers[len(numbers)-1] >= limit {
		return 0, false
	}
	address := uint32(numbers[len(numbers)-1])
	for i, n := range numbers[:len(numbers)-1] {
		address += uint32(n) << (uint(3-i) * 8)
	}
	return address, true
}

// serializeIpv4 renders an address as four dotted octets.
func serializeIpv4(address uint32) string {
	return strconv.FormatUint(uint64(address>>24), 10) + "." +
		strconv.FormatUint(uint64((address>>16)&0xff), 10) + "." +
		strconv.FormatUint(uint64((address>>8)&0xff), 10) + "." +
		strconv.FormatUint(uint64(address&0xff), 10)
}

// parseIpv6 parses an IPv6 literal, including a dotted-quad tail, following
// the WHATWG algorithm; :: marks one run of zero pieces.
func parseIpv6(s string) ([8]uint16, bool) {
	var address [8]uint16
	pieceIndex := 0
	compress := -1
	p := 0
	if len(s) >= 2 && s[0] == ':' && s[1] == ':' {
		p += 2
		pieceIndex++
		compress = pieceIndex
	} else if len(s) >= 1 && s[0] == ':' {
		return address, false
	}
	for p < len(s) {
		if pieceIndex == 8 {
			return address, false
		}
		if s[p] == ':' {
			if compress != -1 {
				return address, false
			}
			p++
			pieceIndex++
			compress = pieceIndex
			continue
		}
		value := 0
		length := 0
		for p < len(s) && length < 4 && isHexDigit(s[p]) {
			value = value*16 + hexValue(s[p])
			p++
			length++
		}
		if p < len(s) && s[p] == '.' {
			// A dotted tail: the digits just read were its first octet.
			p -= length
			if pieceIndex > 6 {
				return address, false
			}
			numbersSeen := 0
			for p < len(s) {
				if numbersSeen > 0 {
					if s[p] == '.' && numbersSeen < 4 {
						p++
					} else {
						return address, false
					}
				}
				if p >= len(s) || !isDigitByte(s[p]) {
					return address, false
				}
				octet := -1
				for p < len(s) && isDigitByte(s[p]) {
					digit := int(s[p] - '0')
					if octet == -1 {
						octet = digit
					} else if octet == 0 {
						// A leading zero makes a multi-digit octet invalid.
						return address, false
					} else {
						octet = octet*10 + digit
					}
					if octet > 255 {
						return address, false
					}
					p++
				}
				address[pieceIndex] = address[pieceIndex]*256 + uint16(octet)
				numbersSeen++
				if numbersSeen == 2 || numbersSeen == 4 {
					pieceIndex++
				}
				if numbersSeen == 4 {
					break
				}
			}
			if numbersSeen != 4 {
				return address, false
			}
			break
		}
		if p < len(s) {
			if s[p] != ':' {
				return address, false
			}
			if p+1 == len(s) {
				// A trailing single colon.
				return address, false
			}
			p++
		}
		address[pieceIndex] = uint16(value)
		pieceIndex++
	}
	if compress != -1 {
		swaps := 8 - pieceIndex
		for i := pieceIndex - 1; i >= compress; i-- {
			address[i+swaps] = address[i]
			address[i] = 0
		}
	} else if pieceIndex != 8 {
		return address, false
	}
	return address, true
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func hexValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	default:
		return int(c-'A') + 10
	}
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

// serializeIpv6 renders the pieces as the WHATWG serializer does,
// compressing the longest run of zero pieces.
func serializeIpv6(address [8]uint16) string {
	bestStart, bestLen := -1, 1
	for i := 0; i < 8; {
		if address[i] != 0 {
			i++
			continue
		}
		j := i
		for j < 8 && address[j] == 0 {
			j++
		}
		if j-i > bestLen {
			bestStart, bestLen = i, j-i
		}
		i = j
	}
	var b strings.Builder
	if bestStart < 0 {
		for i := 0; i < 8; i++ {
			if i > 0 {
				b.WriteByte(':')
			}
			b.WriteString(strconv.FormatUint(uint64(address[i]), 16))
		}
		return b.String()
	}
	for i := 0; i < bestStart; i++ {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteString(strconv.FormatUint(uint64(address[i]), 16))
	}
	b.WriteString("::")
	for i := bestStart + bestLen; i < 8; i++ {
		if i > bestStart+bestLen {
			b.WriteByte(':')
		}
		b.WriteString(strconv.FormatUint(uint64(address[i]), 16))
	}
	return b.String()
}

// normalizeHost parses a special-scheme host and rewrites IPv4 and IPv6
// literals in their canonical form, refusing what the parser rejects.
func normalizeHost(host string) (string, error) {
	if strings.HasPrefix(host, "[") {
		if !strings.HasSuffix(host, "]") {
			return "", fmt.Errorf("invalid IPv6 address")
		}
		pieces, ok := parseIpv6(host[1 : len(host)-1])
		if !ok {
			return "", fmt.Errorf("invalid IPv6 address")
		}
		return "[" + serializeIpv6(pieces) + "]", nil
	}
	if endsInNumber(host) {
		address, ok := parseIpv4(host)
		if !ok {
			return "", fmt.Errorf("invalid IPv4 address")
		}
		return serializeIpv4(address), nil
	}
	return host, nil
}

// splitHostPort splits a host, with its port when one follows.
func splitHostPort(s string) (host, port string, err error) {
	if strings.HasPrefix(s, "[") {
		end := strings.Index(s, "]")
		if end < 0 {
			return "", "", fmt.Errorf("missing closing bracket")
		}
		host = strings.ToLower(s[:end+1])
		if strings.ContainsAny(host, "%") {
			// Node rejects zone identifiers in IPv6 literals.
			return "", "", fmt.Errorf("invalid IPv6 address")
		}
		rest := s[end+1:]
		if rest != "" {
			if !strings.HasPrefix(rest, ":") {
				return "", "", fmt.Errorf("invalid character after bracket")
			}
			port = rest[1:]
		}
		return host, port, nil
	}
	i := strings.LastIndex(s, ":")
	if i >= 0 {
		host, port = s[:i], s[i+1:]
		if !isDigits(port) {
			return "", "", fmt.Errorf("invalid port")
		}
	} else {
		host = s
	}
	if strings.ContainsAny(host, " \t\n") {
		return "", "", fmt.Errorf("invalid host")
	}
	return strings.ToLower(host), port, nil
}

func isDigits(s string) bool {
	if s == "" {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// resolveRelative resolves a relative reference against a base URL.
func resolveRelative(input string, base *URL) (*URL, error) {
	if input == "" {
		clone := *base
		clone.Fragment = ""
		return &clone, nil
	}
	if strings.HasPrefix(input, "//") {
		return Parse(base.Scheme+":"+input, nil)
	}
	if strings.HasPrefix(input, "#") {
		clone := *base
		clone.Fragment = input[1:]
		return &clone, nil
	}
	clone := *base
	clone.Fragment = ""
	if strings.HasPrefix(input, "?") {
		clone.Query = input[1:]
		return &clone, nil
	}
	path, query, fragment := input, "", ""
	if i := strings.IndexAny(path, "#"); i >= 0 {
		fragment, path = path[i+1:], path[:i]
	}
	if i := strings.Index(path, "?"); i >= 0 {
		query, path = path[i+1:], path[:i]
	}
	switch {
	case strings.HasPrefix(path, "/"):
		clone.Path = removeDotSegments(path)
	default:
		baseDir := base.Path
		if i := strings.LastIndex(baseDir, "/"); i >= 0 {
			baseDir = baseDir[:i+1]
		} else {
			baseDir = "/"
		}
		clone.Path = removeDotSegments(baseDir + path)
	}
	clone.Query = query
	clone.Fragment = fragment
	return &clone, nil
}

// removeDotSegments resolves "." and ".." in an absolute path the way
// RFC 3986's algorithm, which the WHATWG parser follows, does.
func removeDotSegments(path string) string {
	if !strings.HasPrefix(path, "/") {
		return path
	}
	segs := strings.Split(path[1:], "/")
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		switch seg {
		case ".":
			// A trailing "." leaves the directory slash.
		case "..":
			if len(out) > 0 && out[len(out)-1] != "" {
				out = out[:len(out)-1]
			} else if len(out) > 1 {
				out = out[:len(out)-1]
			}
		default:
			out = append(out, seg)
		}
	}
	res := "/" + strings.Join(out, "/")
	if (strings.HasSuffix(path, "/.") || strings.HasSuffix(path, "/..")) && !strings.HasSuffix(res, "/") {
		res += "/"
	}
	return res
}

// Protocol is the scheme with its colon.
func (u *URL) Protocol() string { return u.Scheme + ":" }

// Hostname is the host without brackets.
func (u *URL) Hostname() string { return u.Host }

// Origin is scheme://host[:port] for special schemes.
func (u *URL) Origin() string {
	if _, special := specialSchemes[u.Scheme]; !special {
		return "null"
	}
	s := u.Scheme + "://" + u.Host
	if u.Port != "" {
		s += ":" + u.Port
	}
	return s
}

// Href is the URL as a string, like URL.prototype.href.
func (u *URL) Href() string {
	var b strings.Builder
	b.WriteString(u.Scheme)
	b.WriteString(":")
	if !u.Opaque {
		b.WriteString("//")
		if u.Username != "" || u.Password != "" {
			b.WriteString(u.Username)
			if u.Password != "" {
				b.WriteString(":" + u.Password)
			}
			b.WriteString("@")
		}
		b.WriteString(u.Host)
		if u.Port != "" {
			b.WriteString(":" + u.Port)
		}
	}
	b.WriteString(u.Path)
	if u.Query != "" {
		b.WriteString("?" + u.Query)
	}
	if u.Fragment != "" {
		b.WriteString("#" + u.Fragment)
	}
	return b.String()
}

// String is Href, matching URL.prototype.toString.
func (u *URL) String() string { return u.Href() }
