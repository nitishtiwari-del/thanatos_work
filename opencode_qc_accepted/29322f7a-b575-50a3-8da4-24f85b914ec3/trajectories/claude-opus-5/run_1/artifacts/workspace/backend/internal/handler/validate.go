// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package handler

import (
	"strings"

	"github.com/SinTan1729/chhoto-url/backend/internal/urlcheck"
)

// isLonglinkValid only allows the configured URI schemes.
func isLonglinkValid(link string, allowedProtocols []string) bool {
	scheme, ok := urlcheck.Scheme(link)
	if !ok {
		return false
	}
	for _, allowed := range allowedProtocols {
		if allowed == scheme {
			return true
		}
	}
	return false
}

// isShortlinkValid only allows a-z, 0-9, - and _ in a shortlink, plus A-Z when
// capital letters are enabled.
func isShortlinkValid(link string, allowCapitalLetters bool) bool {
	for _, c := range link {
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_', c == '-':
		case allowCapitalLetters && c >= 'A' && c <= 'Z':
		default:
			return false
		}
	}
	return true
}

// isNoteValid only allows printable ASCII characters in notes.
func isNoteValid(note *string) bool {
	if note == nil {
		return true
	}
	for _, c := range *note {
		if !(c >= 0x21 && c <= 0x7E) && c != ' ' {
			return false
		}
	}
	return true
}

// isASCIIPunctuation reports whether r is one of the ASCII punctuation marks.
func isASCIIPunctuation(r rune) bool {
	switch {
	case r >= '!' && r <= '/', r >= ':' && r <= '@', r >= '[' && r <= '`', r >= '{' && r <= '~':
		return true
	}
	return false
}

// normalizeFilter turns a filter into an FTS query, collapsing punctuation into
// single spaces. It fails for filters that are too short or not printable
// ASCII.
func normalizeFilter(link string) (string, bool) {
	if len(link) < 3 {
		return "", false
	}
	var out strings.Builder
	out.Grow(len(link))
	lastWasSep := true
	for _, c := range link {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			out.WriteRune(c)
			lastWasSep = false
		case isASCIIPunctuation(c), c == ' ':
			if !lastWasSep {
				out.WriteByte(' ')
				lastWasSep = true
			}
		default:
			return "", false
		}
	}
	filter := strings.TrimRight(out.String(), " \t\n\v\f\r")
	if len(filter) <= 2 {
		return "", false
	}
	return filter, true
}
