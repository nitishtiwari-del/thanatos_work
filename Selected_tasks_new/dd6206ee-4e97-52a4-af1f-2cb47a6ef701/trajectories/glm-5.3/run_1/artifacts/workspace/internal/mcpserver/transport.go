package mcpserver

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// stdinMaxBuffer mirrors the SDK's default 10MB read buffer.
const stdinMaxBuffer = 10 * 1024 * 1024

// stderrf logs to stderr the way the SDK's error callbacks would.
func stderrf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// RunStdio serves the MCP protocol on stdin/stdout until stdin ends.
func (s *Server) RunStdio() error {
	return s.RunStdioWith(os.Stdin, os.Stdout)
}

// RunStdioWith serves the protocol on the given streams. Lines are read like
// the SDK's ReadBuffer: a trailing carriage return is stripped, and a message
// larger than the buffer closes the connection.
func (s *Server) RunStdioWith(in io.Reader, out io.Writer) error {
	reader := bufio.NewReaderSize(in, 64*1024)
	writer := bufio.NewWriter(out)
	var buf []byte
	scratch := make([]byte, 32*1024)
	for {
		n, rerr := reader.Read(scratch)
		if n > 0 {
			buf = append(buf, scratch[:n]...)
			if len(buf) > stdinMaxBuffer {
				return fmt.Errorf("ReadBuffer exceeded maximum size of %d bytes", stdinMaxBuffer)
			}
		}
		for {
			idx := indexByte(buf, '\n')
			if idx < 0 {
				break
			}
			line := buf[:idx]
			buf = buf[idx+1:]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			if reply := s.HandleMessage(line); reply != nil {
				text, serr := jsval.Stringify(reply, 0)
				if serr != nil {
					stderrf("Failed to serialize response: %v", serr)
					continue
				}
				if _, werr := writer.WriteString(text + "\n"); werr != nil {
					return werr
				}
				if werr := writer.Flush(); werr != nil {
					return werr
				}
			}
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

func indexByte(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}
