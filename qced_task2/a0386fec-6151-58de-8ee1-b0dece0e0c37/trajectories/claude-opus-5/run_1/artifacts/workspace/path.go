package twig

import (
	"errors"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"syscall"
)

// parsePath generates the canonical version of a path, expanding namespaces
// and resolving relative paths.
func parsePath(t *Template, rawFile jsValue) string {
	namespaces := t.options.namespaces
	var file jsValue = ""
	if truthy(rawFile) {
		file = rawFile
	}

	if namespaces != nil {
		expanded := expandNamespaceValue(namespaces, file)
		if !strictEquals(expanded, file) {
			return toStringValue(expanded)
		}
	}

	return relativePath(t, file)
}

func expandNamespaceValue(namespaces map[string]string, file jsValue) jsValue {
	s, ok := file.(string)
	if !ok {
		panic(typeError("path.replace is not a function"))
	}
	return expandNamespace(namespaces, s)
}

// expandNamespace replaces a leading namespace reference with its path.
func expandNamespace(namespaces map[string]string, path string) string {
	identifiers := make([]string, 0, len(namespaces))
	for name := range namespaces {
		identifiers = append(identifiers, name)
	}
	sort.Strings(identifiers)

	joined := strings.Join(identifiers, "|")
	pattern, err := regexp.Compile(`^(?:@(` + joined + `)/|(` + joined + `)::)`)
	if err != nil {
		panic(&thrown{name: "SyntaxError",
			message: "Invalid regular expression: /^(?:@(" + joined + ")/|(" + joined + ")::)/"})
	}

	m := pattern.FindStringSubmatchIndex(path)
	if m == nil {
		return path
	}
	groups := indexToGroups(path, m)

	identifier := groups[2].s
	if groups[1].ok {
		identifier = groups[1].s
	}

	replacement, ok := namespaces[identifier]
	if !ok {
		replacement = "undefined"
	}

	return replacement + "/" + path[m[1]:]
}

// relativePath generates the canonical version of a path relative to the
// template it is referenced from.
func relativePath(t *Template, rawFile jsValue) string {
	var base string
	sepChr := "/"
	newPath := []string{}

	fileStr, fileIsString := rawFile.(string)

	switch {
	case t.hasURL:
		if !t.hasBase {
			base = t.url
		} else {
			base = reTrailingSlash.ReplaceAllString(t.base, "$1/")
		}
	case t.hasPath:
		if !fileIsString {
			panic(typeError("file.replace is not a function"))
		}
		sep := "/"
		if t.hasBase && !reRelativePrefix.MatchString(fileStr) {
			fileStr = replaceFirst(fileStr, t.base, "")
			base = t.base + sep
		} else {
			base = normalizePath(t.path)
		}
		base = replaceFirst(base, sep+sep, sep)
		sepChr = sep
	case (t.hasName || t.hasID) && t.method != "" && t.method != "fs" && t.method != "ajax":
		switch {
		case t.hasBase:
			base = t.base
		case t.hasName:
			base = t.name
		default:
			base = t.id
		}
	default:
		throwTwig("Cannot extend an inline template.")
	}

	if !fileIsString {
		panic(typeError("file.split is not a function"))
	}

	basePath := strings.Split(base, sepChr)
	basePath = basePath[:len(basePath)-1]
	basePath = append(basePath, strings.Split(fileStr, sepChr)...)

	for len(basePath) > 0 {
		val := basePath[0]
		basePath = basePath[1:]
		switch {
		case val == ".":
			// Ignored.
		case val == ".." && len(newPath) > 0 && newPath[len(newPath)-1] != "..":
			newPath = newPath[:len(newPath)-1]
		default:
			newPath = append(newPath, val)
		}
	}

	return strings.Join(newPath, sepChr)
}

var (
	reTrailingSlash  = regexp.MustCompile(`([^/])$`)
	reRelativePrefix = regexp.MustCompile(`^\.{1,2}/`)
)

// normalizePath implements the POSIX path.normalize of Node.js.
func normalizePath(p string) string {
	if p == "" {
		return "."
	}
	isAbsolute := p[0] == '/'
	trailingSlash := strings.HasSuffix(p, "/")

	var parts []string
	for _, segment := range strings.Split(p, "/") {
		switch segment {
		case "", ".":
			continue
		case "..":
			if len(parts) > 0 && parts[len(parts)-1] != ".." {
				parts = parts[:len(parts)-1]
				continue
			}
			if !isAbsolute {
				parts = append(parts, "..")
			}
		default:
			parts = append(parts, segment)
		}
	}

	out := strings.Join(parts, "/")
	if out == "" {
		if isAbsolute {
			return "/"
		}
		if trailingSlash {
			return "./"
		}
		return "."
	}
	if isAbsolute {
		out = "/" + out
	}
	if trailingSlash {
		out += "/"
	}
	return out
}

// nodeErrnoInfo returns the error code and message Node.js reports for a
// filesystem error.
func nodeErrnoInfo(err error) (string, string) {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ENOENT:
			return "ENOENT", "no such file or directory"
		case syscall.ENOTDIR:
			return "ENOTDIR", "not a directory"
		case syscall.EACCES:
			return "EACCES", "permission denied"
		case syscall.EISDIR:
			return "EISDIR", "is a directory"
		case syscall.ELOOP:
			return "ELOOP", "too many symbolic links encountered"
		case syscall.ENAMETOOLONG:
			return "ENAMETOOLONG", "file name too long"
		}
		return strings.ToUpper(errno.Error()), errno.Error()
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "ENOENT", "no such file or directory"
	}
	if errors.Is(err, fs.ErrPermission) {
		return "EACCES", "permission denied"
	}
	return "UNKNOWN", err.Error()
}
