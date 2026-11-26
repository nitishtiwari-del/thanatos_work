// Command ignored-verdict reports verdicts for paths and diagnostics for ignore files.
//
// Verdict mode reads newline separated paths relative to a root directory from standard
// input and, in input order, asks a single evaluator whether each path below the root is
// ignored.
//
// It prints "ignored <path>" or "kept <path>" for every non-empty input line, skipping
// empty lines. The exit status is 0 when at least one path was ignored, 1 when none was,
// and 2 on a usage error or when standard input is not valid UTF-8.
//
// With --trace, every log record emitted while answering one path is printed before that
// path's verdict line as "<LEVEL> <message>", in emission order.
//
// Check mode reads each file the way ignore files are read (one pattern per line) and
// prints "ok <file> <count>" (the number of non-empty globs), or "invalid <file>:<line>:
// <error>" for the first line whose pattern is rejected, or "invalid <file>:0: <error>"
// when the file cannot be read. The exit status is 0 when every file is ok, 1 when any is
// invalid, and 2 without any file.
//
// In printed messages a backslash is written as "\\", a new line as "\n" and a carriage
// return as "\r", so every record and diagnostic stays on one line.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ryanmab/ignored/evaluator"
)

// traceBuffer collects the log records of the path currently being evaluated.
type traceBuffer struct {
	mu      sync.Mutex
	records []string
}

// log appends a record, keeping the records of the path being evaluated in order.
func (t *traceBuffer) log(level, message string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.records = append(t.records, level+" "+escape(message))
}

// take returns the collected records, and clears them for the next path.
func (t *traceBuffer) take() []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	records := t.records
	t.records = nil
	return records
}

func main() {
	os.Exit(run())
}

// run runs the command, returning the exit status.
func run() int {
	args := os.Args[1:]

	switch {
	case len(args) > 0 && args[0] == "--check":
		return check(args[1:])
	case len(args) == 2 && args[0] == "--trace":
		return verdicts(args[1], true)
	case len(args) == 1 && args[0] == "--trace":
		return usage()
	case len(args) == 1:
		return verdicts(args[0], false)
	default:
		return usage()
	}
}

// usage prints the usage of the command, and returns its exit status.
func usage() int {
	fmt.Fprintln(os.Stderr, "usage: verdict [--trace] ROOT < PATHS | verdict --check FILE...")
	return 2
}

// verdicts reports the verdicts of the paths read from standard input, relative to the
// given root.
func verdicts(root string, traceEnabled bool) int {
	if !isDirectory(root) {
		return usage()
	}

	records := &traceBuffer{}
	if traceEnabled {
		evaluator.SetLogger(records.log)
	}

	root = strings.TrimRight(root, "/")

	e := evaluator.NewEvaluator()

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	anyIgnored := false

	input := bufio.NewReader(os.Stdin)
	for {
		line, readErr := readLine(input)
		if readErr != nil {
			// Lines which are not valid UTF-8 stop the command, as do read failures.
			fmt.Fprintln(os.Stderr, "verdict: standard input is not valid UTF-8")
			return 2
		}
		if line == nil {
			break
		}

		if *line == "" {
			continue
		}

		ignored := e.IsIgnored(root + "/" + *line)
		anyIgnored = anyIgnored || ignored

		if traceEnabled {
			for _, record := range records.take() {
				if _, err := fmt.Fprintln(out, record); err != nil {
					return 2
				}
			}
		}

		word := "kept"
		if ignored {
			word = "ignored"
		}
		if _, err := fmt.Fprintln(out, word+" "+*line); err != nil {
			return 2
		}
	}

	if err := out.Flush(); err != nil {
		return 2
	}

	if anyIgnored {
		return 0
	}
	return 1
}

// check reports the diagnostics of the given ignore files.
func check(files []string) int {
	if len(files) == 0 {
		return usage()
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	anyInvalid := false
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			fileError := evaluator.FileError{File: file, Err: err}
			anyInvalid = true
			fmt.Fprintf(out, "invalid %s:0: %s\n", file, escape(fileError.Error()))
			continue
		}

		globs, failure := checkPatterns(file, content)
		if failure == "" {
			fmt.Fprintf(out, "ok %s %d\n", file, globs)
			continue
		}

		anyInvalid = true
		fmt.Fprintln(out, failure)
	}

	if err := out.Flush(); err != nil {
		return 2
	}

	if anyInvalid {
		return 1
	}
	return 0
}

// checkPatterns counts the non-empty globs of an ignore file, and reports the first line
// whose pattern is rejected.
func checkPatterns(file string, content []byte) (globs int, failure string) {
	for index, pattern := range patternLines(content) {
		glob, err := evaluator.NewGlob(pattern)
		if err != nil {
			return globs, fmt.Sprintf("invalid %s:%d: %s", file, index+1, escape(err.Error()))
		}
		if !glob.IsEmpty() {
			globs++
		}
	}
	return globs, ""
}

// readLine reads one line from the input, dropping the new line and one carriage return
// before it. It returns nil at the end of the input, and an error when a line is not valid
// UTF-8, or when the input cannot be read.
func readLine(input *bufio.Reader) (*string, error) {
	line, err := input.ReadString('\n')
	if len(line) == 0 && err != nil {
		return nil, nil
	}
	if len(line) > 0 && line[len(line)-1] == '\n' {
		line = line[:len(line)-1]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if !utf8.ValidString(line) {
		return nil, errors.New("standard input is not valid UTF-8")
	}
	return &line, nil
}

// patternLines splits file content into lines the way ignore files are read: on new lines,
// dropping one carriage return before each of them, with no final empty line. A line which
// is not valid UTF-8 reads as empty.
func patternLines(content []byte) []string {
	var lines []string

	for rest := content; len(rest) > 0; {
		var line []byte
		if end := bytes.IndexByte(rest, '\n'); end >= 0 {
			line = rest[:end]
			rest = rest[end+1:]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
		} else {
			line = rest
			rest = nil
		}

		if !utf8.Valid(line) {
			line = nil
		}
		lines = append(lines, string(line))
	}

	return lines
}

// escape renders a message on a single line, writing a backslash as "\\", a new line as
// "\n" and a carriage return as "\r".
func escape(message string) string {
	var out strings.Builder
	for _, char := range message {
		switch char {
		case '\\':
			out.WriteString(`\\`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		default:
			out.WriteRune(char)
		}
	}
	return out.String()
}

// isDirectory reports whether the path is an existing directory.
func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
