// Package mcptest drives an MCP server over stdio from Go tests. With MCP_SERVER_BIN set it
// starts that executable; otherwise it serves the in-process server over a pipe, so both
// modes exercise the same protocol code.
package mcptest

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// Client is a connected MCP client.
type Client struct {
	t      *testing.T
	in     io.WriteCloser
	out    *bufio.Reader
	cmd    *exec.Cmd
	closer func()

	mu         sync.Mutex
	nextID     int
	serverName string
}

// Tool is one entry of tools/list.
type Tool struct {
	Name        string
	Title       string
	Description string
	Annotations jsval.Value
}

// CallResult is the outcome of tools/call.
type CallResult struct {
	Text    string
	IsError bool
}

// JSON parses the result text, which every tool of these servers returns as JSON.
func (r *CallResult) JSON(t *testing.T) jsval.Value {
	t.Helper()
	v, err := jsval.Parse(r.Text)
	if err != nil {
		t.Fatalf("tools/call result text is not JSON: %v (text %q)", err, r.Text)
	}
	return v
}

// ExternalBinary returns the server executable tests must drive, if any.
func ExternalBinary() string { return os.Getenv("MCP_SERVER_BIN") }

// RequireInProcess skips the test when it is pointed at an external server, which is the
// only way to run the cases that inject a fake fetch or resolver.
func RequireInProcess(t *testing.T) {
	t.Helper()
	if ExternalBinary() != "" {
		t.Skip("case needs an injected fake; it only runs against the in-process server")
	}
}

// Connect starts a server and completes the initialize handshake.
func Connect(t *testing.T, server *mcp.Server) *Client {
	t.Helper()
	c := &Client{t: t, nextID: 1}
	if bin := ExternalBinary(); bin != "" {
		c.startBinary(bin)
	} else {
		c.startInProcess(server)
	}
	t.Cleanup(c.Close)
	c.initialize()
	return c
}

// ConnectVia starts the executable at path and completes the initialize handshake.
func ConnectVia(t *testing.T, path string) *Client {
	t.Helper()
	c := &Client{t: t, nextID: 1}
	c.startBinary(path)
	t.Cleanup(c.Close)
	c.initialize()
	return c
}

// ServerBinary returns the executable to test: MCP_SERVER_BIN when set, otherwise the
// result of building mainPackage (a path relative to the package being tested).
func ServerBinary(t *testing.T, mainPackage string) string {
	t.Helper()
	if bin := ExternalBinary(); bin != "" {
		return bin
	}
	out := filepath.Join(t.TempDir(), "mcp-server")
	build := exec.Command("go", "build", "-o", out, mainPackage)
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("go build -o %s %s: %v", out, mainPackage, err)
	}
	return out
}

func (c *Client) startBinary(bin string) {
	c.t.Helper()
	cmd := exec.Command(bin)
	cmd.Stderr = nil
	stdin, err := cmd.StdinPipe()
	if err != nil {
		c.t.Fatalf("StdinPipe for %s: %v", bin, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		c.t.Fatalf("StdoutPipe for %s: %v", bin, err)
	}
	if err := cmd.Start(); err != nil {
		c.t.Fatalf("starting %s: %v", bin, err)
	}
	c.cmd = cmd
	c.in = stdin
	c.out = bufio.NewReaderSize(stdout, 1<<20)
	c.closer = func() {
		_ = stdin.Close()
		done := make(chan struct{})
		go func() {
			_, _ = cmd.Process.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
		}
	}
}

func (c *Client) startInProcess(server *mcp.Server) {
	c.t.Helper()
	if server == nil {
		c.t.Fatal("Connect needs a server when MCP_SERVER_BIN is not set")
	}
	toServer, clientWrites := io.Pipe()
	serverWrites, fromServer := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := server.Serve(toServer, fromServer); err != nil {
			fmt.Fprintf(os.Stderr, "in-process server stopped: %v\n", err)
		}
		_ = fromServer.Close()
	}()
	c.in = clientWrites
	c.out = bufio.NewReaderSize(serverWrites, 1<<20)
	c.closer = func() {
		_ = clientWrites.Close()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		_ = serverWrites.Close()
	}
}

// Close stops the server.
func (c *Client) Close() {
	if c.closer != nil {
		c.closer()
		c.closer = nil
	}
}

func (c *Client) initialize() {
	c.t.Helper()
	result := c.request("initialize", jsval.O(
		jsval.P("protocolVersion", jsval.S(mcp.LatestProtocolVersion)),
		jsval.P("capabilities", jsval.O()),
		jsval.P("clientInfo", jsval.O(
			jsval.P("name", jsval.S("go-test-client")),
			jsval.P("version", jsval.S("0.0.0")),
		)),
	))
	info := result.Get("serverInfo")
	c.serverName = info.Get("name").Str()
	c.notify("notifications/initialized")
}

// ServerName returns the name the server reported during initialize.
func (c *Client) ServerName() string { return c.serverName }

// ListTools returns the tools in the order the server lists them.
func (c *Client) ListTools() []Tool {
	c.t.Helper()
	result := c.request("tools/list", jsval.Undef())
	items := result.Get("tools").Items()
	tools := make([]Tool, 0, len(items))
	for _, item := range items {
		tools = append(tools, Tool{
			Name:        item.Get("name").Str(),
			Title:       item.Get("title").Str(),
			Description: item.Get("description").Str(),
			Annotations: item.Get("annotations"),
		})
	}
	return tools
}

// ToolNames returns the tool names in list order.
func (c *Client) ToolNames() []string {
	c.t.Helper()
	tools := c.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}

// Call invokes a tool. Arguments are an object value, usually built with jsval.O.
func (c *Client) Call(name string, arguments jsval.Value) *CallResult {
	c.t.Helper()
	params := jsval.O(
		jsval.P("name", jsval.S(name)),
		jsval.P("arguments", arguments),
	)
	result := c.request("tools/call", params)
	content := result.Get("content").Items()
	if len(content) == 0 {
		c.t.Fatalf("tools/call %s: result has no content block", name)
	}
	return &CallResult{Text: content[0].Get("text").Str(), IsError: result.Get("isError").Bool()}
}

// CallJSON invokes a tool and parses its JSON result, failing when the tool reports an error.
func (c *Client) CallJSON(name string, arguments jsval.Value) jsval.Value {
	c.t.Helper()
	r := c.Call(name, arguments)
	if r.IsError {
		c.t.Fatalf("tools/call %s: unexpected error result %q", name, r.Text)
	}
	return r.JSON(c.t)
}

func (c *Client) notify(method string) {
	c.t.Helper()
	c.send(jsval.O(
		jsval.P("jsonrpc", jsval.S("2.0")),
		jsval.P("method", jsval.S(method)),
	))
}

// request sends one request and returns its result, matching the reply by id.
func (c *Client) request(method string, params jsval.Value) jsval.Value {
	c.t.Helper()
	c.mu.Lock()
	id := c.nextID
	c.nextID++
	c.mu.Unlock()
	pairs := []jsval.Pair{
		jsval.P("jsonrpc", jsval.S("2.0")),
		jsval.P("id", jsval.I(id)),
		jsval.P("method", jsval.S(method)),
	}
	if !params.IsUndefined() {
		pairs = append(pairs, jsval.P("params", params))
	}
	c.send(jsval.O(pairs...))
	for {
		line, err := c.out.ReadString('\n')
		if err != nil && line == "" {
			c.t.Fatalf("%s: reading the reply failed: %v", method, err)
		}
		msg, perr := jsval.Parse(strings.TrimRight(line, "\r\n"))
		if perr != nil {
			c.t.Fatalf("%s: server wrote a line that is not JSON: %v", method, perr)
		}
		replyID := msg.Get("id")
		if !replyID.IsNumber() || int(replyID.Num()) != id {
			continue
		}
		if msg.Has("error") {
			c.t.Fatalf("%s: server replied with error %s: %s", method,
				jsval.NumberString(msg.Get("error").Get("code").Num()), msg.Get("error").Get("message").Str())
		}
		return msg.Get("result")
	}
}

// RequestError sends a request and returns the JSON-RPC error code of the reply, or 0 when
// the reply is a result.
func (c *Client) RequestError(method string, params jsval.Value) int {
	c.t.Helper()
	c.mu.Lock()
	id := c.nextID
	c.nextID++
	c.mu.Unlock()
	pairs := []jsval.Pair{
		jsval.P("jsonrpc", jsval.S("2.0")),
		jsval.P("id", jsval.I(id)),
		jsval.P("method", jsval.S(method)),
	}
	if !params.IsUndefined() {
		pairs = append(pairs, jsval.P("params", params))
	}
	c.send(jsval.O(pairs...))
	for {
		line, err := c.out.ReadString('\n')
		if err != nil && line == "" {
			c.t.Fatalf("%s: reading the reply failed: %v", method, err)
		}
		msg, perr := jsval.Parse(strings.TrimRight(line, "\r\n"))
		if perr != nil {
			c.t.Fatalf("%s: server wrote a line that is not JSON: %v", method, perr)
		}
		replyID := msg.Get("id")
		if !replyID.IsNumber() || int(replyID.Num()) != id {
			continue
		}
		if msg.Has("error") {
			return int(msg.Get("error").Get("code").Num())
		}
		return 0
	}
}

func (c *Client) send(message jsval.Value) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, message.Stringify(0)+"\n"); err != nil {
		c.t.Fatalf("writing to the server failed: %v", err)
	}
}
