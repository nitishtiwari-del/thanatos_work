package evaluator

import "unicode/utf8"

// File is a parsed ".gitignore" file.
//
// It holds the base path (the directory containing the ".gitignore" file on the
// filesystem), the content (a list of syntactically valid Glob patterns), and the checksum
// of the file content as it was when the patterns were parsed (used for caching).
type File struct {
	// BasePath is the base path of the ".gitignore" file, which is the directory
	// containing the ".gitignore" file on the filesystem.
	BasePath string

	// Content is the content of the ".gitignore" file, which is a list of syntactically
	// valid Glob patterns.
	Content []*Glob

	// Checksum is the checksum of the file content as it was when the patterns were
	// parsed, used for caching purposes.
	Checksum []byte
}

// NewFile creates a File with the given base path, content, and checksum.
func NewFile(basePath string, content []*Glob, checksum []byte) *File {
	return &File{BasePath: basePath, Content: content, Checksum: checksum}
}

// IsIgnored evaluates whether an arbitrary path is ignored based on the content of this
// ".gitignore" file.
//
// matched reports whether any of the patterns in the ".gitignore" file match the path.
// Otherwise, ignored reports whether the path is ignored, which is false when the
// matching pattern is negated.
func (f *File) IsIgnored(path string) (ignored, matched bool) {
	// The path must be made relative to the ".gitignore" file, by removing the base path
	// and any leading separator (since ".gitignore" patterns are relative to the directory
	// of the ".gitignore" file, and should not start with a path separator).
	//
	// Paths which are not valid UTF-8 are matched as the empty string.
	trimmed := path
	if !validUTF8String(path) {
		trimmed = ""
	}
	trimmed = trimStartMatches(trimmed, f.BasePath)
	trimmed = trimStartMatches(trimmed, "/")

	// Within one level of precedence, the last matching pattern decides the outcome.
	for index := len(f.Content) - 1; index >= 0; index-- {
		if ignored, matched := f.Content[index].IsIgnored(trimmed); matched {
			return ignored, true
		}
	}

	return false, false
}

// validUTF8String reports whether the string is valid UTF-8.
func validUTF8String(s string) bool {
	return utf8.ValidString(s)
}
