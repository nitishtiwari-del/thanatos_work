package dockerfilelint

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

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

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

func TestListsTheThreeTools(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	names := c.ToolNames()
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	mcptest.EqualSlice(t, "tools/list names sorted", sorted, []string{"explain_rule", "lint_dockerfile", "parse_dockerfile"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestLintDockerfileFindsEveryPlantedProblemAndStaysQuietOnAGoodFile(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	r := c.CallJSON("lint_dockerfile", args(jsval.P("content", jsval.S(badDockerfile))))
	rules := mcptest.FieldOf(r.Get("findings"), "rule")
	for _, expected := range []string{"latest-tag", "maintainer-deprecated", "secret-in-env", "secret-in-arg", "apt-no-cleanup",
		"apt-no-recommends", "curl-pipe-shell", "sudo", "apk-no-cache", "pip-no-cache", "add-for-copy", "add-remote",
		"workdir-relative", "copy-whole-context", "expose-ssh", "shell-form-cmd", "multiple-cmd", "root-user", "no-healthcheck"} {
		mcptest.AnyMatch(t, "lint_dockerfile rules", rules, "^"+expected+"$")
	}
	mcptest.NoneMatch(t, "lint_dockerfile rules", rules, "^secret-literal$")
	mcptest.Equal(t, "lint_dockerfile curl-pipe-shell line (continuations report the first line)", findingLine(t, r, "curl-pipe-shell"), 6)
	mcptest.Equal(t, "lint_dockerfile add-for-copy line", findingLine(t, r, "add-for-copy"), 10)
	for _, f := range r.Get("findings").Items() {
		if f.Get("rule").Str() == "add-for-copy" && int(f.Get("line").Num()) == 12 {
			t.Errorf("lint_dockerfile reported add-for-copy on line 12, want tar archives to be a legitimate ADD")
		}
	}
	mcptest.Equal(t, "lint_dockerfile findings[0].severity", r.Get("findings").Items()[0].Get("severity").Str(), "error")
	for _, f := range r.Get("findings").Items() {
		mcptest.True(t, "lint_dockerfile finding fix is a sentence", len(f.Get("fix").Str()) > 10)
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(file, []byte(goodDockerfile), 0o644); err != nil {
		t.Fatalf("writing %s failed: %v", file, err)
	}
	good := c.CallJSON("lint_dockerfile", args(jsval.P("path", jsval.S(file))))
	mcptest.Equal(t, "lint_dockerfile source", good.Get("source").Str(), file)
	mcptest.Equal(t, "lint_dockerfile stage count", len(good.Get("stages").Items()), 2)
	mcptest.Equal(t, "lint_dockerfile stages[0].name", good.Get("stages").Items()[0].Get("name").Str(), "build")
	mcptest.Equal(t, "lint_dockerfile findings on a good file", len(good.Get("findings").Items()), 0)

	ignored := c.CallJSON("lint_dockerfile", args(
		jsval.P("content", jsval.S(badDockerfile)),
		jsval.P("ignore", jsval.Strings([]string{"latest-tag", "no-healthcheck"})),
	))
	ignoredRules := mcptest.FieldOf(ignored.Get("findings"), "rule")
	mcptest.NoneMatch(t, "lint_dockerfile ignored rules", ignoredRules, "^(latest-tag|no-healthcheck)$")

	both := c.Call("lint_dockerfile", args(jsval.P("content", jsval.S(badDockerfile)), jsval.P("path", jsval.S(file))))
	mcptest.True(t, "lint_dockerfile with both path and content isError", both.IsError)
	missing := c.Call("lint_dockerfile", args(jsval.P("path", jsval.S(filepath.Join(dir, "nope")))))
	mcptest.True(t, "lint_dockerfile with a missing path isError", missing.IsError)
}

func findingLine(t *testing.T, result jsval.Value, rule string) int {
	t.Helper()
	for _, f := range result.Get("findings").Items() {
		if f.Get("rule").Str() == rule {
			return int(f.Get("line").Num())
		}
	}
	t.Fatalf("lint_dockerfile findings have no %s rule, want one", rule)
	return 0
}

func TestRulesHandleDigestsScratchBuildArgBasesRootUSERChownAndSecretLiterals(t *testing.T) {
	rules := func(text string) []string {
		parsed, err := ParseDockerfile(text)
		if err != nil {
			t.Fatalf("ParseDockerfile(%q) returned error %v, want a parsed file", text, err)
		}
		out := []string{}
		for _, f := range Lint(parsed, nil) {
			out = append(out, f.Rule)
		}
		return out
	}
	mcptest.AnyMatch(t, `Lint("FROM alpine:3.20")`, rules("FROM alpine:3.20\nUSER nobody\nHEALTHCHECK NONE\n"), "^unpinned-digest$")
	mcptest.AnyMatch(t, `Lint("FROM alpine:latest")`, rules("FROM alpine:latest\n"), "^latest-tag$")
	mcptest.AnyMatch(t, `Lint("FROM ghcr.io/org/image")`, rules("FROM ghcr.io/org/image\n"), "^latest-tag$")
	mcptest.NoneMatch(t, `Lint("FROM ghcr.io/org/image:1.2")`, rules("FROM ghcr.io/org/image:1.2\n"), "^latest-tag$")
	mcptest.EqualSlice(t, `Lint("FROM scratch ...")`, rules("FROM scratch\nCOPY --chown=1000:1000 app /app\nUSER 1000\nENTRYPOINT [\"/app\"]\n"), []string{})
	mcptest.NoneMatch(t, `Lint("ARG BASE=alpine:3.20\nFROM $BASE")`, rules("ARG BASE=alpine:3.20\nFROM $BASE\nUSER nobody\nHEALTHCHECK NONE\n"), "^latest-tag$")
	mcptest.AnyMatch(t, `Lint("FROM ${UNDECLARED}")`, rules("FROM ${UNDECLARED}\n"), "^latest-tag$")

	parsed, err := ParseDockerfile("FROM alpine:3.20@sha256:aa\nUSER nobody\nUSER root\nHEALTHCHECK NONE\n")
	if err != nil {
		t.Fatalf("ParseDockerfile of the root USER file returned error %v, want a parsed file", err)
	}
	line := 0
	for _, f := range Lint(parsed, nil) {
		if f.Rule == "root-user" {
			line = f.Line
		}
	}
	mcptest.Equal(t, "Lint root-user line for a trailing USER root", line, 3)

	mcptest.AnyMatch(t, `Lint("COPY after USER")`, rules("FROM alpine:3.20@sha256:aa\nUSER nobody\nCOPY app /app\nHEALTHCHECK NONE\n"), "^copy-chown-missing$")
	mcptest.AnyMatch(t, `Lint("RUN echo AKIA...")`, rules("FROM alpine:3.20@sha256:aa\nRUN echo AKIAIOSFODNN7EXAMPLE > /k\nUSER nobody\nHEALTHCHECK NONE\n"), "^secret-literal$")
	mcptest.NoneMatch(t, `Lint("ENV GITHUB_TOKEN=$TOKEN") (variable references are not literals)`,
		rules("FROM alpine:3.20@sha256:aa\nENV GITHUB_TOKEN=$TOKEN\nUSER nobody\nHEALTHCHECK NONE\n"), "^secret-in-env$")
	mcptest.AnyMatch(t, `Lint("ENV SECRET_KEY value")`, rules("FROM alpine:3.20@sha256:aa\nENV SECRET_KEY value\nUSER nobody\nHEALTHCHECK NONE\n"), "^secret-in-env$")
	mcptest.AnyMatch(t, `Lint("")`, rules(""), "^empty-dockerfile$")
	mcptest.AnyMatch(t, `Lint("RUN echo hi")`, rules("RUN echo hi\n"), "^from-missing$")
	mcptest.NoneMatch(t, `Lint("RUN --mount=type=cache,target=/var/lib/apt apt-get install")`,
		rules("FROM debian:12@sha256:aa\nRUN --mount=type=cache,target=/var/lib/apt apt-get install -y --no-install-recommends git\nUSER nobody\nHEALTHCHECK NONE\n"), "^apt-no-cleanup$")
}

func TestParseDockerfileHandlesDirectivesContinuationsCommentsInsideContinuationsAndHeredocs(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	text := "# escape=`\nFROM alpine:3.20 AS base\nRUN apk add --no-cache `\n    # a comment in the middle\n    git\nRUN <<EOF\necho one\necho two\nEOF\nCOPY a b\n"
	r := c.CallJSON("parse_dockerfile", args(jsval.P("content", jsval.S(text))))
	mcptest.Equal(t, "parse_dockerfile escape", r.Get("escape").Str(), "`")
	stages := r.Get("stages")
	mcptest.Equal(t, "parse_dockerfile stage count", len(stages.Items()), 1)
	stage := stages.Items()[0]
	mcptest.Equal(t, "parse_dockerfile stages[0].index", int(stage.Get("index").Num()), 0)
	mcptest.Equal(t, "parse_dockerfile stages[0].name", stage.Get("name").Str(), "base")
	mcptest.Equal(t, "parse_dockerfile stages[0].base", stage.Get("base").Str(), "alpine:3.20")
	mcptest.Equal(t, "parse_dockerfile stages[0].line", int(stage.Get("line").Num()), 2)
	instructions := r.Get("instructions")
	mcptest.EqualSlice(t, "parse_dockerfile instruction keywords", mcptest.FieldOf(instructions, "instruction"), []string{"FROM", "RUN", "RUN", "COPY"})
	mcptest.Equal(t, "parse_dockerfile instructions[1].args", instructions.Items()[1].Get("args").Str(), "apk add --no-cache git")
	mcptest.EqualSlice(t, "parse_dockerfile instructions[1] line range",
		[]int{int(instructions.Items()[1].Get("line").Num()), int(instructions.Items()[1].Get("end_line").Num())}, []int{3, 5})
	mcptest.EqualSlice(t, "parse_dockerfile instructions[2] line range",
		[]int{int(instructions.Items()[2].Get("line").Num()), int(instructions.Items()[2].Get("end_line").Num())}, []int{6, 9})
	mcptest.Match(t, "parse_dockerfile instructions[2].args", instructions.Items()[2].Get("args").Str(), "echo two")
	mcptest.Equal(t, "parse_dockerfile instructions[3].line", int(instructions.Items()[3].Get("line").Num()), 10)

	platform, err := ParseDockerfile("FROM --platform=linux/amd64 node:22-slim AS deps\n")
	if err != nil {
		t.Fatalf("ParseDockerfile of a --platform FROM returned error %v, want a parsed file", err)
	}
	mcptest.Equal(t, "ParseDockerfile stages[0].base with --platform", platform.Stages[0].Base, "node:22-slim")
	mcptest.Equal(t, "ParseDockerfile stages[0].name with --platform", platform.Stages[0].Name, "deps")

	bad := c.Call("parse_dockerfile", args())
	mcptest.True(t, "parse_dockerfile without path or content isError", bad.IsError)
}

func TestExplainRuleDocumentsEveryRule(t *testing.T) {
	c := mcptest.Connect(t, NewServer())
	for _, rule := range RuleNames {
		r := c.CallJSON("explain_rule", args(jsval.P("rule", jsval.S(rule))))
		mcptest.Equal(t, "explain_rule "+rule+" rule", r.Get("rule").Str(), rule)
		mcptest.AnyMatch(t, "explain_rule "+rule+" severity", []string{r.Get("severity").Str()}, "^(error|warning|info)$")
	}
	bad := c.Call("explain_rule", args(jsval.P("rule", jsval.S("nope"))))
	mcptest.True(t, `explain_rule "nope" isError`, bad.IsError)
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-dockerfile-lint"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
