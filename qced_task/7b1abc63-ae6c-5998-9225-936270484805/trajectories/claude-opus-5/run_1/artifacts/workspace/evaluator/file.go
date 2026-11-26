package evaluator

import "unicode/utf8"

// File is a parsed `.gitignore` file.
//
// This holds the base path (the directory containing the `.gitignore` in the
// filesystem), the content (a list of syntactically valid [Glob] patterns),
// and the checksum of the file content as it was when the [Glob] patterns were
// parsed (used for caching purposes).
type File struct {
	// BasePath is the base path of the `.gitignore` file, which is the
	// directory containing the `.gitignore` file in the filesystem.
	BasePath string

	// Content is the content of the `.gitignore` file, which is a list of
	// syntactically valid [Glob] patterns.
	Content []*Glob

	// Checksum is the checksum of the file content as it was when the [Glob]
	// patterns were parsed, used for caching purposes.
	Checksum []byte
}

// NewFile creates a [File] with the given base path, content and checksum.
func NewFile(basePath string, content []*Glob, checksum []byte) *File {
	return &File{BasePath: basePath, Content: content, Checksum: checksum}
}

// IsIgnored evaluates whether an arbitrary path is ignored based on the
// content of this `.gitignore` file.
//
// The second result reports whether any of the patterns in the `.gitignore`
// file matched the path, and is false when none of them did, which means that
// the path is not ignored based on this file.
//
// Otherwise the first result is true when the path **is** ignored, or false
// when the matching pattern is negated (i.e. the path **is not** ignored).
func (f *File) IsIgnored(path string) (bool, bool) {
	// The leading base path must be removed (so the path is relative to the
	// `.gitignore` file) along with any leading path separator (since
	// `.gitignore` patterns are relative to the directory of the `.gitignore`
	// file, and should not start with a path separator).
	relative := trimStart(trimStart(validText(path), validText(f.BasePath)), separator)

	// Within one level of precedence, the last matching pattern decides the
	// outcome.
	for i := len(f.Content) - 1; i >= 0; i-- {
		if ignored, matched := f.Content[i].IsIgnored(relative); matched {
			return ignored, true
		}
	}

	return false, false
}

// validText returns the text only when it is valid UTF-8, since a path which
// is not has no text representation.
func validText(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}

	return text
}
