// Copyright (c) 2011, Mike Samuel
// All rights reserved.
//
// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
//
// Redistributions of source code must retain the above copyright
// notice, this list of conditions and the following disclaimer.
// Redistributions in binary form must reproduce the above copyright
// notice, this list of conditions and the following disclaimer in the
// documentation and/or other materials provided with the distribution.
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
// "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
// LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
// FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
// COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
// INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
// BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
// LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
// CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN
// ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.

package main

import (
	"fmt"
	"unicode/utf16"
)

// reporter writes one line for every change-listener call: a JSON array of
// the method name and its string arguments, with the context argument left
// out.
type reporter struct {
	lines []byte
}

// line appends one report line.  In it the quote and the backslash are
// escaped with a backslash, every other character from U+0020 to U+007E is
// written as it is, and every other UTF-16 code unit, which includes each
// half of a surrogate pair, as a backslash, "u" and four lower-case hex
// digits.
func (r *reporter) line(parts ...string) {
	r.lines = append(r.lines, '[')
	for i, part := range parts {
		if i > 0 {
			r.lines = append(r.lines, ',')
		}
		r.lines = append(r.lines, '"')
		for _, unit := range utf16.Encode([]rune(part)) {
			switch {
			case unit == '"' || unit == '\\':
				r.lines = append(r.lines, '\\', byte(unit))
			case unit >= 0x20 && unit <= 0x7e:
				r.lines = append(r.lines, byte(unit))
			default:
				r.lines = append(r.lines, fmt.Sprintf(`\u%04x`, unit)...)
			}
		}
		r.lines = append(r.lines, '"')
	}
	r.lines = append(r.lines, ']', '\n')
}

// DiscardedTag reports an element whose start tag the policy did not write.
func (r *reporter) DiscardedTag(context any, elementName string) {
	r.line("discardedTag", elementName)
}

// DiscardedAttributes reports the attributes the policy left off a tag.
func (r *reporter) DiscardedAttributes(context any, tagName string, attributeNames ...string) {
	parts := make([]string, 0, len(attributeNames)+2)
	parts = append(parts, "discardedAttributes", tagName)
	parts = append(parts, attributeNames...)
	r.line(parts...)
}

// DiscardedAttribute reports one attribute, with its value, that the policy
// left off a tag.
func (r *reporter) DiscardedAttribute(context any, tagName, attributeName, attributeValue string) {
	r.line("discardedAttribute", tagName, attributeName, attributeValue)
}

// DiscardedText reports literal content the policy filtered out.
func (r *reporter) DiscardedText(context any, elementName, text string) {
	r.line("discardedText", elementName, text)
}
