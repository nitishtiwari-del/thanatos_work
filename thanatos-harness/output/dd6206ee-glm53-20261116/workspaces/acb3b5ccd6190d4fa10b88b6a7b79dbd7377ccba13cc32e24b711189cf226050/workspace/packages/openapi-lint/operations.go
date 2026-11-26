package openapilint

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

var (
	openapiVersionRe = regexp.MustCompile(`^3\.\d+(\.\d+)?`)
	httpURLRe        = regexp.MustCompile(`(?i)^http://`)
	localURLRe       = regexp.MustCompile(`(?i)^http://(localhost|127\.0\.0\.1|\[::1\])`)
	versionSegRe     = regexp.MustCompile(`(?i)/v\d+(\.\d+)*(/|$)`)
	versionBracesRe  = regexp.MustCompile(`(?i)\{version\}`)
	templatedRe      = regexp.MustCompile(`\{([^}]+)\}`)
	successCodeRe    = regexp.MustCompile(`^[23]`)
)

// securityNames lists the scheme names of each requirement, or nil when the
// value is not an array.
func securityNames(req jsval.Value) [][]string {
	arr, ok := req.(*jsval.Arr)
	if !ok {
		return nil
	}
	out := make([][]string, 0, arr.Len())
	for _, item := range arr.Items {
		if obj, isObj := item.(*jsval.Obj); isObj {
			names := []string{}
			for _, entry := range obj.Entries() {
				names = append(names, entry.Key)
			}
			out = append(out, names)
		} else {
			out = append(out, []string{})
		}
	}
	return out
}

// pathsObj returns the document's paths object.
func pathsObj(doc *jsval.Obj) *jsval.Obj {
	paths := asObject(doc, "paths")
	if paths == nil {
		return jsval.NewObj()
	}
	return paths
}

// ListOperations tabulates every operation of the document.
func ListOperations(doc *jsval.Obj) []*jsval.Obj {
	out := []*jsval.Obj{}
	paths := pathsObj(doc)
	var globalSecurity [][]string
	if raw, present := doc.Get("security"); present {
		globalSecurity = securityNames(raw)
	}
	for _, entry := range paths.Entries() {
		path := entry.Key
		item, isObj := Deref(doc, entry.Val).(*jsval.Obj)
		if !isObj {
			continue
		}
		pathParams := asArray(item, "parameters")
		for _, method := range Methods {
			op := asObject(item, method)
			if op == nil {
				continue
			}
			params := mergedParams(doc, pathParams, asArray(op, "parameters"))
			opSecurity := securityNames(mustGet(op, "security"))
			var security jsval.Value
			if _, present := op.Get("security"); present && opSecurity != nil {
				if len(opSecurity) == 0 {
					security = "public"
				} else {
					security = namesArray(opSecurity)
				}
			} else if globalSecurity != nil && len(globalSecurity) > 0 {
				security = namesArray(globalSecurity)
			} else {
				security = "inherited-none"
			}
			body, _ := Deref(doc, mustGet(op, "requestBody")).(*jsval.Obj)
			var requestBody jsval.Value
			if body != nil {
				if content := asObject(body, "content"); content != nil {
					media := &jsval.Arr{}
					for _, contentEntry := range content.Entries() {
						media.Append(contentEntry.Key)
					}
					requestBody = media
				}
			}
			if requestBody == nil {
				requestBody = nil
			}
			responses := &jsval.Arr{}
			if responsesObj := asObject(op, "responses"); responsesObj != nil {
				for _, responseEntry := range responsesObj.Entries() {
					responses.Append(responseEntry.Key)
				}
			}
			var summary jsval.Value
			if hasString(op, "summary") {
				summary, _ = asString(op, "summary")
			} else if description, ok := asString(op, "description"); ok {
				first := strings.SplitN(description, "\n", 2)[0]
				summary = jsSubstr(first, 0, 120)
			}
			operation := jsval.NewObj()
			operation.Set("method", strings.ToUpper(method))
			operation.Set("path", path)
			if id, ok := asString(op, "operationId"); ok {
				operation.Set("operation_id", id)
			} else {
				operation.Set("operation_id", nil)
			}
			operation.Set("summary", summary)
			tags := &jsval.Arr{}
			if tagList := asArray(op, "tags"); tagList != nil {
				for _, tag := range tagList.Items {
					tags.Append(jsStringOf(tag))
				}
			}
			operation.Set("tags", tags)
			operation.Set("deprecated", hasTrue(op, "deprecated"))
			operation.Set("security", security)
			paramArray := &jsval.Arr{}
			for _, p := range params {
				pObj, isParamObj := p.(*jsval.Obj)
				if !isParamObj {
					continue
				}
				param := jsval.NewObj()
				param.Set("name", jsStringOf(mustGet(pObj, "name")))
				param.Set("in", jsStringOf(mustGet(pObj, "in")))
				param.Set("required", hasTrue(pObj, "required") || jsStringOf(mustGet(pObj, "in")) == "path")
				paramArray.Append(param)
			}
			operation.Set("parameters", paramArray)
			operation.Set("request_body", requestBody)
			operation.Set("responses", responses)
			out = append(out, operation)
		}
	}
	return out
}

// mergedParams joins path-level and operation-level parameters, dereferenced.
func mergedParams(doc *jsval.Obj, pathParams, opParams *jsval.Arr) []jsval.Value {
	var params []jsval.Value
	if pathParams != nil {
		for _, item := range pathParams.Items {
			params = append(params, Deref(doc, item))
		}
	}
	if opParams != nil {
		for _, item := range opParams.Items {
			params = append(params, Deref(doc, item))
		}
	}
	return params
}

// objectParams filters merged parameters down to plain objects.
func objectParams(doc *jsval.Obj, pathParams, opParams *jsval.Arr) []*jsval.Obj {
	out := []*jsval.Obj{}
	for _, item := range mergedParams(doc, pathParams, opParams) {
		if obj, isObj := item.(*jsval.Obj); isObj {
			out = append(out, obj)
		}
	}
	return out
}

// namesArray renders a security requirement as an array of name arrays.
func namesArray(security [][]string) *jsval.Arr {
	out := &jsval.Arr{}
	for _, names := range security {
		row := &jsval.Arr{}
		for _, name := range names {
			row.Append(name)
		}
		out.Append(row)
	}
	return out
}

// mustGet reads a field as a value, nil when absent.
func mustGet(obj *jsval.Obj, key string) jsval.Value {
	if obj == nil {
		return nil
	}
	value, present := obj.Get(key)
	if !present {
		return nil
	}
	return value
}

// hasString reports a field present and a string.
func hasString(obj *jsval.Obj, key string) bool {
	if obj == nil {
		return false
	}
	value, present := obj.Get(key)
	if !present {
		return false
	}
	_, ok := value.(string)
	return ok
}

// hasTrue reports a field holding true.
func hasTrue(obj *jsval.Obj, key string) bool {
	if obj == nil {
		return false
	}
	value, present := obj.Get(key)
	if !present {
		return false
	}
	isTrue, ok := value.(bool)
	return ok && isTrue
}

// jsStringOf renders a value the way String() does: null reads "null", an
// array joins its items with commas and a plain object reads
// "[object Object]".
func jsStringOf(value jsval.Value) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case string:
		return typed
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case float64:
		return jsval.MustStringify(typed, 0)
	case *jsval.Arr:
		parts := make([]string, 0, typed.Len())
		for _, item := range typed.Items {
			switch item.(type) {
			case nil:
				parts = append(parts, "")
			case *jsval.Arr, *jsval.Obj:
				parts = append(parts, jsStringOf(item))
			default:
				parts = append(parts, jsStringOf(item))
			}
		}
		return strings.Join(parts, ",")
	case *jsval.Obj:
		return "[object Object]"
	}
	return jsval.MustStringify(value, 0)
}

// jsSubstr slices by UTF-16 code units, the way String.prototype.slice does.
func jsSubstr(s string, start, end int) string {
	units := jsval.UTF16Of(s)
	if start < 0 {
		start = 0
	}
	if end > len(units) {
		end = len(units)
	}
	if start >= end {
		return ""
	}
	return jsval.U16ToUTF8(units[start:end])
}

// ListOptions configure a lint run.
type ListOptions struct {
	Ignore []string
}

// Lint checks a document and returns findings sorted the way the original
// sorts them: by severity, then by path with the runtime's locale order.
func Lint(doc *jsval.Obj, options ListOptions) []Finding {
	findings := []Finding{}
	ignore := map[string]bool{}
	for _, rule := range options.Ignore {
		ignore[rule] = true
	}
	add := func(rule, path, message string) {
		if ignore[rule] {
			return
		}
		findings = append(findings, Finding{Rule: rule, Severity: Rules[rule].Severity, Path: path, Message: message})
	}

	version, hasVersion := asString(doc, "openapi")
	if !hasVersion || !openapiVersionRe.MatchString(version) {
		if hasVersion {
			add("openapi-version", "/openapi", "openapi is "+jsval.MustStringify(version, 0)+", not 3.x")
		} else if _, isSwagger := doc.Get("swagger"); isSwagger {
			add("openapi-version", "/openapi", "this is a Swagger "+jsStringOf(mustGet(doc, "swagger"))+" document")
		} else {
			add("openapi-version", "/openapi", "openapi field is missing")
		}
	}
	info := asObject(doc, "info")
	description, hasDescription := asString(info, "description")
	if !hasDescription || strings.TrimSpace(description) == "" {
		add("info-description", "/info", "info.description is missing")
	}

	versionedServer := false
	if servers := asArray(doc, "servers"); servers != nil {
		for i, server := range servers.Items {
			serverObj, isObj := server.(*jsval.Obj)
			if !isObj {
				continue
			}
			url, ok := asString(serverObj, "url")
			if !ok {
				continue
			}
			if httpURLRe.MatchString(url) && !localURLRe.MatchString(url) {
				add("server-http", "/servers/"+strconv.Itoa(i), url+" is not HTTPS")
			}
			if versionSegRe.MatchString(url) || versionBracesRe.MatchString(url) {
				versionedServer = true
			}
		}
	}

	components := asObject(doc, "components")
	schemes := []string{}
	if schemesObj := asObject(components, "securitySchemes"); schemesObj != nil {
		for _, entry := range schemesObj.Entries() {
			schemes = append(schemes, entry.Key)
		}
	}
	if len(schemes) == 0 {
		add("no-security-schemes", "/components/securitySchemes", "no security schemes are defined")
	}
	used := map[string]bool{}
	var checkSecurity func(req jsval.Value, path string)
	checkSecurity = func(req jsval.Value, path string) {
		arr, ok := req.(*jsval.Arr)
		if !ok {
			return
		}
		for i, item := range arr.Items {
			reqObj, isObj := item.(*jsval.Obj)
			if !isObj {
				continue
			}
			for _, entry := range reqObj.Entries() {
				used[entry.Key] = true
				if !containsString(schemes, entry.Key) {
					add("security-scheme-undefined", path+"/"+strconv.Itoa(i), "security scheme "+jsval.MustStringify(entry.Key, 0)+" is not defined in components.securitySchemes")
				}
			}
		}
	}
	if raw, present := doc.Get("security"); present {
		checkSecurity(raw, "/security")
	}
	globalSecurity := false
	if securityList := asArray(doc, "security"); securityList != nil && securityList.Len() > 0 {
		globalSecurity = true
	}

	declaredTags := map[string]bool{}
	if tagList := asArray(doc, "tags"); tagList != nil {
		for _, tag := range tagList.Items {
			if tagObj, isObj := tag.(*jsval.Obj); isObj {
				declaredTags[jsStringOf(mustGet(tagObj, "name"))] = true
			} else {
				declaredTags[jsStringOf(tag)] = true
			}
		}
	}
	operationIds := map[string]string{}
	paths := pathsObj(doc)
	for _, pathEntry := range paths.Entries() {
		path := pathEntry.Key
		item, isObj := Deref(doc, pathEntry.Val).(*jsval.Obj)
		if !isObj {
			continue
		}
		pathPointer := "/paths/" + escapePointer(path)
		templated := []string{}
		for _, match := range templatedRe.FindAllStringSubmatch(path, -1) {
			templated = append(templated, match[1])
		}
		if !versionedServer && !versionSegRe.MatchString(path) {
			add("path-unversioned", pathPointer, path+" has no version segment and no server URL is versioned")
		}
		pathParams := asArray(item, "parameters")
		for _, method := range Methods {
			op := asObject(item, method)
			if op == nil {
				continue
			}
			opPointer := pathPointer + "/" + method
			label := strings.ToUpper(method) + " " + path
			operationID, hasID := asString(op, "operationId")
			if !hasID || operationID == "" {
				add("operation-no-operation-id", opPointer, label+" has no operationId")
			} else if other, seen := operationIds[operationID]; seen {
				add("duplicate-operation-id", opPointer, "operationId "+jsval.MustStringify(operationID, 0)+" is also used by "+other)
			} else {
				operationIds[operationID] = label
			}
			summaryText, hasSummary := asString(op, "summary")
			descriptionText, hasDescription := asString(op, "description")
			if (!hasSummary || strings.TrimSpace(summaryText) == "") && (!hasDescription || strings.TrimSpace(descriptionText) == "") {
				add("operation-no-description", opPointer, label+" has neither summary nor description")
			}
			if hasTrue(op, "deprecated") {
				add("deprecated-operation", opPointer, label+" is deprecated")
			}
			if tagList := asArray(op, "tags"); tagList != nil {
				for _, tag := range tagList.Items {
					name := jsStringOf(tag)
					if !declaredTags[name] {
						add("tag-undefined", opPointer+"/tags", label+" uses undeclared tag "+jsval.MustStringify(tagString(tag), 0))
					}
				}
			}
			securityRaw, hasSecurity := op.Get("security")
			switch {
			case !hasSecurity:
				if !globalSecurity {
					add("operation-no-security", opPointer, label+" has no security requirement and there is no global security")
				}
			case isEmptyArray(securityRaw):
				add("operation-public", opPointer+"/security", label+" is explicitly public (security: [])")
			default:
				checkSecurity(securityRaw, opPointer+"/security")
			}

			params := objectParams(doc, pathParams, asArray(op, "parameters"))
			declaredPath := map[string]bool{}
			for _, p := range params {
				if jsStringOf(mustGet(p, "in")) == "path" {
					declaredPath[jsStringOf(mustGet(p, "name"))] = true
				}
			}
			for _, t := range templated {
				if !declaredPath[t] {
					add("path-parameter-undefined", opPointer, label+": path parameter {"+t+"} is not declared")
				}
			}
			for i, p := range params {
				pp := opPointer + "/parameters/" + strconv.Itoa(i)
				if jsStringOf(mustGet(p, "in")) == "path" && !hasTrue(p, "required") {
					add("path-parameter-not-required", pp, label+": path parameter "+jsStringOf(mustGet(p, "name"))+" must be required")
				}
				paramDescription, hasParamDescription := asString(p, "description")
				if !hasParamDescription || strings.TrimSpace(paramDescription) == "" {
					add("parameter-no-description", pp, label+": parameter "+jsStringOf(mustGet(p, "name"))+" has no description")
				}
				if _, hasSchema := p.Get("schema"); !hasSchema {
					if _, hasContent := p.Get("content"); !hasContent {
						add("parameter-no-schema", pp, label+": parameter "+jsStringOf(mustGet(p, "name"))+" has no schema")
					}
				}
			}

			if body, isObj := Deref(doc, mustGet(op, "requestBody")).(*jsval.Obj); isObj {
				content := asObject(body, "content")
				if content == nil || content.Len() == 0 {
					add("request-body-no-content", opPointer+"/requestBody", label+": requestBody has no content")
				}
			}

			responses := asObject(op, "responses")
			if responses == nil || responses.Len() == 0 {
				add("operation-no-responses", opPointer+"/responses", label+" documents no responses")
			} else {
				codes := []string{}
				for _, responseEntry := range responses.Entries() {
					codes = append(codes, responseEntry.Key)
				}
				hasSuccess := false
				for _, code := range codes {
					if code == "default" || successCodeRe.MatchString(code) {
						hasSuccess = true
					}
				}
				if !hasSuccess {
					add("operation-no-success-response", opPointer+"/responses", label+" documents only "+strings.Join(codes, ", "))
				}
				for _, responseEntry := range responses.Entries() {
					code := responseEntry.Key
					r, isObj := Deref(doc, responseEntry.Val).(*jsval.Obj)
					if !isObj {
						continue
					}
					responseDescription, hasResponseDescription := asString(r, "description")
					if !hasResponseDescription || strings.TrimSpace(responseDescription) == "" {
						add("response-no-description", opPointer+"/responses/"+code, label+": response "+code+" has no description")
					}
				}
			}
		}
	}
	for _, name := range schemes {
		if !used[name] {
			add("unused-security-scheme", "/components/securitySchemes/"+name, "security scheme "+jsval.MustStringify(name, 0)+" is never referenced")
		}
	}
	order := map[Severity]int{"error": 0, "warning": 1, "info": 2}
	sort.SliceStable(findings, func(i, j int) bool {
		if order[findings[i].Severity] != order[findings[j].Severity] {
			return order[findings[i].Severity] < order[findings[j].Severity]
		}
		return localeCompare(findings[i].Path, findings[j].Path) < 0
	})
	return findings
}

// tagString renders a tag as the original does for its message.
func tagString(tag jsval.Value) string { return jsStringOf(tag) }

// isEmptyArray reports the empty array.
func isEmptyArray(value jsval.Value) bool {
	arr, ok := value.(*jsval.Arr)
	return ok && arr.Len() == 0
}

// escapePointer escapes a JSON Pointer segment.
func escapePointer(path string) string {
	replaced := strings.ReplaceAll(path, "~", "~0")
	return strings.ReplaceAll(replaced, "/", "~1")
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// localeCompare orders strings the way the runtime's default locale does:
// punctuation first, then digits, then letters with case folded, and equal
// text ordered lowercase first.
func localeCompare(a, b string) int {
	ua, ub := jsval.UTF16Of(a), jsval.UTF16Of(b)
	for i := 0; i < len(ua) && i < len(ub); i++ {
		ra, rb := collationKey(ua[i]), collationKey(ub[i])
		if ra != rb {
			if ra < rb {
				return -1
			}
			return 1
		}
	}
	if len(ua) != len(ub) {
		if len(ua) < len(ub) {
			return -1
		}
		return 1
	}
	for i := 0; i < len(ua); i++ {
		if ua[i] != ub[i] {
			if ua[i] < ub[i] {
				if isUpper(ua[i]) || isUpper(ub[i]) {
					if strings.ToLower(string(rune(ua[i]))) < strings.ToLower(string(rune(ub[i]))) {
						return -1
					}
					return 1
				}
				return -1
			}
			return 1
		}
	}
	return 0
}

// collationKey ranks one UTF-16 unit the way the root locale ranks ASCII.
func collationKey(u uint16) int {
	switch {
	case u >= 33 && u <= 47, u >= 58 && u <= 64, u >= 91 && u <= 96, u >= 123 && u <= 126:
		return int(u)
	case u >= 48 && u <= 57:
		return 0x1000 + int(u)
	case u >= 65 && u <= 90:
		return 0x2000 + int(u-'A')*2 + 1
	case u >= 97 && u <= 122:
		return 0x2000 + int(u-'a')*2
	}
	return 0x3000 + int(u)
}

func isUpper(u uint16) bool { return u >= 65 && u <= 90 }
