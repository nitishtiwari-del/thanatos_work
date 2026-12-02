// Command logchain reads a stream of logrus-style entry records (one JSON object
// per non-blank line), folds each entry forward through the whole pinned Go
// toolchain chain, and prints the terminal rendered state. It is the stable
// front door the migration must preserve.
//
// Exit contract:
//
//	0  the stream folded
//	2  usage error (unknown flag, unknown subcommand)
//	3  an entry line is not a JSON object; stderr names the one-based line
//	4  input path could not be read
//	5  a migration step named with --apply is out of chain order; stderr names it
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"logchain/internal/fold"
	"logchain/internal/links"
)

type options struct {
	apply   []string
	format  string
	command string
	paths   []string
}

func parseArgs(argv []string) (options, bool) {
	opts := options{format: "line", paths: []string{}}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--apply":
			i++
			if i >= len(argv) {
				return opts, false
			}
			opts.apply = append(opts.apply, argv[i])
		case token == "--format":
			i++
			if i >= len(argv) || (argv[i] != "line" && argv[i] != "json") {
				return opts, false
			}
			opts.format = argv[i]
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.paths = append(opts.paths, token)
		}
	}
	if opts.command != "fold" && opts.command != "links" {
		return opts, false
	}
	return opts, true
}

// checkOrder requires --apply steps to name links in Chain order. Naming 1.19
// before 1.16 is a step applied out of order, which exits 5.
func checkOrder(applied []string) (string, bool) {
	seen := -1
	for _, link := range applied {
		pos := links.Index(link)
		if pos < 0 || pos <= seen {
			return link, false
		}
		seen = pos
	}
	return "", true
}

func readLines(paths []string) (string, bool) {
	if len(paths) > 0 {
		var b strings.Builder
		for _, p := range paths {
			blob, err := os.ReadFile(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "logchain: cannot read %s\n", p)
				return "", false
			}
			b.Write(blob)
		}
		return b.String(), true
	}
	blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
	return string(blob), true
}

type rawEntry struct {
	Level    string            `json:"level"`
	Message  string            `json:"message"`
	Duration float64           `json:"duration"`
	Label    string            `json:"label"`
	Wrapped  bool              `json:"wrapped"`
	Fields   map[string]string `json:"fields"`
	Order    []string          `json:"order"`
}

func parseEntries(payload string) ([]fold.Entry, int) {
	entries := []fold.Entry{}
	for offset, raw := range strings.Split(payload, "\n") {
		line := offset + 1
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, line
		}
		if _, ok := decoded.(map[string]any); !ok {
			return nil, line
		}
		var re rawEntry
		if err := json.Unmarshal([]byte(raw), &re); err != nil {
			return nil, line
		}
		if re.Level == "" || re.Message == "" {
			return nil, line
		}
		// Preserve first-seen field order via the explicit ``order`` array, so a
		// colliding sort key keeps first-seen order under the stable sort.
		fields := make([]fold.Field, 0, len(re.Order))
		for _, k := range re.Order {
			fields = append(fields, fold.Field{Key: k, Val: re.Fields[k]})
		}
		entries = append(entries, fold.Entry{
			Level:    re.Level,
			Message:  re.Message,
			Duration: re.Duration,
			Label:    re.Label,
			Wrapped:  re.Wrapped,
			Fields:   fields,
		})
	}
	return entries, 0
}

func renderLine(st fold.State) string {
	order, _ := json.Marshal(st.FieldOrder)
	lines := []string{
		fmt.Sprintf("rows=%d", st.Rows),
		fmt.Sprintf("duration=%s", st.Duration),
		fmt.Sprintf("order=%s", string(order)),
		fmt.Sprintf("label=%s", st.Label),
		fmt.Sprintf("deprec=%s", st.DeprecTag),
		fmt.Sprintf("sentinel=%d", st.SentinelHit),
		fmt.Sprintf("jitter=%d", st.Jitter),
		fmt.Sprintf("fold=%d", st.Fold),
	}
	return strings.Join(lines, "\n")
}

func renderJSON(st fold.State) string {
	blob, _ := json.Marshal(map[string]any{
		"rows":     st.Rows,
		"duration": st.Duration,
		"order":    st.FieldOrder,
		"label":    st.Label,
		"deprec":   st.DeprecTag,
		"sentinel": st.SentinelHit,
		"jitter":   st.Jitter,
		"fold":     st.Fold,
	})
	return string(blob)
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	if opts.command == "links" {
		fmt.Println(strings.Join(links.Chain, "\n"))
		return 0
	}

	if bad, ok := checkOrder(opts.apply); !ok {
		fmt.Fprintf(os.Stderr, "logchain: migration step out of order at link %s\n", bad)
		return 5
	}

	payload, readable := readLines(opts.paths)
	if !readable {
		return 4
	}
	entries, badLine := parseEntries(payload)
	if badLine > 0 {
		fmt.Fprintf(os.Stderr, "logchain: malformed entry at line %d\n", badLine)
		return 3
	}

	st := fold.Fold(entries)
	if opts.format == "json" {
		fmt.Println(renderJSON(st))
	} else {
		fmt.Println(renderLine(st))
	}
	return 0
}

func main() {
	os.Exit(run())
}
