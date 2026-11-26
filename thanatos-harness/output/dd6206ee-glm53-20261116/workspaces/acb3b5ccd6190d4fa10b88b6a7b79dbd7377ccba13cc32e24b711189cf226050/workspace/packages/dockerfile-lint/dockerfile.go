// Package dockerfilelint parses Dockerfiles (comments, escape directives,
// continuations, heredocs, stages) and applies the lint rules of the original
// server.
package dockerfilelint

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MaxDockerfileBytes bounds the size of a parsed Dockerfile.
const MaxDockerfileBytes = 1024 * 1024

// Instruction is one logical instruction.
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
	Name  string // empty when the stage has no AS name
	Base  string
	Line  int
}

// Parsed is a whole Dockerfile.
type Parsed struct {
	Instructions []Instruction
	Stages       []Stage
	Escape       string
}

var (
	reEscapeDirective = regexp.MustCompile(`(?i)^#\s*escape\s*=\s*(\S)\s*$`)
	reDirectiveish    = regexp.MustCompile(`^#\s*\w+\s*=`)
	reLeadingSpace    = regexp.MustCompile(`^\s*#`)
	reHeredoc         = regexp.MustCompile(`<<-?\s*["']?([A-Za-z_][0-9A-Za-z_]*)["']?`)
	reInstruction     = regexp.MustCompile(`(?s)^\s*([A-Za-z]+)\s*(.*)$`)
	reFlag            = regexp.MustCompile(`--\S+\s+`)
	reWhitespace      = regexp.MustCompile(`\s+`)
)

// jsTrimEnd trims trailing whitespace the way JavaScript's trimEnd does.
func jsTrimEnd(s string) string {
	return strings.TrimRightFunc(s, unicode.IsSpace)
}

func jsTrimStart(s string) string {
	return strings.TrimLeftFunc(s, unicode.IsSpace)
}

func jsTrim(s string) string {
	return strings.TrimSpace(s)
}

// splitLines splits on /\r?\n/ the way JavaScript's String.split does.
func splitLines(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			end := i
			if end > start && text[end-1] == '\r' {
				end--
			}
			out = append(out, text[start:end])
			start = i + 1
		}
	}
	out = append(out, text[start:])
	return out
}

// ParseDockerfile parses the text into instructions and stages.
func ParseDockerfile(text string) (*Parsed, error) {
	if jsvalLen(text) > MaxDockerfileBytes {
		return nil, fmt.Errorf("Dockerfile exceeds %d characters", MaxDockerfileBytes)
	}
	lines := splitLines(text)
	escape := "\\"
	var instructions []Instruction
	var stages []Stage
	stage := -1
	i := 0
	// Parser directives appear before the first instruction or comment.
	for i < len(lines) {
		if m := reEscapeDirective.FindStringSubmatch(lines[i]); m != nil {
			escape = m[1]
			i++
			continue
		}
		if reLeadingSpace.MatchString(lines[i]) && reDirectiveish.MatchString(lines[i]) {
			i++
			continue
		}
		break
	}
	for i < len(lines) {
		raw := lines[i]
		if jsTrim(raw) == "" || strings.HasPrefix(jsTrim(raw), "#") {
			i++
			continue
		}
		start := i
		logical := raw
		for strings.HasSuffix(jsTrimEnd(logical), escape) && i+1 < len(lines) {
			logical = jsTrimEnd(strings.TrimSuffix(jsTrimEnd(logical), escape))
			i++
			next := lines[i]
			if strings.HasPrefix(jsTrim(next), "#") {
				logical += escape
				continue
			}
			logical += " " + jsTrimStart(next)
		}
		heredoc := reHeredoc.FindStringSubmatch(logical)
		endLine := i
		if heredoc != nil {
			terminator := heredoc[1]
			j := i + 1
			for j < len(lines) && jsTrim(lines[j]) != terminator {
				j++
			}
			if j < len(lines) {
				logical += "\n" + strings.Join(lines[i+1:j+1], "\n")
				endLine = j
				i = j
			}
		}
		i++
		m := reInstruction.FindStringSubmatch(logical)
		if m == nil {
			continue
		}
		instruction := strings.ToUpper(m[1])
		args := jsTrim(m[2])
		if instruction == "FROM" {
			stage++
			parts := reWhitespace.Split(reFlag.ReplaceAllString(args, ""), -1)
			asIdx := -1
			for idx, p := range parts {
				if strings.ToUpper(p) == "AS" {
					asIdx = idx
					break
				}
			}
			name := ""
			if asIdx > 0 && asIdx+1 < len(parts) {
				name = parts[asIdx+1]
			}
			base := ""
			if len(parts) > 0 {
				base = parts[0]
			}
			stages = append(stages, Stage{Index: stage, Name: name, Base: base, Line: start + 1})
		}
		instructions = append(instructions, Instruction{
			Line: start + 1, EndLine: endLine + 1, Instruction: instruction, Args: args, Stage: stage,
		})
	}
	return &Parsed{Instructions: instructions, Stages: stages, Escape: escape}, nil
}

// jsvalLen counts UTF-16 code units, the length JavaScript sees.
func jsvalLen(s string) int {
	n := 0
	for i := 0; i < len(s); {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if size == 4 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// Severity ranks a finding.
type Severity string

// Severity values, as the original reports them.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Finding is one lint result.
type Finding struct {
	Rule     string
	Severity Severity
	Line     int
	Message  string
	Fix      string
}

// RuleDoc documents one rule.
type RuleDoc struct {
	Severity    Severity
	Description string
	Fix         string
}

// RuleName is the id of a rule.
type RuleName struct {
	Name string
	Doc  RuleDoc
}

// ruleList keeps the rules in the original's insertion order.
var ruleList = []RuleName{
	{"root-user", RuleDoc{SeverityWarning, "The final stage runs as root: there is no USER instruction, or the last one selects root or uid 0.", "Create an unprivileged user in the image and add USER <name> after the last instruction that needs root."}},
	{"latest-tag", RuleDoc{SeverityWarning, "A base image is used without a tag or with :latest, so the build is not reproducible and can silently change.", "Pin a specific tag such as node:22-bookworm-slim."}},
	{"unpinned-digest", RuleDoc{SeverityInfo, "A base image is pinned by tag only; tags can be re-pointed, a digest cannot.", "Add the digest: FROM node:22-bookworm-slim@sha256:<digest>, and update it with your dependency tooling."}},
	{"secret-in-env", RuleDoc{SeverityError, "An ENV sets a variable whose name suggests a credential; the value is stored in the image configuration and every layer that reads it.", "Pass secrets at run time (environment from the orchestrator or a secrets manager) and never through ENV."}},
	{"secret-in-arg", RuleDoc{SeverityWarning, "An ARG named like a credential; build arguments are recorded in the image history (docker history) even without a default.", "Use RUN --mount=type=secret,id=<name> and read the secret from /run/secrets/<name> during the build."}},
	{"secret-literal", RuleDoc{SeverityError, "A line contains what looks like a credential literal (private key header, cloud access key id, token prefix, password flag).", "Remove the literal, rotate the credential, and use a build secret mount."}},
	{"no-healthcheck", RuleDoc{SeverityInfo, "The final stage has no HEALTHCHECK, so the runtime cannot tell a hung container from a healthy one.", "Add HEALTHCHECK --interval=30s --timeout=3s CMD <probe> || exit 1, or HEALTHCHECK NONE deliberately for a base image."}},
	{"apt-no-cleanup", RuleDoc{SeverityWarning, "apt-get install runs without removing /var/lib/apt/lists in the same RUN, so the package index is baked into the layer.", "Append && rm -rf /var/lib/apt/lists/* to the same RUN instruction."}},
	{"apt-no-recommends", RuleDoc{SeverityInfo, "apt-get install without --no-install-recommends pulls in packages that are rarely needed in a container.", "Add --no-install-recommends to apt-get install."}},
	{"apt-upgrade", RuleDoc{SeverityInfo, "apt-get upgrade or dist-upgrade in a Dockerfile makes the result depend on the day it was built.", "Use an up-to-date base image tag instead of upgrading at build time."}},
	{"apk-no-cache", RuleDoc{SeverityInfo, "apk add without --no-cache leaves the package index in the layer.", "Use apk add --no-cache <packages>."}},
	{"pip-no-cache", RuleDoc{SeverityInfo, "pip install without --no-cache-dir keeps downloaded wheels in the layer.", "Use pip install --no-cache-dir, or a cache mount."}},
	{"add-for-copy", RuleDoc{SeverityWarning, "ADD is used for a plain local file or directory. ADD also extracts archives and fetches URLs, which is surprising; COPY does only what it says.", "Use COPY for local files. Keep ADD only for extracting a local tar archive."}},
	{"add-remote", RuleDoc{SeverityWarning, "ADD fetches a remote URL at build time with no checksum, so the image depends on the remote content at build time.", "Download with curl or wget in a RUN, verify the checksum, and remove the downloader's cache; or vendor the file."}},
	{"curl-pipe-shell", RuleDoc{SeverityError, "A RUN pipes downloaded content straight into a shell, executing whatever the server (or an attacker in the path) returns.", "Download to a file, verify a checksum or signature, then run it."}},
	{"sudo", RuleDoc{SeverityWarning, "RUN uses sudo; the build already runs as root until USER, and sudo in images adds a setuid binary.", "Run the command directly before switching to a non-root user."}},
	{"workdir-relative", RuleDoc{SeverityWarning, "WORKDIR is relative, so it depends on the previous WORKDIR and on the base image.", "Use an absolute path such as WORKDIR /app."}},
	{"multiple-cmd", RuleDoc{SeverityWarning, "More than one CMD (or ENTRYPOINT) in a stage; only the last one takes effect.", "Keep one CMD and one ENTRYPOINT per stage."}},
	{"shell-form-cmd", RuleDoc{SeverityInfo, "CMD or ENTRYPOINT uses shell form, so the process runs under /bin/sh -c and does not receive SIGTERM directly.", "Use exec (JSON array) form: CMD [\"node\", \"server.js\"]."}},
	{"expose-ssh", RuleDoc{SeverityWarning, "EXPOSE 22 suggests an SSH daemon in the container.", "Remove SSH from the image and use docker exec or the orchestrator's exec for debugging."}},
	{"maintainer-deprecated", RuleDoc{SeverityInfo, "MAINTAINER is deprecated.", "Use LABEL org.opencontainers.image.authors=\"...\"."}},
	{"copy-whole-context", RuleDoc{SeverityInfo, "COPY copies the entire build context; without a .dockerignore this includes .git, node_modules, .env files and other secrets.", "Copy only what the image needs, and add a .dockerignore that excludes .git, .env*, node_modules and build output."}},
	{"copy-chown-missing", RuleDoc{SeverityInfo, "Files are copied as root after USER switched to a non-root user, so the application cannot write to them.", "Use COPY --chown=<user>:<group> when the application needs write access, or copy before switching USER if read-only is intended."}},
	{"empty-dockerfile", RuleDoc{SeverityError, "No instructions were found.", "A Dockerfile starts with FROM (or ARG followed by FROM)."}},
	{"from-missing", RuleDoc{SeverityError, "The first non-ARG instruction is not FROM.", "Start with FROM <image>."}},
}

// RuleNames lists the rule ids in the original's order.
func RuleNames() []string {
	names := make([]string, len(ruleList))
	for i, r := range ruleList {
		names[i] = r.Name
	}
	return names
}

// RuleDocOf returns the documentation for a rule.
func RuleDocOf(name string) (RuleDoc, bool) {
	for _, r := range ruleList {
		if r.Name == name {
			return r.Doc, true
		}
	}
	return RuleDoc{}, false
}

var (
	reSecretName = regexp.MustCompile(`(?i)(PASS(WORD|WD)?|SECRET|TOKEN|API[_-]?KEY|PRIVATE[_-]?KEY|ACCESS[_-]?KEY|CREDENTIALS?|AUTH[_-]?KEY|CLIENT[_-]?SECRET)`)
	reSecretLit  = regexp.MustCompile(`(-----BEGIN [A-Z ]*PRIVATE KEY-----|AKIA[0-9A-Z]{16}|ghp_[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|sk-[A-Za-z0-9]{20,}|--password[= ]\S+|-p\s*['"]?[^\s'"$]{6,})`)
	reArchive    = regexp.MustCompile(`(?i)\.(tar|tar\.gz|tgz|tar\.bz2|tbz2|tar\.xz|txz)$`)
	reFlagArg    = regexp.MustCompile(`--\S+(=\S+)?\s+`)
	reEnvPairs   = regexp.MustCompile(`([A-Za-z_][0-9A-Za-z_.-]*)(?:=("(?:[^"\\]|\\.)*"|'[^']*'|\S*))?`)
	reCurlPipe   = regexp.MustCompile(`\b(curl|wget)\b[^|]*\|\s*(sudo\s+)?(ba|z|da|k)?sh\b`)
	reShProcess  = regexp.MustCompile(`\b(ba|z)?sh\s+<\(\s*(curl|wget)`)
	reSudo       = regexp.MustCompile(`(^|[\s;&|])sudo\s`)
	reAptInstall = regexp.MustCompile(`\bapt(-get)?\s+(-\S+\s+)*install\b`)
	reRmApt      = regexp.MustCompile(`rm\s+(-\S+\s+)*\/var\/lib\/apt\/lists`)
	reAptCache   = regexp.MustCompile(`--mount=type=cache,[^ ]*\/var\/lib\/apt`)
	reNoRecomm   = regexp.MustCompile(`--no-install-recommends`)
	reAptUpgrade = regexp.MustCompile(`\bapt(-get)?\s+(-\S+\s+)*(dist-)?upgrade\b`)
	reApkAdd     = regexp.MustCompile(`\bapk\s+(-\S+\s+)*add\b`)
	reNoCache    = regexp.MustCompile(`--no-cache`)
	reMountCache = regexp.MustCompile(`--mount=type=cache`)
	rePipInstall = regexp.MustCompile(`\bpip3?\s+(-\S+\s+)*install\b`)
	reNoCacheDir = regexp.MustCompile(`--no-cache-dir`)
	reHTTP       = regexp.MustCompile(`(?i)^https?://`)
	reGitAt      = regexp.MustCompile(`^git@`)
	reFromFlag   = regexp.MustCompile(`--from=`)
	reWorkdirRel = regexp.MustCompile(`^(\/|[A-Za-z]:\\|\$)`)
	reExpose22   = regexp.MustCompile(`(^|\s)22(\/tcp)?(\s|$)`)
	reRootUser   = regexp.MustCompile(`^(root|0)(:|$)`)
	reDigits     = regexp.MustCompile(`^\d+$`)
	reVarStart   = regexp.MustCompile(`^\$`)
	reVarName    = regexp.MustCompile(`^\$\{?([A-Za-z_][0-9A-Za-z_]*)`)
)

func splitArgs(args string) []string {
	cleaned := reFlagArg.ReplaceAllString(args, "")
	var out []string
	for _, p := range reWhitespace.Split(jsTrim(cleaned), -1) {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// envPair is one ENV key with an optional literal value.
type envPair struct {
	key   string
	value string // empty and unset when the key had no =
	set   bool
}

func envPairs(args string) []envPair {
	trimmed := jsTrim(args)
	words := reWhitespace.Split(trimmed, -1)
	// Legacy ENV KEY value form.
	if len(words) >= 1 && !strings.Contains(words[0], "=") && len(words) >= 2 && !strings.Contains(trimmed, "=") {
		return []envPair{{key: words[0], value: strings.Join(words[1:], " "), set: true}}
	}
	var pairs []envPair
	rest := trimmed
	for rest != "" {
		loc := reEnvPairs.FindStringSubmatchIndex(rest)
		if loc == nil {
			break
		}
		if loc[1] == loc[0] {
			rest = rest[1:]
			continue
		}
		pair := envPair{key: rest[loc[2]:loc[3]]}
		if loc[4] >= 0 {
			pair.value = rest[loc[4]:loc[5]]
			pair.set = true
		}
		pairs = append(pairs, pair)
		rest = rest[loc[1]:]
	}
	return pairs
}

// Lint checks a parsed Dockerfile; ignored rules are skipped.
func Lint(parsed *Parsed, ignore []string) []Finding {
	ignored := map[string]bool{}
	for _, r := range ignore {
		ignored[r] = true
	}
	var findings []Finding
	add := func(rule string, line int, message string) {
		if ignored[rule] {
			return
		}
		doc, ok := RuleDocOf(rule)
		if !ok {
			return
		}
		findings = append(findings, Finding{Rule: rule, Severity: doc.Severity, Line: line, Message: message, Fix: doc.Fix})
	}
	instructions := parsed.Instructions
	stages := parsed.Stages
	if len(instructions) == 0 {
		add("empty-dockerfile", 1, "no instructions found")
		return findings
	}
	for _, ins := range instructions {
		if ins.Instruction != "ARG" {
			if ins.Instruction != "FROM" {
				add("from-missing", ins.Line, "first instruction is "+ins.Instruction+", expected FROM")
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
	for _, ins := range instructions {
		if ins.Instruction == "ARG" && ins.Stage == -1 {
			argNames[strings.TrimSpace(strings.Split(ins.Args, "=")[0])] = true
		}
	}
	for _, s := range stages {
		base := s.Base
		if base == "scratch" || stageNames[base] || reDigits.MatchString(base) {
			continue
		}
		if reVarStart.MatchString(base) || strings.Contains(base, "${") {
			m := reVarName.FindStringSubmatch(base)
			name := ""
			if m != nil {
				name = m[1]
			}
			if !argNames[name] {
				add("latest-tag", s.Line, "FROM "+base+" uses an undeclared build argument; the tag cannot be checked")
			}
			continue
		}
		hasDigest := strings.Contains(base, "@sha256:")
		withoutDigest := strings.SplitN(base, "@", 2)[0]
		tag := ""
		if strings.Contains(withoutDigest, "/") {
			tail := withoutDigest[strings.LastIndex(withoutDigest, "/"):]
			parts := strings.SplitN(tail, ":", 2)
			if len(parts) == 2 {
				tag = parts[1]
			}
		} else {
			parts := strings.SplitN(withoutDigest, ":", 2)
			if len(parts) == 2 {
				tag = parts[1]
			}
		}
		if !hasDigest && (tag == "" || tag == "latest") {
			reason := "has no tag"
			if tag == "latest" {
				reason = "uses the latest tag"
			}
			add("latest-tag", s.Line, "FROM "+base+" "+reason)
		} else if !hasDigest {
			add("unpinned-digest", s.Line, "FROM "+base+" is pinned by tag only")
		}
	}

	for _, ins := range instructions {
		a := ins.Args
		switch ins.Instruction {
		case "ENV":
			for _, pair := range envPairs(a) {
				// value.replace(/^["']/, "") removes one leading quote only.
				value := pair.value
				if strings.HasPrefix(value, `"`) || strings.HasPrefix(value, `'`) {
					value = value[1:]
				}
				if reSecretName.MatchString(pair.key) && pair.set && pair.value != "" && !reVarStart.MatchString(value) {
					add("secret-in-env", ins.Line, "ENV "+pair.key+" looks like a credential with a literal value")
				}
			}
		case "ARG":
			key := strings.TrimSpace(strings.SplitN(a, "=", 2)[0])
			hasDefault := strings.Contains(a, "=")
			if reSecretName.MatchString(key) {
				suffix := ""
				if hasDefault {
					suffix = " has a default value and"
				}
				add("secret-in-arg", ins.Line, "ARG "+key+suffix+" is recorded in the image history")
			}
		case "RUN":
			if reSecretLit.MatchString(a) {
				add("secret-literal", ins.Line, "RUN contains what looks like a credential literal")
			}
			if reCurlPipe.MatchString(a) || reShProcess.MatchString(a) {
				add("curl-pipe-shell", ins.Line, "downloaded content is piped into a shell")
			}
			if reSudo.MatchString(a) {
				add("sudo", ins.Line, "RUN uses sudo")
			}
			if reAptInstall.MatchString(a) {
				if !reRmApt.MatchString(a) && !reAptCache.MatchString(a) {
					add("apt-no-cleanup", ins.Line, "apt-get install without rm -rf /var/lib/apt/lists/* in the same RUN")
				}
				if !reNoRecomm.MatchString(a) {
					add("apt-no-recommends", ins.Line, "apt-get install without --no-install-recommends")
				}
			}
			if reAptUpgrade.MatchString(a) {
				add("apt-upgrade", ins.Line, "apt-get upgrade at build time")
			}
			if reApkAdd.MatchString(a) && !reNoCache.MatchString(a) && !reMountCache.MatchString(a) {
				add("apk-no-cache", ins.Line, "apk add without --no-cache")
			}
			if rePipInstall.MatchString(a) && !reNoCacheDir.MatchString(a) && !reMountCache.MatchString(a) {
				add("pip-no-cache", ins.Line, "pip install without --no-cache-dir")
			}
		case "ADD":
			parts := splitArgs(a)
			if len(parts) == 0 {
				break
			}
			for _, src := range parts[:len(parts)-1] {
				if reHTTP.MatchString(src) || reGitAt.MatchString(src) {
					add("add-remote", ins.Line, "ADD fetches "+src)
				} else if !reArchive.MatchString(src) {
					add("add-for-copy", ins.Line, "ADD "+src+" copies a plain file or directory")
				}
			}
		case "COPY":
			parts := splitArgs(a)
			if len(parts) >= 2 && (parts[0] == "." || parts[0] == "./" || parts[0] == "*") && !reFromFlag.MatchString(a) {
				add("copy-whole-context", ins.Line, "COPY "+parts[0]+" "+parts[len(parts)-1]+" copies the whole build context")
			}
		case "WORKDIR":
			if !reWorkdirRel.MatchString(a) && !strings.HasPrefix(a, "${") {
				add("workdir-relative", ins.Line, "WORKDIR "+a+" is relative")
			}
		case "EXPOSE":
			if reExpose22.MatchString(a) {
				add("expose-ssh", ins.Line, "EXPOSE 22")
			}
		case "MAINTAINER":
			add("maintainer-deprecated", ins.Line, "MAINTAINER is deprecated")
		case "CMD", "ENTRYPOINT":
			if !strings.HasPrefix(a, "[") {
				add("shell-form-cmd", ins.Line, ins.Instruction+" uses shell form")
			}
		}
	}

	for _, s := range stages {
		for _, kind := range []string{"CMD", "ENTRYPOINT"} {
			var multiple []Instruction
			for _, ins := range instructions {
				if ins.Stage == s.Index && ins.Instruction == kind {
					multiple = append(multiple, ins)
				}
			}
			if len(multiple) > 1 {
				name := fmt.Sprint(s.Index)
				if s.Name != "" {
					name = s.Name
				}
				add("multiple-cmd", multiple[len(multiple)-1].Line,
					fmt.Sprintf("%s appears %d times in stage %s; only the last one applies", kind, len(multiple), name))
			}
		}
	}

	if len(stages) > 0 {
		last := stages[len(stages)-1]
		var inStage []Instruction
		for _, ins := range instructions {
			if ins.Stage == last.Index {
				inStage = append(inStage, ins)
			}
		}
		var users []Instruction
		for _, ins := range inStage {
			if ins.Instruction == "USER" {
				users = append(users, ins)
			}
		}
		if len(users) == 0 {
			stageName := ""
			if last.Name != "" {
				stageName = " " + last.Name
			}
			add("root-user", last.Line, "final stage"+stageName+" has no USER instruction and runs as root")
		} else {
			finalUser := users[len(users)-1]
			if reRootUser.MatchString(jsTrim(finalUser.Args)) {
				add("root-user", finalUser.Line, "the last USER selects root")
			} else {
				for _, c := range inStage {
					if (c.Instruction == "COPY" || c.Instruction == "ADD") && c.Line > finalUser.Line && !strings.Contains(c.Args, "--chown=") {
						add("copy-chown-missing", c.Line, c.Instruction+" after USER "+jsTrim(finalUser.Args)+" creates root-owned files")
					}
				}
			}
		}
		hasHealthcheck := false
		for _, ins := range inStage {
			if ins.Instruction == "HEALTHCHECK" {
				hasHealthcheck = true
			}
		}
		if !hasHealthcheck && last.Base != "scratch" {
			stageName := ""
			if last.Name != "" {
				stageName = " " + last.Name
			}
			add("no-healthcheck", last.Line, "final stage"+stageName+" has no HEALTHCHECK")
		}
	}
	order := map[Severity]int{SeverityError: 0, SeverityWarning: 1, SeverityInfo: 2}
	sort.SliceStable(findings, func(i, j int) bool {
		if order[findings[i].Severity] != order[findings[j].Severity] {
			return order[findings[i].Severity] < order[findings[j].Severity]
		}
		return findings[i].Line < findings[j].Line
	})
	return findings
}
