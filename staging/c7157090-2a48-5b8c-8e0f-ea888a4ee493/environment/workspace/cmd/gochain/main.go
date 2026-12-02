// Command line front door for gochain.
//
// It reads a resolution-scenario stream (one JSON object per non-blank line),
// folds each scenario forward through the whole pinned Go toolchain chain, and
// prints one terminal line per surviving field followed by a final accumulated-
// state line. The terminal field line is the field, a space, and the compact-JSON
// terminal state, written by hand in first-seen key order because a Go map has no
// stable iteration order.
//
// Exit contract:
//     0  the stream replayed
//     2  usage error (unknown flag, unknown subcommand)
//     3  a scenario line is not a JSON object; stderr names the one-based line
//     4  input path could not be read
//     5  a migration step named with --apply is out of chain order; stderr names it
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

	"gochain/internal/chain"
)

var requiredFields = []string{"field", "weight", "constraints"}

type options struct {
	apply   []string
	format  string
	command string
	paths   []string
}

type malformed struct {
	line   int
	reason string
}

func parseArgs(argv []string) (options, bool) {
	opts := options{apply: []string{}, format: "line", paths: []string{}}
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
	if opts.command != "replay" && opts.command != "links" {
		return opts, false
	}
	return opts, true
}

// checkOrder requires --apply steps to name links in Chain order. Naming 1.22
// before 1.17 is a step applied out of order, exit 5.
func checkOrder(applied []string) (string, bool) {
	seen := -1
	for _, link := range applied {
		position := chain.IndexOf(link)
		if position == -1 || position <= seen {
			return link, true
		}
		seen = position
	}
	return "", false
}

func readInput(paths []string) (string, bool) {
	if len(paths) > 0 {
		var chunks strings.Builder
		for _, path := range paths {
			blob, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "gochain: cannot read %s\n", path)
				return "", false
			}
			chunks.Write(blob)
		}
		return chunks.String(), true
	}
	blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
	return string(blob), true
}

func parseScenarios(payload string) ([]chain.Scenario, *malformed) {
	scenarios := []chain.Scenario{}
	lines := strings.Split(payload, "\n")
	for offset, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		line := offset + 1
		var decoded interface{}
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, &malformed{line: line, reason: "scenario line is not valid json"}
		}
		record, ok := decoded.(map[string]interface{})
		if !ok {
			return nil, &malformed{line: line, reason: "scenario line is not an object"}
		}
		for _, field := range requiredFields {
			if _, present := record[field]; !present {
				return nil, &malformed{line: line, reason: "missing field " + field}
			}
		}
		constraints := []chain.Constraint{}
		if rawConstraints, ok := record["constraints"].([]interface{}); ok {
			for _, entry := range rawConstraints {
				c, _ := entry.(map[string]interface{})
				name, _ := c["name"].(string)
				priority, _ := c["priority"].(float64)
				constraints = append(constraints, chain.Constraint{Name: name, Priority: int(priority)})
			}
		}
		over := map[string]string{}
		overOrder := []string{}
				if rawOver, ok := record["over"].(map[string]interface{}); ok {
			// Recover first-seen key order from the raw bytes, since a decoded
			// map has none and the terminal override order is observable.
			for _, name := range orderedKeys(raw, rawOver) {
				over[name] = fmt.Sprintf("%v", rawOver[name])
				overOrder = append(overOrder, name)
			}
		}
		hasValue := false
		if v, present := record["hasValue"]; present {
			hasValue, _ = v.(bool)
		}
		weight, _ := record["weight"].(float64)
		field, _ := record["field"].(string)
		scenarios = append(scenarios, chain.Scenario{
			Field:       field,
			HasValue:    hasValue,
			Weight:      weight,
			Constraints: constraints,
			Over:        over,
			OverOrder:   overOrder,
		})
	}
	return scenarios, nil
}

// orderedKeys recovers the first-seen order of the keys of the "over" object by
// scanning the raw JSON line, because encoding/json decodes an object into a map
// that has no order. Only keys present in decoded are returned.
func orderedKeys(raw string, decoded map[string]interface{}) []string {
	ordered := []string{}
	seen := map[string]bool{}
	for _, key := range scanKeys(raw) {
		if _, present := decoded[key]; present && !seen[key] {
			seen[key] = true
			ordered = append(ordered, key)
		}
	}
	// Any key the scan missed falls back to decoded membership; stable but rare.
	for key := range decoded {
		if !seen[key] {
			seen[key] = true
			ordered = append(ordered, key)
		}
	}
	return ordered
}

// scanKeys returns every JSON string that is immediately followed by a colon in
// the "over" sub-object of the raw line, in source order. It is a small scanner,
// enough to recover insertion order without a second JSON pass.
func scanKeys(raw string) []string {
	start := strings.Index(raw, "\"over\"")
	if start == -1 {
		return nil
	}
	brace := strings.Index(raw[start:], "{")
	if brace == -1 {
		return nil
	}
	seg := raw[start+brace:]
	keys := []string{}
	i := 0
	depth := 0
	for i < len(seg) {
		switch seg[i] {
		case '{':
			depth++
			i++
		case '}':
			depth--
			if depth == 0 {
				return keys
			}
			i++
		case '"':
			j := i + 1
			for j < len(seg) && seg[j] != '"' {
				if seg[j] == '\\' {
					j++
				}
				j++
			}
			key := seg[i+1 : j]
			k := j + 1
			for k < len(seg) && (seg[k] == ' ' || seg[k] == '\t') {
				k++
			}
			if k < len(seg) && seg[k] == ':' && depth == 1 {
				keys = append(keys, key)
			}
			i = j + 1
		default:
			i++
		}
	}
	return keys
}

func fixedWeight(value float64) string {
	// Render the weight to one decimal place so a whole value keeps its trailing
	// ".0", matching the source's fixed-point contract.
	return strconv.FormatFloat(value, 'f', 1, 64)
}

func encodeStrings(values []string) string {
	blob, _ := json.Marshal(values)
	return string(blob)
}

func stateBody(state chain.FieldState) string {
	var buf bytes.Buffer
	buf.WriteString("{\"defined\":")
	buf.WriteString(strconv.FormatBool(state.Defined))
	buf.WriteString(",\"weight\":")
	buf.WriteString(fixedWeight(state.Weight))
	buf.WriteString(",\"messages\":")
	buf.WriteString(encodeStrings(state.Messages))
	buf.WriteString(",\"captured\":")
	buf.WriteString(encodeStrings(state.Captured))
	buf.WriteByte('}')
	return buf.String()
}

// sortedOverrides renders the override map in sorted key order, matching the
// source contract for the accumulated line.
func sortedOverrides(overrides map[string]string) string {
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	// A deterministic sort over a small key set; the source sorts here.
	for a := 0; a < len(keys); a++ {
		for b := a + 1; b < len(keys); b++ {
			if keys[b] < keys[a] {
				keys[a], keys[b] = keys[b], keys[a]
			}
		}
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(k)
		val, _ := json.Marshal(overrides[k])
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(val)
	}
	buf.WriteByte('}')
	return buf.String()
}

// marshalTerminal writes the terminal map in first-seen field order. Ranging the
// map directly would randomise the order and lose the source's contract.
func marshalTerminal(state chain.TerminalState) string {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, field := range state.Order {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(field)
		buf.Write(key)
		buf.WriteByte(':')
		buf.WriteString(stateBody(state.Terminal[field]))
	}
	buf.WriteByte('}')
	return buf.String()
}

func render(state chain.TerminalState, format string) string {
	if format == "json" {
		return "{\"terminal\":" + marshalTerminal(state) + ",\"overrides\":" + sortedOverrides(state.Overrides) + "}"
	}
	lines := []string{}
	for _, field := range state.Order {
		lines = append(lines, field+" "+stateBody(state.Terminal[field]))
	}
	lines = append(lines, "overrides="+sortedOverrides(state.Overrides))
	return strings.Join(lines, "\n")
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	if opts.command == "links" {
		fmt.Printf("%s\n", strings.Join(chain.Chain, "\n"))
		return 0
	}

	if bad, out := checkOrder(opts.apply); out {
		fmt.Fprintf(os.Stderr, "gochain: migration step out of order at link %s\n", bad)
		return 5
	}

	payload, readable := readInput(opts.paths)
	if !readable {
		return 4
	}

	scenarios, bad := parseScenarios(payload)
	if bad != nil {
		fmt.Fprintf(os.Stderr, "gochain: malformed scenario at line %d: %s\n", bad.line, bad.reason)
		return 3
	}

	state := chain.Replay(scenarios)
	text := render(state, opts.format)
	if text != "" {
		fmt.Printf("%s\n", text)
	}
	return 0
}

func main() {
	os.Exit(run())
}
