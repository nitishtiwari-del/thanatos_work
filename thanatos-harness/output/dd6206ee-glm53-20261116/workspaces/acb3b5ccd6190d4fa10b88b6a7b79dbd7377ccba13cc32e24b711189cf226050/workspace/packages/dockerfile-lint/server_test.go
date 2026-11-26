package dockerfilelint_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/dockerfile-lint"
)

// badDockerfile is the upstream test's BAD fixture.
const badDockerfile = `# syntax=docker/dockerfile:1
FROM node
MAINTAINER someone
ENV API_KEY=abc123 DEBUG=true
ARG DB_PASSWORD=hunter2
RUN apt-get update && apt-get install -y curl \
    && curl -sSL https://example.com/install.sh | bash
RUN sudo apk add git
RUN pip install requests
ADD ./src /app/src
ADD https://example.com/file.txt /tmp/file.txt
ADD dist.tar.gz /app/
WORKDIR app
COPY . .
EXPOSE 22 8080
CMD npm start
CMD ["npm", "run", "serve"]
`

// goodDockerfile is the upstream test's GOOD fixture.
const goodDockerfile = `FROM node:22-bookworm-slim@sha256:0000000000000000000000000000000000000000000000000000000000000000 AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY src ./src

FROM node:22-bookworm-slim@sha256:0000000000000000000000000000000000000000000000000000000000000000
RUN apt-get update && apt-get install -y --no-install-recommends tini \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build --chown=node:node /app /app
USER node
HEALTHCHECK --interval=30s CMD node healthcheck.js
ENTRYPOINT ["tini", "--"]
CMD ["node", "src/server.js"]
`

type session struct {
	conn *mcptest.Conn
	info map[string]any
}

func connected(t *testing.T) (*session, func()) {
	t.Helper()
	c := mcptest.New(t, dockerfilelint.NewServer())
	info := c.Initialize()
	return &session{conn: c, info: info}, func() { c.Close() }
}

func stringAt(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, _ := m[key].(string)
	return v
}

func arrayOf(t *testing.T, m map[string]any, key string) []any {
	t.Helper()
	raw, ok := m[key].([]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want array", key, m[key], m[key])
	}
	return raw
}

func objAt(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	raw, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want object", key, m[key], m[key])
	}
	return raw
}

func numberAt(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("result key %q: got %T (%v), want number", key, m[key], m[key])
	}
	return v
}

func rulesOf(t *testing.T, result map[string]any) map[string]bool {
	t.Helper()
	rules := map[string]bool{}
	for _, f := range arrayOf(t, result, "findings") {
		fm, ok := f.(map[string]any)
		if !ok {
			t.Fatalf("findings entry is not an object: %v", f)
		}
		rules[stringAt(t, fm, "rule")] = true
	}
	return rules
}

// TestListsTheThreeTools ports "lists the three tools".
func TestListsTheThreeTools(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	tools := s.conn.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	want := []string{"explain_rule", "lint_dockerfile", "parse_dockerfile"}
	if len(names) != len(want) {
		t.Fatalf("client.listTools: got %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("client.listTools: got %v, want %v", names, want)
		}
	}
	if name := stringAt(t, s.info, "name"); name != dockerfilelint.ServerName {
		t.Fatalf("initialize serverInfo.name: got %q, want %q", name, dockerfilelint.ServerName)
	}
}

// TestLintDockerfileFindsEveryPlantedProblemAndStaysQuietOnAGoodFile ports
// "lint_dockerfile finds every planted problem and stays quiet on a good file".
func TestLintDockerfileFindsEveryPlantedProblemAndStaysQuietOnAGoodFile(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()

	r := s.conn.CallTool("lint_dockerfile", map[string]any{"content": badDockerfile})
	if r.IsError {
		t.Fatalf("lint_dockerfile(BAD): unexpected error %q", r.Text)
	}
	rules := rulesOf(t, r.JSON)
	for _, expected := range []string{
		"latest-tag", "maintainer-deprecated", "secret-in-env", "secret-in-arg", "apt-no-cleanup",
		"apt-no-recommends", "curl-pipe-shell", "sudo", "apk-no-cache", "pip-no-cache", "add-for-copy",
		"add-remote", "workdir-relative", "copy-whole-context", "expose-ssh", "shell-form-cmd",
		"multiple-cmd", "root-user", "no-healthcheck",
	} {
		if !rules[expected] {
			t.Fatalf("lint_dockerfile(BAD).findings: missing rule %q (have %v)", expected, rules)
		}
	}
	if rules["secret-literal"] {
		t.Fatalf("lint_dockerfile(BAD).findings: unexpected secret-literal (have %v)", rules)
	}
	findings := arrayOf(t, r.JSON, "findings")
	if len(findings) == 0 {
		t.Fatalf("lint_dockerfile(BAD).findings: got none, want findings")
	}
	for _, f := range findings {
		fm, _ := f.(map[string]any)
		if fix := stringAt(t, fm, "fix"); len(fix) <= 10 {
			t.Fatalf("lint_dockerfile(BAD).findings[%v].fix: got %q, want more than 10 characters", stringAt(t, fm, "rule"), fix)
		}
	}
	first, _ := findings[0].(map[string]any)
	if got := stringAt(t, first, "severity"); got != "error" {
		t.Fatalf("lint_dockerfile(BAD).findings[0].severity: got %q, want %q", got, "error")
	}
	lineOf := func(rule string) float64 {
		for _, f := range findings {
			fm, _ := f.(map[string]any)
			if stringAt(t, fm, "rule") == rule {
				return numberAt(t, fm, "line")
			}
		}
		return -1
	}
	if got := lineOf("curl-pipe-shell"); got != 6 {
		t.Fatalf("lint_dockerfile(BAD) curl-pipe-shell line: got %v, want 6", got)
	}
	if got := lineOf("add-for-copy"); got != 10 {
		t.Fatalf("lint_dockerfile(BAD) add-for-copy line: got %v, want 10", got)
	}
	for _, f := range findings {
		fm, _ := f.(map[string]any)
		if stringAt(t, fm, "rule") == "add-for-copy" && numberAt(t, fm, "line") == 12 {
			t.Fatalf("lint_dockerfile(BAD): add-for-copy at line 12, but tar archives are a legitimate ADD")
		}
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(file, []byte(goodDockerfile), 0o644); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}
	good := s.conn.CallTool("lint_dockerfile", map[string]any{"path": file})
	if good.IsError {
		t.Fatalf("lint_dockerfile(GOOD path): unexpected error %q", good.Text)
	}
	if got := stringAt(t, good.JSON, "source"); got != file {
		t.Fatalf("lint_dockerfile(GOOD).source: got %q, want %q", got, file)
	}
	stages := arrayOf(t, good.JSON, "stages")
	if len(stages) != 2 {
		t.Fatalf("lint_dockerfile(GOOD).stages: got %d stages, want 2", len(stages))
	}
	stage0, _ := stages[0].(map[string]any)
	if got := stringAt(t, stage0, "name"); got != "build" {
		t.Fatalf("lint_dockerfile(GOOD).stages[0].name: got %q, want %q", got, "build")
	}
	if findings := arrayOf(t, good.JSON, "findings"); len(findings) != 0 {
		t.Fatalf("lint_dockerfile(GOOD).findings: got %v, want none", findings)
	}

	ignored := s.conn.CallTool("lint_dockerfile", map[string]any{"content": badDockerfile, "ignore": []any{"latest-tag", "no-healthcheck"}})
	if ignored.IsError {
		t.Fatalf("lint_dockerfile(ignore): unexpected error %q", ignored.Text)
	}
	for _, f := range arrayOf(t, ignored.JSON, "findings") {
		fm, _ := f.(map[string]any)
		rule := stringAt(t, fm, "rule")
		if rule == "latest-tag" || rule == "no-healthcheck" {
			t.Fatalf("lint_dockerfile(ignore): rule %q still reported", rule)
		}
	}
	both := s.conn.CallTool("lint_dockerfile", map[string]any{"content": badDockerfile, "path": file})
	if !both.IsError {
		t.Fatalf("lint_dockerfile(path and content): got success, want isError")
	}
	missing := s.conn.CallTool("lint_dockerfile", map[string]any{"path": filepath.Join(dir, "nope")})
	if !missing.IsError {
		t.Fatalf("lint_dockerfile(missing path): got success, want isError")
	}
	if want := "cannot read " + filepath.Join(dir, "nope") + ": ENOENT: no such file or directory, stat '" + filepath.Join(dir, "nope") + "'"; missing.Text != want {
		t.Fatalf("lint_dockerfile(missing path): got %q, want %q", missing.Text, want)
	}
}

// TestRulesHandleDigestsScratchBuildArgBasesRootUserChownAndSecretLiterals
// ports "rules handle digests, scratch, build-arg bases, root USER, chown and
// secret literals".
func TestRulesHandleDigestsScratchBuildArgBasesRootUserChownAndSecretLiterals(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	rulesOfText := func(text string) map[string]bool {
		t.Helper()
		r := s.conn.CallTool("lint_dockerfile", map[string]any{"content": text})
		if r.IsError {
			t.Fatalf("lint_dockerfile(%q): unexpected error %q", text, r.Text)
		}
		return rulesOf(t, r.JSON)
	}
	hasRule := func(rules map[string]bool, rule string) bool { return rules[rule] }

	if !hasRule(rulesOfText("FROM alpine:3.20\nUSER nobody\nHEALTHCHECK NONE\n"), "unpinned-digest") {
		t.Fatalf("rules(FROM alpine:3.20): missing unpinned-digest")
	}
	if !hasRule(rulesOfText("FROM alpine:latest\n"), "latest-tag") {
		t.Fatalf("rules(FROM alpine:latest): missing latest-tag")
	}
	if !hasRule(rulesOfText("FROM ghcr.io/org/image\n"), "latest-tag") {
		t.Fatalf("rules(FROM ghcr.io/org/image): missing latest-tag")
	}
	if hasRule(rulesOfText("FROM ghcr.io/org/image:1.2\n"), "latest-tag") {
		t.Fatalf("rules(FROM ghcr.io/org/image:1.2): unexpected latest-tag")
	}
	scratch := rulesOfText("FROM scratch\nCOPY --chown=1000:1000 app /app\nUSER 1000\nENTRYPOINT [\"/app\"]\n")
	if len(scratch) != 0 {
		t.Fatalf("rules(FROM scratch...): got %v, want none", scratch)
	}
	argBase := rulesOfText("ARG BASE=alpine:3.20\nFROM $BASE\nUSER nobody\nHEALTHCHECK NONE\n")
	if argBase["latest-tag"] {
		t.Fatalf("rules(declared build-arg base): unexpected latest-tag")
	}
	if !hasRule(rulesOfText("FROM ${UNDECLARED}\n"), "latest-tag") {
		t.Fatalf("rules(FROM ${UNDECLARED}): missing latest-tag")
	}
	root := s.conn.CallTool("lint_dockerfile", map[string]any{"content": "FROM alpine:3.20@sha256:aa\nUSER nobody\nUSER root\nHEALTHCHECK NONE\n"})
	if root.IsError {
		t.Fatalf("lint_dockerfile(root USER): unexpected error %q", root.Text)
	}
	for _, f := range arrayOf(t, root.JSON, "findings") {
		fm, _ := f.(map[string]any)
		if stringAt(t, fm, "rule") == "root-user" {
			if got := numberAt(t, fm, "line"); got != 3 {
				t.Fatalf("lint_dockerfile(root USER) root-user line: got %v, want 3", got)
			}
		}
	}
	if !hasRule(rulesOfText("FROM alpine:3.20@sha256:aa\nUSER nobody\nCOPY app /app\nHEALTHCHECK NONE\n"), "copy-chown-missing") {
		t.Fatalf("rules(COPY after USER): missing copy-chown-missing")
	}
	if !hasRule(rulesOfText("FROM alpine:3.20@sha256:aa\nRUN echo AKIAIOSFODNN7EXAMPLE > /k\nUSER nobody\nHEALTHCHECK NONE\n"), "secret-literal") {
		t.Fatalf("rules(AKIA literal): missing secret-literal")
	}
	if envVar := rulesOfText("FROM alpine:3.20@sha256:aa\nENV GITHUB_TOKEN=$TOKEN\nUSER nobody\nHEALTHCHECK NONE\n"); envVar["secret-in-env"] {
		t.Fatalf("rules(ENV GITHUB_TOKEN=$TOKEN): unexpected secret-in-env, variable references are not literals")
	}
	if !hasRule(rulesOfText("FROM alpine:3.20@sha256:aa\nENV SECRET_KEY value\nUSER nobody\nHEALTHCHECK NONE\n"), "secret-in-env") {
		t.Fatalf("rules(ENV SECRET_KEY value): missing secret-in-env")
	}
	// The upstream test lints the empty Dockerfile through the library, since
	// the tool schema refuses empty content.
	parsed, err := dockerfilelint.ParseDockerfile("")
	if err != nil {
		t.Fatalf("parseDockerfile(\"\"): %v", err)
	}
	emptyRules := map[string]bool{}
	for _, f := range dockerfilelint.Lint(parsed, nil) {
		emptyRules[f.Rule] = true
	}
	if !emptyRules["empty-dockerfile"] {
		t.Fatalf("rules(empty): missing empty-dockerfile (got %v)", emptyRules)
	}
	if !hasRule(rulesOfText("RUN echo hi\n"), "from-missing") {
		t.Fatalf("rules(RUN first): missing from-missing")
	}
	cache := rulesOfText("FROM debian:12@sha256:aa\nRUN --mount=type=cache,target=/var/lib/apt apt-get install -y --no-install-recommends git\nUSER nobody\nHEALTHCHECK NONE\n")
	if cache["apt-no-cleanup"] {
		t.Fatalf("rules(cache mount): unexpected apt-no-cleanup")
	}
}

// TestParseDockerfileHandlesDirectivesContinuationsCommentsInsideContinuationsAndHeredocs
// ports "parse_dockerfile handles directives, continuations, comments inside
// continuations and heredocs".
func TestParseDockerfileHandlesDirectivesContinuationsCommentsInsideContinuationsAndHeredocs(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()

	text := "# escape=`\nFROM alpine:3.20 AS base\nRUN apk add --no-cache `\n    # a comment in the middle\n    git\nRUN <<EOF\necho one\necho two\nEOF\nCOPY a b\n"
	r := s.conn.CallTool("parse_dockerfile", map[string]any{"content": text})
	if r.IsError {
		t.Fatalf("parse_dockerfile(escape): unexpected error %q", r.Text)
	}
	if got := stringAt(t, r.JSON, "escape"); got != "`" {
		t.Fatalf("parse_dockerfile.escape: got %q, want %q", got, "`")
	}
	stages := arrayOf(t, r.JSON, "stages")
	if len(stages) != 1 {
		t.Fatalf("parse_dockerfile.stages: got %d stages, want 1", len(stages))
	}
	if got := stringAt(t, stages[0].(map[string]any), "base"); got != "alpine:3.20" {
		t.Fatalf("parse_dockerfile.stages[0].base: got %q, want %q", got, "alpine:3.20")
	}
	instructions := arrayOf(t, r.JSON, "instructions")
	gotNames := make([]string, 0, len(instructions))
	for _, ins := range instructions {
		im, _ := ins.(map[string]any)
		gotNames = append(gotNames, stringAt(t, im, "instruction"))
	}
	if strings.Join(gotNames, ",") != "FROM,RUN,RUN,COPY" {
		t.Fatalf("parse_dockerfile.instructions: got %v, want [FROM RUN RUN COPY]", gotNames)
	}
	if got := stringAt(t, instructions[1].(map[string]any), "args"); got != "apk add --no-cache git" {
		t.Fatalf("parse_dockerfile.instructions[1].args: got %q, want %q", got, "apk add --no-cache git")
	}
	if got := numberAt(t, instructions[1].(map[string]any), "line"); got != 3 {
		t.Fatalf("parse_dockerfile.instructions[1].line: got %v, want 3", got)
	}
	if got := numberAt(t, instructions[1].(map[string]any), "end_line"); got != 5 {
		t.Fatalf("parse_dockerfile.instructions[1].end_line: got %v, want 5", got)
	}
	if got := numberAt(t, instructions[2].(map[string]any), "line"); got != 6 {
		t.Fatalf("parse_dockerfile.instructions[2].line: got %v, want 6", got)
	}
	if got := numberAt(t, instructions[2].(map[string]any), "end_line"); got != 9 {
		t.Fatalf("parse_dockerfile.instructions[2].end_line: got %v, want 9", got)
	}
	if args := stringAt(t, instructions[2].(map[string]any), "args"); !strings.Contains(args, "echo two") {
		t.Fatalf("parse_dockerfile.instructions[2].args: got %q, want match on /echo two/", args)
	}
	if got := numberAt(t, instructions[3].(map[string]any), "line"); got != 10 {
		t.Fatalf("parse_dockerfile.instructions[3].line: got %v, want 10", got)
	}

	platform := platformCheck(t, s)
	if platform.base != "node:22-slim" {
		t.Fatalf("parseDockerfile(platform).stages[0].base: got %q, want %q", platform.base, "node:22-slim")
	}
	if platform.name != "deps" {
		t.Fatalf("parseDockerfile(platform).stages[0].name: got %q, want %q", platform.name, "deps")
	}
	bad := s.conn.CallTool("parse_dockerfile", map[string]any{})
	if !bad.IsError {
		t.Fatalf("parse_dockerfile(no arguments): got success, want isError")
	}
	if !strings.Contains(bad.Text, "supply exactly one of path or content") {
		t.Fatalf("parse_dockerfile(no arguments): got %q, want match on /supply exactly one of path or content/", bad.Text)
	}
}

type platformStage struct {
	base string
	name string
}

func platformCheck(t *testing.T, s *session) platformStage {
	t.Helper()
	r := s.conn.CallTool("parse_dockerfile", map[string]any{
		"content": "FROM --platform=linux/amd64 node:22-slim AS deps\n",
	})
	if r.IsError {
		t.Fatalf("parse_dockerfile(platform): unexpected error %q", r.Text)
	}
	stages := arrayOf(t, r.JSON, "stages")
	if len(stages) == 0 {
		t.Fatalf("parse_dockerfile(platform): no stages in %v", r.JSON)
	}
	st := stages[0].(map[string]any)
	return platformStage{base: stringAt(t, st, "base"), name: stringAt(t, st, "name")}
}

// TestExplainRuleDocumentsEveryRule ports "explain_rule documents every rule".
func TestExplainRuleDocumentsEveryRule(t *testing.T) {
	s, closeConn := connected(t)
	defer closeConn()
	for _, rule := range dockerfilelint.RuleNames() {
		r := s.conn.CallTool("explain_rule", map[string]any{"rule": rule})
		if r.IsError {
			t.Fatalf("explain_rule(%q): unexpected error %q", rule, r.Text)
		}
		if got := stringAt(t, r.JSON, "rule"); got != rule {
			t.Fatalf("explain_rule(%q).rule: got %q", rule, got)
		}
		severity := stringAt(t, r.JSON, "severity")
		if severity != "error" && severity != "warning" && severity != "info" {
			t.Fatalf("explain_rule(%q).severity: got %q, want error, warning or info", rule, severity)
		}
	}
	bad := s.conn.CallTool("explain_rule", map[string]any{"rule": "nope"})
	if !bad.IsError {
		t.Fatalf("explain_rule(nope): got success, want isError")
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "dockerfile-lint")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name := stringAt(t, info, "name"); name != dockerfilelint.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, dockerfilelint.ServerName)
	}
}
