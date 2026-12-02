package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ansikit/internal/render"
	"ansikit/internal/styles"
)

// jsString encodes a string exactly as JavaScript JSON.stringify does: control
// characters become \u escapes, but <, > and & are left unescaped, unlike Go's
// default HTML-escaping encoder and unlike strconv.Quote which renders ESC as
// \x1b where JSON.stringify writes \u001b.
func jsString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return strconv.Quote(s)
	}
	return strings.TrimRight(buf.String(), "\n")
}

var commands = map[string]bool{
	"style": true, "rank": true, "measure": true,
	"ansi256": true, "adjust": true, "slot": true,
}

type options struct {
	format  string
	command string
	rest    []string
	file    string
}

func parseArgs(argv []string) (options, bool) {
	opts := options{format: "json", rest: []string{}}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--format":
			i++
			if i >= len(argv) || (argv[i] != "json" && argv[i] != "text") {
				return opts, false
			}
			opts.format = argv[i]
		case token == "--file":
			i++
			if i >= len(argv) {
				return opts, false
			}
			opts.file = argv[i]
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.rest = append(opts.rest, token)
		}
	}
	if !commands[opts.command] {
		return opts, false
	}
	return opts, true
}

// jsInt renders an integer exactly as JavaScript String() does.
func jsInt(n int) string {
	return strconv.Itoa(n)
}

// marshalReport writes the width report with the ratio formatted as
// JSON.stringify would render it.
func marshalReport(report render.Report) string {
	var buf bytes.Buffer
	buf.WriteString("{\"units\":")
	buf.WriteString(jsInt(report.Units))
	buf.WriteString(",\"runes\":")
	buf.WriteString(jsInt(report.Runes))
	buf.WriteString(",\"ratio\":")
	buf.WriteString(render.FormatRatio(report.Ratio))
	buf.WriteByte('}')
	return buf.String()
}

// marshalRows writes the ranked rows in order, by hand so the key order holds.
func marshalRows(rows []render.Row) string {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, row := range rows {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString("{\"name\":\"")
		buf.WriteString(row.Name)
		buf.WriteString("\",\"weight\":")
		buf.WriteString(jsInt(row.Weight))
		buf.WriteByte('}')
	}
	buf.WriteByte(']')
	return buf.String()
}

func readPayload(opts options) (string, bool) {
	if opts.file != "" {
		blob, err := os.ReadFile(opts.file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ansikit: cannot read %s\n", opts.file)
			return "", false
		}
		return string(blob), true
	}
	return strings.Join(opts.rest, " "), true
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	switch opts.command {
	case "ansi256":
		if len(opts.rest) < 3 {
			return 2
		}
		red, e1 := strconv.Atoi(opts.rest[0])
		green, e2 := strconv.Atoi(opts.rest[1])
		blue, e3 := strconv.Atoi(opts.rest[2])
		if e1 != nil || e2 != nil || e3 != nil {
			return 2
		}
		fmt.Printf("%s\n", jsInt(styles.RgbToAnsi256(red, green, blue)))
		return 0
	case "adjust":
		if len(opts.rest) < 1 {
			return 2
		}
		value, err := strconv.Atoi(opts.rest[0])
		if err != nil {
			return 2
		}
		fmt.Printf("%s\n", jsInt(styles.Adjust(value)))
		return 0
	case "slot":
		if len(opts.rest) < 1 {
			return 2
		}
		code, err := strconv.Atoi(opts.rest[0])
		if err != nil {
			return 2
		}
		fmt.Printf("%s\n", jsInt(styles.PaletteSlot(code)))
		return 0
	case "measure":
		payload, readable := readPayload(opts)
		if !readable {
			return 4
		}
		report := render.Measure(payload)
		if opts.format == "text" {
			fmt.Printf("units=%d runes=%d ratio=%s\n", report.Units, report.Runes, render.FormatRatio(report.Ratio))
			return 0
		}
		fmt.Printf("%s\n", marshalReport(report))
		return 0
	}

	// style and rank take a comma-separated style chain as the first arg.
	if len(opts.rest) < 1 {
		return 2
	}
	names := []string{}
	for _, part := range strings.Split(opts.rest[0], ",") {
		if part != "" {
			names = append(names, part)
		}
	}
	comp, bad, okCompose := render.Compose(names)
	if !okCompose {
		fmt.Fprintf(os.Stderr, "ansikit: unknown style %s\n", bad)
		return 3
	}

	if opts.command == "rank" {
		fmt.Printf("%s\n", marshalRows(render.Rank(comp)))
		return 0
	}

	payload := ""
	if len(opts.rest) > 1 {
		payload = strings.Join(opts.rest[1:], " ")
	}
	if opts.format == "text" {
		fmt.Printf("%s:%s\n", strings.Join(comp.Order, ","), payload)
		return 0
	}
	fmt.Printf("{\"output\":%s}\n", jsString(render.Wrap(comp, payload)))
	return 0
}

func main() {
	os.Exit(run())
}
