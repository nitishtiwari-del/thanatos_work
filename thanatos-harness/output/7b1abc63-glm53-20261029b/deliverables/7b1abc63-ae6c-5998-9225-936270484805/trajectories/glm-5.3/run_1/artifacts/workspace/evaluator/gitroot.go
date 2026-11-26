package evaluator

import "sync"

// gitRootHandler records the git roots (directories containing a ".git" entry) which have
// been encountered.
//
// This is an optimisation which lets frequent evaluations in the same or similar directory
// trees skip traversal of common ancestor directories, by jumping straight to the closest
// git root which has already been encountered.
type gitRootHandler struct {
	mu    sync.RWMutex
	roots []string
}

// record records a path as a git root, when a ".git" entry is present inside it.
//
// It reports whether the path is a git root.
func (h *gitRootHandler) record(gitRoot string) bool {
	if !existsPath(joinPath(gitRoot, localGitPath)) {
		// There's no git root path here, so we shouldn't record it.
		return false
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, root := range h.roots {
		if root == gitRoot {
			// This is a previously encountered root, no need to record it again.
			return true
		}
	}

	h.roots = append(h.roots, gitRoot)
	return true
}

// getClosest returns the closest known git root for the path.
//
// This only looks for already encountered git roots, and even when one is returned, doesn't
// guarantee another git root further up the directory tree won't be encountered.
func (h *gitRootHandler) getClosest(path string) (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var closest string
	found := false
	for _, root := range h.roots {
		if !startsWithPath(path, root) {
			continue
		}
		if !found || startsWithPath(root, closest) {
			closest, found = root, true
		}
	}

	return closest, found
}

// contains reports whether the given git root has been recorded.
func (h *gitRootHandler) contains(gitRoot string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, root := range h.roots {
		if root == gitRoot {
			return true
		}
	}
	return false
}

// getExcludePath returns the path to the local (git repository scoped - ".git/info/exclude")
// exclude file of a git root, when it has been recorded and exists.
func (h *gitRootHandler) getExcludePath(gitRoot string) (string, bool) {
	if !h.contains(gitRoot) {
		logWarnf("Local exclude path was requested for git root which has not been recorded: %s", displayPath(gitRoot))
		return "", false
	}

	excludeFile := joinPath(gitRoot, localGitExcludePath)
	if !existsPath(excludeFile) {
		return "", false
	}

	return excludeFile, true
}
