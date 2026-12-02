package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"domstat/internal/stats"
)

var requiredFields = []string{"tag", "text", "order_seed"}

type options struct {
	since   string
	format  string
	limit   int
	command string
	paths   []string
}

type malformed struct {
	line   int
	reason string
}

// formatDouble renders a double the way Java Double.toString does: a whole
// value keeps its trailing ".0" where Go's shortest form would drop it.
func formatDouble(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eEnN") {
		s += ".0"
	}
	return s
}

func parseArgs(argv []string) (options, bool) {
	opts := options{format: "json", limit: 3, paths: []string{}}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--since":
			i++
			if i >= len(argv) {
				return opts, false
			}
			opts.since = argv[i]
		case token == "--format":
			i++
			if i >= len(argv) || (argv[i] != "json" && argv[i] != "text") {
				return opts, false
			}
			opts.format = argv[i]
		case token == "--limit":
			i++
			if i >= len(argv) {
				return opts, false
			}
			n, err := strconv.Atoi(argv[i])
			if err != nil {
				return opts, false
			}
			opts.limit = n
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.paths = append(opts.paths, token)
		}
	}
	if opts.command != "summarise" && opts.command != "tail" && opts.command != "verify" {
		return opts, false
	}
	return opts, true
}

func readRecords(opts options) ([]stats.Record, *malformed, bool) {
	var payload string
	if len(opts.paths) > 0 {
		var chunks strings.Builder
		for _, path := range opts.paths {
			blob, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "domstat: cannot read %s\n", path)
				return nil, nil, false
			}
			chunks.Write(blob)
		}
		payload = chunks.String()
	} else {
		blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
		payload = string(blob)
	}

	records := []stats.Record{}
	for offset, raw := range strings.Split(payload, "\n") {
		line := offset + 1
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, &malformed{line: line, reason: "not valid json"}, true
		}
		object, ok := decoded.(map[string]any)
		if !ok {
			return nil, &malformed{line: line, reason: "record is not an object"}, true
		}
		for _, field := range requiredFields {
			if _, present := object[field]; !present {
				return nil, &malformed{line: line, reason: "missing field " + field}, true
			}
		}
		ts := ""
		if raw, present := object["ts"]; present {
			ts = fmt.Sprintf("%v", raw)
			if str, ok := raw.(string); ok {
				ts = str
			}
		}
		if opts.since != "" && ts < opts.since {
			continue
		}
		text, _ := object["text"].(string)
		tag, _ := object["tag"].(string)
		seed, _ := object["order_seed"].(float64)
		records = append(records, stats.Record{
			Tag:       tag,
			Text:      text,
			OrderSeed: int(seed),
		})
	}
	return records, nil, true
}

// marshalSummary writes the summary in first-seen tag order. Handing the map to
// encoding/json would sort the keys and lose the source's order.
func marshalSummary(summary stats.Summary) string {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, tag := range summary.Order {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(tag)
		buf.Write(key)
		body := summary.Body[tag]
		buf.WriteString(":{\"count\":")
		buf.WriteString(strconv.Itoa(body.Count))
		buf.WriteString(",\"width\":")
		buf.WriteString(strconv.Itoa(body.TotalWidth))
		buf.WriteString(",\"mean\":")
		buf.WriteString(formatDouble(body.Mean))
		buf.WriteString(",\"colours\":[")
		for j, colour := range body.Colours {
			if j > 0 {
				buf.WriteByte(',')
			}
			buf.WriteString(strconv.Itoa(colour))
		}
		buf.WriteString("]}")
	}
	buf.WriteByte('}')
	return buf.String()
}

func marshalTail(rows []stats.TailRow) string {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, row := range rows {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString("{\"tag\":")
		key, _ := json.Marshal(row.Tag)
		buf.Write(key)
		buf.WriteString(",\"count\":")
		buf.WriteString(strconv.Itoa(row.Count))
		buf.WriteByte('}')
	}
	buf.WriteByte(']')
	return buf.String()
}

func renderText(summary stats.Summary) string {
	lines := []string{}
	for _, tag := range summary.Order {
		body := summary.Body[tag]
		colours := make([]string, 0, len(body.Colours))
		for _, colour := range body.Colours {
			colours = append(colours, strconv.Itoa(colour))
		}
		lines = append(lines, fmt.Sprintf(
			"%s count=%d width=%d mean=%s colours=%s",
			tag, body.Count, body.TotalWidth, formatDouble(body.Mean), strings.Join(colours, ","),
		))
	}
	return strings.Join(lines, "\n")
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	records, bad, readable := readRecords(opts)
	if !readable {
		return 4
	}
	if bad != nil {
		fmt.Fprintf(os.Stderr, "domstat: malformed record at line %d: %s\n", bad.line, bad.reason)
		return 3
	}

	summary := stats.Summarise(records)

	switch opts.command {
	case "verify":
		fmt.Printf("%d\n", len(records))
		return 0
	case "tail":
		fmt.Printf("%s\n", marshalTail(stats.Tail(summary, opts.limit)))
		return 0
	}

	if opts.format == "text" {
		text := renderText(summary)
		if text != "" {
			fmt.Printf("%s\n", text)
		}
		return 0
	}

	fmt.Printf("%s\n", marshalSummary(summary))
	return 0
}

func main() {
	os.Exit(run())
}
