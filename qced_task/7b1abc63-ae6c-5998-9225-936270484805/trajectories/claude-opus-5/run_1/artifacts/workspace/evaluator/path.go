package evaluator

import (
	"os"
	"strings"
)

// separator is the directory separator paths are built with.
const separator = "/"

// components splits a path into the parts it is made of.
//
// Repeated separators are collapsed and a `.` part is dropped, except at the
// very beginning of a relative path. A leading separator is a part of its own,
// so that an absolute path can be told apart from a relative one.
func components(path string) []string {
	var parts []string

	rest := path
	switch {
	case strings.HasPrefix(rest, separator):
		parts = append(parts, separator)
		rest = rest[1:]
	case rest == ".", strings.HasPrefix(rest, "./"):
		parts = append(parts, ".")
		rest = rest[1:]
	}

	for rest != "" {
		part := rest
		if at := strings.Index(rest, separator); at >= 0 {
			part, rest = rest[:at], rest[at+1:]
		} else {
			rest = ""
		}

		if part == "" || part == "." {
			continue
		}

		parts = append(parts, part)
	}

	return parts
}

// fromComponents joins parts back into a path.
func fromComponents(parts []string) string {
	path := ""
	for _, part := range parts {
		path = join(path, part)
	}

	return path
}

// join appends a part to a path, adding a separator between them only where
// one is needed.
//
// Joining an empty part therefore leaves a path with a trailing separator,
// which is how a path is marked as a directory.
func join(path, part string) string {
	switch {
	case strings.HasPrefix(part, separator):
		return part
	case path == "", strings.HasSuffix(path, separator):
		return path + part
	default:
		return path + separator + part
	}
}

// parent returns the path without its final part, reporting false when the
// path has no part to remove.
func parent(path string) (string, bool) {
	parts := components(path)
	if len(parts) == 0 || parts[len(parts)-1] == separator {
		return "", false
	}

	return fromComponents(parts[:len(parts)-1]), true
}

// startsWith reports whether the path begins with all of the parts of the
// prefix.
func startsWith(path, prefix string) bool {
	parts, prefixParts := components(path), components(prefix)
	if len(prefixParts) > len(parts) {
		return false
	}

	for i, part := range prefixParts {
		if parts[i] != part {
			return false
		}
	}

	return true
}

// exists reports whether there is anything at the path, following links.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// trimStart removes every leading occurrence of the prefix from the text.
func trimStart(text, prefix string) string {
	if prefix == "" {
		return text
	}

	for strings.HasPrefix(text, prefix) {
		text = text[len(prefix):]
	}

	return text
}
