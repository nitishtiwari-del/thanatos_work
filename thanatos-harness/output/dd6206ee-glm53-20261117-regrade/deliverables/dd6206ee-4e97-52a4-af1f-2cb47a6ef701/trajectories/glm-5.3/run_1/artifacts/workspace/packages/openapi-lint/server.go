package openapilint

import (
	"fmt"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "openapi-lint"
	ServerVersion = "0.1.0"
)

func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// localReadAnnotations marks the tools read-only and offline.
func localReadAnnotations() *jsval.Obj {
	annotations := jsval.NewObj()
	annotations.Set("readOnlyHint", true)
	annotations.Set("destructiveHint", false)
	annotations.Set("idempotentHint", true)
	annotations.Set("openWorldHint", false)
	return annotations
}

// sourceFields builds the shared path and document schema fields.
func sourceFields() []mcpserver.Field {
	return []mcpserver.Field{
		{Name: "path", Schema: mcpserver.String().Min(1).Max(4096).Optional().Describe(fmt.Sprintf("Path to a local OpenAPI JSON or YAML file (up to %d bytes).", MaxDocumentBytes))},
		{Name: "document", Schema: mcpserver.Union(
			mcpserver.String().Min(1).Max(MaxDocumentBytes),
			mcpserver.Record(mcpserver.String(), mcpserver.Unknown()),
		).Optional().Describe("The document itself, as JSON or YAML text or as an object. Alternative to path.")},
	}
}

// NewServer wires the four tools in the original's order.
func NewServer() *mcpserver.Server {
	ruleNames := RuleNames()
	server := mcpserver.New(ServerName, ServerVersion,
		"Reads OpenAPI 3.0 and 3.1 documents (JSON or YAML, from a local path or inline). lint_openapi reports security and completeness problems with JSON Pointer paths; "+
			"list_operations tabulates every operation with its effective security; get_operation returns one operation in full; explain_rule documents a rule. Rules: "+strings.Join(ruleNames, ", ")+". "+
			"Only local #/ references are resolved. Findings describe the document, not the running API.")

	ignore := make([]mcpserver.Field, 0, 3)
	ignore = append(ignore, sourceFields()...)
	ignore = append(ignore, mcpserver.Field{Name: "ignore", Schema: mcpserver.Array(mcpserver.Enum(ruleNames...)).Max(50).Optional().Describe("Rule ids to skip.")})
	server.RegisterTool(&mcpserver.Tool{
		Name:  "lint_openapi",
		Title: "Lint an OpenAPI document",
		Description: "Check an OpenAPI 3.x document and return findings sorted by severity (error, warning, info), each with a rule id, a JSON Pointer path into the document and a message. " +
			"Rules cover: openapi version, http server URLs, missing or unused security schemes, operations with no security requirement (and explicitly public ones), undefined schemes, " +
			"operations without responses or without a success response, responses and parameters without descriptions, path parameters not declared or not required, missing operationId " +
			"and duplicates, unversioned paths, request bodies without content, deprecated operations and undeclared tags. Pass ignore to silence rule ids.",
		Schema:      mcpserver.Object(ignore...),
		Annotations: localReadAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			loaded, err := LoadDocument(callPath(args), hasField(args, "path"), mustGet(args, "document"), hasField(args, "document"))
			if err != nil {
				return failResult(err.Error()), nil
			}
			ignoreList := []string{}
			if ignoreValues := asArray(args, "ignore"); ignoreValues != nil {
				for _, item := range ignoreValues.Items {
					if text, ok := item.(string); ok {
						ignoreList = append(ignoreList, text)
					}
				}
			}
			findings := Lint(loaded.Doc, ListOptions{Ignore: ignoreList})
			counts := map[string]int{"error": 0, "warning": 0, "info": 0}
			findingArray := &jsval.Arr{}
			for _, finding := range findings {
				counts[string(finding.Severity)]++
				entry := jsval.NewObj()
				entry.Set("rule", finding.Rule)
				entry.Set("severity", string(finding.Severity))
				entry.Set("path", finding.Path)
				entry.Set("message", finding.Message)
				findingArray.Append(entry)
			}
			result := jsval.NewObj()
			result.Set("source", loaded.Source)
			if value, present := loaded.Doc.Get("openapi"); present {
				result.Set("openapi", value)
			} else {
				result.Set("openapi", nil)
			}
			if info := asObject(loaded.Doc, "info"); info != nil {
				if title, ok := asString(info, "title"); ok {
					result.Set("title", title)
				} else {
					result.Set("title", nil)
				}
			} else {
				result.Set("title", nil)
			}
			result.Set("operations", float64(len(ListOperations(loaded.Doc))))
			result.Set("error", float64(counts["error"]))
			result.Set("warning", float64(counts["warning"]))
			result.Set("info", float64(counts["info"]))
			result.Set("findings", findingArray)
			return jsonResult(result), nil
		},
	})

	listFields := append(sourceFields(),
		mcpserver.Field{Name: "tag", Schema: mcpserver.String().Max(100).Optional()},
		mcpserver.Field{Name: "method", Schema: mcpserver.Enum(Methods...).Optional()},
		mcpserver.Field{Name: "path_prefix", Schema: mcpserver.String().Max(500).Optional()},
	)
	server.RegisterTool(&mcpserver.Tool{
		Name:  "list_operations",
		Title: "List the operations of an OpenAPI document",
		Description: "Return every operation (method and path) with operationId, summary, tags, deprecated flag, effective security (the operation's own requirement, the global one, " +
			"'public' for security: [], or 'inherited-none' when nothing applies), parameters with location and required flag, request body media types and response codes. " +
			"Optional filters: tag, method, path_prefix.",
		Schema:      mcpserver.Object(listFields...),
		Annotations: localReadAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			loaded, err := LoadDocument(callPath(args), hasField(args, "path"), mustGet(args, "document"), hasField(args, "document"))
			if err != nil {
				return failResult(err.Error()), nil
			}
			tag, _ := asString(args, "tag")
			method, _ := asString(args, "method")
			pathPrefix, _ := asString(args, "path_prefix")
			operations := ListOperations(loaded.Doc)
			if tag != "" {
				filtered := []*jsval.Obj{}
				for _, op := range operations {
					if tags := asArray(op, "tags"); tags != nil {
						for _, item := range tags.Items {
							if text, ok := item.(string); ok && text == tag {
								filtered = append(filtered, op)
								break
							}
						}
					}
				}
				operations = filtered
			}
			if method != "" {
				filtered := []*jsval.Obj{}
				for _, op := range operations {
					if opMethod, _ := asString(op, "method"); strings.EqualFold(opMethod, method) {
						filtered = append(filtered, op)
					}
				}
				operations = filtered
			}
			if pathPrefix != "" {
				filtered := []*jsval.Obj{}
				for _, op := range operations {
					if opPath, _ := asString(op, "path"); strings.HasPrefix(opPath, pathPrefix) {
						filtered = append(filtered, op)
					}
				}
				operations = filtered
			}
			operationArray := &jsval.Arr{}
			for _, op := range operations {
				operationArray.Append(op)
			}
			result := jsval.NewObj()
			result.Set("source", loaded.Source)
			result.Set("count", float64(len(operations)))
			result.Set("operations", operationArray)
			return jsonResult(result), nil
		},
	})

	getFields := append(sourceFields(),
		mcpserver.Field{Name: "operation_id", Schema: mcpserver.String().Max(200).Optional()},
		mcpserver.Field{Name: "method", Schema: mcpserver.Enum(Methods...).Optional()},
		mcpserver.Field{Name: "operation_path", Schema: mcpserver.String().Max(500).Optional().Describe("Path template as written in the document, for example /users/{id}.")},
	)
	server.RegisterTool(&mcpserver.Tool{
		Name:  "get_operation",
		Title: "Get one operation",
		Description: "Return the full definition of one operation, selected by operation_id or by method and path, with path-level parameters merged in and local $ref values resolved one level. " +
			"Useful for reading a single endpoint out of a large document.",
		Schema:      mcpserver.Object(getFields...),
		Annotations: localReadAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			loaded, err := LoadDocument(callPath(args), hasField(args, "path"), mustGet(args, "document"), hasField(args, "document"))
			if err != nil {
				return failResult(err.Error()), nil
			}
			operationID, _ := asString(args, "operation_id")
			method, _ := asString(args, "method")
			operationPath, _ := asString(args, "operation_path")
			if operationID == "" && (method == "" || operationPath == "") {
				return failResult("Supply operation_id, or both method and operation_path."), nil
			}
			paths := pathsObj(loaded.Doc)
			for _, pathEntry := range paths.Entries() {
				path := pathEntry.Key
				item, isObj := Deref(loaded.Doc, pathEntry.Val).(*jsval.Obj)
				if !isObj {
					continue
				}
				for _, m := range Methods {
					op := asObject(item, m)
					if op == nil {
						continue
					}
					matches := false
					if operationID != "" {
						if id, ok := asString(op, "operationId"); ok && id == operationID {
							matches = true
						}
					} else if m == method && path == operationPath {
						matches = true
					}
					if !matches {
						continue
					}
					params := mergedParams(loaded.Doc, asArray(item, "parameters"), asArray(op, "parameters"))
					responses := jsval.NewObj()
					if responsesObj := asObject(op, "responses"); responsesObj != nil {
						for _, responseEntry := range responsesObj.Entries() {
							responses.Set(responseEntry.Key, Deref(loaded.Doc, responseEntry.Val))
						}
					}
					operation := jsval.NewObj()
					for _, opEntry := range op.Entries() {
						switch opEntry.Key {
						case "parameters":
							paramArray := &jsval.Arr{}
							for _, param := range params {
								paramArray.Append(param)
							}
							operation.Set("parameters", paramArray)
						case "requestBody":
							operation.Set("requestBody", Deref(loaded.Doc, mustGet(op, "requestBody")))
						case "responses":
							operation.Set("responses", responses)
						default:
							operation.Set(opEntry.Key, opEntry.Val)
						}
					}
					if _, present := op.Get("parameters"); !present {
						paramArray := &jsval.Arr{}
						for _, param := range params {
							paramArray.Append(param)
						}
						operation.Set("parameters", paramArray)
					}

					if _, present := op.Get("responses"); !present {
						operation.Set("responses", responses)
					}

					result := jsval.NewObj()
					result.Set("method", strings.ToUpper(m))
					result.Set("path", path)
					result.Set("operation", operation)
					if security, present := op.Get("security"); present {
						result.Set("effective_security", security)
					} else if globalSecurity, present := loaded.Doc.Get("security"); present {
						result.Set("effective_security", globalSecurity)
					} else {
						result.Set("effective_security", nil)
					}
					return jsonResult(result), nil
				}
			}
			if operationID != "" {
				return failResult(fmt.Sprintf("No operation with operationId %s.", jsval.MustStringify(operationID, 0))), nil
			}
			return failResult(fmt.Sprintf("No %s operation at %s.", strings.ToUpper(method), operationPath)), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:        "explain_rule",
		Title:       "Explain a lint rule",
		Description: "Describe one lint rule: its default severity, what it detects and how to fix it. Rules: " + strings.Join(ruleNames, ", ") + ".",
		Schema:      mcpserver.Object(mcpserver.Field{Name: "rule", Schema: mcpserver.Enum(ruleNames...)}),
		Annotations: localReadAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			rule, _ := asString(args, "rule")
			doc := Rules[rule]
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

// callPath reads the path argument.
func callPath(args *jsval.Obj) string {
	path, _ := asString(args, "path")
	return path
}

// hasField reports an argument present.
func hasField(obj *jsval.Obj, key string) bool {
	_, present := obj.Get(key)
	return present
}
