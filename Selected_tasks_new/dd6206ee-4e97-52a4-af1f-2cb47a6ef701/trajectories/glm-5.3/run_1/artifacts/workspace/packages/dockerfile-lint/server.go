// Package dockerfilelint also wires the MCP server: the three tools the
// TypeScript server exposes, with the same results.
package dockerfilelint

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "dockerfile-lint"
	ServerVersion = "0.1.0"
)

// jsonResult renders a value like the original's JSON.stringify(value, null, 1).
func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	text, err := jsval.Stringify(value, 1)
	if err != nil {
		return mcpserver.CallToolResult{Text: err.Error(), IsError: true}
	}
	return mcpserver.CallToolResult{Text: text}
}

// failResult is the original's fail() helper.
func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// load reads the Dockerfile from exactly one of path or content.
func load(path, content string, pathSet, contentSet bool) (string, string, error) {
	if (pathSet && contentSet) || (!pathSet && !contentSet) {
		return "", "", fmt.Errorf("supply exactly one of path or content")
	}
	if contentSet {
		return content, "inline", nil
	}
	abs := nodefs.Resolve(path)
	st, err := os.Stat(abs)
	if err != nil {
		return "", "", fmt.Errorf("cannot read %s: %s", abs, nodefs.StatErrorText(err, abs))
	}
	if st.IsDir() {
		return "", "", fmt.Errorf("%s is not a file", abs)
	}
	if st.Size() > MaxDockerfileBytes {
		return "", "", fmt.Errorf("%s is %d bytes; the limit is %d", abs, st.Size(), MaxDockerfileBytes)
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", "", fmt.Errorf("cannot read %s: %s", abs, nodefs.StatErrorText(err, abs))
	}
	return string(data), abs, nil
}

// NewServer wires the three tools in the order the original registers them.
func NewServer() *mcpserver.Server {
	ruleNames := RuleNames()
	instructions := "Lints Dockerfiles without running Docker. lint_dockerfile returns findings with rule ids, line numbers and fixes; parse_dockerfile returns the instructions and build stages; " +
		"explain_rule documents one rule. Rules: " + strings.Join(ruleNames, ", ") + ". Findings are static observations about the file; they do not scan the image or its packages."
	server := mcpserver.New(ServerName, ServerVersion, instructions)

	sourceShape := func() []mcpserver.Field {
		return []mcpserver.Field{
			{Name: "path", Schema: mcpserver.String().Min(1).Max(4096).Optional().Describe(fmt.Sprintf("Path to a local Dockerfile (up to %d bytes).", MaxDockerfileBytes))},
			{Name: "content", Schema: mcpserver.String().Min(1).Max(MaxDockerfileBytes).Optional().Describe("Dockerfile text. Alternative to path.")},
		}
	}
	localRead := jsval.NewObj()
	localRead.Set("readOnlyHint", true)
	localRead.Set("destructiveHint", false)
	localRead.Set("idempotentHint", true)
	localRead.Set("openWorldHint", false)

	server.RegisterTool(&mcpserver.Tool{
		Name:  "lint_dockerfile",
		Title: "Lint a Dockerfile",
		Description: "Parse a Dockerfile (comments, escape directive, line continuations, heredocs, multi-stage builds) and return findings sorted by severity with line numbers and fixes. " +
			"Checks: final stage running as root, base images without a tag or with :latest, images without a digest, credential-like names in ENV or ARG, credential literals in RUN, " +
			"missing HEALTHCHECK, apt-get install without list cleanup or --no-install-recommends, apt-get upgrade, apk add without --no-cache, pip without --no-cache-dir, ADD for plain files " +
			"or remote URLs, curl piped to a shell, sudo, relative WORKDIR, repeated CMD or ENTRYPOINT, shell-form CMD, EXPOSE 22, MAINTAINER, copying the whole build context, " +
			"and COPY after USER without --chown. Pass ignore to silence rule ids.",
		Schema: mcpserver.Object(append(sourceShape(),
			mcpserver.Field{Name: "ignore", Schema: mcpserver.Array(mcpserver.Enum(ruleNames...)).Max(50).Optional().Describe("Rule ids to skip.")},
		)...),
		Annotations: localRead,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			path, pathSet := args.GetString("path")
			content, contentSet := args.GetString("content")
			var ignore []string
			if raw, ok := args.Get("ignore"); ok {
				if arr, isArr := raw.(*jsval.Arr); isArr {
					for _, item := range arr.Items {
						if s, isStr := item.(string); isStr {
							ignore = append(ignore, s)
						}
					}
				}
			}
			text, source, err := load(path, content, pathSet, contentSet)
			if err != nil {
				return failResult(err.Error()), nil
			}
			parsed, err := ParseDockerfile(text)
			if err != nil {
				return failResult(err.Error()), nil
			}
			findings := Lint(parsed, ignore)
			counts := map[string]int{"error": 0, "warning": 0, "info": 0}
			for _, f := range findings {
				counts[string(f.Severity)]++
			}
			result := jsval.NewObj()
			result.Set("source", source)
			result.Set("instructions", float64(len(parsed.Instructions)))
			stages := &jsval.Arr{}
			for _, s := range parsed.Stages {
				stage := jsval.NewObj()
				stage.Set("index", float64(s.Index))
				name := jsval.Value(nil)
				if s.Name != "" {
					name = s.Name
				}
				stage.Set("name", name)
				stage.Set("base", s.Base)
				stage.Set("line", float64(s.Line))
				stages.Append(stage)
			}
			result.Set("stages", stages)
			result.Set("error", float64(counts["error"]))
			result.Set("warning", float64(counts["warning"]))
			result.Set("info", float64(counts["info"]))
			findingsArr := &jsval.Arr{}
			for _, f := range findings {
				finding := jsval.NewObj()
				finding.Set("rule", f.Rule)
				finding.Set("severity", string(f.Severity))
				finding.Set("line", float64(f.Line))
				finding.Set("message", f.Message)
				finding.Set("fix", f.Fix)
				findingsArr.Append(finding)
			}
			result.Set("findings", findingsArr)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "parse_dockerfile",
		Title: "Parse a Dockerfile",
		Description: "Return the Dockerfile's instructions in order (instruction keyword, arguments with continuations joined, start and end line, stage index) and its build stages " +
			"(index, AS name, base image, line), plus the escape character in effect.",
		Schema:      mcpserver.Object(sourceShape()...),
		Annotations: localRead,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			path, pathSet := args.GetString("path")
			content, contentSet := args.GetString("content")
			text, source, err := load(path, content, pathSet, contentSet)
			if err != nil {
				return failResult(err.Error()), nil
			}
			parsed, err := ParseDockerfile(text)
			if err != nil {
				return failResult(err.Error()), nil
			}
			result := jsval.NewObj()
			result.Set("source", source)
			result.Set("escape", parsed.Escape)
			stages := &jsval.Arr{}
			for _, s := range parsed.Stages {
				stage := jsval.NewObj()
				stage.Set("index", float64(s.Index))
				name := jsval.Value(nil)
				if s.Name != "" {
					name = s.Name
				}
				stage.Set("name", name)
				stage.Set("base", s.Base)
				stage.Set("line", float64(s.Line))
				stages.Append(stage)
			}
			result.Set("stages", stages)
			instructions := &jsval.Arr{}
			for _, ins := range parsed.Instructions {
				entry := jsval.NewObj()
				entry.Set("line", float64(ins.Line))
				entry.Set("end_line", float64(ins.EndLine))
				entry.Set("instruction", ins.Instruction)
				entry.Set("args", ins.Args)
				entry.Set("stage", float64(ins.Stage))
				instructions.Append(entry)
			}
			result.Set("instructions", instructions)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:        "explain_rule",
		Title:       "Explain a lint rule",
		Description: "Describe one lint rule: its default severity, what it detects and how to fix it. Rules: " + strings.Join(ruleNames, ", ") + ".",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "rule", Schema: mcpserver.Enum(ruleNames...)},
		),
		Annotations: localRead,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			rule, _ := args.GetString("rule")
			doc, ok := RuleDocOf(rule)
			if !ok {
				return failResult("unknown rule " + strconv.Quote(rule)), nil
			}
			result := jsval.NewObj()
			result.Set("rule", rule)
			result.Set("severity", string(doc.Severity))
			result.Set("description", doc.Description)
			result.Set("fix", doc.Fix)
			return jsonResult(result), nil
		},
	})

	return server
}
