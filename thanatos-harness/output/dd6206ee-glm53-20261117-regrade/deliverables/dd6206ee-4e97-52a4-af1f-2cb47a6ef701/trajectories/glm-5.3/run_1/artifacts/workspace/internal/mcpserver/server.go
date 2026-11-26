// Package mcpserver is a faithful re-implementation of the Model Context
// Protocol stdio server that the TypeScript SDK provides: it speaks the same
// JSON-RPC dialect, answers the same requests with the same result shapes,
// and reports failures with the same error codes and texts.
package mcpserver

import (
	"fmt"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Protocol version constants, matching the SDK.
const (
	LatestProtocolVersion            = "2025-11-25"
	DefaultNegotiatedProtocolVersion = "2025-03-26"
)

// SupportedProtocolVersions lists the versions the server echoes back.
var SupportedProtocolVersions = []string{
	LatestProtocolVersion,
	"2025-06-18",
	"2025-03-26",
	"2024-11-05",
	"2024-10-07",
}

// JSON-RPC error codes, matching the SDK's ErrorCode.
const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

// CallToolResult is what a tool handler returns: a text block plus isError.
type CallToolResult struct {
	Text    string
	IsError bool
}

// ToolError marks a failure the tool wants reported as an error result; it is
// rendered as `MCP error <code>: <message>` the way the SDK's McpError is.
type ToolError struct {
	Code    int
	Message string
}

func (e *ToolError) Error() string { return fmt.Sprintf("MCP error %d: %s", e.Code, e.Message) }

// Tool is one registered tool. Handlers receive the parsed arguments.
type Tool struct {
	Name        string
	Title       string
	Description string
	Schema      *Z
	Annotations *jsval.Obj
	Handler     func(args *jsval.Obj) (CallToolResult, error)
}

// Server holds the identity and tools of one MCP server.
type Server struct {
	Name         string
	Version      string
	Instructions string
	tools        []*Tool
}

// New creates a server with the given identity.
func New(name, version, instructions string) *Server {
	return &Server{Name: name, Version: version, Instructions: instructions}
}

// RegisterTool adds a tool; tools are listed in registration order.
func (s *Server) RegisterTool(t *Tool) {
	s.tools = append(s.tools, t)
}

// Tools returns the registered tools in order.
func (s *Server) Tools() []*Tool { return s.tools }

// HandleMessage processes one incoming JSON-RPC message and returns the reply
// to write back, or nil when the message expects no reply (a notification, a
// response, or a message the SDK would drop).
func (s *Server) HandleMessage(line []byte) *jsval.Obj {
	v, perr := jsval.ParseBytes(line)
	if perr != nil {
		stderrf("JSON parse error: %s", perr.Error())
		return nil
	}
	obj, ok := v.(*jsval.Obj)
	if !ok {
		stderrf("Unknown message type: %s", jsval.MustStringify(v, 0))
		return nil
	}
	kind, id, method, params := classify(obj)
	switch kind {
	case msgResponse:
		// A response to a request this server never made: the SDK logs it.
		stderrf("Received response for unknown id: %s", jsval.MustStringify(obj, 0))
		return nil
	case msgNotification:
		return nil
	case msgRequest:
		return s.handleRequest(id, method, params)
	default:
		stderrf("Unknown message type: %s", jsval.MustStringify(obj, 0))
		return nil
	}
}

// classify sorts a message the way the SDK's zod union does.
func classify(obj *jsval.Obj) (kind msgKind, id jsval.Value, method string, params *jsval.Obj) {
	if jr, ok := obj.GetString("jsonrpc"); !ok || jr != "2.0" {
		return msgInvalid, nil, "", nil
	}
	m, hasMethod := obj.GetString("method")
	if hasMethod {
		rawID, hasID := obj.Get("id")
		if hasID {
			if !validID(rawID) {
				return msgInvalid, nil, "", nil
			}
			p, ok := paramsOf(obj)
			if !ok {
				return msgInvalid, nil, "", nil
			}
			return msgRequest, rawID, m, p
		}
		p, ok := paramsOf(obj)
		if !ok {
			return msgInvalid, nil, "", nil
		}
		return msgNotification, nil, m, p
	}
	rawID, hasID := obj.Get("id")
	if !hasID || !validID(rawID) {
		return msgInvalid, nil, "", nil
	}
	if r, ok := obj.Get("result"); ok {
		if _, isObj := r.(*jsval.Obj); !isObj {
			return msgInvalid, nil, "", nil
		}
		return msgResponse, rawID, "", nil
	}
	if e, ok := obj.Get("error"); ok {
		eo, isObj := e.(*jsval.Obj)
		if !isObj {
			return msgInvalid, nil, "", nil
		}
		if code, ok := eo.GetNumber("code"); !ok || code != float64(int64(code)) {
			return msgInvalid, nil, "", nil
		}
		if _, ok := eo.GetString("message"); !ok {
			return msgInvalid, nil, "", nil
		}
		return msgResponse, rawID, "", nil
	}
	return msgInvalid, nil, "", nil
}

type msgKind int

const (
	msgInvalid msgKind = iota
	msgRequest
	msgNotification
	msgResponse
)

// validID reports whether the id is a string or an integer number, as the
// SDK's RequestIdSchema requires.
func validID(v jsval.Value) bool {
	switch id := v.(type) {
	case string:
		return true
	case float64:
		return id == float64(int64(id))
	}
	return false
}

// paramsOf returns the params object when it is a valid object, reporting
// whether the message's params field is acceptable.
func paramsOf(obj *jsval.Obj) (*jsval.Obj, bool) {
	if !obj.Has("params") {
		return nil, true
	}
	raw, _ := obj.Get("params")
	p, ok := raw.(*jsval.Obj)
	if !ok {
		return nil, false
	}
	// The SDK validates _meta when present: progressToken must be a string or
	// an integer.
	if m, ok := p.Get("_meta"); ok {
		mo, isObj := m.(*jsval.Obj)
		if !isObj {
			return nil, false
		}
		if pt, ok := mo.Get("progressToken"); ok {
			if !validID(pt) {
				return nil, false
			}
		}
	}
	return p, true
}

func isString(v jsval.Value) bool {
	_, ok := v.(string)
	return ok
}

// handleRequest dispatches a request to its handler, mirroring the SDK.
func (s *Server) handleRequest(id jsval.Value, method string, params *jsval.Obj) *jsval.Obj {
	// Task augmentation is rejected before anything else, for any method.
	if params != nil {
		if t, ok := params.Get("task"); ok && validTaskMetadata(t) {
			return errorReply(id, codeInternalError,
				fmt.Sprintf("Server does not support task creation (required for %s)", method))
		}
	}
	switch method {
	case "initialize":
		return s.handleInitialize(id, params)
	case "ping":
		return s.handlePing(id, params)
	case "tools/list":
		return s.handleListTools(id, params)
	case "tools/call":
		return s.handleCallTool(id, params)
	default:
		return errorReply(id, codeMethodNotFound, "Method not found")
	}
}

// validTaskMetadata reports whether the value is the SDK's TaskMetadataSchema:
// an object whose ttl, if present, is a number.
func validTaskMetadata(v jsval.Value) bool {
	o, ok := v.(*jsval.Obj)
	if !ok {
		return false
	}
	if ttl, ok := o.Get("ttl"); ok {
		if _, isNum := ttl.(float64); !isNum {
			return false
		}
	}
	return true
}

// handleInitialize negotiates the protocol version and returns the identity.
func (s *Server) handleInitialize(id jsval.Value, params *jsval.Obj) *jsval.Obj {
	if params == nil {
		return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
			{expected: "object", path: []string{"params"}, message: "Invalid input: expected object, received undefined"},
		}))
	}
	protocolVersion, ok := initParams(params)
	if !ok {
		return errorReply(id, codeInternalError, zodIssuesJSON(initIssues(params)))
	}
	supported := false
	for _, v := range SupportedProtocolVersions {
		if v == protocolVersion {
			supported = true
			break
		}
	}
	if !supported {
		protocolVersion = LatestProtocolVersion
	}
	result := jsval.NewObj()
	result.Set("protocolVersion", protocolVersion)
	caps := jsval.NewObj()
	tools := jsval.NewObj()
	tools.Set("listChanged", true)
	caps.Set("tools", tools)
	result.Set("capabilities", caps)
	info := jsval.NewObj()
	info.Set("name", s.Name)
	info.Set("version", s.Version)
	result.Set("serverInfo", info)
	if s.Instructions != "" {
		result.Set("instructions", s.Instructions)
	}
	return resultReply(id, result)
}

// initParams validates InitializeRequestParamsSchema and returns the
// protocolVersion when the params are valid.
func initParams(params *jsval.Obj) (protocolVersion string, ok bool) {
	pv, has := params.Get("protocolVersion")
	if !has {
		return "", false
	}
	protocolVersion, isStr := pv.(string)
	if !isStr {
		return "", false
	}
	caps, hasCaps := params.Get("capabilities")
	if !hasCaps {
		return "", false
	}
	if _, isObj := caps.(*jsval.Obj); !isObj {
		return "", false
	}
	clientInfo, hasInfo := params.Get("clientInfo")
	if !hasInfo {
		return "", false
	}
	ci, isObj := clientInfo.(*jsval.Obj)
	if !isObj {
		return "", false
	}
	if _, ok := ci.GetString("name"); !ok {
		return "", false
	}
	if _, ok := ci.GetString("version"); !ok {
		return "", false
	}
	return protocolVersion, true
}

// initIssues builds the zod issue list for invalid initialize params, matching
// zod v4's issue shape (the SDK serialises this in the error message).
func initIssues(params *jsval.Obj) []protoIssue {
	var issues []protoIssue
	if pv, has := params.Get("protocolVersion"); !has {
		issues = append(issues, protoIssue{
			expected: "string",
			path:     []string{"params", "protocolVersion"},
			message:  "Invalid input: expected string, received undefined",
		})
	} else if _, isStr := pv.(string); !isStr {
		issues = append(issues, protoIssue{
			expected: "string",
			path:     []string{"params", "protocolVersion"},
			message:  typeIssueMessage("string", pv),
		})
	}
	if caps, has := params.Get("capabilities"); !has {
		issues = append(issues, protoIssue{
			expected: "object",
			path:     []string{"params", "capabilities"},
			message:  "Invalid input: expected object, received undefined",
		})
	} else if _, isObj := caps.(*jsval.Obj); !isObj {
		issues = append(issues, protoIssue{
			expected: "object",
			path:     []string{"params", "capabilities"},
			message:  typeIssueMessage("object", caps),
		})
	}
	if ci, has := params.Get("clientInfo"); !has {
		issues = append(issues, protoIssue{
			expected: "object",
			path:     []string{"params", "clientInfo"},
			message:  "Invalid input: expected object, received undefined",
		})
	} else if o, isObj := ci.(*jsval.Obj); !isObj {
		issues = append(issues, protoIssue{
			expected: "object",
			path:     []string{"params", "clientInfo"},
			message:  typeIssueMessage("object", ci),
		})
	} else {
		if n, has := o.Get("name"); !has {
			issues = append(issues, protoIssue{
				expected: "string",
				path:     []string{"params", "clientInfo", "name"},
				message:  "Invalid input: expected string, received undefined",
			})
		} else if _, isStr := n.(string); !isStr {
			issues = append(issues, protoIssue{
				expected: "string",
				path:     []string{"params", "clientInfo", "name"},
				message:  typeIssueMessage("string", n),
			})
		}
		if v, has := o.Get("version"); !has {
			issues = append(issues, protoIssue{
				expected: "string",
				path:     []string{"params", "clientInfo", "version"},
				message:  "Invalid input: expected string, received undefined",
			})
		} else if _, isStr := v.(string); !isStr {
			issues = append(issues, protoIssue{
				expected: "string",
				path:     []string{"params", "clientInfo", "version"},
				message:  typeIssueMessage("string", v),
			})
		}
	}
	return issues
}

// typeIssueMessage is the zod v4 wording for a wrong type.
func typeIssueMessage(expected string, got jsval.Value) string {
	return "Invalid input: expected " + expected + ", received " + receivedName(got)
}

func receivedName(v jsval.Value) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case *jsval.Obj:
		return "object"
	case *jsval.Arr:
		return "array"
	}
	return "unknown"
}

// handlePing answers an empty result.
func (s *Server) handlePing(id jsval.Value, params *jsval.Obj) *jsval.Obj {
	return resultReply(id, jsval.NewObj())
}

// handleListTools returns every registered tool; the cursor is ignored, as in
// the SDK, which never paginates these tools.
func (s *Server) handleListTools(id jsval.Value, params *jsval.Obj) *jsval.Obj {
	if params != nil {
		if c, ok := params.Get("cursor"); ok {
			if _, isStr := c.(string); !isStr {
				return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
					{expected: "string", path: []string{"params", "cursor"}, message: typeIssueMessage("string", c)},
				}))
			}
		}
	}
	tools := &jsval.Arr{}
	for _, t := range s.tools {
		entry := jsval.NewObj()
		entry.Set("name", t.Name)
		if t.Title != "" {
			entry.Set("title", t.Title)
		}
		if t.Description != "" {
			entry.Set("description", t.Description)
		}
		entry.Set("inputSchema", withSchemaRef(t.Schema.jsonSchema()))
		if t.Annotations != nil {
			entry.Set("annotations", t.Annotations)
		}
		execution := jsval.NewObj()
		execution.Set("taskSupport", "forbidden")
		entry.Set("execution", execution)
		tools.Append(entry)
	}
	result := jsval.NewObj()
	result.Set("tools", tools)
	return resultReply(id, result)
}

// handleCallTool validates the request, finds the tool and returns its result,
// mapping failures to the same results and errors the SDK produces.
func (s *Server) handleCallTool(id jsval.Value, params *jsval.Obj) *jsval.Obj {
	// CallToolRequestParamsSchema: name is a required string, arguments a
	// record, task (when present) an object with a numeric ttl.
	if params == nil {
		return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
			{expected: "object", path: []string{"params"}, message: "Invalid input: expected object, received undefined"},
		}))
	}
	if t, has := params.Get("task"); has && !validTaskMetadata(t) {
		return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
			{expected: "object", path: []string{"params", "task"}, message: typeIssueMessage("object", t)},
		}))
	}
	rawName, hasName := params.Get("name")
	if !hasName {
		return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
			{expected: "string", path: []string{"params", "name"}, message: "Invalid input: expected string, received undefined"},
		}))
	}
	name, isStr := rawName.(string)
	if !isStr {
		return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
			{expected: "string", path: []string{"params", "name"}, message: typeIssueMessage("string", rawName)},
		}))
	}
	var args *jsval.Obj
	if raw, has := params.Get("arguments"); has {
		o, isObj := raw.(*jsval.Obj)
		if !isObj {
			return errorReply(id, codeInternalError, zodIssuesJSON([]protoIssue{
				{expected: "record", path: []string{"params", "arguments"}, message: typeIssueMessage("record", raw)},
			}))
		}
		args = o
	}
	var tool *Tool
	for _, t := range s.tools {
		if t.Name == name {
			tool = t
			break
		}
	}
	if tool == nil {
		return toolErrorResult(id, &ToolError{Code: codeInvalidParams, Message: fmt.Sprintf("Tool %s not found", name)})
	}
	parsed, issues := tool.Schema.parseValue(args)
	if len(issues) > 0 {
		return toolErrorResult(id, &ToolError{
			Code:    codeInvalidParams,
			Message: fmt.Sprintf("Input validation error: Invalid arguments for tool %s: %s", name, issuesMessage(issues)),
		})
	}
	argsObj, _ := parsed.(*jsval.Obj)
	result, err := tool.Handler(argsObj)
	if err != nil {
		return toolErrorResult(id, err)
	}
	res := jsval.NewObj()
	content := &jsval.Arr{}
	block := jsval.NewObj()
	block.Set("type", "text")
	block.Set("text", result.Text)
	content.Append(block)
	res.Set("content", content)
	if result.IsError {
		res.Set("isError", true)
	}
	return resultReply(id, res)
}

// toolErrorResult turns a tool failure into the isError result the SDK sends.
func toolErrorResult(id jsval.Value, err error) *jsval.Obj {
	res := jsval.NewObj()
	content := &jsval.Arr{}
	block := jsval.NewObj()
	block.Set("type", "text")
	block.Set("text", err.Error())
	content.Append(block)
	res.Set("content", content)
	res.Set("isError", true)
	return resultReply(id, res)
}

func mustGet(obj *jsval.Obj, key string) jsval.Value {
	v, _ := obj.Get(key)
	return v
}

// withSchemaRef appends the draft-07 $schema tag zod-to-json-schema adds to a
// tool's top-level input schema.
func withSchemaRef(o *jsval.Obj) *jsval.Obj {
	o.Set("$schema", "http://json-schema.org/draft-07/schema#")
	return o
}

// resultReply wraps a result in a JSON-RPC response with the SDK's key order.
func resultReply(id jsval.Value, result jsval.Value) *jsval.Obj {
	out := jsval.NewObj()
	out.Set("result", result)
	out.Set("jsonrpc", "2.0")
	out.Set("id", id)
	return out
}

// errorReply wraps an error in a JSON-RPC response with the SDK's key order.
func errorReply(id jsval.Value, code int, message string) *jsval.Obj {
	out := jsval.NewObj()
	out.Set("jsonrpc", "2.0")
	out.Set("id", id)
	errObj := jsval.NewObj()
	errObj.Set("code", float64(code))
	errObj.Set("message", message)
	out.Set("error", errObj)
	return out
}

// protoIssue is one zod v4 issue, rendered as the SDK serialises it in a
// protocol-level error response: {"expected","code","path","message"}.
type protoIssue struct {
	expected string
	path     []string
	message  string
}

// zodIssuesJSON renders issues the way a zod v4 error's message looks, which is
// what the SDK puts in a protocol-level error response.
func zodIssuesJSON(issues []protoIssue) string {
	arr := &jsval.Arr{}
	for _, i := range issues {
		o := jsval.NewObj()
		o.Set("expected", i.expected)
		o.Set("code", "invalid_type")
		o.Set("path", pathArr(i.path))
		o.Set("message", i.message)
		arr.Append(o)
	}
	return jsval.MustStringify(arr, 2)
}

func pathArr(path []string) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, p := range path {
		arr.Append(p)
	}
	return arr
}
