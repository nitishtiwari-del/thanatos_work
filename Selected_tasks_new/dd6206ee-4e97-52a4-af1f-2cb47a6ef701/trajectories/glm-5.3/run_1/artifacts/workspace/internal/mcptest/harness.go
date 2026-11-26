// Package mcptest drives an MCP server for tests: in-process over pipes, or an
// external binary named by MCP_SERVER_BIN over stdio.
package mcptest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// Conn is a live connection to a server under test.
type Conn struct {
	t          *testing.T
	mu         sync.Mutex
	closed     bool
	nextID     int
	proc       *exec.Cmd         // set when driving an external binary
	stdin      io.WriteCloser    // the server's stdin
	stdout     *bufio.Reader     // the server's stdout
	inProc     *mcpserver.Server // set in in-process mode
	pipeIn     *io.PipeWriter    // in-process stdin write end
	pipeOut    *io.PipeReader    // in-process stdout read end
	done       chan error        // in-process run completion
	serverInfo map[string]any    // identity reported by initialize
}

// New starts a server connection: MCP_SERVER_BIN names an external server;
// otherwise the given server is served in-process over pipes.
func New(t *testing.T, server *mcpserver.Server) *Conn {
	t.Helper()
	c := &Conn{t: t}
	if bin := os.Getenv("MCP_SERVER_BIN"); bin != "" {
		cmd := exec.Command(serverBinFields()[0], serverBinFields()[1:]...)
		cmd.Stderr = io.Discard
		stdin, err := cmd.StdinPipe()
		if err != nil {
			t.Fatalf("StdinPipe: %v", err)
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatalf("StdoutPipe: %v", err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatalf("starting MCP_SERVER_BIN %s: %v", bin, err)
		}
		c.proc = cmd
		c.stdin = stdin
		c.stdout = bufio.NewReaderSize(stdout, 64*1024)
		return c
	}
	clientOutR, clientOutW := io.Pipe() // clientOutW = server stdout write end
	clientInR, clientInW := io.Pipe()   // clientInW = server stdin write end
	c.inProc = server
	c.done = make(chan error, 1)
	go func() {
		c.done <- server.RunStdioWith(clientInR, clientOutW)
		clientInR.Close()
		clientOutW.Close()
	}()
	c.stdin = clientInW
	c.pipeOut = clientOutR
	c.stdout = bufio.NewReaderSize(clientOutR, 64*1024)
	return c
}

// Close stops the server and waits for it to exit.
func (c *Conn) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	c.stdin.Close()
	if c.proc != nil {
		done := make(chan error, 1)
		go func() { done <- c.proc.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			c.proc.Process.Kill()
			<-done
		}
		return
	}
	c.pipeOut.Close()
	select {
	case <-c.done:
	case <-time.After(10 * time.Second):
		c.t.Errorf("in-process server did not stop after Close")
	}
}

func (c *Conn) write(line string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		c.t.Fatal("write on closed connection")
	}
	if _, err := io.WriteString(c.stdin, line+"\n"); err != nil {
		c.t.Fatalf("writing request: %v", err)
	}
}

func (c *Conn) readReply() map[string]any {
	line, err := c.stdout.ReadString('\n')
	if err != nil {
		c.t.Fatalf("reading reply: %v", err)
	}
	trimmed := strings.TrimRight(line, "\r\n")
	var msg map[string]any
	if err := json.Unmarshal([]byte(trimmed), &msg); err != nil {
		c.t.Fatalf("parsing reply %q: %v", trimmed, err)
	}
	return msg
}

// send performs a request/reply round trip and returns the reply object.
func (c *Conn) send(method string, params any) map[string]any {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.mu.Unlock()
	req := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	raw, err := json.Marshal(req)
	if err != nil {
		c.t.Fatalf("marshalling %s request: %v", method, err)
	}
	c.write(string(raw))
	reply := c.readReply()
	if got, want := fmt.Sprint(reply["id"]), fmt.Sprint(id); got != want {
		c.t.Fatalf("%s: reply id %s, want %s (reply %v)", method, got, want, reply)
	}
	return reply
}

// Initialize performs the startup handshake and returns the serverInfo object.
func (c *Conn) Initialize() map[string]any {
	reply := c.send("initialize", map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "test-client", "version": "0.0.0"},
	})
	result, ok := reply["result"].(map[string]any)
	if !ok {
		c.t.Fatalf("initialize: no result in reply %v", reply)
	}
	c.write(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	info, ok := result["serverInfo"].(map[string]any)
	if !ok {
		c.t.Fatalf("initialize: no serverInfo in result %v", result)
	}
	c.mu.Lock()
	c.serverInfo = info
	c.mu.Unlock()
	return info
}

// ServerInfo returns the identity initialize reported.
func (c *Conn) ServerInfo() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.serverInfo == nil {
		c.t.Fatalf("ServerInfo: initialize has not run yet")
	}
	return c.serverInfo
}

// ToolInfo describes one listed tool.
type ToolInfo struct {
	Name string
}

// ListTools returns the server's tools, in order.
func (c *Conn) ListTools() []ToolInfo {
	reply := c.send("tools/list", nil)
	result, ok := reply["result"].(map[string]any)
	if !ok {
		c.t.Fatalf("tools/list: no result in reply %v", reply)
	}
	rawTools, ok := result["tools"].([]any)
	if !ok {
		c.t.Fatalf("tools/list: no tools array in result %v", result)
	}
	tools := make([]ToolInfo, 0, len(rawTools))
	for _, rt := range rawTools {
		tm, ok := rt.(map[string]any)
		if !ok {
			c.t.Fatalf("tools/list: tool entry is not an object: %v", rt)
		}
		name, _ := tm["name"].(string)
		tools = append(tools, ToolInfo{Name: name})
	}
	return tools
}

// ListToolAnnotations returns each tool's annotations.readOnlyHint.
func (c *Conn) ListToolAnnotations(t *testing.T) map[string]bool {
	t.Helper()
	full := c.ListAnnotationSets(t)
	out := map[string]bool{}
	for name, annotations := range full {
		out[name] = annotations["readOnlyHint"]
	}
	return out
}

// ListAnnotationSets returns every tool's annotations as a set of booleans.
func (c *Conn) ListAnnotationSets(t *testing.T) map[string]map[string]bool {
	t.Helper()
	reply := c.send("tools/list", nil)
	result, ok := reply["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/list: no result in reply %v", reply)
	}
	rawTools, ok := result["tools"].([]any)
	if !ok {
		t.Fatalf("tools/list: no tools array in result %v", result)
	}
	out := map[string]map[string]bool{}
	for _, rt := range rawTools {
		tm, ok := rt.(map[string]any)
		if !ok {
			t.Fatalf("tools/list: tool entry is not an object: %v", rt)
		}
		name, _ := tm["name"].(string)
		annotations := map[string]bool{}
		if ann, ok := tm["annotations"].(map[string]any); ok {
			for key, value := range ann {
				if b, isBool := value.(bool); isBool {
					annotations[key] = b
				}
			}
		}
		out[name] = annotations
	}
	return out
}

// CallResult is a tools/call outcome: the first text block and isError.
type CallResult struct {
	Text    string
	IsError bool
	JSON    map[string]any
}

// CallTool invokes a tool and returns its first text block.
func (c *Conn) CallTool(name string, arguments map[string]any) CallResult {
	params := map[string]any{"name": name}
	if arguments != nil {
		params["arguments"] = arguments
	}
	reply := c.send("tools/call", params)
	result, ok := reply["result"].(map[string]any)
	if !ok {
		c.t.Fatalf("tools/call %s: no result in reply %v", name, reply)
	}
	out := CallResult{}
	if isError, ok := result["isError"].(bool); ok {
		out.IsError = isError
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) == 0 {
		c.t.Fatalf("tools/call %s: no content in result %v", name, result)
	}
	first, ok := content[0].(map[string]any)
	if !ok {
		c.t.Fatalf("tools/call %s: content block is not an object: %v", name, content[0])
	}
	text, _ := first["text"].(string)
	out.Text = text
	if !out.IsError {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(text), &parsed); err != nil {
			c.t.Fatalf("tools/call %s: result is not JSON: %q", name, text)
		}
		out.JSON = parsed
	}
	return out
}

// External reports whether the connection drives an external binary.
func (c *Conn) External() bool { return c.proc != nil }

// serverBinFields splits MCP_SERVER_BIN into a command and arguments, so a
// wrapper like "node path/to/index.js" works as well as a plain binary.
func serverBinFields() []string {
	return strings.Fields(os.Getenv("MCP_SERVER_BIN"))
}

// ServerBin returns the MCP_SERVER_BIN value.
func ServerBin() string { return os.Getenv("MCP_SERVER_BIN") }

// BuildServerBinary builds a package's command into a temporary binary,
// so the symlink test can run a real server even without MCP_SERVER_BIN.
func BuildServerBinary(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "mcp-"+name)
	cmd := exec.Command("go", "build", "-o", out,
		"github.com/basitalisandhu/dev-mcp-servers/packages/"+name+"/cmd/mcp-"+name)
	if build, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build for %s: %v\n%s", name, err, build)
	}
	return out
}

// SymlinkRun starts the server through a symlink, the way an installed bin
// runs: a single MCP_SERVER_BIN path is linked and executed, while a
// "interpreter script" command links the script and runs it through the
// interpreter. It returns the serverInfo reported on initialize.
func SymlinkRun(t *testing.T, bin string) map[string]any {
	t.Helper()
	fields := strings.Fields(bin)
	if len(fields) == 0 {
		t.Fatalf("SymlinkRun: empty server command")
	}
	target := fields[len(fields)-1]
	dir := t.TempDir()
	link := filepath.Join(dir, "server-bin")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("creating symlink to %s: %v", target, err)
	}
	args := []string{link}
	if len(fields) > 1 {
		args = append(fields[1:len(fields)-1], link)
	}
	cmd := exec.Command(fields[0], args...)
	cmd.Stderr = io.Discard
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting %s: %v", link, err)
	}
	defer func() {
		stdin.Close()
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			cmd.Process.Kill()
		}
	}()
	reader := bufio.NewReaderSize(stdout, 64*1024)
	send := func(method string, params any, id any) map[string]any {
		req := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
		if params != nil {
			req["params"] = params
		}
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("marshalling request: %v", err)
		}
		if _, err := io.WriteString(stdin, string(raw)+"\n"); err != nil {
			t.Fatalf("writing request: %v", err)
		}
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("reading reply: %v", err)
		}
		var msg map[string]any
		if err := json.Unmarshal([]byte(strings.TrimRight(line, "\r\n")), &msg); err != nil {
			t.Fatalf("parsing reply %q: %v", line, err)
		}
		return msg
	}
	reply := send("initialize", map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "bin-test", "version": "0.0.0"},
	}, 1)
	if _, err := io.WriteString(stdin, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
		t.Fatalf("writing notification: %v", err)
	}
	result, ok := reply["result"].(map[string]any)
	if !ok {
		t.Fatalf("initialize through symlink: no result in reply %v", reply)
	}
	info, ok := result["serverInfo"].(map[string]any)
	if !ok {
		t.Fatalf("initialize through symlink: no serverInfo in result %v", result)
	}
	return info
}
