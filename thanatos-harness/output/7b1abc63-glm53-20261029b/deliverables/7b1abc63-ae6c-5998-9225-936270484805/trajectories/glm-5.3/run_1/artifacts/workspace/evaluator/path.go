package evaluator

import (
	"os"
	"strings"
)

// This file implements the path handling semantics of the original implementation: paths
// are separated by "/", repeated separators are ignored, trailing separators are ignored,
// "." components are normalized away (except a leading one), and ".." components are kept.

// pathComponent is a component of a path, with the byte range it occupies.
type pathComponent struct {
	start int
	end   int
}

// componentList returns the components of the path, with their byte ranges. An absolute
// path starts with the root component, and a relative path starting with "." starts with a
// current directory component.
func componentList(path string) []pathComponent {
	var components []pathComponent

	bodyStart := 0
	if strings.HasPrefix(path, "/") || includeCurDir(path) {
		components = append(components, pathComponent{start: 0, end: 1})
		bodyStart = 1
	}

	for offset := bodyStart; offset < len(path); {
		segment := path[offset:]
		if index := strings.IndexByte(segment, '/'); index >= 0 {
			segment = segment[:index]
		}
		if segment != "" && segment != "." {
			components = append(components, pathComponent{start: offset, end: offset + len(segment)})
		}
		offset += len(segment) + 1
	}

	return components
}

// includeCurDir reports whether a relative path starts with a current directory component.
func includeCurDir(path string) bool {
	if strings.HasPrefix(path, "/") || !strings.HasPrefix(path, ".") {
		return false
	}
	return len(path) == 1 || path[1] == '/'
}

// pathComponents returns the components of the path, in order.
func pathComponents(path string) []string {
	list := componentList(path)
	components := make([]string, len(list))
	for i, component := range list {
		components[i] = path[component.start:component.end]
	}
	return components
}

// countComponents returns the number of components of the path.
func countComponents(path string) int {
	return len(componentList(path))
}

// joinComponents joins components back into a path.
func joinComponents(components []string) string {
	var path string
	for _, component := range components {
		path = joinPath(path, component)
	}
	return path
}

// joinPath appends a path to a base path. An absolute path replaces the base, and an empty
// base is replaced.
func joinPath(base, path string) string {
	if strings.HasPrefix(path, "/") || base == "" {
		return path
	}
	if strings.HasSuffix(base, "/") {
		return base + path
	}
	return base + "/" + path
}

// parentOf returns the parent of the path, and whether there is one. The parent of a path
// with a single component is the empty path, and a path which is only a root has none.
func parentOf(path string) (string, bool) {
	components := componentList(path)
	if len(components) == 0 {
		return "", false
	}

	last := components[len(components)-1]
	if last.end-last.start == 1 && path[last.start] == '/' {
		// The root is not a component which can be removed, so such paths have no parent.
		return "", false
	}

	return trimRightComponents(path[:last.start]), true
}

// trimRightComponents removes trailing separators and current directory components, keeping
// the root and a leading current directory.
func trimRightComponents(path string) string {
	for {
		bodyStart := 0
		if strings.HasPrefix(path, "/") || includeCurDir(path) {
			bodyStart = 1
		}
		if len(path) <= bodyStart {
			return path
		}

		body := path[bodyStart:]
		segment := body
		separator := strings.LastIndexByte(body, '/')
		if separator >= 0 {
			segment = body[separator+1:]
		}
		if segment != "" && segment != "." {
			return path
		}

		path = path[:len(path)-len(segment)]
		if separator >= 0 {
			path = path[:len(path)-1]
		}
	}
}

// startsWithPath reports whether the path starts with the base path, comparing components.
func startsWithPath(path, base string) bool {
	pathParts := pathComponents(path)
	baseParts := pathComponents(base)
	if len(baseParts) > len(pathParts) {
		return false
	}
	for i, base := range baseParts {
		if pathParts[i] != base {
			return false
		}
	}
	return true
}

// trimStartMatches repeatedly removes a prefix from a string.
func trimStartMatches(s, prefix string) string {
	if prefix == "" {
		return s
	}
	for strings.HasPrefix(s, prefix) {
		s = s[len(prefix):]
	}
	return s
}

// existsPath reports whether a path exists, following links.
func existsPath(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
