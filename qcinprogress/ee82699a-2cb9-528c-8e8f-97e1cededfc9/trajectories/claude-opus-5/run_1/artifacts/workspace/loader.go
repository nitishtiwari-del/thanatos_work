// The template loader, ported from chameleon/loader.py and
// chameleon/zpt/loader.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// Loader is chameleon.PageTemplateLoader.
type Loader struct {
	searchPath       []string
	defaultExtension string
	opts             Options
	registry         map[string]*Template
	textFile         bool
	mode             string
}

// NewPageTemplateLoader is PageTemplateLoader(search_path, default_extension,
// **options).
func NewPageTemplateLoader(searchPath []string, defaultExtension string, opts Options) *Loader {
	l := &Loader{
		searchPath: append([]string{}, searchPath...),
		opts:       opts,
		registry:   map[string]*Template{},
	}
	if defaultExtension != "" {
		l.defaultExtension = "." + strings.TrimLeft(defaultExtension, ".")
	}
	return l
}

// Load is loader.load(filename, format).
func (l *Loader) Load(filename, format string) (tpl *Template, err error) {
	defer guard(&err)
	text := false
	switch format {
	case "", "xml":
	case "text":
		text = true
	default:
		return nil, wrapError(py.KeyErrorV(py.NewStr(format)))
	}
	saved := l.textFile
	l.textFile = text
	t, err := l.loadTemplate(filename)
	l.textFile = saved
	if err != nil {
		return nil, wrapError(err)
	}
	return t, nil
}

// loadTemplate resolves a template spec and returns the template.
func (l *Loader) loadTemplate(spec string) (*Template, error) {
	key := spec
	if l.textFile {
		key = "text:" + spec
	}
	if t, ok := l.registry[key]; ok {
		return t, nil
	}
	resolved := strings.TrimSpace(spec)
	if l.defaultExtension != "" && !strings.Contains(resolved, ".") {
		resolved += l.defaultExtension
	}
	if !filepath.IsAbs(resolved) {
		found := false
		for _, path := range l.searchPath {
			candidate := filepath.Join(path, resolved)
			if _, err := os.Stat(candidate); err == nil {
				resolved = candidate
				found = true
				break
			}
		}
		if !found {
			return nil, py.ValueErrorf("Template not found: %s.", resolved)
		}
	}
	opts := l.opts
	opts.SearchPath = append([]string{}, l.searchPath...)
	var t *Template
	if l.textFile {
		t = NewPageTextTemplateFile(resolved, opts)
	} else {
		t = NewPageTemplateFile(resolved, opts)
	}
	l.registry[key] = t
	return t, nil
}
