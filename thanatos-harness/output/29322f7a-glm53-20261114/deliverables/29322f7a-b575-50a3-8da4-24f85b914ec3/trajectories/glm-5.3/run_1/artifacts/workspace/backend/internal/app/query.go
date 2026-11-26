// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package app

import (
	"strconv"
	"strings"
)

// queryError is a query string the reference's Query extractor rejects.
// The message is part of the 400 response body.
type queryError struct {
	msg string
}

func (e *queryError) Error() string { return e.msg }

// parseQuery parses a query string the way serde_urlencoded does for the
// /api/all parameters. Unknown keys are ignored, duplicate keys are
// rejected, and integers must be plain decimal digits.
func parseQuery(query string) (pageAfter *string, pageNo *int64, pageSize *int64, filter *string, err error) {
	seen := map[string]bool{}
	if query == "" {
		return nil, nil, nil, nil, nil
	}
	for _, pair := range strings.Split(query, "&") {
		if pair == "" {
			continue
		}
		name := pair
		value := ""
		if eq := strings.IndexByte(pair, '='); eq >= 0 {
			name, value = pair[:eq], pair[eq+1:]
		}
		name = percentDecodeQuery(name)
		value = percentDecodeQuery(value)
		if seen[name] {
			return nil, nil, nil, nil, &queryError{msg: "duplicate field `" + name + "`"}
		}
		seen[name] = true
		switch name {
		case "page_after":
			pageAfter = &value
		case "page_no":
			n, ok := parseQueryInt(value)
			if !ok {
				return nil, nil, nil, nil, &queryError{msg: queryIntError(value)}
			}
			pageNo = &n
		case "page_size":
			n, ok := parseQueryInt(value)
			if !ok {
				return nil, nil, nil, nil, &queryError{msg: queryIntError(value)}
			}
			pageSize = &n
		case "filter":
			filter = &value
		}
	}
	return pageAfter, pageNo, pageSize, filter, nil
}

// parseQueryInt parses an i64 like Rust's str::parse, which rejects a
// leading plus sign and any surrounding whitespace.
func parseQueryInt(s string) (int64, bool) {
	if s == "" {
		return 0, false
	}
	digits := s
	if s[0] == '-' {
		digits = s[1:]
	}
	if digits == "" {
		return 0, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
	}
	if len(digits) > 19 {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// queryIntError describes why an integer was rejected, with serde's exact
// wording for the two shapes that appear in practice.
func queryIntError(s string) string {
	if s == "" {
		return "cannot parse integer from empty string"
	}
	if len(s) > 20 || (len(s) == 20 && s[0] != '-') || (len(s) == 19 && s[0] == '-') {
		return "number too large to fit in target type"
	}
	return "invalid digit found in string"
}

// percentDecodeQuery decodes %XX escapes and converts '+' to a space, the
// way serde_urlencoded does. Invalid escapes are left as written.
func percentDecodeQuery(s string) string {
	if !strings.Contains(s, "%") && !strings.Contains(s, "+") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		switch {
		case s[i] == '+':
			b.WriteByte(' ')
			i++
		case s[i] == '%' && i+2 < len(s):
			hi, ok1 := hexVal(s[i+1])
			lo, ok2 := hexVal(s[i+2])
			if ok1 && ok2 {
				b.WriteByte(hi<<4 | lo)
				i += 3
			} else {
				b.WriteByte(s[i])
				i++
			}
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}
