package evaluator

import (
	"os"
	"os/user"
	"sync"
	"unicode"
	"unicode/utf8"
)

// This file locates and parses the global git config files, to find the global git exclude
// file ("core.excludesfile").

// configFile is a parsed global git config file.
type configFile struct {
	// path is the path of the config file.
	//
	// In priority order, this is either:
	//
	//  1. "$XDG_CONFIG_HOME/git/config"
	//  2. "$HOME/.config/git/config"
	//  3. "$HOME/.gitconfig"
	path string

	// excludeFilePath is the path to the exclude file defined in the config file, when
	// present.
	excludeFilePath string
	// hasExcludeFilePath records whether the config file defines an exclude file.
	hasExcludeFilePath bool

	// checksum is the checksum of the file content as it was when the exclude file path
	// was parsed, used for caching purposes.
	checksum []byte
}

// gitConfigHandler caches the parsed global git config files.
type gitConfigHandler struct {
	mu      sync.RWMutex
	configs map[string]configFile
}

// getGlobalGitExcludeFilePath returns the path of the global git exclude file, which is
// defined either by "core.excludesfile" in the global git config file, or by the default
// path inside the user's configuration directory.
//
// The returned flag reports whether a path was found at all, which it always is when the
// user's home directory can be determined.
func (h *gitConfigHandler) getGlobalGitExcludeFilePath() (string, bool, error) {
	// The config file inside the configuration directory takes priority over the legacy
	// config file in the home directory.
	xdgConfigPath, xdgConfigPresent := globalConfigPath()
	legacyConfigPath, legacyConfigPresent := legacyGlobalConfigPath()
	candidates := []struct {
		path    string
		present bool
	}{
		{path: xdgConfigPath, present: xdgConfigPresent},
		{path: legacyConfigPath, present: legacyConfigPresent},
	}

	for _, candidate := range candidates {
		logDebugf("Attempting read of git config file potentially in: %s", debugPathOption(candidate.path, candidate.present))
		if !candidate.present {
			continue
		}

		h.mu.RLock()
		cached, cachedOk := h.configs[candidate.path]
		h.mu.RUnlock()

		checksum, content, err := readChecksum(candidate.path)
		if err != nil {
			if isNotFound(err) {
				// If the file doesn't exist, we can just continue to the next path without
				// error.
				continue
			}
			// We couldn't read the file to compute the hash, so we can't move on from here.
			return "", false, &FileError{File: candidate.path, Err: err}
		}

		if cachedOk && stringsEqual(cached.checksum, checksum) {
			// We've found an exclude file in the config, we can return here and avoid any
			// further work.
			logDebugf("Using existing cached core.excludesfile set as: %s",
				debugPathOption(cached.excludeFilePath, cached.hasExcludeFilePath))

			return cached.excludeFilePath, cached.hasExcludeFilePath, nil
		}

		file, err := readGitConfig(candidate.path, string(content), checksum)
		if err != nil {
			// Config files which can't be read are skipped, so that the next candidate path
			// is still considered.
			continue
		}

		h.mu.Lock()
		if h.configs == nil {
			h.configs = map[string]configFile{}
		}
		h.configs[candidate.path] = file
		h.mu.Unlock()

		if file.hasExcludeFilePath {
			// We've found an exclude file in the config, we can return here and avoid any
			// further work.
			logDebugf("Git config file set core.excludesfile as: %s",
				debugPathOption(file.excludeFilePath, true))

			return file.excludeFilePath, true, nil
		}
	}

	// If "$XDG_CONFIG_HOME" is either not set or empty, "$HOME/.config/git/ignore" is
	// used instead.
	defaultPath, defaultPresent := globalExcludePath()

	logDebugf("No valid core.excludesfile config found in any git config file. Using default path: %s",
		debugPathOption(defaultPath, defaultPresent))

	return defaultPath, defaultPresent, nil
}

// readGitConfig parses a global git config file and extracts the "excludesfile" value, when
// present.
//
// The last matching definition in the file wins, as with the original implementation.
func readGitConfig(path string, contents string, checksum []byte) (configFile, error) {
	if !utf8.ValidString(contents) {
		// Config files are read as text, so files which are not valid UTF-8 cannot be read.
		return configFile{}, &FileError{File: path, Err: &utf8Error{}}
	}

	excludePath, present := lastExcludesFile(contents)

	logTracef("Config file at %s defines core.excludesfile as: %s",
		displayPath(path), debugPathOption(excludePath, present))

	return configFile{
		path:               path,
		excludeFilePath:    excludePath,
		hasExcludeFilePath: present,
		checksum:           checksum,
	}, nil
}

// utf8Error reports content which is not valid UTF-8.
type utf8Error struct{}

// Error implements the error interface with the message of the original implementation.
func (e *utf8Error) Error() string {
	return "stream did not contain valid UTF-8"
}

// lastExcludesFile returns the path defined by the last "core.excludesfile" definition in
// the given git config file contents.
//
// The definition is found the same way the original implementation finds it: the
// case insensitive pattern "excludesfile" followed by any whitespace, "=", any number of
// whitespace or quotes, and then the path, which is everything up to the next whitespace
// or quote.
func lastExcludesFile(contents string) (string, bool) {
	runes := []rune(contents)

	var path string
	found := false

	for offset := 0; offset < len(runes); {
		match, pathStart, pathEnd, ok := matchExcludesFile(runes, offset)
		if !ok {
			offset++
			continue
		}
		path, found = string(runes[pathStart:pathEnd]), true
		offset = match
	}

	return path, found
}

// matchExcludesFile attempts to match an "excludesfile" definition starting at the given
// rune offset. It returns the offset the whole match ends at, the offsets of the path, and
// whether the definition matched.
func matchExcludesFile(runes []rune, offset int) (end int, pathStart int, pathEnd int, ok bool) {
	keyword := []rune("excludesfile")

	// "excludesfile", ignoring case.
	for i, char := range keyword {
		if offset+i >= len(runes) || foldASCII(runes[offset+i]) != foldASCII(char) {
			return 0, 0, 0, false
		}
	}
	offset += len(keyword)

	// Any amount of whitespace.
	for offset < len(runes) && unicode.IsSpace(runes[offset]) {
		offset++
	}

	// The "=" separating the key from the value.
	if offset >= len(runes) || runes[offset] != '=' {
		return 0, 0, 0, false
	}
	offset++

	// Any amount of whitespace and quotes.
	for offset < len(runes) && (unicode.IsSpace(runes[offset]) || runes[offset] == '"') {
		offset++
	}

	// The path itself, which runs up to the next whitespace or quote.
	pathStart = offset
	for offset < len(runes) && !unicode.IsSpace(runes[offset]) && runes[offset] != '"' {
		offset++
	}
	if offset == pathStart {
		return 0, 0, 0, false
	}

	return offset, pathStart, offset, true
}

// foldASCII lower cases an ASCII letter.
func foldASCII(char rune) rune {
	if char >= 'A' && char <= 'Z' {
		return char + ('a' - 'A')
	}
	return char
}

// globalConfigPath returns the path of the global git config file.
func globalConfigPath() (string, bool) {
	dir, ok := configDir()
	if !ok {
		return "", false
	}
	return joinPath(dir, globalGitConfigPath), true
}

// legacyGlobalConfigPath returns the path of the legacy global git config file, which is
// stored in the user's home directory.
func legacyGlobalConfigPath() (string, bool) {
	home, ok := homeDir()
	if !ok {
		return "", false
	}
	return joinPath(home, legacyGlobalGitConfigPath), true
}

// globalExcludePath returns the default global git exclude file path, used when
// "core.excludesfile" is not defined in any of the config files.
func globalExcludePath() (string, bool) {
	dir, ok := configDir()
	if !ok {
		return "", false
	}
	return joinPath(dir, defaultGlobalGitExcludePath), true
}

// configDir returns the user's configuration directory, which is "$XDG_CONFIG_HOME" when
// set, and "$HOME/.config" otherwise.
func configDir() (string, bool) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return dir, true
	}
	home, ok := homeDir()
	if !ok {
		return "", false
	}
	return joinPath(home, ".config"), true
}

// homeDir returns the user's home directory, which is "$HOME" when set, and the home
// directory of the current user from the user database otherwise.
func homeDir() (string, bool) {
	if home := os.Getenv("HOME"); home != "" {
		return home, true
	}
	user, err := user.Current()
	if err != nil || user.HomeDir == "" {
		return "", false
	}
	return user.HomeDir, true
}

// stringsEqual reports whether two byte slices are equal.
func stringsEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
