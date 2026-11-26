// Package osvadvisories queries the OSV.dev database for known vulnerabilities and parses
// the lockfiles whose pinned dependencies it looks up.
package osvadvisories

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// LockfileFormats are the lockfile kinds the scanner understands.
var LockfileFormats = []string{"package-lock", "requirements", "poetry", "go-sum"}

// LockPackage is one exactly pinned dependency.
type LockPackage struct {
	Ecosystem string
	Name      string
	Version   string
}

// SkippedEntry is a lockfile entry the parser did not turn into a query.
type SkippedEntry struct {
	Entry  string
	Reason string
}

// ParsedLockfile is the outcome of parsing a lockfile.
type ParsedLockfile struct {
	Format   string
	Packages []LockPackage
	Skipped  []SkippedEntry
}

var (
	jsonStart        = regexp.MustCompile(`^\s*\{`)
	lockfileVersion  = regexp.MustCompile(`"lockfileVersion"`)
	poetryPackage    = regexp.MustCompile(`(?m)^\[\[package\]\]`)
	poetryPackageSep = regexp.MustCompile(`(?m)^\[\[package\]\]\s*$`)
	poetrySection    = regexp.MustCompile(`(?m)^\[`)
	poetryName       = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)
	poetryVersion    = regexp.MustCompile(`(?m)^version\s*=\s*"([^"]+)"`)
	goSumLine        = regexp.MustCompile(`(?m)^\S+ v[\w.+\-]+(/go\.mod)? h1:`)
	requirementLine  = regexp.MustCompile(`(?m)^[A-Za-z0-9_.\-]+(\[[^\]]*\])?\s*==\s*[\w.*+!\-]+`)
	lineComment      = regexp.MustCompile(`(^|\s)#.*$`)
	requirementSpec  = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._\-]*)(\[[^\]]*\])?\s*(===|==|~=|>=|<=|!=|>|<|@)\s*(\S+)(.*)$`)
	newlines         = regexp.MustCompile(`\r?\n`)
	continuations    = regexp.MustCompile(`\\\r?\n`)
	whitespaceRun    = regexp.MustCompile(`\s+`)
	wildcard         = regexp.MustCompile(`[*]`)
	nameSeparators   = regexp.MustCompile(`[._]+`)
	nonRegistryURL   = regexp.MustCompile(`^(file|link|git|http|npm):`)
	goModSuffix      = regexp.MustCompile(`/go\.mod$`)
)

// DetectFormat guesses the lockfile format from the file name and the content.
func DetectFormat(filename string, hasFilename bool, content string) (string, bool) {
	base := ""
	if hasFilename {
		parts := regexp.MustCompile(`[\\/]`).Split(filename, -1)
		base = strings.ToLower(parts[len(parts)-1])
	}
	switch {
	case base == "package-lock.json" || base == "npm-shrinkwrap.json":
		return "package-lock", true
	case base == "poetry.lock":
		return "poetry", true
	case base == "go.sum":
		return "go-sum", true
	case strings.HasSuffix(base, ".txt") && strings.Contains(base, "requirements"):
		return "requirements", true
	}
	head := content
	if len(head) > 2000 {
		head = head[:2000]
	}
	switch {
	case jsonStart.MatchString(head) && lockfileVersion.MatchString(head):
		return "package-lock", true
	case poetryPackage.MatchString(head):
		return "poetry", true
	case goSumLine.MatchString(head):
		return "go-sum", true
	case requirementLine.MatchString(head):
		return "requirements", true
	}
	return "", false
}

// ParseLockfile reads the exactly pinned dependencies of a lockfile.
func ParseLockfile(content, format string) (ParsedLockfile, error) {
	switch format {
	case "package-lock":
		return parsePackageLock(content)
	case "requirements":
		return parseRequirements(content), nil
	case "poetry":
		return parsePoetryLock(content), nil
	case "go-sum":
		return parseGoSum(content), nil
	}
	return ParsedLockfile{}, fmt.Errorf("unknown lockfile format %s", format)
}

func dedupe(packages []LockPackage) []LockPackage {
	seen := map[string]bool{}
	out := []LockPackage{}
	for _, p := range packages {
		key := p.Ecosystem + "\x00" + p.Name + "\x00" + p.Version
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out
}

func parsePackageLock(content string) (ParsedLockfile, error) {
	skipped := []SkippedEntry{}
	doc, err := jsval.Parse(content)
	if err != nil {
		return ParsedLockfile{}, fmt.Errorf("package-lock.json is not valid JSON: %s", err)
	}
	packages := []LockPackage{}
	entries := doc.Get("packages")
	dependencies := doc.Get("dependencies")
	switch {
	case entries.IsObject():
		for _, key := range entries.Keys() {
			if key == "" {
				continue
			}
			entry := entries.Get(key)
			if !entry.IsObject() {
				continue
			}
			if truthy(entry.Get("link")) {
				skipped = append(skipped, SkippedEntry{Entry: key, Reason: "workspace link"})
				continue
			}
			name := key
			if entry.Get("name").IsString() {
				name = entry.Get("name").Str()
			} else if idx := strings.LastIndex(key, "node_modules/"); idx >= 0 {
				name = key[idx+len("node_modules/"):]
			}
			if !truthy(entry.Get("version")) {
				skipped = append(skipped, SkippedEntry{Entry: key, Reason: "no version"})
				continue
			}
			packages = append(packages, LockPackage{Ecosystem: "npm", Name: name, Version: stringOf(entry.Get("version"))})
		}
	case dependencies.IsObject():
		var walk func(deps jsval.Value)
		walk = func(deps jsval.Value) {
			for _, name := range deps.Keys() {
				entry := deps.Get(name)
				version := entry.Get("version")
				if truthy(version) && !nonRegistryURL.MatchString(stringOf(version)) {
					packages = append(packages, LockPackage{Ecosystem: "npm", Name: name, Version: stringOf(version)})
				} else if truthy(version) {
					skipped = append(skipped, SkippedEntry{Entry: name, Reason: "non-registry version " + stringOf(version)})
				} else {
					skipped = append(skipped, SkippedEntry{Entry: name, Reason: "no version"})
				}
				if entry.Get("dependencies").IsObject() {
					walk(entry.Get("dependencies"))
				}
			}
		}
		walk(dependencies)
	default:
		return ParsedLockfile{}, fmt.Errorf("package-lock.json has neither a packages nor a dependencies map")
	}
	return ParsedLockfile{Format: "package-lock", Packages: dedupe(packages), Skipped: skipped}, nil
}

func clip(s string, max int) string {
	runes := []rune(s)
	if len(runes) > max {
		return string(runes[:max])
	}
	return s
}

func parseRequirements(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []SkippedEntry{}
	logical := newlines.Split(continuations.ReplaceAllString(content, " "), -1)
	for _, rawLine := range logical {
		line := strings.TrimSpace(lineComment.ReplaceAllString(rawLine, ""))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			skipped = append(skipped, SkippedEntry{Entry: clip(line, 80), Reason: "pip option, not a requirement"})
			continue
		}
		spec := strings.TrimSpace(strings.Split(strings.Split(line, ";")[0], "--hash")[0])
		m := requirementSpec.FindStringSubmatch(spec)
		if m == nil {
			skipped = append(skipped, SkippedEntry{Entry: clip(spec, 80), Reason: "unpinned or unrecognised requirement"})
			continue
		}
		name, op, version, rest := m[1], m[3], m[4], m[5]
		if (op != "==" && op != "===") || strings.HasPrefix(strings.TrimSpace(rest), ",") {
			skipped = append(skipped, SkippedEntry{Entry: clip(spec, 80), Reason: fmt.Sprintf("not pinned with == (found %s)", op)})
			continue
		}
		if wildcard.MatchString(version) {
			skipped = append(skipped, SkippedEntry{Entry: clip(spec, 80), Reason: "wildcard version"})
			continue
		}
		packages = append(packages, LockPackage{
			Ecosystem: "PyPI",
			Name:      nameSeparators.ReplaceAllString(strings.ToLower(name), "-"),
			Version:   version,
		})
	}
	return ParsedLockfile{Format: "requirements", Packages: dedupe(packages), Skipped: skipped}
}

func parsePoetryLock(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []SkippedEntry{}
	blocks := poetryPackageSep.Split(content, -1)
	if len(blocks) > 0 {
		blocks = blocks[1:]
	}
	for _, block := range blocks {
		body := poetrySection.Split(block, -1)[0]
		name := poetryName.FindStringSubmatch(body)
		version := poetryVersion.FindStringSubmatch(body)
		if name == nil || version == nil {
			first := ""
			trimmed := strings.TrimSpace(body)
			if trimmed != "" {
				first = clip(strings.Split(trimmed, "\n")[0], 80)
			}
			skipped = append(skipped, SkippedEntry{Entry: first, Reason: "package block without name or version"})
			continue
		}
		packages = append(packages, LockPackage{
			Ecosystem: "PyPI",
			Name:      nameSeparators.ReplaceAllString(strings.ToLower(name[1]), "-"),
			Version:   version[1],
		})
	}
	return ParsedLockfile{Format: "poetry", Packages: dedupe(packages), Skipped: skipped}
}

func parseGoSum(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []SkippedEntry{}
	for _, rawLine := range newlines.Split(content, -1) {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parts := whitespaceRun.Split(line, -1)
		if len(parts) < 3 {
			skipped = append(skipped, SkippedEntry{Entry: clip(line, 80), Reason: "malformed go.sum line"})
			continue
		}
		version := strings.TrimPrefix(goModSuffix.ReplaceAllString(parts[1], ""), "v")
		packages = append(packages, LockPackage{Ecosystem: "Go", Name: parts[0], Version: version})
	}
	return ParsedLockfile{Format: "go-sum", Packages: dedupe(packages), Skipped: skipped}
}

func truthy(v jsval.Value) bool {
	switch v.Kind() {
	case jsval.Undefined, jsval.Null:
		return false
	case jsval.Bool:
		return v.Bool()
	case jsval.Number:
		return v.Num() != 0
	case jsval.String:
		return v.Str() != ""
	default:
		return true
	}
}

func stringOf(v jsval.Value) string {
	switch v.Kind() {
	case jsval.String:
		return v.Str()
	case jsval.Number:
		return jsval.NumberString(v.Num())
	case jsval.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}
