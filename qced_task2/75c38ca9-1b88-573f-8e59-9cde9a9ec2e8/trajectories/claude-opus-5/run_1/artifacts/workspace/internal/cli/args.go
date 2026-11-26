package cli

import (
	"fmt"
	"sort"
	"strings"
)

// The parser below mirrors the behaviour of the argparse parser the original
// command line used, including its help layout and error messages.

const (
	progName  = "markdown2"
	usageLine = "usage: " + progName + " [PATHS...]"
	helpWidth = 78 // terminal width (80) minus 2, as argparse does
)

type action int

const (
	actionStore action = iota
	actionStoreTrue
	actionAppend
	actionHelp
	actionVersion
)

type optionDef struct {
	strings []string // e.g. {"-s", "--safe"}
	metavar string   // "" for options that take no argument
	help    string
	action  action
	dest    string
}

type options struct {
	paths            []string
	verbose          bool
	encoding         string
	html4tags        bool
	safeMode         string
	extras           []string
	useFileVars      bool
	linkPatternsFile string
	selfTest         bool
	compare          bool
	output           string
	outputSet        bool
}

var optionDefs = []optionDef{
	{strings: []string{"-h", "--help"}, action: actionHelp, help: "show this help message and exit"},
	{strings: []string{"--version"}, action: actionVersion, help: "show program's version number and exit"},
	{strings: []string{"-v", "--verbose"}, action: actionStoreTrue, dest: "verbose", help: "more verbose output"},
	{strings: []string{"--encoding"}, metavar: "ENCODING", dest: "encoding", help: "specify encoding of text content"},
	{strings: []string{"--html4tags"}, action: actionStoreTrue, dest: "html4tags", help: "use HTML 4 style for empty element tags"},
	{strings: []string{"-s", "--safe"}, metavar: "MODE", dest: "safe_mode",
		help: "sanitize literal HTML: 'escape' escapes HTML meta chars, 'replace' replaces with an [HTML_REMOVED] note"},
	{strings: []string{"-x", "--extras"}, metavar: "EXTRAS", action: actionAppend, dest: "extras",
		help: "Turn on specific extra features (not part of the core Markdown spec). See above."},
	{strings: []string{"--use-file-vars"}, action: actionStoreTrue, dest: "use_file_vars",
		help: "Look for and use Emacs-style 'markdown-extras' file var to turn on extras. See <https://github.com/trentm/python-markdown2/wiki/Extras>"},
	{strings: []string{"--link-patterns-file"}, metavar: "LINK_PATTERNS_FILE", dest: "link_patterns_file",
		help: "path to a link pattern file"},
	{strings: []string{"--self-test"}, action: actionStoreTrue, dest: "self_test",
		help: "run internal self-tests (some doctests)"},
	{strings: []string{"--compare"}, action: actionStoreTrue, dest: "compare",
		help: "run against Markdown.pl as well (for testing)"},
	{strings: []string{"--output"}, metavar: "OUTPUT", dest: "output", help: "output to a file instead of stdout"},
}

// parseError is a command line error; argparse exits with status 2 for these.
type parseError struct{ msg string }

func (e *parseError) Error() string { return e.msg }

// exitRequest is raised by --help and --version.
type exitRequest struct {
	out  string
	code int
}

func (e *exitRequest) Error() string { return e.out }

func findOption(name string) (*optionDef, error) {
	var matches []*optionDef
	var matched []string
	for i := range optionDefs {
		for _, s := range optionDefs[i].strings {
			if s == name {
				return &optionDefs[i], nil
			}
			if strings.HasPrefix(s, "--") && strings.HasPrefix(s, name) {
				matches = append(matches, &optionDefs[i])
				matched = append(matched, s)
			}
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		sort.Strings(matched)
		return nil, &parseError{fmt.Sprintf("ambiguous option: %s could match %s", name, strings.Join(matched, ", "))}
	}
	return nil, nil
}

// parseArgs parses the command line the way argparse does, including the
// handling of positional arguments interleaved with options.
func parseArgs(args []string) (*options, error) {
	opts := &options{encoding: "utf-8"}

	var groups [][]string
	var current []string
	var unrecognized []string
	flushGroup := func() {
		groups = append(groups, current)
		current = nil
	}

	setValue := func(def *optionDef, value string) {
		switch def.dest {
		case "encoding":
			opts.encoding = value
		case "safe_mode":
			opts.safeMode = value
		case "extras":
			opts.extras = append(opts.extras, value)
		case "link_patterns_file":
			opts.linkPatternsFile = value
		case "output":
			opts.output = value
			opts.outputSet = true
		}
	}
	setFlag := func(def *optionDef) {
		switch def.dest {
		case "verbose":
			opts.verbose = true
		case "html4tags":
			opts.html4tags = true
		case "use_file_vars":
			opts.useFileVars = true
		case "self_test":
			opts.selfTest = true
		case "compare":
			opts.compare = true
		}
	}

	onlyPositional := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case onlyPositional || arg == "-" || !strings.HasPrefix(arg, "-") || arg == "":
			current = append(current, arg)
			continue
		case arg == "--":
			onlyPositional = true
			continue
		}

		flushGroup()

		if strings.HasPrefix(arg, "--") {
			name, value, hasValue := strings.Cut(arg, "=")
			def, err := findOption(name)
			if err != nil {
				return nil, err
			}
			if def == nil {
				unrecognized = append(unrecognized, arg)
				continue
			}
			if err := applyOption(def, name, value, hasValue, args, &i, setValue, setFlag); err != nil {
				return nil, err
			}
			continue
		}

		// Short options, possibly bundled (e.g. "-vx foo" or "-sescape").
		rest := arg[1:]
		for len(rest) > 0 {
			name := "-" + rest[:1]
			rest = rest[1:]
			def, err := findOption(name)
			if err != nil {
				return nil, err
			}
			if def == nil {
				unrecognized = append(unrecognized, arg)
				break
			}
			if def.metavar == "" {
				if err := applyOption(def, name, "", false, args, &i, setValue, setFlag); err != nil {
					return nil, err
				}
				continue
			}
			if rest != "" {
				setValue(def, rest)
				rest = ""
				continue
			}
			if err := applyOption(def, name, "", false, args, &i, setValue, setFlag); err != nil {
				return nil, err
			}
		}
	}
	flushGroup()

	assigned := false
	for _, g := range groups {
		if len(g) == 0 {
			continue
		}
		if !assigned {
			opts.paths = g
			assigned = true
			continue
		}
		unrecognized = append(unrecognized, g...)
	}

	if len(unrecognized) > 0 {
		return nil, &parseError{"unrecognized arguments: " + strings.Join(unrecognized, " ")}
	}
	return opts, nil
}

func applyOption(def *optionDef, name, value string, hasValue bool, args []string, i *int,
	setValue func(*optionDef, string), setFlag func(*optionDef)) error {
	switch def.action {
	case actionHelp:
		return &exitRequest{out: formatHelp(), code: 0}
	case actionVersion:
		return &exitRequest{out: progName + " " + version + "\n", code: 0}
	case actionStoreTrue:
		if hasValue {
			return &parseError{fmt.Sprintf("argument %s: ignored explicit argument %q",
				strings.Join(def.strings, "/"), value)}
		}
		setFlag(def)
		return nil
	}
	if !hasValue {
		if *i+1 >= len(args) {
			return &parseError{fmt.Sprintf("argument %s: expected one argument", strings.Join(def.strings, "/"))}
		}
		*i++
		value = args[*i]
	}
	setValue(def, value)
	return nil
}

// formatHelp renders the --help output.
func formatHelp() string {
	var sb strings.Builder
	sb.WriteString(usageLine + "\n\n")
	sb.WriteString(cmdlnDesc + "\n\n")

	// Work out the column the help text starts in, as argparse does.
	actionMaxLength := len("paths") + 2
	for _, def := range optionDefs {
		if n := len(invocation(def)) + 2; n > actionMaxLength {
			actionMaxLength = n
		}
	}
	helpPosition := actionMaxLength + 2
	if helpPosition > 24 {
		helpPosition = 24
	}
	width := helpWidth - helpPosition
	if width < 11 {
		width = 11
	}
	actionWidth := helpPosition - 2 - 2

	sb.WriteString("\npositional arguments:\n")
	sb.WriteString(formatAction("paths",
		"optional list of files to convert.If none are given, stdin will be used",
		actionWidth, helpPosition, width))
	sb.WriteString("\n")

	sb.WriteString("\noptions:\n")
	for _, def := range optionDefs {
		sb.WriteString(formatAction(invocation(def), def.help, actionWidth, helpPosition, width))
	}
	sb.WriteString("\n")

	// argparse collapses runs of blank lines and trims the result.
	out := sb.String()
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.Trim(out, "\n") + "\n"
}

func invocation(def optionDef) string {
	if def.metavar == "" {
		return strings.Join(def.strings, ", ")
	}
	parts := make([]string, 0, len(def.strings))
	for _, s := range def.strings {
		parts = append(parts, s+" "+def.metavar)
	}
	return strings.Join(parts, ", ")
}

func formatAction(header, help string, actionWidth, helpPosition, width int) string {
	var sb strings.Builder
	indentFirst := 0
	if len(header) <= actionWidth {
		sb.WriteString(fmt.Sprintf("  %-*s  ", actionWidth, header))
	} else {
		sb.WriteString("  " + header + "\n")
		indentFirst = helpPosition
	}
	lines := wrap(help, width)
	if len(lines) == 0 {
		if !strings.HasSuffix(sb.String(), "\n") {
			sb.WriteString("\n")
		}
		return sb.String()
	}
	sb.WriteString(strings.Repeat(" ", indentFirst) + lines[0] + "\n")
	for _, line := range lines[1:] {
		sb.WriteString(strings.Repeat(" ", helpPosition) + line + "\n")
	}
	return sb.String()
}
