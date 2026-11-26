package openapilint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// MaxDocumentBytes caps a document, as the original does.
const MaxDocumentBytes = 5 * 1024 * 1024

// Methods lists the operation methods in the original's order.
var Methods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// Severity grades a finding.
type Severity string

// RuleDoc documents one rule.
type RuleDoc struct {
	Severity    Severity
	Description string
	Fix         string
}

// Rules lists every rule in the original's order.
var Rules = map[string]RuleDoc{
	"openapi-version":               {"error", "The document must declare an OpenAPI 3.x version in the top-level openapi field.", "Add openapi: 3.0.3 (or 3.1.0). Swagger 2.0 documents use a different structure and must be converted."},
	"info-description":              {"info", "info has no description, so consumers see only a title.", "Add info.description with the API's purpose, audience and authentication model."},
	"server-http":                   {"warning", "A server URL uses plain http://, so credentials and data travel unencrypted.", "Use https:// server URLs. Keep http only for an explicitly local development server."},
	"no-security-schemes":           {"warning", "components.securitySchemes is empty, so no operation can declare how it is authenticated.", "Define at least one scheme (http bearer, apiKey, oauth2 or openIdConnect) under components.securitySchemes and reference it in security."},
	"operation-no-security":         {"warning", "The operation has no security requirement and no global security applies, so it is documented as anonymous.", "Add a security requirement to the operation, or a top-level security array for the whole API. Use security: [] only for intentionally public operations."},
	"operation-public":              {"info", "The operation sets security: [] and is therefore explicitly public.", "Confirm the endpoint is meant to be callable without credentials."},
	"security-scheme-undefined":     {"error", "A security requirement names a scheme that components.securitySchemes does not define.", "Define the scheme or correct the name in the security requirement."},
	"unused-security-scheme":        {"info", "A security scheme is defined but never referenced.", "Reference it from security or remove it."},
	"operation-no-responses":        {"error", "The operation has no responses object or it is empty; the specification requires at least one response.", "Document at least the success response and the common error responses."},
	"operation-no-success-response": {"warning", "No 2xx, 3xx or default response is documented.", "Add the success response (for example 200 or 204) with its content."},
	"response-no-description":       {"warning", "A response has no description; the specification requires one.", "Add a short description to every response."},
	"operation-no-description":      {"warning", "The operation has neither a summary nor a description.", "Add a summary (one line) and, where useful, a description."},
	"operation-no-operation-id":     {"warning", "The operation has no operationId, which code generators and tooling use to name functions.", "Add a unique, camelCase operationId such as listUsers."},
	"duplicate-operation-id":        {"error", "Two operations share an operationId; identifiers must be unique across the document.", "Rename one of them."},
	"path-unversioned":              {"info", "Neither the path nor any server URL carries a version segment such as /v1, so breaking changes cannot be introduced side by side.", "Version the API in the server URL (https://api.example.com/v1) or in the path (/v1/users)."},
	"path-parameter-undefined":      {"error", "The path template contains a {parameter} that no path-level or operation-level parameter with in: path declares.", "Declare the parameter with in: path and required: true."},
	"path-parameter-not-required":   {"error", "A parameter with in: path is not marked required: true, which the specification demands.", "Set required: true on every path parameter."},
	"parameter-no-description":      {"info", "A parameter has no description.", "Describe the parameter's meaning, format and default."},
	"parameter-no-schema":           {"warning", "A parameter has neither schema nor content, so its type is unknown.", "Add a schema (type, format, enum) to the parameter."},
	"request-body-no-content":       {"warning", "A requestBody declares no content media types.", "Add content with at least one media type and schema."},
	"deprecated-operation":          {"info", "The operation is marked deprecated.", "Document the replacement in the description and plan removal."},
	"tag-undefined":                 {"info", "An operation uses a tag that is not declared in the top-level tags list.", "Declare the tag with a description under tags, which groups operations in generated documentation."},
}

// RuleNames lists the rule ids in the original's order.
func RuleNames() []string {
	return []string{
		"openapi-version", "info-description", "server-http", "no-security-schemes", "operation-no-security",
		"operation-public", "security-scheme-undefined", "unused-security-scheme", "operation-no-responses",
		"operation-no-success-response", "response-no-description", "operation-no-description",
		"operation-no-operation-id", "duplicate-operation-id", "path-unversioned", "path-parameter-undefined",
		"path-parameter-not-required", "parameter-no-description", "parameter-no-schema", "request-body-no-content",
		"deprecated-operation", "tag-undefined",
	}
}

// Finding is one lint result.
type Finding struct {
	Rule     string
	Severity Severity
	Path     string
	Message  string
}

// ParseDocument reads JSON or YAML text into a document value.
func ParseDocument(text string) (jsval.Value, error) {
	if jsval.U16Len(text) > MaxDocumentBytes {
		return nil, fmt.Errorf("document exceeds %d characters", MaxDocumentBytes)
	}
	trimmed := strings.TrimLeft(text, " \t\n\r\v\f\u00a0\ufeff")
	if strings.HasPrefix(trimmed, "{") {
		doc, parseErr := jsval.Parse(text)
		if parseErr != nil {
			return nil, fmt.Errorf("not valid JSON: %s", parseErr.Error())
		}
		if _, isObj := doc.(*jsval.Obj); !isObj {
			return nil, fmt.Errorf("the document is not an object")
		}
		return doc, nil
	}
	doc, err := parseYamlDocument(text)
	if err != nil {
		return nil, fmt.Errorf("not valid YAML: %s", err.Error())
	}
	if _, isObj := doc.(*jsval.Obj); !isObj {
		return nil, fmt.Errorf("the document is not an object")
	}
	return doc, nil
}

// LoadResult is a loaded document and where it came from.
type LoadResult struct {
	Doc    *jsval.Obj
	Source string
}

// LoadDocument reads the document from a path or from the given text or value.
func LoadDocument(path string, hasPath bool, document jsval.Value, hasDocument bool) (LoadResult, error) {
	if hasPath == hasDocument {
		return LoadResult{}, fmt.Errorf("supply exactly one of path or document")
	}
	if hasPath {
		abs := absYamlPath(path)
		info, err := os.Stat(abs)
		if err != nil {
			return LoadResult{}, fmt.Errorf("cannot read %s: %s", abs, statMessage(err, abs))
		}
		if info.IsDir() {
			return LoadResult{}, fmt.Errorf("%s is not a file", abs)
		}
		if info.Size() > MaxDocumentBytes {
			return LoadResult{}, fmt.Errorf("%s is %d bytes; the limit is %d", abs, info.Size(), MaxDocumentBytes)
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return LoadResult{}, fmt.Errorf("cannot read %s: %s", abs, statMessage(err, abs))
		}
		doc, err := ParseDocument(string(data))
		if err != nil {
			return LoadResult{}, err
		}
		return LoadResult{Doc: doc.(*jsval.Obj), Source: abs}, nil
	}
	if text, isStr := document.(string); isStr {
		doc, err := ParseDocument(text)
		if err != nil {
			return LoadResult{}, err
		}
		return LoadResult{Doc: doc.(*jsval.Obj), Source: "inline"}, nil
	}
	obj, isObj := document.(*jsval.Obj)
	if !isObj {
		return LoadResult{}, fmt.Errorf("document must be an object or a string")
	}
	if len(jsval.MustStringify(obj, 0)) > MaxDocumentBytes {
		return LoadResult{}, fmt.Errorf("document exceeds %d characters", MaxDocumentBytes)
	}
	return LoadResult{Doc: obj, Source: "inline"}, nil
}

// absYamlPath resolves a path the way node's resolve does.
func absYamlPath(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Clean(p)
	}
	return filepath.Join(cwd, p)
}

// statMessage words an os error the way node's message reads.
func statMessage(err error, path string) string {
	if os.IsNotExist(err) {
		return "ENOENT: no such file or directory, stat '" + path + "'"
	}
	if os.IsPermission(err) {
		return "EACCES: permission denied, stat '" + path + "'"
	}
	return err.Error()
}

// Deref resolves a local JSON pointer reference such as #/components/parameters/Id.
func Deref(doc *jsval.Obj, value jsval.Value) jsval.Value {
	return derefDepth(doc, value, 0)
}

func derefDepth(doc *jsval.Obj, value jsval.Value, depth int) jsval.Value {
	obj, isObj := value.(*jsval.Obj)
	if !isObj || depth > 16 {
		return value
	}
	refRaw, has := obj.Get("$ref")
	if !has {
		return value
	}
	ref, isStr := refRaw.(string)
	if !isStr || !strings.HasPrefix(ref, "#/") {
		return value
	}
	node := jsval.Value(doc)
	for _, part := range strings.Split(ref[2:], "/") {
		key := strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		objNode, isObj := node.(*jsval.Obj)
		if !isObj {
			return value
		}
		next, present := objNode.Get(key)
		if !present {
			return value
		}
		node = next
	}
	return derefDepth(doc, node, depth+1)
}

// isObject reports a plain object.
func isObject(v jsval.Value) bool {
	_, ok := v.(*jsval.Obj)
	return ok
}

// isString reports a string value.
func isString(v jsval.Value) bool { _, ok := v.(string); return ok }

// asString reads a string field.
func asString(obj *jsval.Obj, key string) (string, bool) {
	if obj == nil {
		return "", false
	}
	raw, present := obj.Get(key)
	if !present {
		return "", false
	}
	text, ok := raw.(string)
	return text, ok
}

// asObject reads an object field.
func asObject(obj *jsval.Obj, key string) *jsval.Obj {
	if obj == nil {
		return nil
	}
	raw, present := obj.Get(key)
	if !present {
		return nil
	}
	typed, ok := raw.(*jsval.Obj)
	if !ok {
		return nil
	}
	return typed
}

// asArray reads an array field.
func asArray(obj *jsval.Obj, key string) *jsval.Arr {
	if obj == nil {
		return nil
	}
	raw, present := obj.Get(key)
	if !present {
		return nil
	}
	typed, ok := raw.(*jsval.Arr)
	if !ok {
		return nil
	}
	return typed
}
