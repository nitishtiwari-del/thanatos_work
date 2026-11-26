package evaluator

import (
	"bytes"
	"errors"
	"os"
	"os/user"
	"regexp"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/ryanmab/ignored/internal/logfmt"
)

// excludesFilePattern parses `core.excludesfile` from a global git config
// file.
//
// Ideally this would be a full INI parser with support for all the ways in
// which git config files can be formatted, but this regular expression should
// cover _most_ of the common cases.
//
// The whitespace it allows is any whitespace character rather than only the
// ASCII ones.
var excludesFilePattern = regexp.MustCompile(
	`(?i)excludesfile` + whitespace + `*=[` + whitespaceClass + `"]*(?P<path>[^` + whitespaceClass + `"]+)`,
)

const (
	// whitespaceClass holds the members of the whitespace character class.
	whitespaceClass = "\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000"

	// whitespace is the whitespace character class.
	whitespace = "[" + whitespaceClass + "]"
)

// errInvalidText reports content which was expected to be text.
var errInvalidText = errors.New("stream did not contain valid UTF-8")

// configFile is a parsed global git config file.
type configFile struct {
	// path is the path to the config file.
	//
	// In priority order, this path will be either:
	//
	//  1. `$XDG_CONFIG_HOME/git/config`
	//  2. `$HOME/.config/git/config`
	//  3. `$HOME/.gitconfig`
	path string

	// excludePath is the path to the exclude file defined in the config file,
	// and hasExcludePath reports whether the config file defined one.
	//
	// For example:
	//
	//	[core]
	//	excludesfile = some/path
	excludePath    string
	hasExcludePath bool

	// checksum is the checksum of the file content as it was when excludePath
	// was parsed, used for caching purposes.
	checksum []byte
}

// readGitConfig parses a global git config file and extracts the
// `excludesfile` config if present.
//
// If the path is not present the parsed file reports no exclude path. An error
// is returned when the git config file could not be read.
func readGitConfig(path string, content, checksum []byte) (*configFile, error) {
	if !utf8.Valid(content) {
		return nil, &FileError{File: path, Err: errInvalidText}
	}

	excludePath, hasExcludePath := "", false
	if matches := excludesFilePattern.FindAllStringSubmatch(string(content), -1); len(matches) > 0 {
		excludePath = matches[len(matches)-1][excludesFilePattern.SubexpIndex("path")]
		hasExcludePath = true
	}

	if logging() {
		logTrace(
			"Config file at %s defines core.excludesfile as: %s",
			logfmt.Display(path),
			logfmt.QuoteOptionalPath(excludePath, hasExcludePath),
		)
	}

	return &configFile{
		path:           path,
		excludePath:    excludePath,
		hasExcludePath: hasExcludePath,
		checksum:       checksum,
	}, nil
}

// configHandler caches the global git config files an evaluator has read.
type configHandler struct {
	mu    sync.RWMutex
	files map[string]*configFile
}

// globalExcludePath gets the global git exclude file path, defined either by
// default in `$XDG_CONFIG_HOME`/`$HOME` or explicitly set using
// `core.excludesfile` in a git config file.
//
// The second result reports whether a path could be determined at all, which
// it cannot be when the user has no home directory.
func (h *configHandler) globalExcludePath() (string, bool, error) {
	// When the `XDG_CONFIG_HOME` environment variable is not set or empty,
	// `$HOME/.config/` is used as `$XDG_CONFIG_HOME`.
	config, hasConfig := configDir()

	// Legacy `.gitconfig` files are stored in $HOME (`~/.gitconfig`).
	home, hasHome := homeDir()

	candidates := []struct {
		path    string
		present bool
	}{
		{join(config, globalGitConfigPath), hasConfig},
		{join(home, legacyGlobalGitConfigPath), hasHome},
	}

	for _, candidate := range candidates {
		if logging() {
			logDebug(
				"Attempting read of git config file potentially in: %s",
				logfmt.QuoteOptionalPath(candidate.path, candidate.present),
			)
		}

		if !candidate.present {
			continue
		}

		excludePath, hasExcludePath, done, err := h.excludePathFrom(candidate.path)
		if err != nil {
			return "", false, err
		}
		if done {
			return excludePath, hasExcludePath, nil
		}
	}

	// If `$XDG_CONFIG_HOME` is either not set or empty, `$HOME/.config/git/ignore`
	// is used instead.
	fallback := join(config, defaultGlobalGitExcludePath)

	if logging() {
		logDebug(
			"No valid core.excludesfile config found in any git config file. Using default path: %s",
			logfmt.QuoteOptionalPath(fallback, hasConfig),
		)
	}

	if !hasConfig {
		return "", false, nil
	}

	return fallback, true, nil
}

// excludePathFrom reads one git config file, returning the exclude path it
// sets.
//
// The answer is final when the config file was read from the cache, even if it
// set no exclude path, and when it was read from disk and set one. It is not
// final when the config file is missing, could not be parsed, or was read from
// disk without setting an exclude path, in which case the search carries on.
func (h *configHandler) excludePathFrom(path string) (excludePath string, isSet, final bool, err error) {
	h.mu.RLock()
	cached, isCached := h.files[path]

	checksum, content, err := computeChecksum(path)
	if err != nil {
		h.mu.RUnlock()

		if errors.Is(err, os.ErrNotExist) {
			// If the file doesn't exist, we can just continue to the next path
			// without error.
			return "", false, false, nil
		}

		// We couldn't read the file to compute the hash, so we can't move on
		// from here.
		return "", false, false, &FileError{File: path, Err: err}
	}

	if isCached && bytes.Equal(cached.checksum, checksum) {
		known, isKnown := cached.excludePath, cached.hasExcludePath
		h.mu.RUnlock()

		// We've already read this config file, so we can return what it said
		// and avoid any further work.
		if logging() {
			logDebug(
				"Using existing cached core.excludesfile set as: %s",
				logfmt.QuoteOptionalPath(known, isKnown),
			)
		}

		return known, isKnown, true, nil
	}
	h.mu.RUnlock()

	config, err := readGitConfig(path, content, checksum)
	if err != nil {
		// The config file could not be parsed, which is not fatal: the search
		// simply carries on to the next one.
		return "", false, false, nil
	}

	h.mu.Lock()
	if h.files == nil {
		h.files = map[string]*configFile{}
	}
	h.files[path] = config
	h.mu.Unlock()

	if !config.hasExcludePath {
		return "", false, false, nil
	}

	// We've found an exclude file in the config, we can return here and avoid
	// any further work.
	logDebug(
		"Git config file set core.excludesfile as: %s",
		logfmt.QuoteOptionalPath(config.excludePath, true),
	)

	return config.excludePath, true, true, nil
}

// homeDir returns the user's home directory, which is taken from the
// environment and otherwise from the user database.
func homeDir() (string, bool) {
	if home := os.Getenv("HOME"); home != "" {
		return home, true
	}

	// The environment is not set up, so fall back to asking for the home
	// directory of the user the process is running as.
	account, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return "", false
	}

	return account.HomeDir, true
}

// configDir returns the user's config directory, which is taken from the
// environment and otherwise defaults to a directory inside their home
// directory.
//
// A setting which is not valid UTF-8 is no setting at all.
func configDir() (string, bool) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" && utf8.ValidString(dir) {
		return dir, true
	}

	home, ok := homeDir()
	if !ok {
		return "", false
	}

	return join(home, ".config"), true
}
