package nunjucks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFileSystemLoader checks what a loader finds and what it refuses.
func TestFileSystemLoader(t *testing.T) {
	loader := NewFileSystemLoader(templatesPath)

	src, err := loader.GetSource("item.njk")
	if err != nil {
		t.Fatalf("GetSource: %v", err)
	}
	if src == nil {
		t.Fatal("item.njk was not found")
	}
	if !strings.Contains(src.Src, "showing") {
		t.Errorf("unexpected source %q", src.Src)
	}
	if !filepath.IsAbs(src.Path) {
		t.Errorf("the path %q is not absolute", src.Path)
	}

	// A name that does not exist is not an error.
	if src, err := loader.GetSource("does-not-exist.njk"); err != nil || src != nil {
		t.Errorf("got %v, %v, want no source and no error", src, err)
	}

	// A name that climbs out of the search directory is not found.
	if src, err := loader.GetSource("../../package.json"); err != nil || src != nil {
		t.Errorf("directory traversal was allowed: %v, %v", src, err)
	}
}

// TestFileSystemLoaderDefaultsToWorkingDirectory checks the directory a loader
// without search paths reads from.
func TestFileSystemLoaderDefaultsToWorkingDirectory(t *testing.T) {
	loader := NewFileSystemLoader()
	src, err := loader.GetSource("tests/templates/item.njk")
	if err != nil {
		t.Fatalf("GetSource: %v", err)
	}
	if src == nil {
		t.Fatal("the template was not found")
	}
}

// TestLoaderError checks that a template that cannot be read is reported.
func TestLoaderError(t *testing.T) {
	env := New(DefaultOptions(), NewFileSystemLoader(templatesPath))
	// A directory exists but cannot be read as a template.
	_, err := env.Render("relative", NewContext())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "illegal operation on a directory") {
		t.Errorf("got %q", err)
	}
}

// TestSearchPathOrder checks that the first search directory holding a
// template wins.
func TestSearchPathOrder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "item.njk"), []byte("first"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	env := New(DefaultOptions(), NewFileSystemLoader(dir, templatesPath))
	got, err := env.Render("item.njk", NewContext())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if got != "first" {
		t.Errorf("got %q, want %q", got, "first")
	}
}

// TestNoCacheRereadsTemplates checks the option that forgets templates.
func TestNoCacheRereadsTemplates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.html")
	if err := os.WriteFile(path, []byte("{{ name }}"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	loader := NewFileSystemLoader(dir)
	loader.SetNoCache(true)
	env := New(DefaultOptions(), loader)
	ctx := NewContext()
	ctx.Set("name", "foo")

	if got, err := env.Render("test.html", ctx); err != nil || got != "foo" {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := os.WriteFile(path, []byte("{{ name }}-changed"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got, err := env.Render("test.html", ctx); err != nil || got != "foo-changed" {
		t.Errorf("got %q, %v, want %q", got, err, "foo-changed")
	}
}

// TestCachedTemplatesKeepTheirFirstSource checks that templates are kept
// unless the loader asks otherwise.
func TestCachedTemplatesKeepTheirFirstSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.html")
	if err := os.WriteFile(path, []byte("{{ name }}"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	env := New(DefaultOptions(), NewFileSystemLoader(dir))
	ctx := NewContext()
	ctx.Set("name", "foo")

	if got, err := env.Render("test.html", ctx); err != nil || got != "foo" {
		t.Fatalf("got %q, %v", got, err)
	}
	if err := os.WriteFile(path, []byte("{{ name }}-changed"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got, err := env.Render("test.html", ctx); err != nil || got != "foo" {
		t.Errorf("got %q, %v, want the first source", got, err)
	}
}
