// Command nunjucks-render renders one template.
//
// Usage:
//
//	nunjucks-render [flags] TEMPLATE
//	  -p, --path DIR          add a template search directory (repeatable;
//	                          default: the current directory)
//	  -c, --context FILE      read the render context from a JSON file holding
//	                          an object ("-" reads standard input)
//	  -s, --string            TEMPLATE is template source instead of a
//	                          template name
//	      --no-autoescape     turn autoescaping off (it is on by default)
//	      --throw-on-undefined, --trim-blocks, --lstrip-blocks
//	      --tags JSON         custom delimiters: a JSON object with
//	                          blockStart, blockEnd, variableStart,
//	                          variableEnd, commentStart and/or commentEnd
//	      --jinja-compat      install the Jinja compatibility layer
//	      --dev               errors are not rewrapped on their way out of
//	                          nested templates
//
// The rendered text goes to standard output. A render or template error is
// written to standard error and the command exits with status 1; a usage
// error exits with status 2.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mozilla/nunjucks"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Stdin))
}

// options holds the command line of one run.
type options struct {
	paths            []string
	context          string
	hasContext       bool
	str              bool
	autoescape       bool
	throwOnUndefined bool
	trimBlocks       bool
	lstripBlocks     bool
	tags             string
	hasTags          bool
	jinjaCompat      bool
	dev              bool
	template         string
}

// usageError reports a command line that cannot be used.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func run(argv []string, stdout, stderr io.Writer, stdin io.Reader) int {
	opts, err := parseArgs(argv)
	var ctx *nunjucks.Context
	var tags nunjucks.Tags
	if err == nil {
		ctx, err = readContext(opts, stdin)
	}
	if err == nil {
		tags, err = readTags(opts)
	}
	if err != nil {
		var usage *usageError
		if errors.As(err, &usage) {
			fmt.Fprintf(stderr, "nunjucks-render: %s\n", usage.msg)
			return 2
		}
		fmt.Fprintf(stderr, "nunjucks-render: %s\n", err)
		return 2
	}

	env := nunjucks.New(nunjucks.Options{
		Autoescape:       opts.autoescape,
		ThrowOnUndefined: opts.throwOnUndefined,
		TrimBlocks:       opts.trimBlocks,
		LstripBlocks:     opts.lstripBlocks,
		JinjaCompat:      opts.jinjaCompat,
		Dev:              opts.dev,
		Tags:             tags,
	}, nunjucks.NewFileSystemLoader(opts.paths...))

	var out string
	var renderErr error
	if opts.str {
		out, renderErr = env.RenderString(opts.template, ctx)
	} else {
		out, renderErr = env.Render(opts.template, ctx)
	}
	if renderErr != nil {
		fmt.Fprintf(stderr, "%s\n", renderErr)
		return 1
	}

	if _, writeErr := io.WriteString(stdout, out); writeErr != nil {
		fmt.Fprintf(stderr, "nunjucks-render: %s\n", writeErr)
		return 1
	}
	return 0
}

func parseArgs(argv []string) (*options, error) {
	opts := &options{autoescape: true}
	var positional []string

	value := func(i int, flag string) (string, error) {
		if i+1 >= len(argv) {
			return "", &usageError{fmt.Sprintf("flag %s needs a value", flag)}
		}
		return argv[i+1], nil
	}

	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			positional = append(positional, argv[i+1:]...)
			break
		}
		switch a {
		case "-p", "--path":
			v, err := value(i, a)
			if err != nil {
				return nil, err
			}
			opts.paths = append(opts.paths, v)
			i++
		case "-c", "--context":
			v, err := value(i, a)
			if err != nil {
				return nil, err
			}
			opts.context, opts.hasContext = v, true
			i++
		case "-s", "--string":
			opts.str = true
		case "--no-autoescape":
			opts.autoescape = false
		case "--throw-on-undefined":
			opts.throwOnUndefined = true
		case "--trim-blocks":
			opts.trimBlocks = true
		case "--lstrip-blocks":
			opts.lstripBlocks = true
		case "--tags":
			v, err := value(i, a)
			if err != nil {
				return nil, err
			}
			opts.tags, opts.hasTags = v, true
			i++
		case "--jinja-compat":
			opts.jinjaCompat = true
		case "--dev":
			opts.dev = true
		default:
			if len(a) > 1 && a[0] == '-' {
				return nil, &usageError{fmt.Sprintf("unknown flag %s", a)}
			}
			positional = append(positional, a)
		}
	}

	if len(positional) != 1 {
		return nil, &usageError{"expected exactly one TEMPLATE argument"}
	}
	opts.template = positional[0]
	return opts, nil
}

// readContext reads the render context, which is a JSON object.
func readContext(opts *options, stdin io.Reader) (*nunjucks.Context, error) {
	if !opts.hasContext {
		return nunjucks.NewContext(), nil
	}

	var data []byte
	var err error
	if opts.context == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(opts.context)
	}
	if err != nil {
		return nil, &usageError{fmt.Sprintf("cannot read context %s", opts.context)}
	}

	ctx, err := nunjucks.ContextFromJSON(data)
	if err != nil {
		if errors.Is(err, nunjucks.ErrContextNotObject) {
			return nil, &usageError{"context must be a JSON object"}
		}
		return nil, &usageError{"context is not valid JSON"}
	}
	return ctx, nil
}

// readTags reads the custom delimiters, which are a JSON object.
func readTags(opts *options) (nunjucks.Tags, error) {
	if !opts.hasTags {
		return nunjucks.Tags{}, nil
	}

	fields, err := nunjucks.ContextFromJSON([]byte(opts.tags))
	if err != nil {
		if errors.Is(err, nunjucks.ErrContextNotObject) {
			return nunjucks.Tags{}, &usageError{"--tags must be a JSON object"}
		}
		return nunjucks.Tags{}, &usageError{"--tags is not valid JSON"}
	}

	tags := nunjucks.Tags{}
	for name, target := range map[string]*string{
		"blockStart":    &tags.BlockStart,
		"blockEnd":      &tags.BlockEnd,
		"variableStart": &tags.VariableStart,
		"variableEnd":   &tags.VariableEnd,
		"commentStart":  &tags.CommentStart,
		"commentEnd":    &tags.CommentEnd,
	} {
		if s, ok := fields.GetString(name); ok {
			*target = s
		}
	}
	return tags, nil
}
