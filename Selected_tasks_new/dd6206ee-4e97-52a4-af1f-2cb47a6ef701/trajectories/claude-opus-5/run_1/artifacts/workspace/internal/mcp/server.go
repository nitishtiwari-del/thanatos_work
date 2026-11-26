// Package mcp implements the server half of the Model Context Protocol over a stdio
// transport: newline-delimited JSON-RPC 2.0 with the initialize handshake, tools/list
// and tools/call.
package mcp

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Protocol versions this server understands, newest first.
var supportedProtocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05", "2024-10-07"}

// LatestProtocolVersion is the version a client gets when it asks for an unknown one.
const LatestProtocolVersion = "2025-11-25"

// JSON-RPC error codes.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

// Annotations are the behaviour hints published with a tool.
type Annotations struct {
	ReadOnly    bool
	Destructive bool
	Idempotent  bool
	OpenWorld   bool
}

// Result is what a tool returns: one text content block and the error flag.
type Result struct {
	Text    string
	IsError bool
}

// JSONResult renders a value as the indented JSON text the originals return.
func JSONResult(v jsval.Value) Result {
	return Result{Text: v.Stringify(1)}
}

// Fail returns an error result carrying message.
func Fail(message string) Result {
	return Result{Text: message, IsError: true}
}

// Failf returns an error result with a formatted message.
func Failf(format string, args ...any) Result {
	return Fail(fmt.Sprintf(format, args...))
}

// Tool is one callable tool.
type Tool struct {
	Name        string
	Title       string
	Description string
	Params      []*Param
	Annotations Annotations
	Handler     func(Args) Result
}

// Server is an MCP server with a fixed set of tools.
type Server struct {
	Name         string
	Version      string
	Instructions string
	Tools        []*Tool
}

// Serve reads JSON-RPC messages from in until it is exhausted, writing replies to out.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	reader := bufio.NewReaderSize(in, 1<<20)
	writer := bufio.NewWriter(out)
	for {
		line, err := readLine(reader)
		if line != "" {
			reply, ok := s.handleLine(line)
			if ok {
				if _, werr := writer.WriteString(reply + "\n"); werr != nil {
					return werr
				}
				if ferr := writer.Flush(); ferr != nil {
					return ferr
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return writer.Flush()
			}
			return err
		}
	}
}

func readLine(r *bufio.Reader) (string, error) {
	var sb strings.Builder
	for {
		chunk, err := r.ReadString('\n')
		sb.WriteString(chunk)
		if err != nil || strings.HasSuffix(chunk, "\n") {
			return strings.TrimSuffix(strings.TrimSuffix(sb.String(), "\n"), "\r"), err
		}
	}
}

// handleLine processes one input line. The second result is false when the line gets no reply,
// which is what the originals do for anything that is not a well-formed JSON-RPC message.
func (s *Server) handleLine(line string) (string, bool) {
	msg, err := jsval.Parse(line)
	if err != nil || !msg.IsObject() {
		return "", false
	}
	req, ok := asRequest(msg)
	if !ok {
		return "", false
	}
	if req.isNotification {
		return "", false
	}
	result, rpcErr := s.dispatch(req)
	if rpcErr != nil {
		return jsval.O(
			jsval.P("jsonrpc", jsval.S("2.0")),
			jsval.P("id", req.id),
			jsval.P("error", jsval.O(
				jsval.P("code", jsval.I(rpcErr.code)),
				jsval.P("message", jsval.S(rpcErr.message)),
			)),
		).Stringify(0), true
	}
	return jsval.O(
		jsval.P("result", result),
		jsval.P("jsonrpc", jsval.S("2.0")),
		jsval.P("id", req.id),
	).Stringify(0), true
}

type request struct {
	id             jsval.Value
	method         string
	params         jsval.Value
	hasParams      bool
	isNotification bool
}

type rpcError struct {
	code    int
	message string
}

// asRequest validates the JSON-RPC envelope the way the reference schemas do: every member
// must be known, the version must be 2.0, an id must be a string or an integer, and params,
// when present, must be an object.
func asRequest(msg jsval.Value) (request, bool) {
	var req request
	keys := msg.Keys()
	for _, k := range keys {
		switch k {
		case "jsonrpc", "id", "method", "params", "result", "error":
		default:
			return req, false
		}
	}
	if msg.Get("jsonrpc").Str() != "2.0" {
		return req, false
	}
	if msg.Has("result") || msg.Has("error") {
		// A response to a request this server never sent: ignored without a reply.
		return req, false
	}
	method := msg.Get("method")
	if !method.IsString() {
		return req, false
	}
	req.method = method.Str()
	if msg.Has("params") {
		params := msg.Get("params")
		if !params.IsObject() {
			return req, false
		}
		req.params = params
		req.hasParams = true
	}
	if !msg.Has("id") {
		req.isNotification = true
		return req, true
	}
	id := msg.Get("id")
	switch {
	case id.IsString():
	case id.IsNumber():
		if id.Num() != float64(int64(id.Num())) {
			return req, false
		}
	default:
		return req, false
	}
	req.id = id
	return req, true
}

func (s *Server) dispatch(req request) (jsval.Value, *rpcError) {
	switch req.method {
	case "initialize":
		return s.initialize(req)
	case "ping":
		return jsval.O(), nil
	case "tools/list":
		return s.listTools(), nil
	case "tools/call":
		return s.callTool(req)
	default:
		return jsval.Undef(), &rpcError{code: CodeMethodNotFound, message: "Method not found"}
	}
}

func (s *Server) initialize(req request) (jsval.Value, *rpcError) {
	if !req.hasParams {
		return jsval.Undef(), &rpcError{code: CodeInternalError, message: "params is required for initialize"}
	}
	p := req.params
	version := p.Get("protocolVersion")
	clientInfo := p.Get("clientInfo")
	if !version.IsString() || !p.Get("capabilities").IsObject() || !clientInfo.IsObject() ||
		!clientInfo.Get("name").IsString() || !clientInfo.Get("version").IsString() {
		return jsval.Undef(), &rpcError{code: CodeInternalError, message: "invalid initialize params"}
	}
	negotiated := LatestProtocolVersion
	for _, v := range supportedProtocolVersions {
		if v == version.Str() {
			negotiated = v
			break
		}
	}
	return jsval.O(
		jsval.P("protocolVersion", jsval.S(negotiated)),
		jsval.P("capabilities", jsval.O(
			jsval.P("tools", jsval.O(jsval.P("listChanged", jsval.B(true)))),
		)),
		jsval.P("serverInfo", jsval.O(
			jsval.P("name", jsval.S(s.Name)),
			jsval.P("version", jsval.S(s.Version)),
		)),
		jsval.P("instructions", jsval.S(s.Instructions)),
	), nil
}

func (s *Server) listTools() jsval.Value {
	tools := make([]jsval.Value, 0, len(s.Tools))
	for _, t := range s.Tools {
		tools = append(tools, jsval.O(
			jsval.P("name", jsval.S(t.Name)),
			jsval.P("title", jsval.S(t.Title)),
			jsval.P("description", jsval.S(t.Description)),
			jsval.P("inputSchema", inputSchema(t.Params)),
			jsval.P("annotations", jsval.O(
				jsval.P("readOnlyHint", jsval.B(t.Annotations.ReadOnly)),
				jsval.P("destructiveHint", jsval.B(t.Annotations.Destructive)),
				jsval.P("idempotentHint", jsval.B(t.Annotations.Idempotent)),
				jsval.P("openWorldHint", jsval.B(t.Annotations.OpenWorld)),
			)),
			jsval.P("execution", jsval.O(jsval.P("taskSupport", jsval.S("forbidden")))),
		))
	}
	return jsval.O(jsval.P("tools", jsval.A(tools...)))
}

func (s *Server) callTool(req request) (jsval.Value, *rpcError) {
	if !req.hasParams {
		return jsval.Undef(), &rpcError{code: CodeInternalError, message: "params is required for tools/call"}
	}
	name := req.params.Get("name")
	if !name.IsString() {
		return jsval.Undef(), &rpcError{code: CodeInternalError, message: "params.name must be a string"}
	}
	args := req.params.Get("arguments")
	if req.params.Has("arguments") && !args.IsObject() {
		return jsval.Undef(), &rpcError{code: CodeInternalError, message: "params.arguments must be an object"}
	}
	for _, t := range s.Tools {
		if t.Name != name.Str() {
			continue
		}
		parsed, err := Validate(t.Params, args)
		if err != nil {
			return toolResult(Fail(fmt.Sprintf("MCP error %d: Input validation error: Invalid arguments for tool %s: %s", CodeInvalidParams, t.Name, err))), nil
		}
		return toolResult(t.Handler(parsed)), nil
	}
	return toolResult(Fail(fmt.Sprintf("MCP error %d: Tool %s not found", CodeInvalidParams, name.Str()))), nil
}

func toolResult(r Result) jsval.Value {
	content := jsval.A(jsval.O(
		jsval.P("type", jsval.S("text")),
		jsval.P("text", jsval.S(r.Text)),
	))
	if r.IsError {
		return jsval.O(jsval.P("content", content), jsval.P("isError", jsval.B(true)))
	}
	return jsval.O(jsval.P("content", content))
}
