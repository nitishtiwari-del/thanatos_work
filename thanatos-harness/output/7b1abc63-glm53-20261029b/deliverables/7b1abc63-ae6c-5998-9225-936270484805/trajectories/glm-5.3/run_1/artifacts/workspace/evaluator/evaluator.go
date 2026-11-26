// Package evaluator evaluates whether arbitrary paths are ignored by the ".gitignore"
// rules in a given directory and its parent directories.
//
// The full specification of the ".gitignore" format, along with the behaviour and
// hierarchy of ".gitignore" files, can be found in the
// [git documentation](https://git-scm.com/docs/gitignore).
package evaluator

import (
	"sync"
)

// Evaluator evaluates ".gitignore" files in a given directory and its parent directories.
//
// The evaluator maintains an internal cache of parsed ".gitignore" files to optimise
// performance when evaluating multiple paths within the same directory structure.
//
// An Evaluator is safe for concurrent use by multiple goroutines.
type Evaluator struct {
	// files is a map of previously parsed ".gitignore" files.
	//
	// This is an optimisation which allows the evaluator to avoid re-parsing frequently
	// accessed ".gitignore" files.
	files fileCache

	config gitConfigHandler

	root gitRootHandler
}

// fileCache caches the parsed ".gitignore" files by their path.
type fileCache struct {
	mu      sync.Mutex
	entries map[string]*File
}

// NewEvaluator creates an Evaluator with empty caches.
func NewEvaluator() *Evaluator {
	return &Evaluator{files: fileCache{entries: map[string]*File{}}}
}

// IsIgnored evaluates whether an arbitrary path is ignored, based on the ".gitignore" files
// in its directory and parent directories.
//
// IsIgnored follows the precedence rules defined in the
// [git documentation](https://git-scm.com/docs/gitignore#_description), returning true if
// the path is ignored, and false otherwise.
func (e *Evaluator) IsIgnored(path string) bool {
	// Patterns read from a ".gitignore" file in the same directory as the path, or in any
	// parent directory (up to the top-level of the working tree).
	gitRoot, ignored, matched := e.evaluateGitignoreFiles(path)
	if matched {
		logDebugf("%s is ignored by .gitignore: %t", displayPath(path), ignored)
		return ignored
	}

	// Patterns read from "$GIT_DIR/info/exclude".
	if gitRoot != "" {
		if ignored, matched := e.evaluateLocalGitExcludeFile(gitRoot, path); matched {
			return ignored
		}
	}

	// Patterns read from the file specified by the configuration variable
	// "core.excludesFile".
	if ignored, matched := e.evaluateGlobalGitExcludeFile(gitRoot, path); matched {
		return ignored
	}

	return false
}

// evaluateGitignoreFiles evaluates the repository's ".gitignore" files to determine if a
// given path is ignored.
//
// This is the first of three methods of ignoring files in git, and follows the precedence
// rules defined in the
// [git documentation](https://git-scm.com/docs/gitignore#_description).
//
// During traversal the closest git root (the directory containing a ".git" entry) is
// recorded, which is needed by the second evaluation method - the exclude file inside the
// git root (".git/info/exclude").
//
// matched reports whether the path was matched by any ".gitignore" file at all. Otherwise,
// ignored reports whether the path is ignored, which is false when the matching pattern is
// negated. The git root which was reached is returned alongside them.
func (e *Evaluator) evaluateGitignoreFiles(path string) (gitRoot string, ignored, matched bool) {
	closestGitRoot, found := e.root.getClosest(path)

	parts := pathComponents(path)

	offset := 1
	if found {
		offset = countComponents(closestGitRoot)
	}

	isInGitRoot := found

	for index := offset; index < len(parts); index++ {
		basePath := joinComponents(parts[:index])

		if e.root.record(basePath) && (!found || closestGitRoot != basePath) {
			// We've encountered this git root for the first time, so we need to update our
			// list of encountered git roots. We might already be in a git root (i.e. ".git"
			// in a subdirectory of another git root), in which case we need to reset our
			// current ignored decision.
			if isInGitRoot {
				// We've reached another git root, even though we're already in a git root
				// (i.e. a repository inside a repository). We should reset our current
				// ignored decision.
				matched, ignored = false, false

				logDebugf("Encountered recursive git root at: %s", displayPath(basePath))
			} else {
				isInGitRoot = true

				logDebugf("Encountered git root at: %s", displayPath(basePath))
			}

			// Update the closest git root as we've now encountered one we previously didn't
			// know about.
			closestGitRoot, found = basePath, true
		} else if !isInGitRoot {
			// We've still not reached a git root (i.e. a ".git" folder), which means any
			// ".gitignore" files don't apply.
			continue
		}

		potentialGitignore := joinPath(basePath, gitignoreFile)

		gitignoreFile, err := e.getOrParseGitignore("", false, potentialGitignore)
		if err != nil {
			logErrorf("Failed to read .gitignore file at %s: %s", displayPath(potentialGitignore), debugError(err))
			continue
		}
		if gitignoreFile == nil {
			continue
		}

		// The parent path, which includes the component at the current level. Because it is
		// joined with the empty path it always ends with a separator.
		parentPath := joinPath(joinComponents(parts[:index+1]), "")

		if parentIgnored, parentMatched := gitignoreFile.IsIgnored(parentPath); parentMatched && parentIgnored {
			// Git doesn't list excluded directories for performance reasons, so any
			// patterns on contained files have no effect, no matter where they are defined.
			//
			// In other words, despite "keep.me" being explicitly not ignored in the
			// example below, the "vendor" directory is still ignored, which causes
			// "keep.me" to be ignored as well:
			//
			//	vendor/
			//	!vendor/keep.me
			logDebugf("%s is ignored so %s is ignored by association.",
				displayPath(parentPath), displayPath(path))

			return closestGitRoot, true, true
		}

		if pathIgnored, pathMatched := gitignoreFile.IsIgnored(path); pathMatched {
			// Patterns in the higher level files are overridden by those in lower level
			// files down to the directory containing the file.
			//
			// We have to check patterns in the higher levels first because they might
			// ignore whole directories which will prevent evaluations in the lower levels
			// from having any effect.
			ignored, matched = pathIgnored, true
		}
	}

	return closestGitRoot, ignored, matched
}

// evaluateLocalGitExcludeFile evaluates the repository's ".git/info/exclude", located at
// the root of the working tree.
//
// This is the second of three methods of ignoring files in git, and follows the precedence
// rules defined in the
// [git documentation](https://git-scm.com/docs/gitignore#_description).
//
// matched reports whether the path was matched in ".git/info/exclude". Otherwise, ignored
// reports whether the path is ignored, which is false when the matching pattern is negated.
func (e *Evaluator) evaluateLocalGitExcludeFile(gitRoot, path string) (ignored, matched bool) {
	excludeFile, ok := e.root.getExcludePath(gitRoot)
	if !ok {
		return false, false
	}

	gitignoreFile, err := e.getOrParseGitignore(gitRoot, true, excludeFile)
	if err != nil {
		logErrorf("Failed to read .gitignore file at %s: %s", displayPath(excludeFile), debugError(err))
		return false, false
	}

	if gitignoreFile == nil {
		return false, false
	}

	if ignored, matched := gitignoreFile.IsIgnored(path); matched {
		logDebugf("%s is ignored by %s: %t", displayPath(excludeFile), displayPath(path), ignored)
		return ignored, true
	}

	return false, false
}

// evaluateGlobalGitExcludeFile evaluates the user's global ".gitignore" file (located by
// default at "$XDG_CONFIG_HOME/git/ignore", or "$HOME/.config/git/ignore" when
// "$XDG_CONFIG_HOME" is either not set or empty, and customised using
// "core.excludesfile" in the global git configuration).
//
// This is the third of three methods of ignoring files in git, and follows the precedence
// rules defined in the
// [git documentation](https://git-scm.com/docs/gitignore#_description), and the git
// config rules defined in the
// [git documentation](https://git-scm.com/docs/git-config#FILES).
//
// matched reports whether the path was matched in the global git ignore file. Otherwise,
// ignored reports whether the path is ignored, which is false when the matching pattern is
// negated.
func (e *Evaluator) evaluateGlobalGitExcludeFile(gitRoot, path string) (ignored, matched bool) {
	excludeFile, present, err := e.config.getGlobalGitExcludeFilePath()
	if err != nil || !present {
		return false, false
	}

	gitignoreFile, err := e.getOrParseGitignore(gitRoot, gitRoot != "", excludeFile)
	if err != nil {
		logErrorf("Failed to read global .gitignore file at %s: %s",
			debugPathOption(excludeFile, true), debugError(err))
		return false, false
	}

	if gitignoreFile == nil {
		return false, false
	}

	if ignored, matched := gitignoreFile.IsIgnored(path); matched {
		logDebugf("%s is ignored by %s: %t", displayPath(path), debugPathOption(excludeFile, true), ignored)
		return ignored, true
	}

	return false, false
}

// getOrParseGitignore parses a ".gitignore" file at the given path, or returns a cached
// version if it has already been parsed and hasn't changed since.
//
// Optionally, a base path can be given to override the path all glob patterns defined
// inside the file are relative to.
//
// When no base path is given, the base path is assumed to be relative to the file being
// read. This is fine for regular ".gitignore" files, however, when dealing with global
// exclude files, and git root exclude files, the base path is the closest git root, not
// the file itself.
//
// The returned file is nil when the file doesn't exist at all.
func (e *Evaluator) getOrParseGitignore(basePath string, hasBasePath bool, potentialGitignore string) (*File, error) {
	if !existsPath(potentialGitignore) {
		return nil, nil
	}

	e.files.mu.Lock()
	defer e.files.mu.Unlock()

	checksum, contents, err := readChecksum(potentialGitignore)
	if err != nil {
		return nil, &FileError{File: potentialGitignore, Err: err}
	}

	if cached, ok := e.files.entries[potentialGitignore]; ok {
		if stringsEqual(cached.Checksum, checksum) {
			// We've parsed this file before and the content hasn't changed, so the cached
			// version can be used.
			return cached, nil
		}

		// We've parsed this file before but the content has changed, so we need to re-parse
		// it from scratch.
		gitignoreFile, err := readGitignore(basePath, hasBasePath, potentialGitignore, contents, checksum)
		if err != nil {
			return nil, err
		}
		e.files.store(potentialGitignore, gitignoreFile)
		return gitignoreFile, nil
	}

	gitignoreFile, err := readGitignore(basePath, hasBasePath, potentialGitignore, contents, checksum)
	if err != nil {
		return nil, err
	}

	e.files.store(potentialGitignore, gitignoreFile)

	return gitignoreFile, nil
}

// store remembers the parsed file, keyed by its path.
func (c *fileCache) store(path string, file *File) {
	if c.entries == nil {
		c.entries = map[string]*File{}
	}
	c.entries[path] = file
}

// debugError renders an error as the original implementation's debug representation.
func debugError(err error) string {
	switch err := err.(type) {
	case *InvalidPatternError:
		return err.debug()
	case *InvalidRegexError:
		return err.debug()
	case *FileError:
		return err.debug()
	default:
		return debugStr(err.Error())
	}
}
