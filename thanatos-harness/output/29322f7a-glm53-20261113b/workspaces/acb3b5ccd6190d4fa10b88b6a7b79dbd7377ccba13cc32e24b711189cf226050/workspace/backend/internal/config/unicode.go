// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package config

import "unicode"

// unicodeIsLetter mirrors Rust's char::is_alphabetic for the practical cases:
// Unicode alphabetic code points, which both standard libraries agree on.
func unicodeIsLetter(r rune) bool {
	return unicode.IsLetter(r)
}

// unicodeIsDigit mirrors Rust's char::is_numeric, which covers the Unicode
// general categories Nd, Nl and No, exactly like Go's unicode.IsNumber.
func unicodeIsDigit(r rune) bool {
	return unicode.IsNumber(r)
}
