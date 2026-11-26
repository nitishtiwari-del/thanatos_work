package evaluator

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes a file with arbitrary contents, creating its directory.
func writeFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("Should always be able to create the directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("Should always be able to write the file: %v", err)
	}
}

// read reads back a written config file the way the evaluator does.
func read(t *testing.T, path string) *configFile {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("should always be able to read mock git config file: %v", err)
	}

	config, err := readGitConfig(path, content, nil)
	if err != nil {
		t.Fatalf("readGitConfig(%q) returned an error: %v", path, err)
	}

	return config
}

// setEnv sets or removes an environment variable for the duration of the test.
func setEnv(t *testing.T, key, value string, set bool) {
	t.Helper()

	t.Setenv(key, value)
	if !set {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("Should always be able to unset %s: %v", key, err)
		}
	}
}

func TestParsesExcludesfileCorrectly(t *testing.T) {
	cases := []struct {
		template string
		hasPath  bool
	}{
		{"[core]\n\texcludesfile = {path}\n", true},
		{"[core]\n", false},
		{"", false},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config")
			excludePath := filepath.Join(dir, "ignore")

			writeFile(t, configPath, strings.ReplaceAll(test.template, "{path}", excludePath))

			result := read(t, configPath)

			if result.hasExcludePath != test.hasPath {
				t.Fatalf("hasExcludePath = %t, want %t", result.hasExcludePath, test.hasPath)
			}

			if test.hasPath && result.excludePath != excludePath {
				t.Errorf("excludePath = %q, want %q", result.excludePath, excludePath)
			}
		})
	}
}

func TestLastMatchWins(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")

	writeFile(t, configPath, fmt.Sprintf(`
            [core]
                excludesfile = %s
            [core]
                excludesfile = %s
            `, first, second))

	if result := read(t, configPath); result.excludePath != second || !result.hasExcludePath {
		t.Errorf("excludePath = %q, want %q", result.excludePath, second)
	}
}

func TestTolerantToWhitespace(t *testing.T) {
	templates := []string{
		"excludesfile={path}",
		"excludesfile = {path}",
		"excludesfile=    {path}",
		"   excludesfile = {path}",
	}

	for i, template := range templates {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config")
			exclude := filepath.Join(dir, "ignore")

			line := strings.ReplaceAll(template, "{path}", exclude)
			writeFile(t, configPath, fmt.Sprintf("[core]\n%s\n", line))

			if result := read(t, configPath); result.excludePath != exclude || !result.hasExcludePath {
				t.Errorf("excludePath = %q, want %q", result.excludePath, exclude)
			}
		})
	}
}

func TestFuzzParsingDoesNotPanic(t *testing.T) {
	rng := rand.New(rand.NewSource(3))

	for i := 0; i < 256; i++ {
		include, path := rng.Intn(2) == 0, randomConfigPath(rng)

		contents := "\n                    [user]\n                        name = test\n                "
		if include {
			contents = fmt.Sprintf("\n                    [core]\n                        excludesfile = %s\n                ", path)
		}

		dir := t.TempDir()
		configPath := filepath.Join(dir, "config")
		writeFile(t, configPath, contents)

		// Should never panic or error for valid UTF-8 input.
		result := read(t, configPath)

		switch {
		case include && (!result.hasExcludePath || result.excludePath != path):
			t.Fatalf("excludePath = %q, want %q", result.excludePath, path)
		case !include && result.hasExcludePath:
			t.Fatalf("excludePath = %q, want none", result.excludePath)
		}
	}
}

func TestFuzzLastMatchWins(t *testing.T) {
	rng := rand.New(rand.NewSource(4))

	for i := 0; i < 256; i++ {
		var paths []string
		for j, count := 0, 1+rng.Intn(4); j < count; j++ {
			paths = append(paths, randomConfigPath(rng))
		}

		var contents strings.Builder
		contents.WriteString("[core]\n")
		for _, path := range paths {
			contents.WriteString("excludesfile = " + path + "\n")
		}

		dir := t.TempDir()
		configPath := filepath.Join(dir, "config")
		writeFile(t, configPath, contents.String())

		expected := paths[len(paths)-1]
		if result := read(t, configPath); result.excludePath != expected || !result.hasExcludePath {
			t.Fatalf("excludePath = %q, want %q", result.excludePath, expected)
		}
	}
}

// randomConfigPath generates a path of the shape the config parsing property
// tests are run over.
func randomConfigPath(rng *rand.Rand) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._/-"

	var path strings.Builder
	for i, length := 0, 1+rng.Intn(30); i < length; i++ {
		path.WriteByte(alphabet[rng.Intn(len(alphabet))])
	}

	return path.String()
}

func TestParsesTypicalLinuxGitconfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	writeFile(t, configPath, `
        [user]
            name = Jane Doe
            email = jane@example.com

        [core]
            excludesfile = ~/.config/git/ignore

        [init]
            defaultBranch = main
        `)

	if result := read(t, configPath); result.excludePath != "~/.config/git/ignore" {
		t.Errorf("excludePath = %q, want %q", result.excludePath, "~/.config/git/ignore")
	}
}

func TestParsesTypicalWindowsGitconfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	writeFile(t, configPath, `
        [core]
            excludesfile = C:\\Users\\test\\gitignore_global
        [credential]
            helper = manager
        `)

	if result := read(t, configPath); result.excludePath != `C:\\Users\\test\\gitignore_global` {
		t.Errorf("excludePath = %q, want %q", result.excludePath, `C:\\Users\\test\\gitignore_global`)
	}
}

func TestParsesMessyRealworldConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	// Real-world style: comments, spacing, duplicates, unrelated sections.
	writeFile(t, configPath, `
        # global config

        [user]
            email = foo@bar.com

        [core]
            excludesfile = /first/path

        # override later
        [core]
            excludesfile = /final/path

        [alias]
            co = checkout
        `)

	if result := read(t, configPath); result.excludePath != "/final/path" {
		t.Errorf("excludePath = %q, want %q", result.excludePath, "/final/path")
	}
}

func TestHandlesLargeRealisticConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	var contents strings.Builder

	// Simulate a large config file.
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&contents, "[section%d]\nkey%d = value%d\n", i, i, i)
	}

	contents.WriteString("[core]\nexcludesfile = /large/test/path\n")

	writeFile(t, configPath, contents.String())

	if result := read(t, configPath); result.excludePath != "/large/test/path" {
		t.Errorf("excludePath = %q, want %q", result.excludePath, "/large/test/path")
	}
}

func TestParsingExcludesFileFromConfig(t *testing.T) {
	cases := []struct {
		homeContents string
		xdgContents  string
		env          map[string]bool
		expected     string

		// expectedGit is what `git config --get core.excludesfile` reports for
		// the case, recorded as a value because a test may not start a
		// process.
		expectedGit string
	}{
		{
			homeContents: "[core]\n\texcludesfile = /home/excludes\n",
			env:          map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": false},
			expected:     "/home/excludes",
			expectedGit:  "/home/excludes",
		},
		{
			xdgContents: "[core]\n\texcludesfile = /xdg/excludes\n",
			env:         map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			expected:    "/xdg/excludes",
			expectedGit: "/xdg/excludes",
		},
		{
			homeContents: "[core]\n\texcludesfile = /home/excludes\n",
			xdgContents:  "[core]\n\texcludesfile = /xdg/excludes\n",
			env:          map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			expected:     "/xdg/excludes",
			expectedGit:  "/xdg/excludes",
		},
		{
			homeContents: "[core]\n\texcludesfile = /home/excludes\n",
			xdgContents:  "[core]\n\texcludesfile = /xdg/excludes\n",
			env:          map[string]bool{"HOME": true, "XDG_CONFIG_HOME": true, "USERPROFILE": false},
			// XDG takes precedence.
			expected:    "/xdg/excludes",
			expectedGit: "/xdg/excludes",
		},
		{
			homeContents: "[CORE]\n# comment\n excludesfile   =   \"/home/excludes\"  \n",
			xdgContents:  "[core]\n\texcludesfile=/xdg/excludes\n",
			env:          map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			// XDG still takes precedence.
			expected:    "/xdg/excludes",
			expectedGit: "/xdg/excludes",
		},
		{
			xdgContents: "[core]\n  excludesfile   =   /xdg/excludes   \n",
			env:         map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			expected:    "/xdg/excludes",
			expectedGit: "/xdg/excludes",
		},
		{
			homeContents: "[core]\nexcludesfile = /first/path\n[core]\nexcludesfile = \"/second/path\"\n",
			env:          map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": false},
			expected:     "/second/path",
			expectedGit:  "/second/path",
		},
		{
			homeContents: "[core]\n\texcludesfile\t=\t/path/with/spaces\n",
			env:          map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": false},
			expected:     "/path/with/spaces",
			expectedGit:  "/path/with/spaces",
		},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			tempHome := t.TempDir()
			tempXdg := t.TempDir()

			if test.homeContents != "" {
				writeFile(t, filepath.Join(tempHome, ".config", globalGitConfigPath), test.homeContents)
			}
			if test.xdgContents != "" {
				writeFile(t, filepath.Join(tempXdg, globalGitConfigPath), test.xdgContents)
			}

			applyEnv(t, test.env, tempHome, tempXdg)

			handler := &configHandler{files: map[string]*configFile{}}
			path, hasPath, err := handler.globalExcludePath()
			if err != nil {
				t.Fatalf("Should be able to get global git exclude file path: %v", err)
			}

			if !hasPath || path != test.expected {
				t.Errorf("%q does not match expected: %q", path, test.expected)
			}

			if path != test.expectedGit {
				t.Errorf("%q does not match git cli path: %q", path, test.expectedGit)
			}
		})
	}
}

func TestHandlesDefaultsWhenExcludesFileIsNotSetInConfig(t *testing.T) {
	cases := []struct {
		homeContents string
		xdgContents  string
		env          map[string]bool

		// gitReportsNoPath records that `git config --get core.excludesfile`
		// reports nothing for the case, as a value because a test may not
		// start a process.
		gitReportsNoPath bool
	}{
		{
			env:              map[string]bool{"HOME": false, "USERPROFILE": false, "XDG_CONFIG_HOME": false},
			gitReportsNoPath: true,
		},
		{
			env:              map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": false},
			gitReportsNoPath: true,
		},
		{
			env:              map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			gitReportsNoPath: true,
		},
		{
			homeContents:     "[CORE]\n# comment\n",
			env:              map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": false},
			gitReportsNoPath: true,
		},
		{
			xdgContents:      "[CORE]\n# comment\n",
			env:              map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			gitReportsNoPath: true,
		},
		{
			homeContents:     "[CORE]\n# comment\n",
			xdgContents:      "[CORE]\n# comment\n",
			env:              map[string]bool{"HOME": true, "USERPROFILE": true, "XDG_CONFIG_HOME": true},
			gitReportsNoPath: true,
		},
		{
			env:              map[string]bool{"HOME": false, "USERPROFILE": false, "XDG_CONFIG_HOME": true},
			gitReportsNoPath: true,
		},
	}

	for i, test := range cases {
		t.Run(fmt.Sprintf("case_%d", i+1), func(t *testing.T) {
			tempHome := t.TempDir()
			tempXdg := t.TempDir()

			if test.homeContents != "" {
				writeFile(t, filepath.Join(tempHome, ".config", globalGitConfigPath), test.homeContents)
			}
			if test.xdgContents != "" {
				writeFile(t, filepath.Join(tempXdg, globalGitConfigPath), test.xdgContents)
			}

			applyEnv(t, test.env, tempHome, tempXdg)

			handler := &configHandler{files: map[string]*configFile{}}
			path, hasPath, err := handler.globalExcludePath()
			if err != nil {
				t.Fatalf("reading file should succeed: %v", err)
			}

			if !hasPath || !strings.HasSuffix(path, "git/ignore") {
				t.Errorf("%q is not the default excludes file path (ending in .config/git/ignore)", path)
			}

			if !test.gitReportsNoPath {
				t.Errorf("git cli reported a path for the case, want none")
			}
		})
	}
}

func TestDoesntReparseConfigOnRepeatedCalls(t *testing.T) {
	tempXdg := t.TempDir()

	configPath := filepath.Join(tempXdg, globalGitConfigPath)
	writeFile(t, configPath, "[core]\n\texcludesfile = /some/path/read/from/disk\n")

	t.Setenv("XDG_CONFIG_HOME", tempXdg)

	checksum, _, err := computeChecksum(configPath)
	if err != nil {
		t.Fatalf("Should be able to compute checksum for config file: %v", err)
	}

	handler := &configHandler{files: map[string]*configFile{
		configPath: {
			path:           configPath,
			excludePath:    "/some/path/not/read/from/disk",
			hasExcludePath: true,
			checksum:       checksum,
		},
	}}

	// Since the checksum matches, the config handler should return the cached
	// exclude file path and not re-read the config file from disk, which would
	// have returned a different exclude file path.
	path, hasPath, err := handler.globalExcludePath()
	if err != nil {
		t.Fatalf("Should be able to get global git exclude file path: %v", err)
	}

	if !hasPath || path != "/some/path/not/read/from/disk" {
		t.Errorf("globalExcludePath() = %q, want %q", path, "/some/path/not/read/from/disk")
	}
}

// applyEnv points the home and config directory environment variables at the
// temporary directories a case was built in.
func applyEnv(t *testing.T, env map[string]bool, home, config string) {
	t.Helper()

	for _, key := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME"} {
		set, listed := env[key]
		if !listed {
			continue
		}

		value := home
		if key == "XDG_CONFIG_HOME" {
			value = config
		}

		setEnv(t, key, value, set)
	}
}
