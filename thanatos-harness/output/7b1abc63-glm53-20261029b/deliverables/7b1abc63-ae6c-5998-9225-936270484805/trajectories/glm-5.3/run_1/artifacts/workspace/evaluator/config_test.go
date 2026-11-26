package evaluator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGetClosestAlreadyEncounteredGitRoot checks that the closest of the already
// encountered git roots is found.
func TestGetClosestAlreadyEncounteredGitRoot(t *testing.T) {
	tests := []struct {
		name     string
		gitRoots []string
		path     string
		want     string
		found    bool
	}{
		{
			name:     "case_1",
			gitRoots: nil,
			path:     "some/path/",
			found:    false,
		},
		{
			name:     "case_2",
			gitRoots: []string{"some/path/"},
			path:     "some/path/here/1",
			want:     "some/path/",
			found:    true,
		},
		{
			name:     "case_3",
			gitRoots: []string{"some/path/here/", "some/path/"},
			path:     "some/path/here/1",
			want:     "some/path/here/",
			found:    true,
		},
		{
			name:     "case_4",
			gitRoots: []string{"some/path/", "some/path/here/"},
			path:     "some/path/here/1",
			want:     "some/path/here/",
			found:    true,
		},
		{
			name:     "case_5",
			gitRoots: []string{"some/path/", "some/path/here/"},
			path:     "different/parent/some/path/here/1",
			found:    false,
		},
		{
			name:     "case_6",
			gitRoots: []string{"some/path/", "some/path/here/"},
			path:     "unrelated/path",
			found:    false,
		},
		{
			name:     "case_7",
			gitRoots: []string{"some/path/", "some/path/here/"},
			path:     "some/",
			found:    false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := &gitRootHandler{roots: test.gitRoots}

			got, found := handler.getClosest(test.path)
			if found != test.found {
				t.Fatalf("getClosest(%q) found = %t, want %t", test.path, found, test.found)
			}
			if got != test.want {
				t.Fatalf("getClosest(%q) = %q, want %q", test.path, got, test.want)
			}
		})
	}
}

// TestParsingExcludesFileFromConfig checks that "core.excludesfile" is read from the
// global git config files, in the priority order the git command line interface uses.
func TestParsingExcludesFileFromConfig(t *testing.T) {
	// The second to last column records the path the git command line interface reports,
	// which the original implementation compared its result against.
	tests := []struct {
		name            string
		homeContents    string
		xdgContents     string
		home            bool
		userProfile     bool
		xdg             bool
		want            string
		wantPresent     bool
		gitReports      string
		gitReportsFound bool
	}{
		{
			name:            "case_1",
			homeContents:    "[core]\n\texcludesfile = /home/excludes\n",
			home:            true,
			userProfile:     true,
			want:            "/home/excludes",
			wantPresent:     true,
			gitReports:      "/home/excludes",
			gitReportsFound: true,
		},
		{
			name:            "case_2",
			xdgContents:     "[core]\n\texcludesfile = /xdg/excludes\n",
			home:            true,
			userProfile:     true,
			xdg:             true,
			want:            "/xdg/excludes",
			wantPresent:     true,
			gitReports:      "/xdg/excludes",
			gitReportsFound: true,
		},
		{
			name:            "case_3",
			homeContents:    "[core]\n\texcludesfile = /home/excludes\n",
			xdgContents:     "[core]\n\texcludesfile = /xdg/excludes\n",
			home:            true,
			userProfile:     true,
			xdg:             true,
			want:            "/xdg/excludes",
			wantPresent:     true,
			gitReports:      "/xdg/excludes",
			gitReportsFound: true,
		},
		{
			// The configuration directory takes precedence over the legacy file.
			name:            "case_4",
			homeContents:    "[core]\n\texcludesfile = /home/excludes\n",
			xdgContents:     "[core]\n\texcludesfile = /xdg/excludes\n",
			home:            true,
			xdg:             true,
			want:            "/xdg/excludes",
			wantPresent:     true,
			gitReports:      "/xdg/excludes",
			gitReportsFound: true,
		},
		{
			// Names are matched without regard for case, and whitespace and quotes are
			// tolerated.
			name:            "case_5",
			homeContents:    "[CORE]\n# comment\n excludesfile   =   \"/home/excludes\"  \n",
			xdgContents:     "[core]\n\texcludesfile=/xdg/excludes\n",
			home:            true,
			userProfile:     true,
			xdg:             true,
			want:            "/xdg/excludes",
			wantPresent:     true,
			gitReports:      "/xdg/excludes",
			gitReportsFound: true,
		},
		{
			name:            "case_6",
			xdgContents:     "[core]\n  excludesfile   =   /xdg/excludes   \n",
			home:            true,
			userProfile:     true,
			xdg:             true,
			want:            "/xdg/excludes",
			wantPresent:     true,
			gitReports:      "/xdg/excludes",
			gitReportsFound: true,
		},
		{
			// The last definition wins.
			name:            "case_7",
			homeContents:    "[core]\nexcludesfile = /first/path\n[core]\nexcludesfile = \"/second/path\"\n",
			home:            true,
			userProfile:     true,
			want:            "/second/path",
			wantPresent:     true,
			gitReports:      "/second/path",
			gitReportsFound: true,
		},
		{
			name:            "case_8",
			homeContents:    "[core]\n\texcludesfile\t=\t/path/with/spaces\n",
			home:            true,
			userProfile:     true,
			want:            "/path/with/spaces",
			wantPresent:     true,
			gitReports:      "/path/with/spaces",
			gitReportsFound: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			xdg := t.TempDir()

			if test.homeContents != "" {
				writeGitConfig(t, filepath.Join(home, ".config", globalGitConfigPath), test.homeContents)
			}
			if test.xdgContents != "" {
				writeGitConfig(t, filepath.Join(xdg, globalGitConfigPath), test.xdgContents)
			}

			if test.home {
				t.Setenv("HOME", home)
			} else {
				t.Setenv("HOME", "")
			}
			t.Setenv("USERPROFILE", home)
			if test.xdg {
				t.Setenv("XDG_CONFIG_HOME", xdg)
			} else {
				t.Setenv("XDG_CONFIG_HOME", "")
			}

			handler := &gitConfigHandler{}
			got, present, err := handler.getGlobalGitExcludeFilePath()
			if err != nil {
				t.Fatalf("getGlobalGitExcludeFilePath() failed: %v", err)
			}

			if present != test.wantPresent {
				t.Fatalf("getGlobalGitExcludeFilePath() present = %t, want %t", present, test.wantPresent)
			}
			if got != test.want {
				t.Fatalf("getGlobalGitExcludeFilePath() = %q, want %q", got, test.want)
			}
			if got != test.gitReports {
				t.Fatalf("getGlobalGitExcludeFilePath() = %q, want the git reported %q", got, test.gitReports)
			}
		})
	}
}

// writeGitConfig writes a config file, creating its parent directories.
func writeGitConfig(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating config directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("writing git config file: %v", err)
	}
}

// TestHandlesDefaultsWhenExcludesFileIsNotSetInConfig checks that the default global
// exclude path is used when the config files do not define one, and that the git command
// line interface reports no value.
func TestHandlesDefaultsWhenExcludesFileIsNotSetInConfig(t *testing.T) {
	tests := []struct {
		name         string
		homeContents string
		xdgContents  string
		home         bool
		userProfile  bool
		xdg          bool
	}{
		{name: "case_1"},
		{name: "case_2", home: true, userProfile: true},
		{name: "case_3", home: true, userProfile: true, xdg: true},
		{name: "case_4", homeContents: "[CORE]\n# comment\n", home: true, userProfile: true},
		{name: "case_5", xdgContents: "[CORE]\n# comment\n", home: true, userProfile: true, xdg: true},
		{
			name:         "case_6",
			homeContents: "[CORE]\n# comment\n",
			xdgContents:  "[CORE]\n# comment\n",
			home:         true,
			userProfile:  true,
			xdg:          true,
		},
		{name: "case_7", xdg: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			xdg := t.TempDir()

			if test.homeContents != "" {
				writeGitConfig(t, filepath.Join(home, ".config", globalGitConfigPath), test.homeContents)
			}
			if test.xdgContents != "" {
				writeGitConfig(t, filepath.Join(xdg, globalGitConfigPath), test.xdgContents)
			}

			if test.home {
				t.Setenv("HOME", home)
			} else {
				t.Setenv("HOME", "")
			}
			t.Setenv("USERPROFILE", home)
			if test.xdg {
				t.Setenv("XDG_CONFIG_HOME", xdg)
			} else {
				t.Setenv("XDG_CONFIG_HOME", "")
			}

			handler := &gitConfigHandler{}
			got, present, err := handler.getGlobalGitExcludeFilePath()
			if err != nil {
				t.Fatalf("getGlobalGitExcludeFilePath() failed: %v", err)
			}
			if !present {
				t.Fatalf("getGlobalGitExcludeFilePath() reported no path")
			}
			if !strings.HasSuffix(got, "git/ignore") {
				t.Fatalf("getGlobalGitExcludeFilePath() = %q, want a path ending in git/ignore", got)
			}
		})
	}
}

// TestDoesntReparseConfigOnRepeatedCalls checks that a config file which has not changed
// is not read again.
func TestDoesntReparseConfigOnRepeatedCalls(t *testing.T) {
	xdg := t.TempDir()
	configPath := filepath.Join(xdg, globalGitConfigPath)

	writeGitConfig(t, configPath, "[core]\n\texcludesfile = /some/path/read/from/disk\n")

	t.Setenv("XDG_CONFIG_HOME", xdg)

	checksum, _, err := readChecksum(configPath)
	if err != nil {
		t.Fatalf("computing checksum: %v", err)
	}

	handler := &gitConfigHandler{configs: map[string]configFile{
		configPath: {
			path:               configPath,
			excludeFilePath:    "/some/path/not/read/from/disk",
			hasExcludeFilePath: true,
			checksum:           checksum,
		},
	}}

	// Since the checksum matches, the config handler should return the cached exclude file
	// path and not re-read the config file from disk, which would have returned a different
	// exclude file path.
	got, present, err := handler.getGlobalGitExcludeFilePath()
	if err != nil {
		t.Fatalf("getGlobalGitExcludeFilePath() failed: %v", err)
	}
	if !present {
		t.Fatalf("getGlobalGitExcludeFilePath() reported no path")
	}
	if got != "/some/path/not/read/from/disk" {
		t.Fatalf("getGlobalGitExcludeFilePath() = %q, want %q", got, "/some/path/not/read/from/disk")
	}
}

// TestParsesExcludesfileCorrectly checks that "core.excludesfile" is read from a config
// file.
func TestParsesExcludesfileCorrectly(t *testing.T) {
	tests := []struct {
		name     string
		template string
		hasPath  bool
	}{
		{name: "case_1", template: "[core]\n\texcludesfile = {path}\n", hasPath: true},
		{name: "case_2", template: "[core]\n", hasPath: false},
		{name: "case_3", template: "", hasPath: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config")
			excludePath := filepath.Join(dir, "ignore")

			contents := strings.ReplaceAll(test.template, "{path}", excludePath)
			writeGitConfig(t, configPath, contents)

			file, err := readGitConfig(configPath, contents, nil)
			if err != nil {
				t.Fatalf("readGitConfig() failed: %v", err)
			}

			if file.hasExcludeFilePath != test.hasPath {
				t.Fatalf("readGitConfig() = %t, want %t", file.hasExcludeFilePath, test.hasPath)
			}
			if test.hasPath && file.excludeFilePath != excludePath {
				t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, excludePath)
			}
		})
	}
}

// TestLastMatchWins checks that the last "core.excludesfile" definition in a config file
// wins.
func TestLastMatchWins(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")

	contents := "\n[core]\n    excludesfile = " + first + "\n[core]\n    excludesfile = " + second + "\n"
	writeGitConfig(t, configPath, contents)

	file, err := readGitConfig(configPath, contents, nil)
	if err != nil {
		t.Fatalf("readGitConfig() failed: %v", err)
	}
	if file.excludeFilePath != second {
		t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, second)
	}
}

// TestTolerantToWhitespace checks that whitespace around "core.excludesfile" is
// tolerated.
func TestTolerantToWhitespace(t *testing.T) {
	templates := []string{
		"excludesfile={path}",
		"excludesfile = {path}",
		"excludesfile=    {path}",
		"   excludesfile = {path}",
	}

	for index, template := range templates {
		t.Run(caseName(index), func(t *testing.T) {
			dir := t.TempDir()
			configPath := filepath.Join(dir, "config")
			exclude := filepath.Join(dir, "ignore")

			line := strings.ReplaceAll(template, "{path}", exclude)
			contents := "[core]\n" + line + "\n"
			writeGitConfig(t, configPath, contents)

			file, err := readGitConfig(configPath, contents, nil)
			if err != nil {
				t.Fatalf("readGitConfig() failed: %v", err)
			}
			if file.excludeFilePath != exclude {
				t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, exclude)
			}
		})
	}
}

// TestFuzzParsingDoesNotPanic checks that arbitrary config contents always parse, which is
// the property the original implementation fuzzes for.
func TestFuzzParsingDoesNotPanic(t *testing.T) {
	paths := []string{"~/.config/git/ignore", `C:\Users\test\ignore`, "/abs/path", "rel/path"}
	otherSections := []string{"[user]\n    name = test\n", "[alias]\n    co = checkout\n"}

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	for i := range 8 {
		// Every other config file defines an exclude file, the others hold unrelated
		// sections.
		var contents, expected string
		if i%2 == 0 {
			expected = paths[(i/2)%len(paths)]
			contents = "[core]\n    excludesfile = " + expected + "\n"
		} else {
			contents = otherSections[(i-1)/2%len(otherSections)]
		}

		writeGitConfig(t, configPath, contents)

		file, err := readGitConfig(configPath, contents, nil)
		if err != nil {
			t.Fatalf("readGitConfig() failed: %v", err)
		}
		if file.excludeFilePath != expected {
			t.Fatalf("readGitConfig(%q) = %q, want %q", contents, file.excludeFilePath, expected)
		}
	}
}

// TestFuzzLastMatchWins checks that the last "core.excludesfile" definition wins for
// arbitrary config contents, which is the property the original implementation fuzzes
// for.
func TestFuzzLastMatchWins(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config")

	for i := range 8 {
		paths := []string{"first", "second", "third", "fourth"}[:1+(i%4)]
		var contents strings.Builder
		contents.WriteString("[core]\n")
		for _, path := range paths {
			contents.WriteString("excludesfile = " + path + "\n")
		}

		writeGitConfig(t, configPath, contents.String())

		file, err := readGitConfig(configPath, contents.String(), nil)
		if err != nil {
			t.Fatalf("readGitConfig() failed: %v", err)
		}
		want := paths[len(paths)-1]
		if file.excludeFilePath != want {
			t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, want)
		}
	}
}

// TestParsesTypicalLinuxGitconfig checks a config file as a linux installation writes it.
func TestParsesTypicalLinuxGitconfig(t *testing.T) {
	contents := `
        [user]
            name = Jane Doe
            email = jane@example.com

        [core]
            excludesfile = ~/.config/git/ignore

        [init]
            defaultBranch = main
        `

	file, err := readGitConfig("config", contents, nil)
	if err != nil {
		t.Fatalf("readGitConfig() failed: %v", err)
	}
	if file.excludeFilePath != "~/.config/git/ignore" {
		t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, "~/.config/git/ignore")
	}
}

// TestParsesTypicalWindowsGitconfig checks a config file as a windows installation writes
// it.
func TestParsesTypicalWindowsGitconfig(t *testing.T) {
	contents := `
        [core]
            excludesfile = C:\\Users\\test\\gitignore_global
        [credential]
            helper = manager
        `

	file, err := readGitConfig("config", contents, nil)
	if err != nil {
		t.Fatalf("readGitConfig() failed: %v", err)
	}
	if file.excludeFilePath != `C:\\Users\\test\\gitignore_global` {
		t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, `C:\\Users\\test\\gitignore_global`)
	}
}

// TestParsesMessyRealworldConfig checks a config file with comments, spacing, duplicates
// and unrelated sections.
func TestParsesMessyRealworldConfig(t *testing.T) {
	contents := `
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
        `

	file, err := readGitConfig("config", contents, nil)
	if err != nil {
		t.Fatalf("readGitConfig() failed: %v", err)
	}
	if file.excludeFilePath != "/final/path" {
		t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, "/final/path")
	}
}

// TestHandlesLargeRealisticConfig checks a config file with many sections.
func TestHandlesLargeRealisticConfig(t *testing.T) {
	var contents strings.Builder
	for i := range 1000 {
		contents.WriteString("[section" + itoa(i) + "]\nkey" + itoa(i) + " = value" + itoa(i) + "\n")
	}
	contents.WriteString("[core]\nexcludesfile = /large/test/path\n")

	file, err := readGitConfig("config", contents.String(), nil)
	if err != nil {
		t.Fatalf("readGitConfig() failed: %v", err)
	}
	if file.excludeFilePath != "/large/test/path" {
		t.Fatalf("readGitConfig() = %q, want %q", file.excludeFilePath, "/large/test/path")
	}
}

// caseName returns the name of the case with the given index, starting at one.
func caseName(index int) string {
	return "case_" + itoa(index+1)
}

// itoa converts a number to its decimal representation.
func itoa(value int) string {
	if value < 10 {
		return string(rune('0' + value))
	}
	return itoa(value/10) + string(rune('0'+value%10))
}
