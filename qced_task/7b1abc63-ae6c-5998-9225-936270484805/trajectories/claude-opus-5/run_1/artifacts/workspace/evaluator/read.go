package evaluator

import (
	"bytes"
	"crypto/sha256"
	"os"
	"unicode/utf8"
)

// computeChecksum computes the checksum of the file at the given path and
// returns it along with the content it was computed from.
func computeChecksum(path string) ([]byte, []byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}

	checksum := sha256.Sum256(content)

	return checksum[:], content, nil
}

// readGitignore parses the content of a `.gitignore` file into a [File].
//
// A file contains a checksum (a unique value which can be used to safely
// identify if the file has changed since last being read) which is useful for
// caching. It contains a base path, which is the path to which all glob
// patterns defined inside are relative to (when matching arbitrary paths at
// runtime).
//
// When no base path is provided during the reading process (like in the case
// of all `.gitignore` files), the base path is assumed to be relative to the
// `.gitignore`. However, when dealing with both global exclude files, and git
// root exclude files, the base path provided will be the closest git root, not
// the file itself.
func readGitignore(basePath string, hasBasePath bool, gitignorePath string, content, checksum []byte) (*File, error) {
	if !hasBasePath {
		basePath, _ = parent(gitignorePath)
	}

	var globs []*Glob
	for _, line := range patternLines(content) {
		glob, err := NewGlob(line)
		if err != nil {
			return nil, err
		}

		if glob.IsEmpty() {
			continue
		}

		globs = append(globs, glob)
	}

	return NewFile(basePath, globs, checksum), nil
}

// patternLines splits the content of a pattern file into lines.
//
// Lines end at a line feed, with one carriage return before it dropped, and
// there is no final empty line. A line which is not valid UTF-8 has no
// pattern, and reads as an empty one.
func patternLines(content []byte) []string {
	var lines []string

	for len(content) > 0 {
		line := content
		if at := bytes.IndexByte(content, '\n'); at >= 0 {
			line, content = bytes.TrimSuffix(content[:at], []byte("\r")), content[at+1:]
		} else {
			content = nil
		}

		if !utf8.Valid(line) {
			line = nil
		}

		lines = append(lines, string(line))
	}

	return lines
}
