package osvadvisories

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// LockfileFormats lists the formats the tools know, in the original's order.
var LockfileFormats = []string{"package-lock", "requirements", "poetry", "go-sum"}

// LockPackage is one exactly pinned dependency.
type LockPackage struct {
	Ecosystem string
	Name      string
	Version   string
}

// Skipped is an entry a parser could not turn into a pin.
type Skipped struct {
	Entry  string
	Reason string
}

// ParsedLockfile is what a parser returns.
type ParsedLockfile struct {
	Format   string
	Packages []LockPackage
	Skipped  []Skipped
}

var (
	packageLockHeadRe  = regexp.MustCompile(`(?m)^\s*\{`)
	lockfileVersionRe  = regexp.MustCompile(`"lockfileVersion"`)
	poetryHeadRe       = regexp.MustCompile(`(?m)^\[\[package\]\]`)
	goSumHeadRe        = regexp.MustCompile(`(?m)^\S+ v[\w.+-]+(\/go\.mod)? h1:`)
	requirementsHeadRe = regexp.MustCompile(`(?m)^[A-Za-z0-9_.-]+(\[[^\]]*\])?\s*==\s*[\w.*+!-]+`)
	requirementSpecRe  = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)(\[[^\]]*\])?\s*(===|==|~=|>=|<=|!=|>|<|@)\s*(\S+)(.*)$`)
	poetryBlockSplitRe = regexp.MustCompile(`(?m)^\[\[package\]\]\s*$`)
	poetrySectionRe    = regexp.MustCompile(`(?m)^\[`)
	poetryNameRe       = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)
	poetryVersionRe    = regexp.MustCompile(`(?m)^version\s*=\s*"([^"]+)"`)
	nonRegistryRe      = regexp.MustCompile(`^(file|link|git|http|npm):`)
	requirementComment = regexp.MustCompile(`(^|\s)#.*$`)
	lineSplitRe        = regexp.MustCompile(`\r?\n`)
	goSumVersionRe     = regexp.MustCompile(`^v`)
	goSumModSuffixRe   = regexp.MustCompile(`/go\.mod$`)
	pyNameDotsRe       = regexp.MustCompile(`[._]+`)
)

// DetectFormat guesses the lockfile format from the file name and content.
func DetectFormat(filename string, content string) (string, bool) {
	base := ""
	if filename != "" {
		parts := strings.FieldsFunc(filename, func(r rune) bool { return r == '/' || r == '\\' })
		if len(parts) > 0 {
			base = strings.ToLower(parts[len(parts)-1])
		}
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
	case packageLockHeadRe.MatchString(head) && lockfileVersionRe.MatchString(head):
		return "package-lock", true
	case poetryHeadRe.MatchString(head):
		return "poetry", true
	case goSumHeadRe.MatchString(head):
		return "go-sum", true
	case requirementsHeadRe.MatchString(head):
		return "requirements", true
	}
	return "", false
}

// ParseLockfile parses content in the given format.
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

// dedupe drops repeated packages, keeping the first occurrence.
func dedupe(packages []LockPackage) []LockPackage {
	seen := map[string]bool{}
	out := make([]LockPackage, 0, len(packages))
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
	skipped := []Skipped{}
	doc, parseErr := jsval.Parse(content)
	if parseErr != nil {
		return ParsedLockfile{}, fmt.Errorf("package-lock.json is not valid JSON: %s", parseErr.Error())
	}
	obj, isObj := doc.(*jsval.Obj)
	if !isObj {
		return ParsedLockfile{}, fmt.Errorf("package-lock.json is not a JSON object")
	}
	packages := []LockPackage{}
	if packagesRaw, has := obj.Get("packages"); has {
		packagesObj, isObj := packagesRaw.(*jsval.Obj)
		if !isObj {
			return ParsedLockfile{}, fmt.Errorf("package-lock.json has neither a packages nor a dependencies map")
		}
		for _, entry := range packagesObj.Entries() {
			key := entry.Key
			if key == "" {
				continue
			}
			entryObj, isObj := entry.Val.(*jsval.Obj)
			if !isObj {
				continue
			}
			if link, has := entryObj.Get("link"); has {
				if isLink, isBool := link.(bool); isBool && isLink {
					skipped = append(skipped, Skipped{Entry: key, Reason: "workspace link"})
					continue
				}
			}
			idx := strings.LastIndex(key, "node_modules/")
			name := key
			if entryName, has := entryObj.GetString("name"); has {
				name = entryName
			} else if idx >= 0 {
				name = key[idx+len("node_modules/"):]
			}
			version, hasVersion := entryObj.GetString("version")
			if !hasVersion || version == "" {
				skipped = append(skipped, Skipped{Entry: key, Reason: "no version"})
				continue
			}
			packages = append(packages, LockPackage{Ecosystem: "npm", Name: name, Version: version})
		}
	} else if dependenciesRaw, has := obj.Get("dependencies"); has {
		depsObj, isObj := dependenciesRaw.(*jsval.Obj)
		if !isObj {
			return ParsedLockfile{}, fmt.Errorf("package-lock.json has neither a packages nor a dependencies map")
		}
		var walk func(deps *jsval.Obj)
		walk = func(deps *jsval.Obj) {
			for _, entry := range deps.Entries() {
				name := entry.Key
				entryObj, isObj := entry.Val.(*jsval.Obj)
				if !isObj {
					continue
				}
				version, hasVersion := entryObj.GetString("version")
				if hasVersion && version != "" && !nonRegistryRe.MatchString(version) {
					packages = append(packages, LockPackage{Ecosystem: "npm", Name: name, Version: version})
				} else {
					reason := "no version"
					if hasVersion && version != "" {
						reason = "non-registry version " + version
					}
					skipped = append(skipped, Skipped{Entry: name, Reason: reason})
				}
				if nested, hasNested := entryObj.Get("dependencies"); hasNested {
					if nestedObj, isNestedObj := nested.(*jsval.Obj); isNestedObj {
						walk(nestedObj)
					}
				}
			}
		}
		walk(depsObj)
	} else {
		return ParsedLockfile{}, fmt.Errorf("package-lock.json has neither a packages nor a dependencies map")
	}
	return ParsedLockfile{Format: "package-lock", Packages: dedupe(packages), Skipped: skipped}, nil
}

// logicalLines joins backslash continuations, then splits on line breaks.
func logicalLines(content string) []string {
	joined := strings.ReplaceAll(content, "\\\r\n", " ")
	joined = strings.ReplaceAll(joined, "\\\n", " ")
	return lineSplitRe.Split(joined, -1)
}

func parseRequirements(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []Skipped{}
	for _, rawLine := range logicalLines(content) {
		line := requirementComment.ReplaceAllString(rawLine, "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			skipped = append(skipped, Skipped{Entry: truncate(line, 80), Reason: "pip option, not a requirement"})
			continue
		}
		spec := strings.TrimSpace(strings.Split(line, ";")[0])
		spec = strings.TrimSpace(strings.Split(spec, "--hash")[0])
		m := requirementSpecRe.FindStringSubmatch(spec)
		if m == nil {
			skipped = append(skipped, Skipped{Entry: truncate(spec, 80), Reason: "unpinned or unrecognised requirement"})
			continue
		}
		name, op, version, rest := m[1], m[3], m[4], m[5]
		if (op != "==" && op != "===") || strings.HasPrefix(strings.TrimSpace(rest), ",") {
			skipped = append(skipped, Skipped{Entry: truncate(spec, 80), Reason: "not pinned with == (found " + op + ")"})
			continue
		}
		if strings.Contains(version, "*") {
			skipped = append(skipped, Skipped{Entry: truncate(spec, 80), Reason: "wildcard version"})
			continue
		}
		packages = append(packages, LockPackage{
			Ecosystem: "PyPI",
			Name:      pyNameDotsRe.ReplaceAllString(strings.ToLower(name), "-"),
			Version:   version,
		})
	}
	return ParsedLockfile{Format: "requirements", Packages: dedupe(packages), Skipped: skipped}
}

func parsePoetryLock(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []Skipped{}
	blocks := poetryBlockSplitRe.Split(content, -1)
	for _, block := range blocks[1:] {
		body := block
		if at := poetrySectionRe.FindStringIndex(body); at != nil {
			body = body[:at[0]]
		}
		var name, version string
		if m := poetryNameRe.FindStringSubmatch(body); m != nil {
			name = m[1]
		}
		if m := poetryVersionRe.FindStringSubmatch(body); m != nil {
			version = m[1]
		}
		if name == "" || version == "" {
			firstLine := strings.TrimSpace(body)
			if idx := strings.Index(firstLine, "\n"); idx >= 0 {
				firstLine = firstLine[:idx]
			}
			skipped = append(skipped, Skipped{Entry: truncate(firstLine, 80), Reason: "package block without name or version"})
			continue
		}
		packages = append(packages, LockPackage{
			Ecosystem: "PyPI",
			Name:      pyNameDotsRe.ReplaceAllString(strings.ToLower(name), "-"),
			Version:   version,
		})
	}
	return ParsedLockfile{Format: "poetry", Packages: dedupe(packages), Skipped: skipped}
}

func parseGoSum(content string) ParsedLockfile {
	packages := []LockPackage{}
	skipped := []Skipped{}
	for _, rawLine := range lineSplitRe.Split(content, -1) {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			skipped = append(skipped, Skipped{Entry: truncate(line, 80), Reason: "malformed go.sum line"})
			continue
		}
		version := goSumModSuffixRe.ReplaceAllString(parts[1], "")
		version = goSumVersionRe.ReplaceAllString(version, "")
		packages = append(packages, LockPackage{Ecosystem: "Go", Name: parts[0], Version: version})
	}
	return ParsedLockfile{Format: "go-sum", Packages: dedupe(packages), Skipped: skipped}
}

// truncate keeps the first n UTF-16 code units, the way slice(0, 80) does.
func truncate(s string, n int) string {
	if jsval.U16Len(s) <= n {
		return s
	}
	return jsSubstr(s, 0, n)
}
