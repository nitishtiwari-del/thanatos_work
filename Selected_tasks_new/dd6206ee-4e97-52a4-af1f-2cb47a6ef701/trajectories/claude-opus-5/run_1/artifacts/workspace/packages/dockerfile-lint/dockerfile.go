// Package dockerfilelint parses Dockerfiles (comments, escape directive, line continuations,
// heredocs, stages) and applies lint rules without running Docker.
package dockerfilelint

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// MaxDockerfileBytes is the largest Dockerfile the parser accepts.
const MaxDockerfileBytes = 1024 * 1024

// Instruction is one logical Dockerfile instruction.
type Instruction struct {
	Line        int
	EndLine     int
	Instruction string
	Args        string
	Stage       int
}

// Stage is one build stage.
type Stage struct {
	Index int
	Name  string
	Base  string
	Line  int
}

// Parsed is a parsed Dockerfile.
type Parsed struct {
	Instructions []Instruction
	Stages       []Stage
	Escape       string
}

var (
	newlines         = regexp.MustCompile(`\r?\n`)
	escapeDirective  = regexp.MustCompile(`(?i)^#\s*escape\s*=\s*(\S)\s*$`)
	commentLine      = regexp.MustCompile(`^\s*#`)
	directiveLine    = regexp.MustCompile(`^#\s*\w+\s*=`)
	heredocPattern   = regexp.MustCompile(`<<-?\s*["']?([A-Za-z_]\w*)["']?`)
	instructionLine  = regexp.MustCompile(`(?s)^\s*([A-Za-z]+)\s*(.*)$`)
	flagPrefix       = regexp.MustCompile(`--\S+\s+`)
	flagWithValue    = regexp.MustCompile(`--\S+(=\S+)?\s+`)
	whitespaceRun    = regexp.MustCompile(`\s+`)
	numericBase      = regexp.MustCompile(`^\d+$`)
	buildArgBase     = regexp.MustCompile(`^\$\{?([A-Za-z_]\w*)`)
	envPairPattern   = regexp.MustCompile(`([A-Za-z_][\w.\-]*)(?:=("(?:[^"\\]|\\.)*"|'[^']*'|\S*))?`)
	secretName       = regexp.MustCompile(`(?i)(PASS(WORD|WD)?|SECRET|TOKEN|API[_-]?KEY|PRIVATE[_-]?KEY|ACCESS[_-]?KEY|CREDENTIALS?|AUTH[_-]?KEY|CLIENT[_-]?SECRET)`)
	secretLiteral    = regexp.MustCompile(`(-----BEGIN [A-Z ]*PRIVATE KEY-----|AKIA[0-9A-Z]{16}|ghp_[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9\-]{10,}|sk-[A-Za-z0-9]{20,}|--password[= ]\S+|-p\s*['"]?[^\s'"$]{6,})`)
	archiveSuffix    = regexp.MustCompile(`(?i)\.(tar|tar\.gz|tgz|tar\.bz2|tbz2|tar\.xz|txz)$`)
	curlPipeShell    = regexp.MustCompile(`\b(curl|wget)\b[^|]*\|\s*(sudo\s+)?(ba|z|da|k)?sh\b`)
	shellProcessSub  = regexp.MustCompile(`\b(ba|z)?sh\s+<\(\s*(curl|wget)`)
	sudoUse          = regexp.MustCompile(`(^|[\s;&|])sudo\s`)
	aptInstall       = regexp.MustCompile(`\bapt(-get)?\s+(-\S+\s+)*install\b`)
	aptListsCleanup  = regexp.MustCompile(`rm\s+(-\S+\s+)*/var/lib/apt/lists`)
	aptCacheMount    = regexp.MustCompile(`--mount=type=cache,[^ ]*/var/lib/apt`)
	noRecommends     = regexp.MustCompile(`--no-install-recommends`)
	aptUpgrade       = regexp.MustCompile(`\bapt(-get)?\s+(-\S+\s+)*(dist-)?upgrade\b`)
	apkAdd           = regexp.MustCompile(`\bapk\s+(-\S+\s+)*add\b`)
	noCache          = regexp.MustCompile(`--no-cache`)
	cacheMount       = regexp.MustCompile(`--mount=type=cache`)
	pipInstall       = regexp.MustCompile(`\bpip3?\s+(-\S+\s+)*install\b`)
	noCacheDir       = regexp.MustCompile(`--no-cache-dir`)
	remoteSource     = regexp.MustCompile(`(?i)^https?://`)
	gitSource        = regexp.MustCompile(`^git@`)
	copyFromFlag     = regexp.MustCompile(`--from=`)
	chownFlag        = regexp.MustCompile(`--chown=`)
	absoluteWorkdir  = regexp.MustCompile(`^(/|[A-Za-z]:\\|\$)`)
	exposeSSH        = regexp.MustCompile(`(^|\s)22(/tcp)?(\s|$)`)
	rootUserValue    = regexp.MustCompile(`^(root|0)(:|$)`)
	variableRefValue = regexp.MustCompile(`^\$`)
	leadingQuote     = regexp.MustCompile(`^["']`)
)

// ParseDockerfile reads the instructions and stages of a Dockerfile.
func ParseDockerfile(text string) (*Parsed, error) {
	if len(text) > MaxDockerfileBytes {
		return nil, fmt.Errorf("Dockerfile exceeds %d characters", MaxDockerfileBytes)
	}
	lines := newlines.Split(text, -1)
	escape := `\`
	instructions := []Instruction{}
	stages := []Stage{}
	stage := -1
	i := 0
	// Parser directives appear before the first instruction or comment.
	for i < len(lines) {
		if m := escapeDirective.FindStringSubmatch(lines[i]); m != nil {
			escape = m[1]
			i++
			continue
		}
		if commentLine.MatchString(lines[i]) && directiveLine.MatchString(lines[i]) {
			i++
			continue
		}
		break
	}
	for i < len(lines) {
		raw := lines[i]
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			i++
			continue
		}
		start := i
		logical := raw
		for strings.HasSuffix(strings.TrimRight(logical, " \t\r\n"), escape) && i+1 < len(lines) {
			trimmed := strings.TrimRight(logical, " \t\r\n")
			logical = strings.TrimRight(trimmed[:len(trimmed)-len(escape)], " \t\r\n")
			i++
			next := lines[i]
			if strings.HasPrefix(strings.TrimSpace(next), "#") {
				logical += escape
				continue
			}
			logical += " " + strings.TrimLeft(next, " \t")
		}
		endLine := i
		if m := heredocPattern.FindStringSubmatch(logical); m != nil {
			terminator := m[1]
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) != terminator {
				j++
			}
			if j < len(lines) {
				logical += "\n" + strings.Join(lines[i+1:j+1], "\n")
				endLine = j
				i = j
			}
		}
		i++
		m := instructionLine.FindStringSubmatch(logical)
		if m == nil {
			continue
		}
		name := strings.ToUpper(m[1])
		args := strings.TrimSpace(m[2])
		if name == "FROM" {
			stage++
			parts := whitespaceRun.Split(flagPrefix.ReplaceAllString(args, ""), -1)
			asIdx := -1
			for idx, p := range parts {
				if strings.ToUpper(p) == "AS" {
					asIdx = idx
					break
				}
			}
			stageName := ""
			if asIdx > 0 && asIdx+1 < len(parts) && parts[asIdx+1] != "" {
				stageName = parts[asIdx+1]
			}
			base := ""
			if len(parts) > 0 {
				base = parts[0]
			}
			stages = append(stages, Stage{Index: stage, Name: stageName, Base: base, Line: start + 1})
		}
		instructions = append(instructions, Instruction{Line: start + 1, EndLine: endLine + 1, Instruction: name, Args: args, Stage: stage})
	}
	return &Parsed{Instructions: instructions, Stages: stages, Escape: escape}, nil
}

// RuleDoc documents one lint rule.
type RuleDoc struct {
	Severity    string
	Description string
	Fix         string
}

// Finding is one lint result.
type Finding struct {
	Rule     string
	Severity string
	Line     int
	Message  string
	Fix      string
}

// RuleNames lists the rules in documentation order.
var RuleNames = []string{
	"root-user", "latest-tag", "unpinned-digest", "secret-in-env", "secret-in-arg", "secret-literal",
	"no-healthcheck", "apt-no-cleanup", "apt-no-recommends", "apt-upgrade", "apk-no-cache", "pip-no-cache",
	"add-for-copy", "add-remote", "curl-pipe-shell", "sudo", "workdir-relative", "multiple-cmd",
	"shell-form-cmd", "expose-ssh", "maintainer-deprecated", "copy-whole-context", "copy-chown-missing",
	"empty-dockerfile", "from-missing",
}

// Rules documents every lint rule.
var Rules = map[string]RuleDoc{
	"root-user":             {"warning", "The final stage runs as root: there is no USER instruction, or the last one selects root or uid 0.", "Create an unprivileged user in the image and add USER <name> after the last instruction that needs root."},
	"latest-tag":            {"warning", "A base image is used without a tag or with :latest, so the build is not reproducible and can silently change.", "Pin a specific tag such as node:22-bookworm-slim."},
	"unpinned-digest":       {"info", "A base image is pinned by tag only; tags can be re-pointed, a digest cannot.", "Add the digest: FROM node:22-bookworm-slim@sha256:<digest>, and update it with your dependency tooling."},
	"secret-in-env":         {"error", "An ENV sets a variable whose name suggests a credential; the value is stored in the image configuration and every layer that reads it.", "Pass secrets at run time (environment from the orchestrator or a secrets manager) and never through ENV."},
	"secret-in-arg":         {"warning", "An ARG named like a credential; build arguments are recorded in the image history (docker history) even without a default.", "Use RUN --mount=type=secret,id=<name> and read the secret from /run/secrets/<name> during the build."},
	"secret-literal":        {"error", "A line contains what looks like a credential literal (private key header, cloud access key id, token prefix, password flag).", "Remove the literal, rotate the credential, and use a build secret mount."},
	"no-healthcheck":        {"info", "The final stage has no HEALTHCHECK, so the runtime cannot tell a hung container from a healthy one.", "Add HEALTHCHECK --interval=30s --timeout=3s CMD <probe> || exit 1, or HEALTHCHECK NONE deliberately for a base image."},
	"apt-no-cleanup":        {"warning", "apt-get install runs without removing /var/lib/apt/lists in the same RUN, so the package index is baked into the layer.", "Append && rm -rf /var/lib/apt/lists/* to the same RUN instruction."},
	"apt-no-recommends":     {"info", "apt-get install without --no-install-recommends pulls in packages that are rarely needed in a container.", "Add --no-install-recommends to apt-get install."},
	"apt-upgrade":           {"info", "apt-get upgrade or dist-upgrade in a Dockerfile makes the result depend on the day it was built.", "Use an up-to-date base image tag instead of upgrading at build time."},
	"apk-no-cache":          {"info", "apk add without --no-cache leaves the package index in the layer.", "Use apk add --no-cache <packages>."},
	"pip-no-cache":          {"info", "pip install without --no-cache-dir keeps downloaded wheels in the layer.", "Use pip install --no-cache-dir, or a cache mount."},
	"add-for-copy":          {"warning", "ADD is used for a plain local file or directory. ADD also extracts archives and fetches URLs, which is surprising; COPY does only what it says.", "Use COPY for local files. Keep ADD only for extracting a local tar archive."},
	"add-remote":            {"warning", "ADD fetches a remote URL at build time with no checksum, so the image depends on the remote content at build time.", "Download with curl or wget in a RUN, verify the checksum, and remove the downloader's cache; or vendor the file."},
	"curl-pipe-shell":       {"error", "A RUN pipes downloaded content straight into a shell, executing whatever the server (or an attacker in the path) returns.", "Download to a file, verify a checksum or signature, then run it."},
	"sudo":                  {"warning", "RUN uses sudo; the build already runs as root until USER, and sudo in images adds a setuid binary.", "Run the command directly before switching to a non-root user."},
	"workdir-relative":      {"warning", "WORKDIR is relative, so it depends on the previous WORKDIR and on the base image.", "Use an absolute path such as WORKDIR /app."},
	"multiple-cmd":          {"warning", "More than one CMD (or ENTRYPOINT) in a stage; only the last one takes effect.", "Keep one CMD and one ENTRYPOINT per stage."},
	"shell-form-cmd":        {"info", "CMD or ENTRYPOINT uses shell form, so the process runs under /bin/sh -c and does not receive SIGTERM directly.", "Use exec (JSON array) form: CMD [\"node\", \"server.js\"]."},
	"expose-ssh":            {"warning", "EXPOSE 22 suggests an SSH daemon in the container.", "Remove SSH from the image and use docker exec or the orchestrator's exec for debugging."},
	"maintainer-deprecated": {"info", "MAINTAINER is deprecated.", "Use LABEL org.opencontainers.image.authors=\"...\"."},
	"copy-whole-context":    {"info", "COPY copies the entire build context; without a .dockerignore this includes .git, node_modules, .env files and other secrets.", "Copy only what the image needs, and add a .dockerignore that excludes .git, .env*, node_modules and build output."},
	"copy-chown-missing":    {"info", "Files are copied as root after USER switched to a non-root user, so the application cannot write to them.", "Use COPY --chown=<user>:<group> when the application needs write access, or copy before switching USER if read-only is intended."},
	"empty-dockerfile":      {"error", "No instructions were found.", "A Dockerfile starts with FROM (or ARG followed by FROM)."},
	"from-missing":          {"error", "The first non-ARG instruction is not FROM.", "Start with FROM <image>."},
}

func splitArgs(args string) []string {
	cleaned := strings.TrimSpace(flagWithValue.ReplaceAllString(args, ""))
	out := []string{}
	for _, part := range whitespaceRun.Split(cleaned, -1) {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

type envPair struct {
	key      string
	value    string
	hasValue bool
}

func envPairs(args string) []envPair {
	trimmed := strings.TrimSpace(args)
	words := whitespaceRun.Split(trimmed, -1)
	first := ""
	if len(words) > 0 {
		first = words[0]
	}
	// Legacy ENV KEY value form.
	if !strings.Contains(first, "=") && len(words) >= 2 && !strings.Contains(trimmed, "=") {
		return []envPair{{key: words[0], value: strings.Join(words[1:], " "), hasValue: true}}
	}
	pairs := []envPair{}
	for _, m := range envPairPattern.FindAllStringSubmatchIndex(trimmed, -1) {
		if m[0] == m[1] {
			continue
		}
		pair := envPair{key: trimmed[m[2]:m[3]]}
		if m[4] >= 0 {
			pair.value = trimmed[m[4]:m[5]]
			pair.hasValue = true
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

// Lint applies every rule that is not in ignore.
func Lint(parsed *Parsed, ignore []string) []Finding {
	findings := []Finding{}
	skip := map[string]bool{}
	for _, rule := range ignore {
		skip[rule] = true
	}
	add := func(rule string, line int, message string) {
		if skip[rule] {
			return
		}
		doc := Rules[rule]
		findings = append(findings, Finding{Rule: rule, Severity: doc.Severity, Line: line, Message: message, Fix: doc.Fix})
	}
	instructions, stages := parsed.Instructions, parsed.Stages
	if len(instructions) == 0 {
		add("empty-dockerfile", 1, "no instructions found")
		return findings
	}
	for _, x := range instructions {
		if x.Instruction != "ARG" {
			if x.Instruction != "FROM" {
				add("from-missing", x.Line, fmt.Sprintf("first instruction is %s, expected FROM", x.Instruction))
			}
			break
		}
	}

	stageNames := map[string]bool{}
	for _, s := range stages {
		if s.Name != "" {
			stageNames[s.Name] = true
		}
	}
	argNames := map[string]bool{}
	for _, x := range instructions {
		if x.Instruction == "ARG" && x.Stage == -1 {
			argNames[strings.TrimSpace(strings.Split(x.Args, "=")[0])] = true
		}
	}
	for _, s := range stages {
		base := s.Base
		if base == "scratch" || stageNames[base] || numericBase.MatchString(base) {
			continue
		}
		if variableRefValue.MatchString(base) || strings.Contains(base, "${") {
			name := base
			if m := buildArgBase.FindStringSubmatch(base); m != nil {
				name = m[1]
			}
			if !argNames[name] {
				add("latest-tag", s.Line, fmt.Sprintf("FROM %s uses an undeclared build argument; the tag cannot be checked", base))
			}
			continue
		}
		hasDigest := strings.Contains(base, "@sha256:")
		withoutDigest := strings.Split(base, "@")[0]
		tag := ""
		hasTag := false
		if idx := strings.LastIndex(withoutDigest, "/"); idx >= 0 {
			parts := strings.Split(withoutDigest[idx:], ":")
			if len(parts) > 1 {
				tag, hasTag = parts[1], true
			}
		} else {
			parts := strings.Split(withoutDigest, ":")
			if len(parts) > 1 {
				tag, hasTag = parts[1], true
			}
		}
		switch {
		case !hasDigest && (!hasTag || tag == "latest"):
			detail := "has no tag"
			if hasTag && tag == "latest" {
				detail = "uses the latest tag"
			}
			add("latest-tag", s.Line, fmt.Sprintf("FROM %s %s", base, detail))
		case !hasDigest:
			add("unpinned-digest", s.Line, fmt.Sprintf("FROM %s is pinned by tag only", base))
		}
	}

	for _, ins := range instructions {
		a := ins.Args
		switch ins.Instruction {
		case "ENV":
			for _, pair := range envPairs(a) {
				if secretName.MatchString(pair.key) && pair.hasValue && pair.value != "" &&
					!variableRefValue.MatchString(leadingQuote.ReplaceAllString(pair.value, "")) {
					add("secret-in-env", ins.Line, fmt.Sprintf("ENV %s looks like a credential with a literal value", pair.key))
				}
			}
		case "ARG":
			parts := strings.SplitN(a, "=", 2)
			key := parts[0]
			if secretName.MatchString(strings.TrimSpace(key)) {
				suffix := ""
				if len(parts) > 1 {
					suffix = " has a default value and"
				}
				add("secret-in-arg", ins.Line, fmt.Sprintf("ARG %s%s is recorded in the image history", strings.TrimSpace(key), suffix))
			}
		case "RUN":
			if secretLiteral.MatchString(a) {
				add("secret-literal", ins.Line, "RUN contains what looks like a credential literal")
			}
			if curlPipeShell.MatchString(a) || shellProcessSub.MatchString(a) {
				add("curl-pipe-shell", ins.Line, "downloaded content is piped into a shell")
			}
			if sudoUse.MatchString(a) {
				add("sudo", ins.Line, "RUN uses sudo")
			}
			if aptInstall.MatchString(a) {
				if !aptListsCleanup.MatchString(a) && !aptCacheMount.MatchString(a) {
					add("apt-no-cleanup", ins.Line, "apt-get install without rm -rf /var/lib/apt/lists/* in the same RUN")
				}
				if !noRecommends.MatchString(a) {
					add("apt-no-recommends", ins.Line, "apt-get install without --no-install-recommends")
				}
			}
			if aptUpgrade.MatchString(a) {
				add("apt-upgrade", ins.Line, "apt-get upgrade at build time")
			}
			if apkAdd.MatchString(a) && !noCache.MatchString(a) && !cacheMount.MatchString(a) {
				add("apk-no-cache", ins.Line, "apk add without --no-cache")
			}
			if pipInstall.MatchString(a) && !noCacheDir.MatchString(a) && !cacheMount.MatchString(a) {
				add("pip-no-cache", ins.Line, "pip install without --no-cache-dir")
			}
		case "ADD":
			parts := splitArgs(a)
			sources := parts
			if len(parts) > 0 {
				sources = parts[:len(parts)-1]
			}
			for _, src := range sources {
				switch {
				case remoteSource.MatchString(src) || gitSource.MatchString(src):
					add("add-remote", ins.Line, fmt.Sprintf("ADD fetches %s", src))
				case !archiveSuffix.MatchString(src):
					add("add-for-copy", ins.Line, fmt.Sprintf("ADD %s copies a plain file or directory", src))
				}
			}
		case "COPY":
			parts := splitArgs(a)
			if len(parts) >= 2 && (parts[0] == "." || parts[0] == "./" || parts[0] == "*") && !copyFromFlag.MatchString(a) {
				add("copy-whole-context", ins.Line, fmt.Sprintf("COPY %s %s copies the whole build context", parts[0], parts[len(parts)-1]))
			}
		case "WORKDIR":
			if !absoluteWorkdir.MatchString(a) && !strings.HasPrefix(a, "${") {
				add("workdir-relative", ins.Line, fmt.Sprintf("WORKDIR %s is relative", a))
			}
		case "EXPOSE":
			if exposeSSH.MatchString(a) {
				add("expose-ssh", ins.Line, "EXPOSE 22")
			}
		case "MAINTAINER":
			add("maintainer-deprecated", ins.Line, "MAINTAINER is deprecated")
		case "CMD", "ENTRYPOINT":
			if !strings.HasPrefix(a, "[") {
				add("shell-form-cmd", ins.Line, fmt.Sprintf("%s uses shell form", ins.Instruction))
			}
		}
	}

	for _, s := range stages {
		for _, kind := range []string{"CMD", "ENTRYPOINT"} {
			var multiple []Instruction
			for _, x := range instructions {
				if x.Stage == s.Index && x.Instruction == kind {
					multiple = append(multiple, x)
				}
			}
			if len(multiple) > 1 {
				label := s.Name
				if label == "" {
					label = fmt.Sprintf("%d", s.Index)
				}
				add("multiple-cmd", multiple[len(multiple)-1].Line, fmt.Sprintf("%s appears %d times in stage %s; only the last one applies", kind, len(multiple), label))
			}
		}
	}

	if len(stages) > 0 {
		last := stages[len(stages)-1]
		var inStage []Instruction
		for _, x := range instructions {
			if x.Stage == last.Index {
				inStage = append(inStage, x)
			}
		}
		var finalUser *Instruction
		for i := range inStage {
			if inStage[i].Instruction == "USER" {
				finalUser = &inStage[i]
			}
		}
		named := ""
		if last.Name != "" {
			named = " " + last.Name
		}
		switch {
		case finalUser == nil:
			add("root-user", last.Line, fmt.Sprintf("final stage%s has no USER instruction and runs as root", named))
		case rootUserValue.MatchString(strings.TrimSpace(finalUser.Args)):
			add("root-user", finalUser.Line, "the last USER selects root")
		default:
			for _, c := range inStage {
				if (c.Instruction == "COPY" || c.Instruction == "ADD") && c.Line > finalUser.Line && !chownFlag.MatchString(c.Args) {
					add("copy-chown-missing", c.Line, fmt.Sprintf("%s after USER %s creates root-owned files", c.Instruction, strings.TrimSpace(finalUser.Args)))
				}
			}
		}
		hasHealthcheck := false
		for _, x := range inStage {
			if x.Instruction == "HEALTHCHECK" {
				hasHealthcheck = true
				break
			}
		}
		if !hasHealthcheck && last.Base != "scratch" {
			add("no-healthcheck", last.Line, fmt.Sprintf("final stage%s has no HEALTHCHECK", named))
		}
	}
	order := map[string]int{"error": 0, "warning": 1, "info": 2}
	sort.SliceStable(findings, func(i, j int) bool {
		if order[findings[i].Severity] != order[findings[j].Severity] {
			return order[findings[i].Severity] < order[findings[j].Severity]
		}
		return findings[i].Line < findings[j].Line
	})
	return findings
}
