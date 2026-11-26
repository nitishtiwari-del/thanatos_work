package nunjucks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Source is the source of one template as a loader returns it.
type Source struct {
	// Src is the template text.
	Src string
	// Path is where the template was found; it appears in error messages.
	Path string
	// NoCache asks the environment not to remember the compiled template.
	NoCache bool
}

// Loader finds templates by name.
type Loader interface {
	// GetSource returns the source of the named template, or a nil source
	// when this loader does not have it. An error reports a template that
	// exists but could not be read.
	GetSource(name string) (*Source, error)
}

// RelativeLoader is a loader that can resolve a template name against the
// template that refers to it.
type RelativeLoader interface {
	// IsRelative reports whether a name is relative to another template.
	IsRelative(name string) bool
	// Resolve turns a relative name into one this loader can find.
	Resolve(from, to string) string
}

// FileSystemLoader loads templates from a list of directories.
type FileSystemLoader struct {
	searchPaths []string
	noCache     bool
}

// NewFileSystemLoader returns a loader searching the given directories, or
// the current directory when none are given.
func NewFileSystemLoader(searchPaths ...string) *FileSystemLoader {
	paths := make([]string, 0, len(searchPaths))
	for _, p := range searchPaths {
		paths = append(paths, filepath.Clean(p))
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	return &FileSystemLoader{searchPaths: paths}
}

// SetNoCache asks the environment to reread the templates of this loader
// every time they are rendered.
func (l *FileSystemLoader) SetNoCache(noCache bool) { l.noCache = noCache }

// GetSource reads the named template from the first search directory that
// holds it. Names that reach outside a search directory are not found.
func (l *FileSystemLoader) GetSource(name string) (*Source, error) {
	fullpath := ""
	for _, searchPath := range l.searchPaths {
		basePath := resolvePath(searchPath)
		p := resolveFrom(searchPath, name)

		// Only the search directory and anything under it may be read.
		if strings.HasPrefix(p, basePath) && fileExists(p) {
			fullpath = p
			break
		}
	}

	if fullpath == "" {
		return nil, nil
	}

	data, err := os.ReadFile(fullpath)
	if err != nil {
		if info, statErr := os.Stat(fullpath); statErr == nil && info.IsDir() {
			return nil, fmt.Errorf("EISDIR: illegal operation on a directory, read")
		}
		return nil, err
	}

	return &Source{Src: string(data), Path: fullpath, NoCache: l.noCache}, nil
}

// IsRelative reports whether the name is relative to the template that refers
// to it.
func (l *FileSystemLoader) IsRelative(name string) bool {
	return strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../")
}

// Resolve resolves a relative name against the path of the template that
// refers to it.
func (l *FileSystemLoader) Resolve(from, to string) string {
	return resolveFrom(filepath.Dir(from), to)
}

// resolvePath makes a path absolute and clean, like path.resolve does.
func resolvePath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return abs
}

// resolveFrom resolves a name against a directory, keeping it as it is when
// it is already absolute, like path.resolve does with two arguments.
func resolveFrom(base, name string) string {
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	return resolvePath(filepath.Join(base, name))
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
