package evaluator

import (
	"sync"

	"github.com/ryanmab/ignored/internal/logfmt"
)

// rootHandler keeps track of the git roots an evaluator has encountered.
type rootHandler struct {
	mu sync.RWMutex

	// roots is a list of previously encountered git roots (directories with a
	// `.git` inside them).
	//
	// This is an optimisation which allows frequent evaluations in the
	// same/similar directory trees to skip traversal of the common ancestor
	// directories, by jumping straight to the commonest (already encountered)
	// git root.
	roots []string
}

// record records a given path as a git root, if the `.git` path is present.
//
// It returns true if the path is a valid git root. Otherwise false will be
// returned.
func (h *rootHandler) record(root string) bool {
	if !exists(join(root, localGitPath)) {
		// There's no git root path here, so we shouldn't record it.
		return false
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, known := range h.roots {
		if known == root {
			// This is a previously encountered root, no need to record it
			// again.
			return true
		}
	}

	h.roots = append(h.roots, root)

	return true
}

// closest gets the closest known git root.
//
// This _only_ looks for already encountered git roots, and even when one is
// returned, doesn't guarantee another git root further down the directory tree
// won't be encountered (i.e. a `.git` where there is a `.git` in a parent
// directory).
func (h *rootHandler) closest(path string) (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	match, found := "", false
	for _, root := range h.roots {
		if !startsWith(path, root) {
			continue
		}

		if !found || startsWith(root, match) {
			match, found = root, true
		}
	}

	return match, found
}

// excludePath gets the path to the local (git repository scoped -
// `.git/info/exclude`) exclude path.
//
// This path contains a regular `.gitignore` formatted file with patterns for
// files to ignore in the repository.
func (h *rootHandler) excludePath(root string) (string, bool) {
	h.mu.RLock()
	known := false
	for _, recorded := range h.roots {
		if recorded == root {
			known = true
			break
		}
	}
	h.mu.RUnlock()

	if !known {
		logWarn(
			"Local exclude path was requested for git root which has not been recorded: %s",
			logfmt.Display(root),
		)

		return "", false
	}

	exclude := join(root, localGitExcludePath)
	if !exists(exclude) {
		return "", false
	}

	return exclude, true
}
