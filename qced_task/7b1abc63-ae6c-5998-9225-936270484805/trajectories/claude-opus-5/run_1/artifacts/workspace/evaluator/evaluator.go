// Package evaluator evaluates `.gitignore` files in a given directory and its
// parent directories.
//
// The full specification of the `.gitignore` format, along with the behaviour
// and hierarchy of `.gitignore` files, can be found in the
// [git documentation].
//
// [git documentation]: https://git-scm.com/docs/gitignore
package evaluator

import (
	"bytes"
	"sync"

	"github.com/ryanmab/ignored/internal/logfmt"
)

// Evaluator is an evaluator for `.gitignore` files in a given directory and
// its parent directories.
//
// The evaluator maintains an internal cache of parsed `.gitignore` files to
// optimize performance when evaluating multiple paths within the same
// directory structure.
//
// The full specification of the `.gitignore` format, along with the behaviour
// and hierarchy of `.gitignore` files, can be found in the [git documentation].
//
// An evaluator is safe for concurrent use, and is ready to use with an empty
// cache the moment it is created.
//
// [git documentation]: https://git-scm.com/docs/gitignore#_description
type Evaluator struct {
	// mu guards files.
	mu sync.Mutex

	// files is a map of previously parsed `.gitignore` files.
	//
	// This is an optimisation which allows the evaluator to avoid re-parsing
	// frequently accessed `.gitignore` files.
	files map[string]*File

	config configHandler

	root rootHandler
}

// NewEvaluator creates an evaluator with an empty cache.
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// IsIgnored evaluates whether an arbitrary path is ignored based on the
// `.gitignore` files in its directory and parent directories.
//
// It follows the precedence rules defined in the [git documentation] and
// returns true if the path is ignored, and false otherwise.
//
// [git documentation]: https://git-scm.com/docs/gitignore#_description
func (e *Evaluator) IsIgnored(path string) bool {
	// Patterns read from a `.gitignore` file in the same directory as the
	// path, or in any parent directory (up to the top-level of the working
	// tree).
	gitRoot, hasGitRoot, ignored, matched := e.evaluateGitignoreFiles(path)
	if matched {
		logDebug("%s is ignored by .gitignore: %t", logfmt.Display(path), ignored)

		return ignored
	}

	// Patterns read from `$GIT_DIR/info/exclude`.
	if hasGitRoot {
		if ignored, matched := e.evaluateLocalExcludeFile(gitRoot, path); matched {
			return ignored
		}
	}

	// Patterns read from the file specified by the configuration variable
	// `core.excludesFile`.
	if ignored, matched := e.evaluateGlobalExcludeFile(gitRoot, hasGitRoot, path); matched {
		return ignored
	}

	return false
}

// evaluateGitignoreFiles evaluates the repository's `.gitignore` files to
// determine if a given file or path is ignored.
//
// This is the first of three methods of ignoring files in git, and follows the
// precedence rules defined in the [git documentation].
//
// During traversal it also records the closest relative git root (a directory
// containing a `.git`), which is beneficial for the second evaluation method -
// which is an ignore file listed in the git root (`.git/info/exclude`).
//
// The last result reports whether the path was matched in at least one
// `.gitignore` file, and is false when no `.gitignore` file matched the path in
// either direction.
//
// [git documentation]: https://git-scm.com/docs/gitignore#_description
func (e *Evaluator) evaluateGitignoreFiles(path string) (gitRoot string, hasGitRoot, ignored, matched bool) {
	gitRoot, hasGitRoot = e.root.closest(path)

	parts := components(path)
	offset := 1
	if hasGitRoot {
		offset = len(components(gitRoot))
	}

	isInGitRoot := hasGitRoot

	for i := offset; i < len(parts); i++ {
		basePath := fromComponents(parts[:i])

		if e.root.record(basePath) && (!hasGitRoot || gitRoot != basePath) {
			// We've encountered this git root for the first time, we need to
			// update our list of encountered git roots. We also might already
			// be in a git root (i.e. `.git` in a subdirectory of another git
			// root), in which case we need to reset our current ignored
			// decision.
			if isInGitRoot {
				// We've reached _another_ git root, even though we're already
				// in a git root (i.e. a repo inside a repo). We should reset
				// our current ignored decision.
				ignored, matched = false, false

				logDebug("Encountered recursive git root at: %s", logfmt.Display(basePath))
			} else {
				isInGitRoot = true

				logDebug("Encountered git root at: %s", logfmt.Display(basePath))
			}

			// Update the closest git root as we've now encountered one we
			// previously didn't know about.
			gitRoot, hasGitRoot = basePath, true
		} else if !isInGitRoot {
			// We've still not reached a git root (i.e. a `.git` folder).
			// Conforming to git's semantics this means any `.gitignore` files
			// don't apply.
			continue
		}

		potentialGitignore := join(basePath, gitignoreFile)

		gitignore, found, err := e.getOrParseGitignore("", false, potentialGitignore)
		if err != nil {
			logError(
				"Failed to read .gitignore file at %s: %s",
				logfmt.Display(potentialGitignore),
				errorDebug(err),
			)

			continue
		}
		if !found {
			continue
		}

		// The path of the part of the path reached so far, marked as a
		// directory by a trailing separator.
		parentPath := join(fromComponents(parts[:i+1]), "")

		if ignoredParent, matchedParent := gitignore.IsIgnored(parentPath); matchedParent && ignoredParent {
			// Git doesn't list excluded directories for performance reasons, so
			// any patterns on contained files have no effect, no matter where
			// they are defined.
			//
			// In other words, despite keep.me being explicitly not ignored in
			// the example below, the vendor directory is still ignored, which
			// causes keep.me to be ignored as well:
			//
			//	vendor/
			//	!vendor/keep.me
			logDebug(
				"%s is ignored so %s is ignored by association.",
				logfmt.Display(parentPath),
				logfmt.Display(path),
			)

			return gitRoot, hasGitRoot, true, true
		}

		if result, resultMatched := gitignore.IsIgnored(path); resultMatched {
			// Patterns in the higher level files are overridden by those in
			// lower level files down to the directory containing the file.
			//
			// We _have to_ check patterns in the higher levels _first_ because
			// they might ignore whole directories which will prevent
			// evaluations in the lower levels from having any effect.
			ignored, matched = result, true
		}
	}

	return gitRoot, hasGitRoot, ignored, matched
}

// evaluateLocalExcludeFile evaluates the repository's `.git/info/exclude`
// located at the root of the working tree.
//
// This is the second of three methods of ignoring files in git, and follows
// the precedence rules defined in the [git documentation].
//
// The second result reports whether the path was matched in
// `.git/info/exclude`, and is false when the path was not listed.
//
// [git documentation]: https://git-scm.com/docs/gitignore#_description
func (e *Evaluator) evaluateLocalExcludeFile(gitRoot, path string) (bool, bool) {
	excludeFile, hasExcludeFile := e.root.excludePath(gitRoot)
	if !hasExcludeFile {
		return false, false
	}

	gitignore, found, err := e.getOrParseGitignore(gitRoot, true, excludeFile)
	if err != nil {
		logError(
			"Failed to read .gitignore file at %s: %s",
			logfmt.Display(excludeFile),
			errorDebug(err),
		)

		return false, false
	}

	if found {
		if ignored, matched := gitignore.IsIgnored(path); matched {
			logDebug(
				"%s is ignored by %s: %t",
				logfmt.Display(excludeFile),
				logfmt.Display(path),
				ignored,
			)

			return ignored, true
		}
	}

	return false, false
}

// evaluateGlobalExcludeFile evaluates the user's global `.gitignore` file
// (located by default at `$XDG_CONFIG_HOME/git/ignore`, or if
// `$XDG_CONFIG_HOME` is either not set or empty, `$HOME/.config/git/ignore`,
// and customised using `core.excludesfile` in the global git configuration).
//
// This is the third of three methods of ignoring files in git, and follows the
// precedence rules defined in the [gitignore documentation] along with the git
// config rules defined in the [git config documentation].
//
// The second result reports whether the path was matched in the global git
// ignore file, and is false when the path was not listed.
//
// [gitignore documentation]: https://git-scm.com/docs/gitignore#_description
// [git config documentation]: https://git-scm.com/docs/git-config#FILES
func (e *Evaluator) evaluateGlobalExcludeFile(gitRoot string, hasGitRoot bool, path string) (bool, bool) {
	excludeFile, hasExcludeFile, err := e.config.globalExcludePath()
	if err != nil || !hasExcludeFile {
		return false, false
	}

	gitignore, found, err := e.getOrParseGitignore(gitRoot, hasGitRoot, excludeFile)
	if err != nil {
		logError(
			"Failed to read global .gitignore file at %s: %s",
			logfmt.QuoteOptionalPath(excludeFile, true),
			errorDebug(err),
		)

		return false, false
	}

	if found {
		if ignored, matched := gitignore.IsIgnored(path); matched {
			logDebug(
				"%s is ignored by %s: %t",
				logfmt.Display(path),
				logfmt.QuoteOptionalPath(excludeFile, true),
				ignored,
			)

			return ignored, true
		}
	}

	return false, false
}

// getOrParseGitignore parses a `.gitignore` file at the given path, or returns
// a cached version if it has already been parsed and hasn't changed since.
//
// Optionally, a base path overrides the path which all glob patterns defined
// inside the file should be relative to.
//
// When no base path is provided, the base path is assumed to be relative to
// the file being read. This is fine for regular `.gitignore` files, however,
// when dealing with both global exclude files and git root exclude files, the
// base path provided will be the closest git root, not the file itself.
//
// The second result reports whether there was a file to parse at all.
func (e *Evaluator) getOrParseGitignore(basePath string, hasBasePath bool, potentialGitignore string) (*File, bool, error) {
	if !exists(potentialGitignore) {
		return nil, false, nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	checksum, content, err := computeChecksum(potentialGitignore)
	if err != nil {
		return nil, false, &FileError{File: potentialGitignore, Err: err}
	}

	if existing, ok := e.files[potentialGitignore]; ok && bytes.Equal(existing.Checksum, checksum) {
		return existing, true, nil
	}

	// We've either never encountered this file before, or we've parsed it
	// before but the content has changed, so we need to parse it from scratch.
	gitignore, err := readGitignore(basePath, hasBasePath, potentialGitignore, content, checksum)
	if err != nil {
		return nil, false, err
	}

	if e.files == nil {
		e.files = map[string]*File{}
	}
	e.files[potentialGitignore] = gitignore

	return gitignore, true, nil
}
