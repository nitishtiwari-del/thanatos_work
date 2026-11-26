package openapilint

import (
	"fmt"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "openapi-lint"
	ServerVersion = "0.1.0"
)

var localRead = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

func sourceParams() []*mcp.Param {
	return []*mcp.Param{
		mcp.Str("path").Len(1, 4096).Optional().Desc(fmt.Sprintf("Path to a local OpenAPI JSON or YAML file (up to %d bytes).", MaxDocumentBytes)),
		mcp.Union("document", mcp.Str("document").Len(1, MaxDocumentBytes), mcp.Record("document", 1<<30, nil)).
			Optional().Desc("The document itself, as JSON or YAML text or as an object. Alternative to path."),
	}
}

func loadFrom(args mcp.Args) (Source, error) {
	return LoadDocument(args.Str("path"), args.Has("path"), args.Value("document"), args.Has("document"))
}

// NewServer builds the openapi-lint MCP server.
func NewServer() *mcp.Server {
	ruleList := strings.Join(RuleNames, ", ")
	lintParams := append(sourceParams(), mcp.Array("ignore", mcp.Enum("", RuleNames...)).MaxItems(50).Optional().Desc("Rule ids to skip."))
	listParams := append(sourceParams(),
		mcp.Str("tag").MaxLen(100).Optional(),
		mcp.Enum("method", Methods...).Optional(),
		mcp.Str("path_prefix").MaxLen(500).Optional(),
	)
	getParams := append(sourceParams(),
		mcp.Str("operation_id").MaxLen(200).Optional(),
		mcp.Enum("method", Methods...).Optional(),
		mcp.Str("operation_path").MaxLen(500).Optional().Desc("Path template as written in the document, for example /users/{id}."),
	)
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Reads OpenAPI 3.0 and 3.1 documents (JSON or YAML, from a local path or inline). lint_openapi reports security and completeness problems with JSON Pointer paths; " +
			fmt.Sprintf("list_operations tabulates every operation with its effective security; get_operation returns one operation in full; explain_rule documents a rule. Rules: %s. ", ruleList) +
			"Only local #/ references are resolved. Findings describe the document, not the running API.",
		Tools: []*mcp.Tool{
			{
				Name:  "lint_openapi",
				Title: "Lint an OpenAPI document",
				Description: "Check an OpenAPI 3.x document and return findings sorted by severity (error, warning, info), each with a rule id, a JSON Pointer path into the document and a message. " +
					"Rules cover: openapi version, http server URLs, missing or unused security schemes, operations with no security requirement (and explicitly public ones), undefined schemes, " +
					"operations without responses or without a success response, responses and parameters without descriptions, path parameters not declared or not required, missing operationId " +
					"and duplicates, unversioned paths, request bodies without content, deprecated operations and undeclared tags. Pass ignore to silence rule ids.",
				Params:      lintParams,
				Annotations: localRead,
				Handler:     lintTool,
			},
			{
				Name:  "list_operations",
				Title: "List the operations of an OpenAPI document",
				Description: "Return every operation (method and path) with operationId, summary, tags, deprecated flag, effective security (the operation's own requirement, the global one, " +
					"'public' for security: [], or 'inherited-none' when nothing applies), parameters with location and required flag, request body media types and response codes. " +
					"Optional filters: tag, method, path_prefix.",
				Params:      listParams,
				Annotations: localRead,
				Handler:     listTool,
			},
			{
				Name:  "get_operation",
				Title: "Get one operation",
				Description: "Return the full definition of one operation, selected by operation_id or by method and path, with path-level parameters merged in and local $ref values resolved one level. " +
					"Useful for reading a single endpoint out of a large document.",
				Params:      getParams,
				Annotations: localRead,
				Handler:     getTool,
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

func lintTool(args mcp.Args) mcp.Result {
	src, err := loadFrom(args)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	findings := Lint(src.Doc, args.StrList("ignore"))
	counts := map[string]int{"error": 0, "warning": 0, "info": 0}
	items := make([]jsval.Value, 0, len(findings))
	for _, f := range findings {
		counts[f.Severity]++
		items = append(items, jsval.O(
			jsval.P("rule", jsval.S(f.Rule)),
			jsval.P("severity", jsval.S(f.Severity)),
			jsval.P("path", jsval.S(f.Path)),
			jsval.P("message", jsval.S(f.Message)),
		))
	}
	openapi := nullish(src.Doc.Get("openapi"))
	title := nullish(src.Doc.Get("info").Get("title"))
	return mcp.JSONResult(jsval.O(
		jsval.P("source", jsval.S(src.Name)),
		jsval.P("openapi", openapi),
		jsval.P("title", title),
		jsval.P("operations", jsval.I(len(ListOperations(src.Doc)))),
		jsval.P("error", jsval.I(counts["error"])),
		jsval.P("warning", jsval.I(counts["warning"])),
		jsval.P("info", jsval.I(counts["info"])),
		jsval.P("findings", jsval.A(items...)),
	))
}

func operationValue(op Operation) jsval.Value {
	id := jsval.NullValue()
	if op.HasID {
		id = jsval.S(op.OperationID)
	}
	summary := jsval.NullValue()
	if op.HasSummary {
		summary = jsval.S(op.Summary)
	}
	params := make([]jsval.Value, 0, len(op.Parameters))
	for _, p := range op.Parameters {
		params = append(params, jsval.O(
			jsval.P("name", jsval.S(p.Name)),
			jsval.P("in", jsval.S(p.In)),
			jsval.P("required", jsval.B(p.Required)),
		))
	}
	body := jsval.NullValue()
	if op.HasBody {
		body = jsval.Strings(op.RequestBody)
	}
	return jsval.O(
		jsval.P("method", jsval.S(op.Method)),
		jsval.P("path", jsval.S(op.Path)),
		jsval.P("operation_id", id),
		jsval.P("summary", summary),
		jsval.P("tags", jsval.Strings(op.Tags)),
		jsval.P("deprecated", jsval.B(op.Deprecated)),
		jsval.P("security", op.Security),
		jsval.P("parameters", jsval.A(params...)),
		jsval.P("request_body", body),
		jsval.P("responses", jsval.Strings(op.Responses)),
	)
}

func listTool(args mcp.Args) mcp.Result {
	src, err := loadFrom(args)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	ops := ListOperations(src.Doc)
	if tag := args.Str("tag"); tag != "" {
		filtered := ops[:0:0]
		for _, op := range ops {
			if containsString(op.Tags, tag) {
				filtered = append(filtered, op)
			}
		}
		ops = filtered
	}
	if method := args.Str("method"); method != "" {
		filtered := ops[:0:0]
		for _, op := range ops {
			if op.Method == strings.ToUpper(method) {
				filtered = append(filtered, op)
			}
		}
		ops = filtered
	}
	if prefix := args.Str("path_prefix"); prefix != "" {
		filtered := ops[:0:0]
		for _, op := range ops {
			if strings.HasPrefix(op.Path, prefix) {
				filtered = append(filtered, op)
			}
		}
		ops = filtered
	}
	items := make([]jsval.Value, 0, len(ops))
	for _, op := range ops {
		items = append(items, operationValue(op))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("source", jsval.S(src.Name)),
		jsval.P("count", jsval.I(len(ops))),
		jsval.P("operations", jsval.A(items...)),
	))
}

func getTool(args mcp.Args) mcp.Result {
	src, err := loadFrom(args)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	doc := src.Doc
	operationID := args.Str("operation_id")
	method := args.Str("method")
	operationPath := args.Str("operation_path")
	if operationID == "" && !(method != "" && operationPath != "") {
		return mcp.Fail("Supply operation_id, or both method and operation_path.")
	}
	paths := doc.Get("paths")
	if !paths.IsObject() {
		paths = jsval.O()
	}
	for _, p := range paths.Keys() {
		item := Deref(doc, paths.Get(p), 0)
		if !item.IsObject() {
			continue
		}
		for _, m := range Methods {
			op := item.Get(m)
			if !op.IsObject() {
				continue
			}
			matches := false
			if operationID != "" {
				matches = op.Get("operationId").IsString() && op.Get("operationId").Str() == operationID
			} else {
				matches = m == method && p == operationPath
			}
			if !matches {
				continue
			}
			params := []jsval.Value{}
			for _, list := range []jsval.Value{item.Get("parameters"), op.Get("parameters")} {
				if !list.IsArray() {
					continue
				}
				for _, x := range list.Items() {
					params = append(params, Deref(doc, x, 0))
				}
			}
			responses := jsval.NewObj()
			if op.Get("responses").IsObject() {
				for _, code := range op.Get("responses").Keys() {
					responses.Set(code, Deref(doc, op.Get("responses").Get(code), 0))
				}
			}
			merged := jsval.NewObj()
			for _, key := range op.Keys() {
				merged.Set(key, op.Get(key))
			}
			merged.Set("parameters", jsval.A(params...))
			merged.Set("requestBody", Deref(doc, op.Get("requestBody"), 0))
			merged.Set("responses", responses.Value())
			effective := nullish(op.Get("security"))
			if effective.IsNull() {
				effective = nullish(doc.Get("security"))
			}
			return mcp.JSONResult(jsval.O(
				jsval.P("method", jsval.S(strings.ToUpper(m))),
				jsval.P("path", jsval.S(p)),
				jsval.P("operation", merged.Value()),
				jsval.P("effective_security", effective),
			))
		}
	}
	if operationID != "" {
		return mcp.Failf("No operation with operationId %s.", jsval.Quote(operationID))
	}
	return mcp.Failf("No %s operation at %s.", strings.ToUpper(method), operationPath)
}

// nullish maps undefined and null to JSON null, the way ?? null does.
func nullish(v jsval.Value) jsval.Value {
	if v.IsUndefined() || v.IsNull() {
		return jsval.NullValue()
	}
	return v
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
