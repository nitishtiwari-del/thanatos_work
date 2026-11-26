package evaluator

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"unicode/utf8"
)

// This file reads files the way the original implementation reads them, and parses
// ".gitignore" files into their glob patterns.

// readChecksum reads the file at the given path and computes the checksum of its content.
//
// The checksum identifies the content, so that a cached parse can be re-used while the
// content is unchanged. The content is returned along with it.
func readChecksum(path string) ([]byte, []byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, osErrorOrOther(err)
	}
	defer file.Close()

	// Incrementally hash the content in 4KB chunks, as the original implementation does.
	hasher := sha256.New()
	var content []byte
	buffer := make([]byte, 4096)
	for {
		read, err := file.Read(buffer)
		if read > 0 {
			hasher.Write(buffer[:read])
			content = append(content, buffer[:read]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, osErrorOrOther(err)
		}
	}

	return hasher.Sum(nil), content, nil
}

// osErrorOrOther converts a filesystem error into an osError when it came from the
// operating system.
func osErrorOrOther(err error) error {
	if osErr, ok := asOsError(err); ok {
		return osErr
	}
	return err
}

// isNotFound reports whether the error is a missing file.
func isNotFound(err error) bool {
	osErr, ok := asOsError(err)
	return ok && osErr.code == 2
}

// readGitignore parses the content of a ".gitignore" file at the given path.
//
// The base path is the path all glob patterns defined inside the file are relative to.
// When no base path is given, the patterns are relative to the directory containing the
// ".gitignore" file.
func readGitignore(basePath string, hasBasePath bool, gitignorePath string, contents []byte, checksum []byte) (*File, error) {
	if !hasBasePath {
		// Without a base path, the patterns are relative to the directory holding the file,
		// which is the empty path for a file in the current directory.
		basePath = ""
		if parent, ok := parentOf(gitignorePath); ok {
			basePath = parent
		}
	}

	var content []*Glob
	for _, line := range splitLines(contents) {
		glob, err := NewGlob(line)
		if err != nil {
			return nil, err
		}

		if glob.IsEmpty() {
			continue
		}

		content = append(content, glob)
	}

	return NewFile(basePath, content, cloneChecksum(checksum)), nil
}

// cloneChecksum copies a checksum, so that files never alias the buffer they were read
// with.
func cloneChecksum(checksum []byte) []byte {
	clone := make([]byte, len(checksum))
	copy(clone, checksum)
	return clone
}

// splitLines splits file content into lines, the way the original implementation reads
// them: on new lines, dropping one carriage return before each of them, with no final
// empty line. Lines which are not valid UTF-8 are read as empty.
func splitLines(content []byte) []string {
	var lines []string

	for rest := content; len(rest) > 0; {
		var line []byte
		if end := bytes.IndexByte(rest, '\n'); end >= 0 {
			line = rest[:end]
			rest = rest[end+1:]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
		} else {
			line = rest
			rest = nil
		}

		if !utf8.Valid(line) {
			line = nil
		}
		lines = append(lines, string(line))
	}

	return lines
}
