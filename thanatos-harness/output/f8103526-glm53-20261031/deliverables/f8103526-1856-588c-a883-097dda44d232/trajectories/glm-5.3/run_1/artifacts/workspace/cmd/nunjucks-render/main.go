// Command nunjucks-render renders one nunjucks template.
//
//	nunjucks-render [flags] TEMPLATE
//
// The flags mirror the options of the original renderer:
//
//	-p, --path DIR          add a template search directory (repeatable)
//	-c, --context FILE      read the render context from a JSON object
//	-s, --string            TEMPLATE is template source rather than a name
//	    --no-autoescape     turn autoescaping off
//	    --throw-on-undefined, --trim-blocks, --lstrip-blocks
//	    --tags JSON         custom delimiters
//	    --jinja-compat      install the jinja compatibility layer
//	    --dev               do not rewrap errors from nested templates
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mozilla/nunjucks"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// usageError reports a problem with the command line, which exits with status 2.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

// options holds the parsed command line.
type options struct {
	paths            []string
	context          string
	source           bool
	autoescape       bool
	throwOnUndefined bool
	trimBlocks       bool
	lstripBlocks     bool
	tags             *nunjucks.Tags
	jinjaCompat      bool
	dev              bool
	template         string
}

func run(argv []string) int {
	opts, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nunjucks-render: %s\n", err)
		return 2
	}
	out, err := render(opts)
	if err != nil {
		var usage *usageError
		if errors.As(err, &usage) {
			fmt.Fprintf(os.Stderr, "nunjucks-render: %s\n", usage.msg)
			return 2
		}
		fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		return 1
	}
	fmt.Print(out)
	return 0
}

// parseArgs reads the command line, rejecting unknown flags the same way the
// original renderer does.
func parseArgs(argv []string) (*options, error) {
	opts := &options{autoescape: true}
	var positional []string

	value := func(i int, flag string) (string, error) {
		if i+1 >= len(argv) {
			return "", &usageError{msg: "flag " + flag + " needs a value"}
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
			opts.context = v
			i++
		case "-s", "--string":
			opts.source = true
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
			tags, err := parseTags(v)
			if err != nil {
				return nil, err
			}
			opts.tags = tags
			i++
		case "--jinja-compat":
			opts.jinjaCompat = true
		case "--dev":
			opts.dev = true
		default:
			if len(a) > 1 && a[0] == '-' {
				return nil, &usageError{msg: "unknown flag " + a}
			}
			positional = append(positional, a)
		}
	}
	if len(positional) != 1 {
		return nil, &usageError{msg: "expected exactly one TEMPLATE argument"}
	}
	opts.template = positional[0]
	return opts, nil
}

// parseTags reads the custom delimiters of the --tags flag, which must be a
// JSON object; the delimiters themselves may be any JSON value, and the
// original only fails on the non string ones once it renders.
func parseTags(text string) (*nunjucks.Tags, error) {
	val, err := nunjucks.ParseJSON(text)
	if err != nil {
		return nil, &usageError{msg: "--tags is not valid JSON"}
	}
	obj, ok := val.(*nunjucks.Obj)
	if !ok {
		return nil, &usageError{msg: "--tags must be a JSON object"}
	}
	tags := &nunjucks.Tags{}
	for _, name := range obj.Keys() {
		v, _ := obj.Get(name)
		if _, isNull := v.(nunjucks.Null); isNull {
			continue
		}
		if _, isUndef := v.(nunjucks.Undefined); isUndef {
			continue
		}
		if s, ok := v.(nunjucks.Str); ok {
			setTag(tags, name, string(s))
			continue
		}
		// The original falls back to the default only for falsy values, and
		// otherwise fails on the first use of the delimiter.
		setTag(tags, name, nunjucks.NonStringTag())
	}
	return tags, nil
}

// setTag stores one delimiter.
func setTag(tags *nunjucks.Tags, name, value string) {
	switch name {
	case "blockStart":
		tags.BlockStart = value
	case "blockEnd":
		tags.BlockEnd = value
	case "variableStart":
		tags.VariableStart = value
	case "variableEnd":
		tags.VariableEnd = value
	case "commentStart":
		tags.CommentStart = value
	case "commentEnd":
		tags.CommentEnd = value
	}
}

// readContext reads the JSON context, which must hold an object.
func readContext(name string) (*nunjucks.Obj, error) {
	if name == "" {
		return nunjucks.NewObj(), nil
	}
	var data []byte
	var err error
	if name == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(name)
	}
	if err != nil {
		return nil, &usageError{msg: "cannot read context " + name}
	}
	val, err := nunjucks.ParseJSON(string(data))
	if err != nil {
		return nil, &usageError{msg: "context is not valid JSON"}
	}
	obj, ok := val.(*nunjucks.Obj)
	if !ok {
		return nil, &usageError{msg: "context must be a JSON object"}
	}
	return obj, nil
}

// render builds an environment and renders the template, reporting errors
// with the same text and exit status as the original.
func render(opts *options) (string, error) {
	vars, err := readContext(opts.context)
	if err != nil {
		return "", err
	}

	autoescape := opts.autoescape
	envOpts := nunjucks.Options{
		Autoescape:       &autoescape,
		ThrowOnUndefined: opts.throwOnUndefined,
		TrimBlocks:       opts.trimBlocks,
		LstripBlocks:     opts.lstripBlocks,
		Tags:             opts.tags,
		Dev:              opts.dev,
	}
	var paths []string
	if len(opts.paths) > 0 {
		paths = opts.paths
	}
	loader := nunjucks.NewFileSystemLoader(paths)
	env := nunjucks.NewEnvironment([]nunjucks.Loader{loader}, envOpts)

	if opts.jinjaCompat {
		nunjucks.InstallJinjaCompat()
	}

	if opts.source {
		out, rerr := env.RenderString(opts.template, vars)
		if rerr != nil {
			return "", rerr
		}
		return out, nil
	}
	out, rerr := env.Render(opts.template, vars)
	if rerr != nil {
		return "", rerr
	}
	return out, nil
}
