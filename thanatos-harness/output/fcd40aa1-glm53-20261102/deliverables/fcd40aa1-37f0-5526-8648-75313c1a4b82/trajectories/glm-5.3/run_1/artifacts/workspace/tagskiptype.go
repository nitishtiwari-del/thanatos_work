// SPDX-License-Identifier: Apache-2.0 OR BSD-2-Clause

package htmlsanitizer

// htmlTagSkipType tells whether the content of an element that a policy drops
// is skipped over.
type htmlTagSkipType int

const (
	// skipTag skips the content.
	skipTag htmlTagSkipType = iota
	// skipByDefaultTag skips the content unless another policy says not to.
	skipByDefaultTag
	// doNotSkipTag does not skip the content.
	doNotSkipTag
	// doNotSkipByDefaultTag keeps the content unless another policy says to
	// skip it.
	doNotSkipByDefaultTag
)

func (t htmlTagSkipType) skipAvailability() bool {
	switch t {
	case skipTag, skipByDefaultTag:
		return true
	default:
		return false
	}
}

func (t htmlTagSkipType) and(s htmlTagSkipType) htmlTagSkipType {
	if t == s || s == skipByDefaultTag {
		return t
	}

	if s == doNotSkipTag {
		return s
	}

	if s == doNotSkipByDefaultTag {
		return t
	}

	return skipTag
}
