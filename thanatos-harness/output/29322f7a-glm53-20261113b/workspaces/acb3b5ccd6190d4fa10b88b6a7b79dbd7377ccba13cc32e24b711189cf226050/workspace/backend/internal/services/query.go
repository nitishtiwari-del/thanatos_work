// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package services

import (
	"math"
	"strings"
	"unicode/utf8"
)

// getReqParams are the query parameters /api/all reads, mirroring the struct
// the original deserialises with serde.
type getReqParams struct {
	pageAfter *string
	pageNo    *int64
	pageSize  *int64
	filter    *string
}

// parseGetReqParams decodes the query string the way serde's urlencoded
// deserialiser does: fields repeat or hold an unparsable integer only at the
// cost of an error, unknown fields are ignored, and the first error wins.
func parseGetReqParams(query string) (*getReqParams, error) {
	params := &getReqParams{}
	seen := map[string]bool{}
	for _, pair := range splitQuery(query) {
		key, value := decodeFormPair(pair)
		switch key {
		case "page_after", "page_no", "page_size", "filter":
			if seen[key] {
				return nil, queryError("duplicate field `" + key + "`")
			}
			seen[key] = true
		}
		switch key {
		case "page_after":
			s := value
			params.pageAfter = &s
		case "page_no":
			n, err := parseInt64(value)
			if err != nil {
				return nil, queryError(err.Error())
			}
			params.pageNo = &n
		case "page_size":
			n, err := parseInt64(value)
			if err != nil {
				return nil, queryError(err.Error())
			}
			params.pageSize = &n
		case "filter":
			s := value
			params.filter = &s
		}
	}
	return params, nil
}

// splitQuery splits a query string into its pairs, dropping the leading
// question mark a target may still carry.
func splitQuery(query string) []string {
	query = strings.TrimPrefix(query, "?")
	if query == "" {
		return nil
	}
	return strings.Split(query, "&")
}

// decodeFormPair splits one pair into its key and value and decodes them the
// way the urlencoded form parser does: a plus is a space, percent escapes are
// decoded, and invalid UTF-8 becomes the replacement character.
func decodeFormPair(pair string) (string, string) {
	key, value, _ := strings.Cut(pair, "=")
	return decodeFormString(key), decodeFormString(value)
}

// decodeFormString decodes one urlencoded component.
func decodeFormString(s string) string {
	if !strings.ContainsAny(s, "%+") {
		return s
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		switch {
		case s[i] == '+':
			sb.WriteByte(' ')
			i++
		case s[i] == '%' && i+2 < len(s) && isQueryHex(s[i+1]) && isQueryHex(s[i+2]):
			sb.WriteByte(queryHex(s[i+1])<<4 | queryHex(s[i+2]))
			i += 3
		default:
			sb.WriteByte(s[i])
			i++
		}
	}
	out := []byte(sb.String())
	if utf8.Valid(out) {
		return string(out)
	}
	return string(lossyUTF8(out))
}

// isQueryHex reports whether c is a hexadecimal digit.
func isQueryHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// queryHex returns the value of a hexadecimal digit.
func queryHex(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// lossyUTF8 replaces every invalid sequence with the replacement character,
// the way Rust's from_utf8_lossy does.
func lossyUTF8(data []byte) []byte {
	var out []byte
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size <= 1 {
			out = append(out, "\uFFFD"...)
			data = data[1:]
			continue
		}
		out = append(out, data[:size]...)
		data = data[size:]
	}
	return out
}

// parseInt64 parses an integer the way Rust's str::parse::<i64> does, with the
// error messages serde reports.
func parseInt64(s string) (int64, error) {
	if s == "" {
		return 0, errInt{"cannot parse integer from empty string"}
	}
	negative := false
	if s[0] == '-' {
		negative = true
		s = s[1:]
	}
	if s == "" {
		return 0, errInt{"cannot parse integer from empty string"}
	}
	n := int64(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, errInt{"invalid digit found in string"}
		}
		d := int64(c - '0')
		if negative {
			if n < (math.MinInt64+d)/10 {
				return 0, errInt{"number too small to fit in target type"}
			}
			n = n*10 - d
			continue
		}
		if n > (math.MaxInt64-d)/10 {
			return 0, errInt{"number too large to fit in target type"}
		}
		n = n*10 + d
	}
	return n, nil
}

// errInt carries the message Rust's parse error renders.
type errInt struct{ msg string }

func (e errInt) Error() string { return e.msg }

// queryError wraps a deserialisation failure the way actix reports it.
func queryError(msg string) error {
	return errQuery{msg}
}

// errQuery is a query deserialisation failure.
type errQuery struct{ msg string }

func (e errQuery) Error() string { return e.msg }
