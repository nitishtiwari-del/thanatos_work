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

	"procstat/internal/stats"
)

var requiredFields = []string{"proc", "uptime_ms", "restart_seed", "ts"}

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

// pyFloat renders a float the way CPython's repr does: shortest round-trip,
// but a whole value keeps its trailing ".0" where Go would drop it.
func pyFloat(v float64) string {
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
				fmt.Fprintf(os.Stderr, "procstat: cannot read %s\n", path)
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
		ts := fmt.Sprintf("%v", object["ts"])
		if str, ok := object["ts"].(string); ok {
			ts = str
		}
		if opts.since != "" && ts < opts.since {
			continue
		}
		uptime, _ := object["uptime_ms"].(float64)
		seed, _ := object["restart_seed"].(float64)
		proc, _ := object["proc"].(string)
		records = append(records, stats.Record{
			Proc:        proc,
			UptimeMS:    uptime,
			RestartSeed: int(seed),
			TS:          ts,
		})
	}
	return records, nil, true
}

// marshalSummary writes the summary in first-seen process order. Handing the
// map to encoding/json would sort the keys and lose the source's order.
func marshalSummary(summary stats.Summary) string {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, proc := range summary.Order {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(proc)
		buf.Write(key)
		body := summary.Body[proc]
		buf.WriteString(":{\"count\":")
		buf.WriteString(strconv.Itoa(body.Count))
		buf.WriteString(",\"p50\":")
		buf.WriteString(pyFloat(body.P50))
		buf.WriteString(",\"p90\":")
		buf.WriteString(pyFloat(body.P90))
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

func renderText(summary stats.Summary) string {
	lines := []string{}
	for _, proc := range summary.Order {
		body := summary.Body[proc]
		colours := make([]string, 0, len(body.Colours))
		for _, colour := range body.Colours {
			colours = append(colours, strconv.Itoa(colour))
		}
		lines = append(lines, fmt.Sprintf(
			"%s count=%d p50=%.1f p90=%.1f colours=%s",
			proc, body.Count, body.P50, body.P90, strings.Join(colours, ","),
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
		fmt.Fprintf(os.Stderr, "procstat: malformed record at line %d: %s\n", bad.line, bad.reason)
		return 3
	}

	summary := stats.Summarise(records)

	switch opts.command {
	case "verify":
		fmt.Printf("%d\n", len(records))
		return 0
	case "tail":
		blob, _ := json.Marshal(stats.Tail(summary, opts.limit))
		fmt.Printf("%s\n", blob)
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
