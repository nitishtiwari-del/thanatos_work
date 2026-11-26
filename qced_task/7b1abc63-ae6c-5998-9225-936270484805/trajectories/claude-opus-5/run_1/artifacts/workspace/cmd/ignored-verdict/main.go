// Command ignored-verdict reports the verdicts the module gives for paths.
//
//	ignored-verdict ROOT < PATHS           one verdict line per path
//	ignored-verdict --trace ROOT < PATHS   the same, each verdict preceded by the log records for it
//	ignored-verdict --check FILE...        one diagnostic line per pattern file
//
// Verdict mode reads newline-separated paths relative to ROOT from standard
// input and, in input order, asks ONE evaluator (created once for the whole
// run) whether `ROOT/<line>` is ignored. It prints `ignored <line>` or
// `kept <line>` per non-empty input line; empty lines are skipped. Exit
// status: 0 when at least one path was ignored, 1 when none was, 2 on a usage
// error or when standard input is not valid UTF-8.
//
// With `--trace`, every log record emitted while answering one path is printed
// before that path's verdict line as `<LEVEL> <message>`, in emission order.
//
// Check mode reads each FILE the way an ignore file is read (one pattern per
// line) and prints `ok FILE N` (N = number of non-empty globs) or
// `invalid FILE:L: <error>` for the first line L (1-based) whose pattern is
// rejected, or `invalid FILE:0: <error>` when the file cannot be read. Exit
// status: 0 when every file is ok, 1 when any is invalid, 2 without FILE.
//
// In printed messages a backslash is written as `\\`, a newline as `\n` and a
// carriage return as `\r`, so every record and diagnostic stays on one line.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/ryanmab/ignored/evaluator"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	switch {
	case len(args) > 0 && args[0] == "--check":
		return check(args[1:])
	case len(args) == 2 && args[0] == "--trace":
		return verdicts(args[1], true)
	case len(args) == 1 && args[0] != "--trace":
		return verdicts(args[0], false)
	default:
		return usage()
	}
}

func usage() int {
	fmt.Fprintln(os.Stderr, "usage: verdict [--trace] ROOT < PATHS | verdict --check FILE...")

	return 2
}

// collector gathers the log records emitted while one path is evaluated.
type collector struct {
	mu      sync.Mutex
	records []string
}

func (c *collector) record(level, message string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.records = append(c.records, level+" "+oneLine.Replace(message))
}

// take returns the records gathered so far and empties the collector.
func (c *collector) take() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	records := c.records
	c.records = nil

	return records
}

// oneLine keeps a message on a single line, by writing a backslash as `\\`, a
// newline as `\n` and a carriage return as `\r`.
var oneLine = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`)

func verdicts(root string, trace bool) int {
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return usage()
	}

	records := &collector{}
	if trace {
		evaluator.SetLogger(records.record)
	}

	root = strings.TrimRight(root, "/")
	paths := evaluator.NewEvaluator()

	out := bufio.NewWriter(os.Stdout)
	anyIgnored := false

	stdin := bufio.NewReader(os.Stdin)

	for {
		read, err := stdin.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Fprintln(os.Stderr, "verdict: standard input is not valid UTF-8")

			return 2
		}

		// A final line without a line feed is still a line, but the empty
		// remainder after one is not.
		last := err == io.EOF
		if last && read == "" {
			break
		}

		line := strings.TrimSuffix(strings.TrimSuffix(read, "\n"), "\r")
		if !utf8.ValidString(line) {
			fmt.Fprintln(os.Stderr, "verdict: standard input is not valid UTF-8")

			return 2
		}

		if line != "" {
			ignored := paths.IsIgnored(root + "/" + line)
			anyIgnored = anyIgnored || ignored

			if trace {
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

			if _, err := fmt.Fprintln(out, word+" "+line); err != nil {
				return 2
			}
		}

		if last {
			break
		}
	}

	if out.Flush() != nil {
		return 2
	}

	if anyIgnored {
		return 0
	}

	return 1
}

// patternLines splits file content into lines the way a pattern file is read:
// on a line feed, dropping one carriage return before it, with no final empty
// line; a line that is not valid UTF-8 reads as empty.
func patternLines(content []byte) []string {
	var lines []string

	for len(content) > 0 {
		line := content
		if at := bytes.IndexByte(content, '\n'); at >= 0 {
			line, content = bytes.TrimSuffix(content[:at], []byte("\r")), content[at+1:]
		} else {
			content = nil
		}

		if !utf8.Valid(line) {
			line = nil
		}

		lines = append(lines, string(line))
	}

	return lines
}

func check(files []string) int {
	if len(files) == 0 {
		return usage()
	}

	out := bufio.NewWriter(os.Stdout)
	anyInvalid := false

	for _, file := range files {
		line, invalid := diagnose(file)
		anyInvalid = anyInvalid || invalid

		if _, err := fmt.Fprintln(out, line); err != nil {
			return 2
		}
	}

	if out.Flush() != nil {
		return 2
	}

	if anyInvalid {
		return 1
	}

	return 0
}

// diagnose reports on the patterns of one file, and whether it was rejected.
func diagnose(file string) (string, bool) {
	content, err := os.ReadFile(file)
	if err != nil {
		failure := &evaluator.FileError{File: file, Err: err}

		return "invalid " + file + ":0: " + oneLine.Replace(failure.Error()), true
	}

	globs := 0
	for number, pattern := range patternLines(content) {
		glob, err := evaluator.NewGlob(pattern)
		if err != nil {
			return "invalid " + file + ":" + strconv.Itoa(number+1) + ": " + oneLine.Replace(err.Error()), true
		}

		if !glob.IsEmpty() {
			globs++
		}
	}

	return "ok " + file + " " + strconv.Itoa(globs), false
}
