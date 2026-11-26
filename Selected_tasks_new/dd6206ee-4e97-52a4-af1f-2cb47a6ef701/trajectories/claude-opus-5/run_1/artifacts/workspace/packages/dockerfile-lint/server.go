package dockerfilelint

import (
	"fmt"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "dockerfile-lint"
	ServerVersion = "0.1.0"
)

var localRead = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

func sourceParams() []*mcp.Param {
	return []*mcp.Param{
		mcp.Str("path").Len(1, 4096).Optional().Desc(fmt.Sprintf("Path to a local Dockerfile (up to %d bytes).", MaxDockerfileBytes)),
		mcp.Str("content").Len(1, MaxDockerfileBytes).Optional().Desc("Dockerfile text. Alternative to path."),
	}
}

type source struct {
	text string
	name string
}

func load(args mcp.Args) (source, error) {
	hasPath := args.Has("path") && args.Str("path") != ""
	hasContent := args.Has("content") && args.Str("content") != ""
	if (hasPath && hasContent) || (!hasPath && !hasContent) {
		return source{}, fmt.Errorf("supply exactly one of path or content")
	}
	if args.Has("content") {
		return source{text: args.Str("content"), name: "inline"}, nil
	}
	abs := nodefs.Resolve(args.Str("path"))
	info, err := nodefs.Stat(abs)
	if err != nil {
		return source{}, fmt.Errorf("cannot read %s: %s", abs, err)
	}
	if !info.Mode().IsRegular() {
		return source{}, fmt.Errorf("%s is not a file", abs)
	}
	if info.Size() > MaxDockerfileBytes {
		return source{}, fmt.Errorf("%s is %d bytes; the limit is %d", abs, info.Size(), MaxDockerfileBytes)
	}
	data, err := nodefs.ReadFile(abs)
	if err != nil {
		return source{}, err
	}
	return source{text: string(data), name: abs}, nil
}

// NewServer builds the dockerfile-lint MCP server.
func NewServer() *mcp.Server {
	ruleList := strings.Join(RuleNames, ", ")
	lintParams := append(sourceParams(), mcp.Array("ignore", mcp.Enum("", RuleNames...)).MaxItems(50).Optional().Desc("Rule ids to skip."))
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Lints Dockerfiles without running Docker. lint_dockerfile returns findings with rule ids, line numbers and fixes; parse_dockerfile returns the instructions and build stages; " +
			fmt.Sprintf("explain_rule documents one rule. Rules: %s. Findings are static observations about the file; they do not scan the image or its packages.", ruleList),
		Tools: []*mcp.Tool{
			{
				Name:  "lint_dockerfile",
				Title: "Lint a Dockerfile",
				Description: "Parse a Dockerfile (comments, escape directive, line continuations, heredocs, multi-stage builds) and return findings sorted by severity with line numbers and fixes. " +
					"Checks: final stage running as root, base images without a tag or with :latest, images without a digest, credential-like names in ENV or ARG, credential literals in RUN, " +
					"missing HEALTHCHECK, apt-get install without list cleanup or --no-install-recommends, apt-get upgrade, apk add without --no-cache, pip without --no-cache-dir, ADD for plain files " +
					"or remote URLs, curl piped to a shell, sudo, relative WORKDIR, repeated CMD or ENTRYPOINT, shell-form CMD, EXPOSE 22, MAINTAINER, copying the whole build context, " +
					"and COPY after USER without --chown. Pass ignore to silence rule ids.",
				Params:      lintParams,
				Annotations: localRead,
				Handler:     lintTool,
			},
			{
				Name:  "parse_dockerfile",
				Title: "Parse a Dockerfile",
				Description: "Return the Dockerfile's instructions in order (instruction keyword, arguments with continuations joined, start and end line, stage index) and its build stages " +
					"(index, AS name, base image, line), plus the escape character in effect.",
				Params:      sourceParams(),
				Annotations: localRead,
				Handler:     parseTool,
			},
			{
				Name:        "explain_rule",
				Title:       "Explain a lint rule",
				Description: fmt.Sprintf("Describe one lint rule: its default severity, what it detects and how to fix it. Rules: %s.", ruleList),
				Params:      []*mcp.Param{mcp.Enum("rule", RuleNames...)},
				Annotations: localRead,
				Handler:     explainTool,
			},
		},
	}
}

func stageValue(s Stage) jsval.Value {
	name := jsval.NullValue()
	if s.Name != "" {
		name = jsval.S(s.Name)
	}
	return jsval.O(
		jsval.P("index", jsval.I(s.Index)),
		jsval.P("name", name),
		jsval.P("base", jsval.S(s.Base)),
		jsval.P("line", jsval.I(s.Line)),
	)
}

func lintTool(args mcp.Args) mcp.Result {
	src, err := load(args)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	parsed, err := ParseDockerfile(src.text)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	findings := Lint(parsed, args.StrList("ignore"))
	counts := map[string]int{"error": 0, "warning": 0, "info": 0}
	items := make([]jsval.Value, 0, len(findings))
	for _, f := range findings {
		counts[f.Severity]++
		items = append(items, jsval.O(
			jsval.P("rule", jsval.S(f.Rule)),
			jsval.P("severity", jsval.S(f.Severity)),
			jsval.P("line", jsval.I(f.Line)),
			jsval.P("message", jsval.S(f.Message)),
			jsval.P("fix", jsval.S(f.Fix)),
		))
	}
	stages := make([]jsval.Value, 0, len(parsed.Stages))
	for _, s := range parsed.Stages {
		stages = append(stages, stageValue(s))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("source", jsval.S(src.name)),
		jsval.P("instructions", jsval.I(len(parsed.Instructions))),
		jsval.P("stages", jsval.A(stages...)),
		jsval.P("error", jsval.I(counts["error"])),
		jsval.P("warning", jsval.I(counts["warning"])),
		jsval.P("info", jsval.I(counts["info"])),
		jsval.P("findings", jsval.A(items...)),
	))
}

func parseTool(args mcp.Args) mcp.Result {
	src, err := load(args)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	parsed, err := ParseDockerfile(src.text)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	stages := make([]jsval.Value, 0, len(parsed.Stages))
	for _, s := range parsed.Stages {
		stages = append(stages, stageValue(s))
	}
	instructions := make([]jsval.Value, 0, len(parsed.Instructions))
	for _, ins := range parsed.Instructions {
		instructions = append(instructions, jsval.O(
			jsval.P("line", jsval.I(ins.Line)),
			jsval.P("end_line", jsval.I(ins.EndLine)),
			jsval.P("instruction", jsval.S(ins.Instruction)),
			jsval.P("args", jsval.S(ins.Args)),
			jsval.P("stage", jsval.I(ins.Stage)),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("source", jsval.S(src.name)),
		jsval.P("escape", jsval.S(parsed.Escape)),
		jsval.P("stages", jsval.A(stages...)),
		jsval.P("instructions", jsval.A(instructions...)),
	))
}

func explainTool(args mcp.Args) mcp.Result {
	rule := args.Str("rule")
	doc := Rules[rule]
	return mcp.JSONResult(jsval.O(
		jsval.P("rule", jsval.S(rule)),
		jsval.P("severity", jsval.S(doc.Severity)),
		jsval.P("description", jsval.S(doc.Description)),
		jsval.P("fix", jsval.S(doc.Fix)),
	))
}
