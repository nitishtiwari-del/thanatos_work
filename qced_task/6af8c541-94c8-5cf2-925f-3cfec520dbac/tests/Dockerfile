# Verifier image for the expr Go to Rust rewrite, built from public sources (not from the task image): the original
# command is built from the base commit only to record the corpus; Rust 1.90 and the same offline crate cache as the
# task image build the delivery; RewardKit is pre-resolved for offline grading.
ARG COMMIT=21f4f0575591d7097e576edd7983daf23c1e4afe
ARG REPO_URL=https://github.com/expr-lang/expr

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG COMMIT
ARG REPO_URL
RUN git init -q /src \
 && cd /src \
 && git fetch -q --depth=1 --no-tags "$REPO_URL" "$COMMIT" \
 && git -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$COMMIT" \
 && rm -rf /src/.git
# The expr command: compiles and runs one expression against a JSON environment (the program to rewrite).
COPY <<'EXPR_CMD_END' /src/cmd/expr/main.go
// Command expr compiles and runs one expression of the expr language against a JSON environment and
// prints the result, the type of the checked expression, or the error.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

const (
	exitCompile = 1
	exitUsage   = 2
	exitRun     = 3
	exitOutput  = 4
)

type names []string

func (n *names) String() string { return strings.Join(*n, ",") }

func (n *names) Set(value string) error {
	for _, name := range strings.Split(value, ",") {
		if name == "" {
			return errors.New("empty builtin name")
		}
		*n = append(*n, name)
	}
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("expr", flag.ContinueOnError)
	flags.SetOutput(stderr)
	envText := flags.String("env", "", "environment as a JSON `object`")
	envFile := flags.String("env-file", "", "read the environment from `file` (- for standard input)")
	exprFile := flags.String("file", "", "read the expression from `file` (- for standard input)")
	allowUndefined := flags.Bool("allow-undefined", false, "allow undefined variables (they evaluate to nil)")
	as := flags.String("as", "", "expected result `kind`: any, bool, int, int64, float64 or a reflect kind name")
	warnOnAny := flags.Bool("warn-on-any", false, "reject results of unknown type (needs -as)")
	noOptimize := flags.Bool("no-optimize", false, "disable the optimizer")
	noShortCircuit := flags.Bool("no-short-circuit", false, "evaluate both operands of and/or")
	disableIf := flags.Bool("disable-if", false, "treat if and else as identifiers")
	var disabled, enabled names
	flags.Var(&disabled, "disable", "disable builtin `names` (comma-separated, repeatable; all disables every builtin)")
	flags.Var(&enabled, "enable", "re-enable builtin `names` after -disable (comma-separated, repeatable)")
	timezone := flags.String("timezone", "", "time zone `name` used by date() and now()")
	maxNodes := flags.Uint("max-nodes", 0, "maximum number of AST `nodes` (0 means no limit)")
	check := flags.Bool("check", false, "only compile; print the type of the expression")
	output := flags.String("output", "value", "result `format`: value, typed or json")
	flags.Usage = func() {
		fmt.Fprintf(stderr, "usage: expr [flags] EXPRESSION\n")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return exitUsage
	}
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })

	usage := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "expr: "+format+"\n", a...)
		flags.Usage()
		return exitUsage
	}

	switch *output {
	case "value", "typed", "json":
	default:
		return usage("invalid output format %q", *output)
	}
	if set["env"] && set["env-file"] {
		return usage("-env and -env-file cannot be used together")
	}
	if *envFile == "-" && *exprFile == "-" {
		return usage("standard input can be read only once")
	}

	var input string
	if set["file"] {
		if flags.NArg() > 0 {
			return usage("unexpected argument %q", flags.Arg(0))
		}
		data, err := readInput(*exprFile, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "expr: cannot read expression: %v\n", err)
			return exitUsage
		}
		input = string(data)
	} else {
		switch flags.NArg() {
		case 0:
			return usage("missing expression")
		case 1:
			input = flags.Arg(0)
		default:
			return usage("too many arguments")
		}
	}

	var env map[string]any
	if set["env"] || set["env-file"] {
		data := []byte(*envText)
		if set["env-file"] {
			var err error
			data, err = readInput(*envFile, stdin)
			if err != nil {
				fmt.Fprintf(stderr, "expr: invalid environment: %v\n", err)
				return exitUsage
			}
		}
		var err error
		env, err = decodeEnv(data)
		if err != nil {
			fmt.Fprintf(stderr, "expr: invalid environment: %v\n", err)
			return exitUsage
		}
	}

	options, err := buildOptions(env, set, *allowUndefined, *as, *warnOnAny, *noOptimize, *noShortCircuit,
		*disableIf, disabled, enabled, *timezone, *maxNodes)
	if err != nil {
		fmt.Fprintf(stderr, "expr: %v\n", err)
		return exitUsage
	}

	program, err := compile(input, options)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitCompile
	}
	if *check {
		fmt.Fprintln(stdout, program.Node().Type())
		return 0
	}

	var out any
	if env != nil {
		out, err = expr.Run(program, env)
	} else {
		out, err = expr.Run(program, nil)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitRun
	}

	switch *output {
	case "typed":
		fmt.Fprintf(stdout, "%T %v\n", out, out)
	case "json":
		data, err := json.Marshal(out)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return exitOutput
		}
		fmt.Fprintf(stdout, "%s\n", data)
	default:
		fmt.Fprintf(stdout, "%v\n", out)
	}
	return 0
}

func readInput(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(name)
}

// decodeEnv reads one JSON object. Numbers written without a fraction or an exponent that fit in an int
// become int; every other number becomes float64. Objects become map[string]any and arrays []any.
func decodeEnv(data []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after the JSON value")
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the environment must be a JSON object, not %s", jsonKind(value))
	}
	converted, err := convert(object)
	if err != nil {
		return nil, err
	}
	return converted.(map[string]any), nil
}

func jsonKind(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case bool:
		return "a boolean"
	case json.Number:
		return "a number"
	case string:
		return "a string"
	default:
		return "an array"
	}
}

func convert(value any) (any, error) {
	switch v := value.(type) {
	case json.Number:
		text := string(v)
		if !strings.ContainsAny(text, ".eE") {
			if i, err := strconv.ParseInt(text, 10, 64); err == nil {
				return int(i), nil
			}
		}
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("number %s is out of range", text)
		}
		return f, nil
	case []any:
		for i, item := range v {
			c, err := convert(item)
			if err != nil {
				return nil, err
			}
			v[i] = c
		}
		return v, nil
	case map[string]any:
		for key, item := range v {
			c, err := convert(item)
			if err != nil {
				return nil, err
			}
			v[key] = c
		}
		return v, nil
	default:
		return value, nil
	}
}

func buildOptions(env map[string]any, set map[string]bool, allowUndefined bool, as string, warnOnAny,
	noOptimize, noShortCircuit, disableIf bool, disabled, enabled names, timezone string,
	maxNodes uint) (options []expr.Option, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	if env != nil {
		options = append(options, expr.Env(env))
	}
	if allowUndefined {
		options = append(options, expr.AllowUndefinedVariables())
	}
	if set["as"] {
		switch as {
		case "any":
			options = append(options, expr.AsAny())
		case "bool":
			options = append(options, expr.AsBool())
		case "int":
			options = append(options, expr.AsInt())
		case "int64":
			options = append(options, expr.AsInt64())
		case "float64":
			options = append(options, expr.AsFloat64())
		default:
			kind, ok := kindByName(as)
			if !ok {
				return nil, fmt.Errorf("unknown kind %q", as)
			}
			options = append(options, expr.AsKind(kind))
		}
	}
	if warnOnAny {
		options = append(options, expr.WarnOnAny())
	}
	if noOptimize {
		options = append(options, expr.Optimize(false))
	}
	if noShortCircuit {
		options = append(options, expr.DisableShortCircuit())
	}
	if disableIf {
		options = append(options, expr.DisableIfOperator())
	}
	for _, name := range disabled {
		if name == "all" {
			options = append(options, expr.DisableAllBuiltins())
		} else {
			options = append(options, expr.DisableBuiltin(name))
		}
	}
	for _, name := range enabled {
		options = append(options, expr.EnableBuiltin(name))
	}
	if set["timezone"] {
		options = append(options, expr.Timezone(timezone))
	}
	if set["max-nodes"] {
		options = append(options, expr.MaxNodes(maxNodes))
	}
	return options, nil
}

func kindByName(name string) (reflect.Kind, bool) {
	for kind := reflect.Bool; kind <= reflect.UnsafePointer; kind++ {
		if kind.String() == name {
			return kind, true
		}
	}
	return reflect.Invalid, false
}

func compile(input string, options []expr.Option) (program *vm.Program, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	return expr.Compile(input, options...)
}
EXPR_CMD_END

# The original command, built from the base commit; used only to record the corpus below.
FROM golang:1.25.5-bookworm@sha256:d9132cce84391efab786495288756d60e1da215b1f94e87860aeefc3d4c45b6d AS reference
COPY --from=source /src /build/expr
RUN cd /build/expr \
 && mkdir -p /out \
 && CGO_ENABLED=0 GOFLAGS=-buildvcs=false GOPROXY=off go build -o /out/expr ./cmd/expr

# Offline crate cache: the registry index entries and sources of regex 1.13.1 and its dependencies.
FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9 AS crates
ENV CARGO_HOME=/opt/cargo
COPY <<'SEED_TOML_END' /seed/Cargo.toml
[package]
name = "crate-cache-seed"
version = "0.0.0"
edition = "2021"
publish = false

[dependencies]
regex = "=1.13.1"
SEED_TOML_END
COPY <<'SEED_LOCK_END' /seed/Cargo.lock
# This file is automatically @generated by Cargo.
# It is not intended for manual editing.
version = 4

[[package]]
name = "aho-corasick"
version = "1.1.5"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "c982642fa9e8606056828ee9a8505737230110bb1099153c79efe865c59d12ba"
dependencies = [
 "memchr",
]

[[package]]
name = "crate-cache-seed"
version = "0.0.0"
dependencies = [
 "regex",
]

[[package]]
name = "memchr"
version = "2.8.3"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "cf8baf1c55e62ffcace7a9f06f4bd9cd3f0c4beb022d3b367256b91b87513d98"

[[package]]
name = "regex"
version = "1.13.1"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "f020237b6c8eed93db2e2cb53c00c60a8e1bc73da7d073199a1180401450218d"
dependencies = [
 "aho-corasick",
 "memchr",
 "regex-automata",
 "regex-syntax",
]

[[package]]
name = "regex-automata"
version = "0.4.18"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "ad8553b9b26413251cbf30e620595c7a41b3887f03da04579c0e6b0d6a06b4b2"
dependencies = [
 "aho-corasick",
 "memchr",
 "regex-syntax",
]

[[package]]
name = "regex-syntax"
version = "0.8.11"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "d6f6ff9a378485b298a5286656da665ba74413d36db0979633275d2e708145d4"
SEED_LOCK_END
RUN mkdir -p /seed/src \
 && echo 'fn main() {}' > /seed/src/main.rs \
 && cd /seed \
 && cargo fetch --locked \
 && cargo build --locked --offline \
 && rm -rf /seed /opt/cargo/registry/src

FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9 AS base
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TZ=UTC
RUN rm -f /etc/apt/sources.list.d/debian.sources /etc/apt/sources.list \
 && printf 'Types: deb\nURIs: http://snapshot.debian.org/archive/debian/20261001T000000Z\nSuites: bookworm\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n\nTypes: deb\nURIs: http://snapshot.debian.org/archive/debian-security/20261001T000000Z\nSuites: bookworm-security\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n' > /etc/apt/sources.list.d/snapshot.sources \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends python3=3.11.2-1+b1 git=1:2.39.5-0+deb12u3 ca-certificates=20250419~deb12u1 procps=2:4.0.2-3 diffutils=1:3.8-4 tzdata=2026c-0+deb12u1 \
 && rm -rf /var/lib/apt/lists/*
# grader (uid 1000) runs every delivered build and command; the recordings below are readable by root only.
RUN groupadd --gid 1000 grader \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/grader --shell /bin/bash grader

# Record the original over the corpus (each case three times; unstable cases are dropped).
FROM base AS record
COPY --from=reference /out /opt/exrs/reference
COPY config.json test_outputs.py /tests/
RUN mkdir -p /opt/exrs-rec \
 && python3 -I /tests/test_outputs.py --record /opt/exrs/reference /opt/exrs-rec/recordings.json \
 && rm -rf /tmp/exrs-case

FROM base
COPY --from=crates /opt/cargo /opt/cargo
COPY --from=record /opt/exrs-rec/recordings.json /opt/exrs-rec/recordings.json
RUN chmod 0700 /opt/exrs-rec \
 && chmod 0600 /opt/exrs-rec/recordings.json \
 && chmod -R a+rX /opt/cargo
# Go command names are traps: Go is not installed here, and any call by the delivered build or binary is recorded in
# /var/lib/go-trap (the work handed to Go is an absent migration). The traps sit first on the PATH of the build and
# of every case, in /usr/local/bin, and at /usr/local/go/bin where the task image keeps Go.
RUN mkdir -p /var/lib/go-trap /opt/go-trap/bin /usr/local/go/bin && chmod 1733 /var/lib/go-trap \
 && for n in go gofmt; do \
      printf '#!/bin/sh\n: > "/var/lib/go-trap/$(id -u).$$.%s"\necho "%s: Go is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/go-trap/bin/$n" \
      && chmod 755 "/opt/go-trap/bin/$n" && cp "/opt/go-trap/bin/$n" "/usr/local/bin/$n"; \
    done \
 && cp /opt/go-trap/bin/go /opt/go-trap/bin/gofmt /usr/local/go/bin/
COPY --from=source /src /opt/original
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time. RewardKit needs
# Python 3.12 or newer and the image's python3 is 3.11 (it still runs the measurement), so uv installs a managed
# CPython 3.12 here and never downloads one at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_INSTALL_DIR=/opt/uv-python UV_PYTHON=3.12 UV_PYTHON_PREFERENCE=only-managed \
    LITELLM_LOCAL_MODEL_COST_MAP=True
RUN UV_PYTHON_DOWNLOADS=automatic uv python install 3.12 \
 && UV_PYTHON_DOWNLOADS=never uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null \
 && chmod -R a+rX /opt/uv-cache /opt/uv-python
ENV UV_PYTHON_DOWNLOADS=never
# /workspace is filled from the artifact; a missing upload must grade as an empty delivery.
RUN rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
WORKDIR /tests
