package openapilint

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jstext"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// RuleDoc documents one lint rule.
type RuleDoc struct {
	Severity    string
	Description string
	Fix         string
}

// Finding is one lint result with the JSON Pointer it applies to.
type Finding struct {
	Rule     string
	Severity string
	Path     string
	Message  string
}

// RuleNames lists the rules in documentation order.
var RuleNames = []string{
	"openapi-version", "info-description", "server-http", "no-security-schemes", "operation-no-security",
	"operation-public", "security-scheme-undefined", "unused-security-scheme", "operation-no-responses",
	"operation-no-success-response", "response-no-description", "operation-no-description",
	"operation-no-operation-id", "duplicate-operation-id", "path-unversioned", "path-parameter-undefined",
	"path-parameter-not-required", "parameter-no-description", "parameter-no-schema",
	"request-body-no-content", "deprecated-operation", "tag-undefined",
}

// Rules documents every lint rule.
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

var (
	versionThree    = regexp.MustCompile(`^3\.\d+(\.\d+)?`)
	plainHTTP       = regexp.MustCompile(`(?i)^http://`)
	localHTTP       = regexp.MustCompile(`(?i)^http://(localhost|127\.0\.0\.1|\[::1\])`)
	versionSegment  = regexp.MustCompile(`(?i)/v\d+(\.\d+)*(/|$)`)
	versionVariable = regexp.MustCompile(`(?i)\{version\}`)
	templateParam   = regexp.MustCompile(`\{([^}]+)\}`)
	successCode     = regexp.MustCompile(`^[23]`)
)

// Operation is one row of list_operations.
type Operation struct {
	Method      string
	Path        string
	OperationID string
	HasID       bool
	Summary     string
	HasSummary  bool
	Tags        []string
	Deprecated  bool
	Security    jsval.Value
	Parameters  []OperationParam
	RequestBody []string
	HasBody     bool
	Responses   []string
}

// OperationParam is one parameter of an operation.
type OperationParam struct {
	Name     string
	In       string
	Required bool
}

func securityNames(req jsval.Value) (jsval.Value, bool) {
	if !req.IsArray() {
		return jsval.Undef(), false
	}
	out := make([]jsval.Value, 0, len(req.Items()))
	for _, r := range req.Items() {
		names := []jsval.Value{}
		if r.IsObject() {
			for _, key := range r.Keys() {
				names = append(names, jsval.S(key))
			}
		}
		out = append(out, jsval.A(names...))
	}
	return jsval.A(out...), true
}

// ListOperations tabulates every operation of a document.
func ListOperations(doc jsval.Value) []Operation {
	out := []Operation{}
	paths := doc.Get("paths")
	if !paths.IsObject() {
		paths = jsval.O()
	}
	globalSecurity, hasGlobalSecurity := securityNames(doc.Get("security"))
	for _, path := range paths.Keys() {
		item := Deref(doc, paths.Get(path), 0)
		if !item.IsObject() {
			continue
		}
		pathParams := item.Get("parameters")
		for _, method := range Methods {
			op := item.Get(method)
			if !op.IsObject() {
				continue
			}
			params := mergedParams(doc, pathParams, op.Get("parameters"))
			opSecurity, hasOpSecurity := securityNames(op.Get("security"))
			body := Deref(doc, op.Get("requestBody"), 0)
			responses := []string{}
			if op.Get("responses").IsObject() {
				responses = op.Get("responses").Keys()
			}
			var security jsval.Value
			switch {
			case hasOpSecurity:
				if len(opSecurity.Items()) == 0 {
					security = jsval.S("public")
				} else {
					security = opSecurity
				}
			case hasGlobalSecurity && len(globalSecurity.Items()) > 0:
				security = globalSecurity
			default:
				security = jsval.S("inherited-none")
			}
			operation := Operation{
				Method:     strings.ToUpper(method),
				Path:       path,
				Deprecated: op.Get("deprecated").IsBool() && op.Get("deprecated").Bool(),
				Security:   security,
				Responses:  responses,
			}
			if op.Get("operationId").IsString() {
				operation.OperationID = op.Get("operationId").Str()
				operation.HasID = true
			}
			switch {
			case op.Get("summary").IsString():
				operation.Summary = op.Get("summary").Str()
				operation.HasSummary = true
			case op.Get("description").IsString():
				first := strings.Split(op.Get("description").Str(), "\n")[0]
				runes := []rune(first)
				if len(runes) > 120 {
					first = string(runes[:120])
				}
				operation.Summary = first
				operation.HasSummary = true
			}
			if op.Get("tags").IsArray() {
				for _, tag := range op.Get("tags").Items() {
					operation.Tags = append(operation.Tags, stringOf(tag))
				}
			}
			for _, p := range params {
				operation.Parameters = append(operation.Parameters, OperationParam{
					Name:     stringOf(p.Get("name")),
					In:       stringOf(p.Get("in")),
					Required: (p.Get("required").IsBool() && p.Get("required").Bool()) || p.Get("in").Str() == "path",
				})
			}
			if body.IsObject() && body.Get("content").IsObject() {
				operation.RequestBody = body.Get("content").Keys()
				operation.HasBody = true
			}
			out = append(out, operation)
		}
	}
	return out
}

func mergedParams(doc, pathParams, opParams jsval.Value) []jsval.Value {
	merged := []jsval.Value{}
	for _, list := range []jsval.Value{pathParams, opParams} {
		if !list.IsArray() {
			continue
		}
		for _, p := range list.Items() {
			resolved := Deref(doc, p, 0)
			if resolved.IsObject() {
				merged = append(merged, resolved)
			}
		}
	}
	return merged
}

// stringOf renders a value the way String(value) does for the values a document holds.
func stringOf(v jsval.Value) string {
	switch v.Kind() {
	case jsval.String:
		return v.Str()
	case jsval.Number:
		return jsval.NumberString(v.Num())
	case jsval.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case jsval.Null:
		return "null"
	case jsval.Undefined:
		return "undefined"
	case jsval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			if item.IsNull() || item.IsUndefined() {
				parts = append(parts, "")
				continue
			}
			parts = append(parts, stringOf(item))
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}

// Lint applies every rule that is not in ignore.
func Lint(doc jsval.Value, ignore []string) []Finding {
	findings := []Finding{}
	skip := map[string]bool{}
	for _, rule := range ignore {
		skip[rule] = true
	}
	add := func(rule, path, message string) {
		if skip[rule] {
			return
		}
		findings = append(findings, Finding{Rule: rule, Severity: Rules[rule].Severity, Path: path, Message: message})
	}

	version := doc.Get("openapi")
	if !version.IsString() || !versionThree.MatchString(version.Str()) {
		message := "openapi field is missing"
		switch {
		case version.IsString():
			message = fmt.Sprintf("openapi is %s, not 3.x", jsval.Quote(version.Str()))
		case !doc.Get("swagger").IsUndefined() && truthy(doc.Get("swagger")):
			message = fmt.Sprintf("this is a Swagger %s document", stringOf(doc.Get("swagger")))
		}
		add("openapi-version", "/openapi", message)
	}
	info := doc.Get("info")
	if !info.Get("description").IsString() || strings.TrimSpace(info.Get("description").Str()) == "" {
		add("info-description", "/info", "info.description is missing")
	}

	servers := doc.Get("servers")
	versionedServer := false
	if servers.IsArray() {
		for i, s := range servers.Items() {
			if !s.IsObject() || !s.Get("url").IsString() {
				continue
			}
			u := s.Get("url").Str()
			if plainHTTP.MatchString(u) && !localHTTP.MatchString(u) {
				add("server-http", fmt.Sprintf("/servers/%d", i), fmt.Sprintf("%s is not HTTPS", u))
			}
			if versionSegment.MatchString(u) || versionVariable.MatchString(u) {
				versionedServer = true
			}
		}
	}

	components := doc.Get("components")
	schemes := []string{}
	if components.Get("securitySchemes").IsObject() {
		schemes = components.Get("securitySchemes").Keys()
	}
	if len(schemes) == 0 {
		add("no-security-schemes", "/components/securitySchemes", "no security schemes are defined")
	}
	used := map[string]bool{}
	checkSecurity := func(req jsval.Value, path string) {
		if !req.IsArray() {
			return
		}
		for i, r := range req.Items() {
			if !r.IsObject() {
				continue
			}
			for _, name := range r.Keys() {
				used[name] = true
				if !containsString(schemes, name) {
					add("security-scheme-undefined", fmt.Sprintf("%s/%d", path, i),
						fmt.Sprintf("security scheme %s is not defined in components.securitySchemes", jsval.Quote(name)))
				}
			}
		}
	}
	checkSecurity(doc.Get("security"), "/security")
	globalSecurity := doc.Get("security").IsArray() && len(doc.Get("security").Items()) > 0

	declaredTags := map[string]bool{}
	if doc.Get("tags").IsArray() {
		for _, t := range doc.Get("tags").Items() {
			if t.IsObject() {
				declaredTags[stringOf(t.Get("name"))] = true
			} else {
				declaredTags[stringOf(t)] = true
			}
		}
	}
	operationIDs := map[string]string{}
	paths := doc.Get("paths")
	if !paths.IsObject() {
		paths = jsval.O()
	}
	for _, path := range paths.Keys() {
		item := Deref(doc, paths.Get(path), 0)
		if !item.IsObject() {
			continue
		}
		pathPointer := "/paths/" + strings.ReplaceAll(strings.ReplaceAll(path, "~", "~0"), "/", "~1")
		templated := []string{}
		for _, m := range templateParam.FindAllStringSubmatch(path, -1) {
			templated = append(templated, m[1])
		}
		if !versionedServer && !versionSegment.MatchString(path) {
			add("path-unversioned", pathPointer, fmt.Sprintf("%s has no version segment and no server URL is versioned", path))
		}
		pathParams := item.Get("parameters")
		for _, method := range Methods {
			op := item.Get(method)
			if !op.IsObject() {
				continue
			}
			opPointer := pathPointer + "/" + method
			label := fmt.Sprintf("%s %s", strings.ToUpper(method), path)
			switch {
			case !op.Get("operationId").IsString() || op.Get("operationId").Str() == "":
				add("operation-no-operation-id", opPointer, fmt.Sprintf("%s has no operationId", label))
			default:
				id := op.Get("operationId").Str()
				if other, ok := operationIDs[id]; ok {
					add("duplicate-operation-id", opPointer, fmt.Sprintf("operationId %s is also used by %s", jsval.Quote(id), other))
				} else {
					operationIDs[id] = label
				}
			}
			noSummary := !op.Get("summary").IsString() || strings.TrimSpace(op.Get("summary").Str()) == ""
			noDescription := !op.Get("description").IsString() || strings.TrimSpace(op.Get("description").Str()) == ""
			if noSummary && noDescription {
				add("operation-no-description", opPointer, fmt.Sprintf("%s has neither summary nor description", label))
			}
			if op.Get("deprecated").IsBool() && op.Get("deprecated").Bool() {
				add("deprecated-operation", opPointer, fmt.Sprintf("%s is deprecated", label))
			}
			if op.Get("tags").IsArray() {
				for _, t := range op.Get("tags").Items() {
					if !declaredTags[stringOf(t)] {
						add("tag-undefined", opPointer+"/tags", fmt.Sprintf("%s uses undeclared tag %s", label, stringifyValue(t)))
					}
				}
			}

			switch security := op.Get("security"); {
			case security.IsUndefined():
				if !globalSecurity {
					add("operation-no-security", opPointer, fmt.Sprintf("%s has no security requirement and there is no global security", label))
				}
			case security.IsArray() && len(security.Items()) == 0:
				add("operation-public", opPointer+"/security", fmt.Sprintf("%s is explicitly public (security: [])", label))
			default:
				checkSecurity(security, opPointer+"/security")
			}

			params := mergedParams(doc, pathParams, op.Get("parameters"))
			declaredPath := map[string]bool{}
			for _, p := range params {
				if p.Get("in").Str() == "path" {
					declaredPath[stringOf(p.Get("name"))] = true
				}
			}
			for _, tmpl := range templated {
				if !declaredPath[tmpl] {
					add("path-parameter-undefined", opPointer, fmt.Sprintf("%s: path parameter {%s} is not declared", label, tmpl))
				}
			}
			for i, p := range params {
				pp := fmt.Sprintf("%s/parameters/%d", opPointer, i)
				if p.Get("in").Str() == "path" && !(p.Get("required").IsBool() && p.Get("required").Bool()) {
					add("path-parameter-not-required", pp, fmt.Sprintf("%s: path parameter %s must be required", label, stringOf(p.Get("name"))))
				}
				if !p.Get("description").IsString() || strings.TrimSpace(p.Get("description").Str()) == "" {
					add("parameter-no-description", pp, fmt.Sprintf("%s: parameter %s has no description", label, stringOf(p.Get("name"))))
				}
				if p.Get("schema").IsUndefined() && p.Get("content").IsUndefined() {
					add("parameter-no-schema", pp, fmt.Sprintf("%s: parameter %s has no schema", label, stringOf(p.Get("name"))))
				}
			}

			body := Deref(doc, op.Get("requestBody"), 0)
			if body.IsObject() && (!body.Get("content").IsObject() || len(body.Get("content").Keys()) == 0) {
				add("request-body-no-content", opPointer+"/requestBody", fmt.Sprintf("%s: requestBody has no content", label))
			}

			responses := op.Get("responses")
			if !responses.IsObject() || len(responses.Keys()) == 0 {
				add("operation-no-responses", opPointer+"/responses", fmt.Sprintf("%s documents no responses", label))
			} else {
				codes := responses.Keys()
				hasSuccess := false
				for _, code := range codes {
					if code == "default" || successCode.MatchString(code) {
						hasSuccess = true
						break
					}
				}
				if !hasSuccess {
					add("operation-no-success-response", opPointer+"/responses", fmt.Sprintf("%s documents only %s", label, strings.Join(codes, ", ")))
				}
				for _, code := range codes {
					r := Deref(doc, responses.Get(code), 0)
					if r.IsObject() && (!r.Get("description").IsString() || strings.TrimSpace(r.Get("description").Str()) == "") {
						add("response-no-description", fmt.Sprintf("%s/responses/%s", opPointer, code), fmt.Sprintf("%s: response %s has no description", label, code))
					}
				}
			}
		}
	}
	for _, name := range schemes {
		if !used[name] {
			add("unused-security-scheme", "/components/securitySchemes/"+name, fmt.Sprintf("security scheme %s is never referenced", jsval.Quote(name)))
		}
	}
	order := map[string]int{"error": 0, "warning": 1, "info": 2}
	sort.SliceStable(findings, func(i, j int) bool {
		if order[findings[i].Severity] != order[findings[j].Severity] {
			return order[findings[i].Severity] < order[findings[j].Severity]
		}
		return jstext.LocaleCompare(findings[i].Path, findings[j].Path) < 0
	})
	return findings
}

// stringifyValue renders a value the way JSON.stringify does, for messages that quote tags.
func stringifyValue(v jsval.Value) string {
	if v.IsUndefined() {
		return "undefined"
	}
	return v.Stringify(0)
}

func truthy(v jsval.Value) bool {
	switch v.Kind() {
	case jsval.Undefined, jsval.Null:
		return false
	case jsval.Bool:
		return v.Bool()
	case jsval.Number:
		return v.Num() != 0
	case jsval.String:
		return v.Str() != ""
	default:
		return true
	}
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
