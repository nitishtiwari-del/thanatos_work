// Argument parsing for the markdown2 command, mirroring the original's
// argparse behaviour: long options may be abbreviated to an unambiguous
// prefix, options may appear after positional arguments but only one
// contiguous run of positionals is accepted, and a lone dash is a path.
package main

import "strings"

type cliOptions struct {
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
	help             bool
	version          bool
}

// errUsage reports an argparse-style parse failure.
type errUsage struct{ msg string }

func (e *errUsage) Error() string { return e.msg }

// longOption is one --option, with its value requirement.
type longOption struct {
	name       string
	takesValue bool
}

var longOptions = []longOption{
	{"version", false},
	{"help", false},
	{"verbose", false},
	{"encoding", true},
	{"html4tags", false},
	{"safe", true},
	{"extras", true},
	{"use-file-vars", false},
	{"link-patterns-file", true},
	{"self-test", false},
	{"compare", false},
	{"output", true},
}

// matchLongOption resolves an exact or prefix-abbreviated long option name,
// reporting an ambiguity the way argparse does.
func matchLongOption(arg string) (string, bool, error) {
	name := strings.TrimLeft(arg, "-")
	var matches []longOption
	for _, o := range longOptions {
		if o.name == name {
			return o.name, o.takesValue, nil
		}
		if strings.HasPrefix(o.name, name) {
			matches = append(matches, o)
		}
	}
	if len(matches) == 1 {
		return matches[0].name, matches[0].takesValue, nil
	}
	if len(matches) > 1 {
		var names []string
		for _, m := range matches {
			names = append(names, "--"+m.name)
		}
		return "", false, &errUsage{"ambiguous option: " + arg + " could match " + strings.Join(names, ", ")}
	}
	return "", false, nil
}

// parseArgs mirrors the original's argparse result.
func parseArgs(argv []string) (*cliOptions, error) {
	opts := &cliOptions{encoding: "utf-8"}
	noMoreOptions := false
	sawPaths := false // a positional run has been consumed
	var unknown []string
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		// Any option ends the current positional run; a lone dash is a
		// positional, like argparse treats it.
		if !noMoreOptions && len(opts.paths) > 0 && arg != "-" && strings.HasPrefix(arg, "-") {
			sawPaths = true
		}
		switch {
		case noMoreOptions:
			opts.paths = append(opts.paths, arg)
		case arg == "--":
			noMoreOptions = true
		case arg == "-h" || arg == "--help":
			opts.help = true
		case arg == "-v" || arg == "--verbose":
			opts.verbose = true
		case arg == "--version":
			opts.version = true
		case arg == "-s" || arg == "--safe":
			v, err := takeValue(argv, &i, "-s/--safe")
			if err != nil {
				return nil, err
			}
			opts.safeMode = v
		case arg == "-x" || arg == "--extras":
			v, err := takeValue(argv, &i, "-x/--extras")
			if err != nil {
				return nil, err
			}
			opts.extras = append(opts.extras, v)
		case strings.HasPrefix(arg, "-s") && len(arg) > 2:
			opts.safeMode = arg[2:]
		case strings.HasPrefix(arg, "-x") && len(arg) > 2:
			opts.extras = append(opts.extras, arg[2:])
		case arg == "-":
			// a lone dash names stdin, like the original
			if sawPaths {
				unknown = append(unknown, arg)
			} else {
				opts.paths = append(opts.paths, arg)
			}
		case strings.HasPrefix(arg, "--"):
			known, err := applyLong(opts, argv, &i, arg)
			if err != nil {
				return nil, err
			}
			if !known {
				unknown = append(unknown, arg)
			}
		case strings.HasPrefix(arg, "-"):
			unknown = append(unknown, arg)
		default:
			if sawPaths {
				unknown = append(unknown, arg)
			} else {
				opts.paths = append(opts.paths, arg)
			}
		}
	}
	if len(unknown) > 0 {
		return nil, &errUsage{"unrecognized arguments: " + strings.Join(unknown, " ")}
	}
	return opts, nil
}

// takeValue consumes the next argument as an option's value.
func takeValue(argv []string, i *int, long string) (string, error) {
	if *i+1 >= len(argv) {
		return "", &errUsage{"argument " + long + ": expected one argument"}
	}
	*i++
	return argv[*i], nil
}

// applyLong handles a --name or --name=value argument. The bool result
// reports whether the option was recognised.
func applyLong(opts *cliOptions, argv []string, i *int, arg string) (bool, error) {
	name := arg
	value := ""
	hasValue := false
	if eq := strings.Index(arg, "="); eq >= 0 {
		name = arg[:eq]
		value = arg[eq+1:]
		hasValue = true
	}
	resolved, takesValue, err := matchLongOption(name)
	if err != nil {
		return false, err
	}
	if resolved == "" {
		return false, nil
	}
	if !takesValue && hasValue {
		return false, &errUsage{"argument --" + resolved + ": ignored explicit argument '" + value + "'"}
	}
	switch resolved {
	case "version":
		opts.version = true
	case "help":
		opts.help = true
	case "verbose":
		opts.verbose = true
	case "html4tags":
		opts.html4tags = true
	case "use-file-vars":
		opts.useFileVars = true
	case "self-test":
		opts.selfTest = true
	case "compare":
		opts.compare = true
	}
	if !takesValue {
		return true, nil
	}
	if !hasValue {
		var err error
		value, err = takeValue(argv, i, "--"+resolved)
		if err != nil {
			return false, err
		}
	}
	switch resolved {
	case "encoding":
		opts.encoding = value
	case "safe":
		opts.safeMode = value
	case "extras":
		opts.extras = append(opts.extras, value)
	case "link-patterns-file":
		opts.linkPatternsFile = value
	case "output":
		opts.output = value
	}
	return true, nil
}
