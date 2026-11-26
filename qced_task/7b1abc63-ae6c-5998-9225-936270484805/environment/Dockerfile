ARG BASE_SHA=b9667fcc188a3cf504dc27be17a7ebabb5c6b1ca
ARG BASE_TREE=aba565d0f55f0668599d1b09a1ecc2f4f58987f8
ARG REPO_URL=https://github.com/ryanmab/ignored

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
RUN git init -q /workspace \
 && cd /workspace \
 && git fetch -q --depth=1 --no-tags "$REPO_URL" "$BASE_SHA" \
 && git -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && rm -f .git/FETCH_HEAD \
 && git -c gc.auto=0 reflog expire --expire=now --all \
 && test -z "$(git status --porcelain)"

FROM golang:1.25.5-bookworm@sha256:d9132cce84391efab786495288756d60e1da215b1f94e87860aeefc3d4c45b6d AS gotool
COPY <<'REPLAY_END' /build/forge-replay/main.go
// Command forge-replay runs the public verdict cases through the original command (the Rust crate with
// verdict.rs, -ref) and through COMMAND, and reports every case whose standard output or exit status differs.
//
//    forge-replay [-cases FILE] [-ref ORIGINAL] [-only ID] [-verbose] -- COMMAND [ARGS...]
//
// Each case is written below /tmp/forge-replay/<id>/; COMMAND runs there with ROOT=<case>/repo
// appended as its last argument, HOME=<case>/home, XDG_CONFIG_HOME=<case>/xdg only when the case
// sets xdg, the working directory <case>, and the case queries on standard input, one per line.
// Example: forge-replay -- go run /workspace/cmd/ignored-verdict --
package main

import (
    "bytes"
    "encoding/json"
    "flag"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "sort"
    "strings"
)

type verdictCase struct {
    ID       string            `json:"id"`
    Family   string            `json:"family"`
    XDG      bool              `json:"xdg"`
    Dirs     []string          `json:"dirs"`
    Files    map[string]string `json:"files"`
    Queries  []string          `json:"queries"`
}

// run executes argv in the case directory and returns its standard output and exit status.
func run(argv []string, c verdictCase, top string) (string, int) {
    cmd := exec.Command(argv[0], append(argv[1:], filepath.Join(top, "repo"))...)
    cmd.Dir = top
    cmd.Env = environ(c, top)
    cmd.Stdin = strings.NewReader(strings.Join(c.Queries, "\n") + "\n")
    var out bytes.Buffer
    cmd.Stdout = &out
    cmd.Stderr = os.Stderr
    if err := cmd.Run(); err != nil {
        if ee, ok := err.(*exec.ExitError); ok {
            return out.String(), ee.ExitCode()
        }
        fmt.Fprintln(os.Stderr, err)
        os.Exit(2)
    }
    return out.String(), 0
}

func materialize(c verdictCase, parent string) (string, error) {
    top := filepath.Join(parent, c.ID)
    if err := os.RemoveAll(top); err != nil {
        return "", err
    }
    for _, d := range c.Dirs {
        if err := os.MkdirAll(filepath.Join(top, d), 0o755); err != nil {
            return "", err
        }
    }
    names := make([]string, 0, len(c.Files))
    for name := range c.Files {
        names = append(names, name)
    }
    sort.Strings(names)
    for _, name := range names {
        path := filepath.Join(top, name)
        if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
            return "", err
        }
        if err := os.WriteFile(path, []byte(c.Files[name]), 0o644); err != nil {
            return "", err
        }
    }
    return top, nil
}

func environ(c verdictCase, top string) []string {
    var env []string
    for _, kv := range os.Environ() {
        if strings.HasPrefix(kv, "HOME=") || strings.HasPrefix(kv, "XDG_CONFIG_HOME=") {
            continue
        }
        env = append(env, kv)
    }
    env = append(env, "HOME="+filepath.Join(top, "home"))
    if c.XDG {
        env = append(env, "XDG_CONFIG_HOME="+filepath.Join(top, "xdg"))
    }
    return env
}

func main() {
    file := flag.String("cases", "/opt/forge/fixtures/visible-cases.json", "case file")
    ref := flag.String("ref", "/opt/forge/bin/ignored-verdict-ref", "the original command")
    only := flag.String("only", "", "replay only the case with this id")
    verbose := flag.Bool("verbose", false, "print every differing line")
    flag.Parse()
    command := flag.Args()
    if len(command) == 0 {
        fmt.Fprintln(os.Stderr, "usage: forge-replay [-cases FILE] [-ref ORIGINAL] [-only ID] [-verbose] -- COMMAND [ARGS...]")
        os.Exit(2)
    }
    if strings.Contains(command[0], "/") {
        // a relative command path names a file below the current directory, not below the case
        abs, err := filepath.Abs(command[0])
        if err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(2)
        }
        command[0] = abs
    }
    raw, err := os.ReadFile(*file)
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(2)
    }
    var doc struct {
        Cases []verdictCase `json:"cases"`
    }
    if err := json.Unmarshal(raw, &doc); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(2)
    }
    failed, ran := 0, 0
    for _, c := range doc.Cases {
        if *only != "" && c.ID != *only {
            continue
        }
        ran++
        top, err := materialize(c, "/tmp/forge-replay")
        if err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(2)
        }
        wantOut, wantExit := run([]string{*ref}, c, top)
        top, err = materialize(c, "/tmp/forge-replay")
        if err != nil {
            fmt.Fprintln(os.Stderr, err)
            os.Exit(2)
        }
        gotOut, exit := run(command, c, top)
        if gotOut == wantOut && exit == wantExit {
            fmt.Printf("PASS %s (%s)\n", c.ID, c.Family)
            continue
        }
        failed++
        fmt.Printf("FAIL %s (%s): exit %d, original %d\n", c.ID, c.Family, exit, wantExit)
        got, want := strings.Split(gotOut, "\n"), strings.Split(wantOut, "\n")
        for i := 0; i < len(got) || i < len(want); i++ {
            g, w := "", ""
            if i < len(got) {
                g = got[i]
            }
            if i < len(want) {
                w = want[i]
            }
            if g != w {
                fmt.Printf("  line %d: got %q, original %q\n", i+1, g, w)
                if !*verbose {
                    break
                }
            }
        }
    }
    fmt.Printf("%d of %d cases match\n", ran-failed, ran)
    if failed > 0 {
        os.Exit(1)
    }
}
REPLAY_END
RUN cd /build/forge-replay && CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -o /out/forge-replay main.go

FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9 AS reference
ARG TARGETARCH
ENV CARGO_HOME=/opt/cargo-home CARGO_NET_RETRY=10
COPY --from=fetch /workspace /build/ignored
RUN rm -rf /build/ignored/.git && mkdir -p /build/ignored/examples
COPY <<'VERDICT_RS_END' /build/ignored/examples/verdict.rs
//! Task-defined reference CLI over the crate's public API (authored for this task; the crate ships
//! no binary target at its base commit).
//!
//! ```text
//! verdict ROOT < PATHS           one verdict line per path
//! verdict --trace ROOT < PATHS   the same, each verdict preceded by the crate's log records for it
//! verdict --check FILE...        one diagnostic line per pattern file
//! ```
//!
//! Verdict mode reads newline-separated paths relative to ROOT from standard input and, in input
//! order, asks ONE `Evaluator` (created once for the whole run) whether `ROOT/<line>` is ignored.
//! It prints `ignored <line>` or `kept <line>` per non-empty input line; empty lines are skipped.
//! Exit status: 0 when at least one path was ignored, 1 when none was, 2 on a usage error or when
//! standard input is not valid UTF-8.
//!
//! With `--trace`, every log record the crate emits while answering one path is printed before
//! that path's verdict line as `<LEVEL> <message>`, in emission order.
//!
//! Check mode reads each FILE the way the crate reads an ignore file (one pattern per line) and
//! prints `ok FILE N` (N = number of non-empty globs) or `invalid FILE:L: <error>` for the first
//! line L (1-based) whose pattern the crate rejects, or `invalid FILE:0: <error>` when the file
//! cannot be read. Exit status: 0 when every file is ok, 1 when any is invalid, 2 without FILE.
//!
//! In printed messages a backslash is written as `\\`, a newline as `\n` and a carriage return as
//! `\r`, so every record and diagnostic stays on one line.

use std::io::{self, BufRead, Write};
use std::path::{Path, PathBuf};
use std::process::ExitCode;
use std::sync::Mutex;

use ignored::evaluator::{Error, Evaluator, Glob};

struct Collector(Mutex<Vec<String>>);

impl log::Log for Collector {
    fn enabled(&self, metadata: &log::Metadata<'_>) -> bool {
        metadata.target().starts_with("ignored")
    }

    fn log(&self, record: &log::Record<'_>) {
        if !self.enabled(record.metadata()) {
            return;
        }
        let line = format!("{} {}", record.level(), escape(&record.args().to_string()));
        self.0.lock().expect("trace buffer").push(line);
    }

    fn flush(&self) {}
}

static COLLECTOR: Collector = Collector(Mutex::new(Vec::new()));

fn escape(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            _ => out.push(c),
        }
    }
    out
}

fn usage() -> ExitCode {
    eprintln!("usage: verdict [--trace] ROOT < PATHS | verdict --check FILE...");
    ExitCode::from(2)
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match args.first().map(String::as_str) {
        Some("--check") => check(&args[1..]),
        Some("--trace") if args.len() == 2 => verdicts(&args[1], true),
        Some("--trace") => usage(),
        Some(root) if args.len() == 1 => verdicts(root, false),
        _ => usage(),
    }
}

fn verdicts(root: &str, trace: bool) -> ExitCode {
    if !Path::new(root).is_dir() {
        return usage();
    }
    if trace {
        if log::set_logger(&COLLECTOR).is_err() {
            return ExitCode::from(2);
        }
        log::set_max_level(log::LevelFilter::Trace);
    }
    let root = root.trim_end_matches('/');
    let evaluator = Evaluator::default();
    let stdin = io::stdin();
    let mut out = io::BufWriter::new(io::stdout().lock());
    let mut any_ignored = false;
    for line in stdin.lock().lines() {
        let Ok(line) = line else {
            eprintln!("verdict: standard input is not valid UTF-8");
            return ExitCode::from(2);
        };
        if line.is_empty() {
            continue;
        }
        let ignored = evaluator.is_ignored(format!("{root}/{line}"));
        any_ignored |= ignored;
        if trace {
            let records = std::mem::take(&mut *COLLECTOR.0.lock().expect("trace buffer"));
            for record in records {
                if writeln!(out, "{record}").is_err() {
                    return ExitCode::from(2);
                }
            }
        }
        let word = if ignored { "ignored" } else { "kept" };
        if writeln!(out, "{word} {line}").is_err() {
            return ExitCode::from(2);
        }
    }
    if out.flush().is_err() {
        return ExitCode::from(2);
    }
    if any_ignored { ExitCode::SUCCESS } else { ExitCode::from(1) }
}

/// Split file content into lines the way `BufRead::lines` does: on `\n`, dropping one `\r` before
/// it, with no final empty line; a line that is not valid UTF-8 reads as empty, as in the crate.
fn pattern_lines(bytes: &[u8]) -> Vec<&str> {
    let mut lines = Vec::new();
    let mut rest = bytes;
    while !rest.is_empty() {
        let line = match rest.iter().position(|b| *b == b'\n') {
            Some(end) => {
                let line = &rest[..end];
                rest = &rest[end + 1..];
                line.strip_suffix(b"\r").unwrap_or(line)
            }
            None => std::mem::take(&mut rest),
        };
        lines.push(std::str::from_utf8(line).unwrap_or_default());
    }
    lines
}

fn check(files: &[String]) -> ExitCode {
    if files.is_empty() {
        return usage();
    }
    let mut out = io::BufWriter::new(io::stdout().lock());
    let mut any_invalid = false;
    for file in files {
        let line = match std::fs::read(file) {
            Err(source) => {
                let err = Error::FileError { file: PathBuf::from(file), source };
                any_invalid = true;
                format!("invalid {file}:0: {}", escape(&err.to_string()))
            }
            Ok(bytes) => {
                let mut globs = 0usize;
                let mut failure = None;
                for (index, pattern) in pattern_lines(&bytes).into_iter().enumerate() {
                    match Glob::try_from(pattern) {
                        Ok(glob) if glob.is_empty() => {}
                        Ok(_) => globs += 1,
                        Err(err) => {
                            failure = Some((index + 1, err));
                            break;
                        }
                    }
                }
                match failure {
                    None => format!("ok {file} {globs}"),
                    Some((number, err)) => {
                        any_invalid = true;
                        format!("invalid {file}:{number}: {}", escape(&err.to_string()))
                    }
                }
            }
        };
        if writeln!(out, "{line}").is_err() {
            return ExitCode::from(2);
        }
    }
    if out.flush().is_err() {
        return ExitCode::from(2);
    }
    if any_invalid { ExitCode::from(1) } else { ExitCode::SUCCESS }
}
VERDICT_RS_END
RUN if [ "$TARGETARCH" = amd64 ]; then export QEMU_GUEST_BASE=0x800000000000; fi \
 && cd /build/ignored \
 && cargo fetch --locked \
 && cargo build --locked --offline --release --example verdict \
 && cargo test --locked --offline --no-run \
 && install -D -m 0755 target/release/examples/verdict /out/ignored-verdict-ref \
 && rm -rf target \
 && rustup component add rust-src \
 && install -D -m 0644 examples/verdict.rs /out/verdict.rs \
 && mkdir -p /out/sources/crates \
 && cp -a /opt/cargo-home/registry/src/*/. /out/sources/crates/ \
 && cp -a "$(rustc --print sysroot)/lib/rustlib/src/rust/library" /out/sources/rust-library \
 && find /out/sources \( -name AGENTS.md -o -name CLAUDE.md -o -name .cursor \
      -o -path '*/.github/copilot-instructions.md' \) -prune -exec rm -rf {} + \
 && chmod -R a+rX,go-w /out/sources

FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
RUN rm -f /etc/apt/sources.list.d/debian.sources /etc/apt/sources.list \
 && printf 'Types: deb\nURIs: http://snapshot.debian.org/archive/debian/20261001T000000Z\nSuites: bookworm\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n\nTypes: deb\nURIs: http://snapshot.debian.org/archive/debian-security/20261001T000000Z\nSuites: bookworm-security\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n' > /etc/apt/sources.list.d/snapshot.sources \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 python3=3.11.2-1+b1 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 procps=2:4.0.2-3 tmux=3.3a-3 \
 && rm -rf /var/lib/apt/lists/*
# The Rust toolchain of the base image stays: the crate builds and its tests run offline from the cached closure.
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && install -d -o 1000 -g 1000 /home/agent/go /home/agent/.cache /logs/artifacts \
 && mkdir -p /opt/forge/bin /opt/forge/reference /opt/forge/fixtures
COPY --from=gotool /usr/local/go /usr/local/go
COPY --from=gotool /out/forge-replay /opt/forge/bin/forge-replay
COPY --from=reference /out/sources /opt/forge/sources
COPY --from=reference /out/verdict.rs /opt/forge/reference/verdict.rs
COPY --from=reference /out/ignored-verdict-ref /opt/forge/bin/ignored-verdict-ref
COPY --from=reference /opt/cargo-home /opt/cargo-home
# Agent harnesses may export CARGO_HOME=$HOME/.cargo for the uid-1000 user: that path is the same offline cache.
RUN chmod -R a+rwX /opt/cargo-home && chmod 0755 /opt/forge/bin/ignored-verdict-ref \
 && ln -s /opt/cargo-home /home/agent/.cargo && chown -h 1000:1000 /home/agent/.cargo
COPY <<'CASES_END' /opt/forge/fixtures/visible-cases.json
{
 "schema": "forge.slot18.visible-cases/v2",
 "about": "Public verdict case inputs for the task-defined verdict example over the Rust crate ignored 0.0.6 at b9667fcc188a3cf504dc27be17a7ebabb5c6b1ca. Each case runs with ROOT=<case>/repo, HOME=<case>/home, XDG_CONFIG_HOME=<case>/xdg only when xdg is true, the working directory <case>, and the queries on standard input. No answers are recorded: forge-replay obtains them by running the original command /opt/forge/bin/ignored-verdict-ref.",
 "cases": [
  {
   "id": "v000",
   "family": "anchoring",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/dist",
    "repo/dist/inner",
    "repo/docs",
    "repo/logs"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "logs/**\n\n**/dist/\nlogs/**file12\n**/docs/\nlogs/**/x.tmp\n/*.json\n",
    "repo/b.log": "",
    "repo/barfoo": "",
    "repo/dist/b.log": "",
    "repo/dist/inner/README": "",
    "repo/dist/inner/file12.txt": "",
    "repo/dist/main.c": "",
    "repo/dist/x.tmp": "",
    "repo/docs/space name.txt": "",
    "repo/docs/x.tmp": "",
    "repo/filea.txt": "",
    "repo/logs/file1.txt": "",
    "repo/logs/fileé.txt": "",
    "repo/logs/important.log": "",
    "repo/logs/keep.txt": ""
   },
   "queries": [
    "logs/file1.txt",
    "logs/fileé.txt",
    "dist/main.c",
    "dist/b.log",
    "docs/x.tmp",
    "dist/inner",
    "logs/keep.txt",
    "dist/inner/README",
    "dist/x.tmp",
    "filea.txt",
    "logs",
    "b.log",
    "docs",
    "docs/space name.txt",
    "logs/important.log",
    "dist/inner/file12.txt",
    "dist",
    "docs/",
    "barfoo"
   ]
  },
  {
   "id": "v001",
   "family": "dironly",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/cache/inner",
    "repo/cache/old",
    "repo/data",
    "repo/lib",
    "repo/lib/keep",
    "repo/lib/same",
    "repo/vendor",
    "repo/vendor/inner"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "gen/\ncache/inner/\nbuild/\n",
    "repo/barfoo": "",
    "repo/cache/filea.txt": "",
    "repo/cache/inner/data.json": "",
    "repo/cache/old/#hash.txt": "",
    "repo/cache/old/a.txt": "",
    "repo/cache/old/barfoo": "",
    "repo/data/.hidden": "",
    "repo/data/README": "",
    "repo/data/foo": "",
    "repo/file12.txt": "",
    "repo/lib/fileb.txt": "",
    "repo/lib/keep/debug.log": "",
    "repo/lib/same/inside.txt": "",
    "repo/same": "",
    "repo/vendor/#hash.txt": "",
    "repo/vendor/inner/data.json": "",
    "repo/vendor/inner/trail ": "",
    "repo/vendor/main.c": ""
   },
   "queries": [
    "same",
    "data/.hidden",
    "data/README",
    "vendor/main.c",
    "cache/inner/",
    "cache/old/barfoo",
    "cache/old/#hash.txt",
    "lib/keep",
    "lib/",
    "lib/same/",
    "cache/inner/data.json",
    "cache/inner",
    "cache/filea.txt",
    "lib/keep/debug.log",
    "vendor/#hash.txt",
    "vendor/",
    "vendor/inner/trail ",
    "vendor/inner/data.json",
    "lib/fileb.txt",
    "lib/same",
    "cache",
    "lib",
    "file12.txt",
    "cache/old",
    "data",
    "data/foo",
    "barfoo",
    "vendor/inner",
    "lib/same/inside.txt",
    "cache/old/a.txt",
    "vendor"
   ]
  },
  {
   "id": "v002",
   "family": "classes",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/dist",
    "repo/dist/gen",
    "repo/dist/keep",
    "repo/lib",
    "repo/lib/same",
    "repo/out",
    "repo/out/cfg"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "fil\\e1.txt\nfile[0-9].txt\ntrail\\ \n\nfil\\e1.txt\n",
    "repo/dist/!bang.txt": "",
    "repo/dist/gen/README": "",
    "repo/dist/gen/data.json": "",
    "repo/dist/gen/x.tmp": "",
    "repo/dist/keep/.hidden": "",
    "repo/dist/keep/file12.txt": "",
    "repo/dist/trail ": "",
    "repo/file2.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/out/#hash.txt": "",
    "repo/out/cfg/!bang.txt": "",
    "repo/out/cfg/barfoo": "",
    "repo/out/cfg/file1.txt": "",
    "repo/out/space name.txt": "",
    "repo/same": "",
    "repo/y.tmp": ""
   },
   "queries": [
    "dist/keep/file12.txt",
    "dist/gen/README",
    "dist",
    "dist/keep",
    "dist/gen/",
    "out/cfg/barfoo",
    "out/cfg/!bang.txt",
    "lib/same",
    "y.tmp",
    "same",
    "file2.txt",
    "out/#hash.txt",
    "out/cfg",
    "dist/",
    "dist/trail ",
    "dist/keep/.hidden",
    "dist/gen/x.tmp",
    "lib/same/inside.txt",
    "dist/gen/data.json",
    "dist/keep/",
    "dist/gen",
    "lib/same/",
    "out/space name.txt",
    "out",
    "out/cfg/file1.txt",
    "lib",
    "dist/!bang.txt"
   ]
  },
  {
   "id": "v003",
   "family": "wildcard",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/docs",
    "repo/pkg",
    "repo/pkg/gen"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "**.log\na**b\ndocs/*\ndocs**\n",
    "repo/README": "",
    "repo/docs/!bang.txt": "",
    "repo/docs/.hidden": "",
    "repo/docs/foobar": "",
    "repo/docs/trail ": "",
    "repo/important.log": "",
    "repo/pkg/gen/#hash.txt": "",
    "repo/pkg/gen/debug.log": "",
    "repo/pkg/gen/z.bak": "",
    "repo/pkg/notes.md": "",
    "repo/y.tmp": ""
   },
   "queries": [
    "important.log",
    "docs/!bang.txt",
    "docs/.hidden",
    "pkg",
    "y.tmp",
    "pkg/gen/debug.log",
    "pkg/notes.md",
    "pkg/gen",
    "pkg/gen/#hash.txt",
    "README",
    "docs",
    "docs/trail ",
    "docs/foobar",
    "pkg/gen/z.bak"
   ]
  },
  {
   "id": "v004",
   "family": "negation",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/deep",
    "repo/build/old",
    "repo/docs",
    "repo/docs/cfg",
    "repo/docs/old",
    "repo/pkg",
    "repo/pkg/old"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "[ab]*\n![ab]*\npkg**\n!pkg**\n*/file1.txt\n# comment build\nbuild/\n/*.tmp\n!docs/cfg/z.bak\nfoo*\n\n",
    "repo/docs/cfg/notes.md": "",
    "repo/docs/cfg/z.bak": "",
    "repo/docs/fo": "",
    "repo/docs/foobar": "",
    "repo/docs/old/file1.txt": "",
    "repo/docs/old/logs": "",
    "repo/fileé.txt": "",
    "repo/notes.md": "",
    "repo/pkg/a.txt": "",
    "repo/pkg/old/b.log": "",
    "repo/pkg/y.tmp": ""
   },
   "queries": [
    "fileé.txt",
    "build/old",
    "pkg/y.tmp",
    "docs/old/logs",
    "docs/old",
    "docs/foobar",
    "docs",
    "notes.md",
    "pkg",
    "pkg/old",
    "build/",
    "pkg/a.txt",
    "docs/cfg",
    "#hash.txt",
    "docs/old/file1.txt",
    "build/deep",
    "build",
    "docs/fo",
    "docs/cfg/z.bak",
    "docs/cfg/notes.md",
    "pkg/old/b.log",
    "pkg/"
   ]
  },
  {
   "id": "v005",
   "family": "hierarchy",
   "xdg": true,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/inner",
    "repo/cache",
    "repo/lib",
    "repo/lib/same",
    "repo/logs",
    "repo/logs/inner",
    "repo/logs/keep",
    "repo/out",
    "repo/out/cfg",
    "xdg/git"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "foo*\nspace name.txt\nsame/\n\nfile?.txt\nout\n",
    "repo/.hidden": "",
    "repo/b.log": "",
    "repo/barfoo": "",
    "repo/cache/foo": "",
    "repo/cache/trail ": "",
    "repo/lib/.gitignore": "logs/ \r\n# comment assets\r\n*/\r\nlib/\r\n",
    "repo/lib/same/inside.txt": "",
    "repo/logs/.hidden": "",
    "repo/logs/fileé.txt": "",
    "repo/logs/inner/file12.txt": "",
    "repo/logs/inner/y.tmp": "",
    "repo/logs/keep/file12.txt": "",
    "repo/logs/space name.txt": "",
    "repo/main.c": "",
    "repo/out/cfg/b.log": "",
    "repo/out/cfg/filea.txt": "",
    "repo/out/y.tmp": "",
    "repo/same": "",
    "xdg/git/ignore": "fil\\e1.txt\n"
   },
   "queries": [
    "build/inner/",
    "logs/inner/y.tmp",
    "build/",
    "logs/inner/",
    "lib",
    "out",
    "barfoo",
    "logs/keep/",
    "cache/foo",
    "lib/same/inside.txt",
    "build/inner",
    "logs/keep/file12.txt",
    "same",
    "out/",
    "logs",
    "out/cfg/",
    "cache/",
    "cache/trail ",
    "main.c",
    "out/cfg/b.log",
    "out/cfg/filea.txt",
    "lib/",
    ".hidden",
    "lib/same/",
    "logs/space name.txt",
    "logs/keep",
    "cache",
    "lib/same",
    "logs/fileé.txt",
    "logs/inner",
    "out/cfg",
    "build",
    "logs/.hidden",
    "logs/inner/file12.txt",
    "b.log",
    "out/y.tmp"
   ]
  },
  {
   "id": "v006",
   "family": "anchoring",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/dist",
    "repo/pkg",
    "repo/pkg/cfg"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "**/foo\n/dist/\n/pkg/\ndist/logs\n/logs\n",
    "repo/dist/space name.txt": "",
    "repo/pkg/a.txt": "",
    "repo/pkg/cfg/debug.log": "",
    "repo/pkg/cfg/logs": "",
    "repo/x.tmp": "",
    "repo/z.bak": ""
   },
   "queries": [
    "z.bak",
    "x.tmp",
    "dist/space name.txt",
    "pkg/cfg/logs",
    "pkg",
    "dist",
    "pkg/cfg",
    "pkg/",
    "pkg/cfg/debug.log",
    "pkg/a.txt"
   ]
  },
  {
   "id": "v007",
   "family": "dironly",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/logs",
    "repo/logs/old",
    "repo/out",
    "repo/out/cfg",
    "repo/out/deep",
    "repo/src",
    "repo/src/old"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "\nout/\nout/\nbuild/\nsrc/*/\n",
    "repo/barfoo": "",
    "repo/debug.log": "",
    "repo/out/a.txt": "",
    "repo/out/cfg/fileb.txt": "",
    "repo/out/cfg/fileé.txt": "",
    "repo/out/cfg/foobar": "",
    "repo/out/deep/x.tmp": "",
    "repo/out/foobar": "",
    "repo/src/logs": "",
    "repo/src/notes.md": "",
    "repo/src/old/space name.txt": "",
    "repo/src/space name.txt": ""
   },
   "queries": [
    "src/old",
    "debug.log",
    "out/a.txt",
    "logs/old",
    "out",
    "out/cfg",
    "out/cfg/foobar",
    "out/foobar",
    "src/notes.md",
    "out/deep/x.tmp",
    "src/logs",
    "out/cfg/",
    "out/cfg/fileé.txt",
    "src",
    "logs",
    "src/old/space name.txt",
    "barfoo",
    "src/space name.txt",
    "logs/",
    "build",
    "build/",
    "out/cfg/fileb.txt",
    "out/deep"
   ]
  },
  {
   "id": "v008",
   "family": "classes",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/data",
    "repo/dist",
    "repo/dist/deep",
    "repo/lib",
    "repo/lib/same",
    "repo/src",
    "repo/src/cfg",
    "repo/src/old"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "space\\ name.txt\ntrail\\ \n",
    "repo/README": "",
    "repo/data/README": "",
    "repo/data/b.log": "",
    "repo/data/f.o": "",
    "repo/dist/b.log": "",
    "repo/dist/deep/README": "",
    "repo/dist/deep/fileb.txt": "",
    "repo/filea.txt": "",
    "repo/fileé.txt": "",
    "repo/foo": "",
    "repo/lib/b.log": "",
    "repo/lib/fileé.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/same": "",
    "repo/src/cfg/README": "",
    "repo/src/cfg/a.txt": "",
    "repo/src/cfg/debug.log": "",
    "repo/src/old/file2.txt": "",
    "repo/src/z.bak": "",
    "repo/x.tmp": ""
   },
   "queries": [
    "dist/deep",
    "src/cfg/README",
    "lib/same",
    "dist/deep/",
    "lib",
    "src/z.bak",
    "same",
    "lib/same/inside.txt",
    "lib/b.log",
    "fileé.txt",
    "dist/deep/fileb.txt",
    "dist",
    "src/cfg",
    "foo",
    "src/cfg/a.txt",
    "filea.txt",
    "src/old",
    "src/old/file2.txt",
    "data/b.log",
    "dist/deep/README",
    "src",
    "dist/b.log",
    "src/cfg/debug.log",
    "README",
    "src/",
    "lib/fileé.txt",
    "data",
    "data/f.o",
    "x.tmp",
    "data/README"
   ]
  },
  {
   "id": "v009",
   "family": "wildcard",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/lib",
    "repo/lib/same",
    "repo/logs",
    "repo/logs/inner",
    "repo/out",
    "repo/out/keep",
    "repo/out/old",
    "repo/src"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "fo*\nfo*\na**b\n*/trail \nfo*\n*\n",
    "repo/cache/a.txt": "",
    "repo/cache/foobar": "",
    "repo/filea.txt": "",
    "repo/fileé.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/logs/.hidden": "",
    "repo/logs/inner/barfoo": "",
    "repo/logs/inner/notes.md": "",
    "repo/out/barfoo": "",
    "repo/out/keep/file2.txt": "",
    "repo/out/notes.md": "",
    "repo/out/old/file1.txt": "",
    "repo/out/old/fileé.txt": "",
    "repo/out/old/y.tmp": "",
    "repo/out/space name.txt": "",
    "repo/out/y.tmp": "",
    "repo/same": "",
    "repo/src/file1.txt": "",
    "repo/src/trail ": "",
    "repo/src/y.tmp": ""
   },
   "queries": [
    "same",
    "logs/inner/notes.md",
    "cache/a.txt",
    "out/space name.txt",
    "src/trail ",
    "cache",
    "out/old/fileé.txt",
    "out",
    "src/file1.txt",
    "lib/same",
    "logs/inner/",
    "logs/.hidden",
    "filea.txt",
    "out/old/y.tmp",
    "out/notes.md",
    "src/y.tmp",
    "logs/inner/barfoo",
    "cache/foobar",
    "src",
    "out/keep/file2.txt",
    "#hash.txt",
    "out/y.tmp",
    "out/old/file1.txt",
    "out/old",
    "lib/same/inside.txt",
    "out/keep",
    "out/barfoo",
    "fileé.txt",
    "out/",
    "logs",
    "logs/inner",
    "lib"
   ]
  },
  {
   "id": "v010",
   "family": "negation",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/lib",
    "repo/lib/same",
    "repo/src"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "/src\nbuild/\n\n",
    "repo/.hidden": "",
    "repo/fileb.txt": "",
    "repo/lib/f.o": "",
    "repo/lib/filea.txt": "",
    "repo/lib/foobar": "",
    "repo/lib/same/inside.txt": "",
    "repo/lib/y.tmp": "",
    "repo/notes.md": "",
    "repo/same": "",
    "repo/src/barfoo": ""
   },
   "queries": [
    "lib",
    "same",
    "lib/foobar",
    "lib/filea.txt",
    "notes.md",
    "fileb.txt",
    "lib/f.o",
    "src",
    "lib/same",
    ".hidden",
    "src/barfoo",
    "lib/same/inside.txt",
    "lib/",
    "lib/y.tmp"
   ]
  },
  {
   "id": "v011",
   "family": "hierarchy",
   "xdg": true,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/assets/inner",
    "repo/lib",
    "repo/lib/old",
    "repo/lib/same",
    "repo/logs",
    "repo/logs/cfg",
    "repo/logs/old",
    "xdg/git"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "notes.m?\n/*.md\nsame/\n/logs/\n#hash.txt\n# comment logs\nbuild/\n",
    "repo/.hidden": "",
    "repo/assets/b.log": "",
    "repo/assets/f.o": "",
    "repo/assets/file2.txt": "",
    "repo/assets/foobar": "",
    "repo/assets/inner/.gitignore": "logs\\ \r\nlogs/ \r\n",
    "repo/assets/inner/.hidden": "",
    "repo/assets/inner/space name.txt": "",
    "repo/assets/inner/trail ": "",
    "repo/lib/.gitignore": "foo/\nlogs\\ \n/lib/\nlib/\n",
    "repo/lib/data.json": "",
    "repo/lib/fo": "",
    "repo/lib/foobar": "",
    "repo/lib/old/debug.log": "",
    "repo/lib/same/.gitignore": "\n/same\n/same/\n**/foo\n/same/\n",
    "repo/lib/same/inside.txt": "",
    "repo/lib/space name.txt": "",
    "repo/logs/build": "",
    "repo/logs/cfg/barfoo": "",
    "repo/logs/cfg/fileb.txt": "",
    "repo/logs/cfg/fo": "",
    "repo/logs/file12.txt": "",
    "repo/logs/fileb.txt": "",
    "repo/logs/old/file2.txt": "",
    "repo/logs/old/fo": "",
    "repo/logs/old/z.bak": "",
    "repo/same": "",
    "repo/space name.txt": "",
    "repo/y.tmp": "",
    "xdg/git/ignore": "file[ab].txt\nfile[^a].txt\nfile??.txt\n"
   },
   "queries": [
    "same",
    "logs/old/file2.txt",
    "logs/",
    "logs/cfg/fo",
    "assets/f.o",
    "assets/foobar",
    "lib/space name.txt",
    "assets/file2.txt",
    "lib/foobar",
    "assets/inner/.hidden",
    "assets/inner/trail ",
    "logs/cfg/barfoo",
    "logs",
    "logs/build",
    "lib/old/debug.log",
    "logs/old/fo",
    "assets/inner/space name.txt",
    "logs/old",
    "y.tmp",
    "logs/old/z.bak",
    "assets",
    "logs/fileb.txt",
    "lib/same/",
    "logs/cfg/fileb.txt",
    "logs/file12.txt",
    "lib/data.json",
    "logs/cfg",
    "lib/old",
    "lib",
    ".hidden",
    "lib/same",
    "space name.txt",
    "lib/fo",
    "assets/b.log",
    "lib/same/inside.txt",
    "assets/inner"
   ]
  },
  {
   "id": "v012",
   "family": "anchoring",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/lib",
    "repo/lib/same",
    "repo/out",
    "repo/out/keep",
    "repo/pkg",
    "repo/pkg/cfg",
    "repo/src",
    "repo/src/cfg",
    "repo/src/inner"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "out/**\n**/keep.txt\n**/logs\nlib/cfg/\nlib/inside.txt\n# comment pkg\n",
    "repo/assets/.hidden": "",
    "repo/assets/file12.txt": "",
    "repo/assets/fileé.txt": "",
    "repo/assets/space name.txt": "",
    "repo/build": "",
    "repo/data.json": "",
    "repo/fileé.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/out/filea.txt": "",
    "repo/out/fileb.txt": "",
    "repo/out/keep/keep.txt": "",
    "repo/pkg/a.txt": "",
    "repo/pkg/cfg/file12.txt": "",
    "repo/same": "",
    "repo/src/b.log": "",
    "repo/src/cfg/fileb.txt": "",
    "repo/src/cfg/fo": "",
    "repo/src/inner/important.log": "",
    "repo/src/main.c": "",
    "repo/trail ": ""
   },
   "queries": [
    "out/filea.txt",
    "src/inner/important.log",
    "src/inner",
    "src/",
    "assets/.hidden",
    "src/b.log",
    "trail ",
    "out",
    "lib/same/",
    "src",
    "assets/file12.txt",
    "fileé.txt",
    "pkg/a.txt",
    "lib",
    "out/fileb.txt",
    "same",
    "data.json",
    "out/keep",
    "src/cfg/fo",
    "assets/fileé.txt",
    "src/main.c",
    "pkg/cfg",
    "assets/space name.txt",
    "pkg/cfg/file12.txt",
    "pkg",
    "src/inner/",
    "src/cfg",
    "lib/same/inside.txt",
    "assets",
    "lib/same",
    "out/keep/keep.txt",
    "build",
    "src/cfg/fileb.txt"
   ]
  },
  {
   "id": "v013",
   "family": "dironly",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/cache/deep",
    "repo/data",
    "repo/data/deep",
    "repo/data/gen",
    "repo/lib",
    "repo/lib/cfg",
    "repo/lib/inner",
    "repo/logs",
    "repo/logs/cfg"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "logs/ \n# comment pkg\nlogs\\ \n",
    "repo/cache/data.json": "",
    "repo/cache/deep/main.c": "",
    "repo/cache/deep/y.tmp": "",
    "repo/cache/main.c": "",
    "repo/data/debug.log": "",
    "repo/data/deep/a.txt": "",
    "repo/data/deep/file1.txt": "",
    "repo/data/foo": "",
    "repo/data/gen/#hash.txt": "",
    "repo/data/gen/foobar": "",
    "repo/debug.log": "",
    "repo/fileé.txt": "",
    "repo/lib/cfg/file1.txt": "",
    "repo/lib/cfg/foobar": "",
    "repo/lib/cfg/main.c": "",
    "repo/lib/inner/fileé.txt": "",
    "repo/lib/notes.md": "",
    "repo/main.c": ""
   },
   "queries": [
    "#hash.txt",
    "lib/cfg",
    "cache",
    "cache/main.c",
    "lib/inner",
    "cache/deep/y.tmp",
    "cache/deep",
    "lib/inner/fileé.txt",
    "main.c",
    "debug.log",
    "lib/cfg/foobar",
    "cache/data.json",
    "data/",
    "cache/deep/main.c",
    "lib",
    "lib/notes.md",
    "logs",
    "lib/cfg/file1.txt",
    "logs/cfg/",
    "data/gen/#hash.txt",
    "data/foo",
    "lib/",
    "data/gen/",
    "data/gen",
    "data/debug.log",
    "data/gen/foobar",
    "logs/cfg",
    "data/deep",
    "lib/cfg/main.c",
    "logs/",
    "fileé.txt",
    "data/deep/file1.txt",
    "data",
    "data/deep/a.txt"
   ]
  },
  {
   "id": "v014",
   "family": "classes",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/lib",
    "repo/lib/same",
    "repo/out",
    "repo/src"
   ],
   "files": {
    "repo/!bang.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "file[a-c].txt\n[x-z].json\n\\#hash.txt\n# comment pkg\n",
    "repo/file12.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/logs": "",
    "repo/out/data.json": "",
    "repo/out/notes.md": "",
    "repo/out/space name.txt": "",
    "repo/out/y.tmp": "",
    "repo/same": "",
    "repo/space name.txt": "",
    "repo/src/a.txt": "",
    "repo/src/barfoo": "",
    "repo/src/file2.txt": "",
    "repo/x.tmp": ""
   },
   "queries": [
    "lib/same/inside.txt",
    "same",
    "x.tmp",
    "out/",
    "out/y.tmp",
    "space name.txt",
    "file12.txt",
    "src/file2.txt",
    "out/data.json",
    "!bang.txt",
    "src/barfoo",
    "out",
    "out/notes.md",
    "src/a.txt",
    "src",
    "lib",
    "logs",
    "lib/same",
    "out/space name.txt"
   ]
  },
  {
   "id": "v015",
   "family": "wildcard",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/data",
    "repo/data/inner",
    "repo/dist",
    "repo/src",
    "repo/src/gen",
    "repo/src/inner",
    "repo/vendor",
    "repo/vendor/keep"
   ],
   "files": {
    "repo/!bang.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "*foo\n**/*.tmp\n\n# comment src\n",
    "repo/data/#hash.txt": "",
    "repo/data/.hidden": "",
    "repo/data/inner/file2.txt": "",
    "repo/dist/b.log": "",
    "repo/dist/file1.txt": "",
    "repo/dist/trail ": "",
    "repo/dist/x.tmp": "",
    "repo/keep.txt": "",
    "repo/src/gen/f.o": "",
    "repo/src/gen/fileé.txt": "",
    "repo/src/gen/trail ": "",
    "repo/src/important.log": "",
    "repo/src/inner/file12.txt": "",
    "repo/src/inner/filea.txt": "",
    "repo/src/inner/fo": "",
    "repo/src/main.c": "",
    "repo/vendor/filea.txt": "",
    "repo/vendor/keep/z.bak": "",
    "repo/vendor/notes.md": "",
    "repo/vendor/x.tmp": ""
   },
   "queries": [
    "dist/b.log",
    "src/gen",
    "data/.hidden",
    "data/#hash.txt",
    "dist/file1.txt",
    "vendor/x.tmp",
    "dist",
    "data/inner/",
    "data/",
    "src/inner",
    "keep.txt",
    "dist/trail ",
    "dist/x.tmp",
    "!bang.txt",
    "src/main.c",
    "src/important.log",
    "vendor",
    "data",
    "vendor/keep",
    "src/inner/filea.txt",
    "dist/",
    "src/gen/fileé.txt",
    "data/inner/file2.txt",
    "src/inner/fo",
    "src",
    "src/gen/trail ",
    "vendor/keep/z.bak",
    "vendor/notes.md",
    "src/inner/file12.txt",
    "data/inner",
    "vendor/filea.txt",
    "src/gen/f.o"
   ]
  },
  {
   "id": "v016",
   "family": "negation",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/lib",
    "repo/lib/same",
    "repo/pkg",
    "repo/pkg/inner"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "pkg/inner/\nfile[ab].txt\n!lib/same/inside.txt\npkg**\n",
    "repo/.hidden": "",
    "repo/a.txt": "",
    "repo/assets/#hash.txt": "",
    "repo/assets/x.tmp": "",
    "repo/build": "",
    "repo/lib/same/inside.txt": "",
    "repo/pkg/foo": "",
    "repo/pkg/important.log": "",
    "repo/pkg/inner/build": "",
    "repo/pkg/inner/data.json": "",
    "repo/pkg/inner/fileé.txt": "",
    "repo/pkg/keep.txt": "",
    "repo/pkg/notes.md": "",
    "repo/same": ""
   },
   "queries": [
    "pkg/keep.txt",
    "lib/same/",
    "assets/x.tmp",
    ".hidden",
    "lib",
    "lib/same",
    "pkg/inner/data.json",
    "assets",
    "same",
    "pkg",
    "assets/#hash.txt",
    "build",
    "pkg/important.log",
    "pkg/notes.md",
    "a.txt",
    "pkg/inner/build",
    "pkg/foo",
    "lib/same/inside.txt",
    "pkg/inner",
    "pkg/inner/fileé.txt"
   ]
  },
  {
   "id": "v017",
   "family": "hierarchy",
   "xdg": false,
   "dirs": [
    "home",
    "home/.config/git",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/build",
    "repo/build/cfg"
   ],
   "files": {
    "home/.config/git/ignore": "*/*/\n\n",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "assets/\nassets/\nbuild/\n",
    "repo/assets/.gitignore": "assets**\n*.md\n\n",
    "repo/assets/z.bak": "",
    "repo/build/.gitignore": "**\nfile[!a].txt\nbuild/**a\n!a.txt\nnotes.m?\n!a.txt\n\n",
    "repo/build/cfg/.gitignore": "\r\nsame/\r\n!same/\r\n/cfg\r\n!a.txt\r\n*o\r\n!*o\r\ncfg/*/\r\n!cfg/*/\r\n",
    "repo/space name.txt": "",
    "repo/x.tmp": ""
   },
   "queries": [
    "build/cfg",
    "build",
    "assets/z.bak",
    "space name.txt",
    "x.tmp",
    "assets",
    "assets/"
   ]
  },
  {
   "id": "v018",
   "family": "anchoring",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/assets/gen",
    "repo/assets/old",
    "repo/logs",
    "repo/logs/keep",
    "repo/src",
    "repo/vendor",
    "repo/vendor/cfg",
    "repo/vendor/keep"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "vendor/**file12\n**/logs\nvendor/*.bak\n/assets/gen\nvendor/keep/\nassets/deep/\n",
    "repo/assets/.hidden": "",
    "repo/assets/debug.log": "",
    "repo/assets/gen/a.txt": "",
    "repo/assets/gen/y.tmp": "",
    "repo/assets/main.c": "",
    "repo/assets/old/logs": "",
    "repo/data.json": "",
    "repo/important.log": "",
    "repo/logs/debug.log": "",
    "repo/logs/file1.txt": "",
    "repo/logs/keep/f.o": "",
    "repo/logs/keep/foo": "",
    "repo/logs/x.tmp": "",
    "repo/src/important.log": "",
    "repo/vendor/.hidden": "",
    "repo/vendor/README": "",
    "repo/vendor/cfg/build": "",
    "repo/vendor/cfg/file12.txt": "",
    "repo/vendor/cfg/fileb.txt": "",
    "repo/vendor/debug.log": "",
    "repo/vendor/important.log": "",
    "repo/vendor/keep/filea.txt": "",
    "repo/vendor/keep/fileé.txt": ""
   },
   "queries": [
    "data.json",
    "vendor/README",
    "logs/keep/",
    "vendor/keep/filea.txt",
    "assets/old/logs",
    "src/",
    "src/important.log",
    "assets/gen",
    "vendor/cfg/fileb.txt",
    "logs/keep",
    "logs/keep/f.o",
    "assets",
    "vendor/.hidden",
    "important.log",
    "logs/file1.txt",
    "vendor/cfg/build",
    "vendor/cfg/file12.txt",
    "assets/.hidden",
    "vendor/keep/fileé.txt",
    "vendor/keep/",
    "assets/old",
    "vendor/important.log",
    "assets/debug.log",
    "vendor/debug.log",
    "vendor/cfg",
    "assets/gen/",
    "vendor/",
    "assets/main.c",
    "logs/x.tmp",
    "logs/keep/foo",
    "src",
    "assets/gen/a.txt",
    "vendor",
    "logs",
    "assets/gen/y.tmp",
    "logs/debug.log",
    "vendor/keep"
   ]
  },
  {
   "id": "v019",
   "family": "dironly",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/keep",
    "repo/cache",
    "repo/cache/cfg",
    "repo/lib",
    "repo/lib/old",
    "repo/lib/same",
    "repo/vendor"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "build/*/\n*/\nlib/*/\nlogs/ \n/lib/\nlogs/\n",
    "repo/build/data.json": "",
    "repo/build/important.log": "",
    "repo/build/keep/.hidden": "",
    "repo/cache/README": "",
    "repo/cache/cfg/!bang.txt": "",
    "repo/cache/cfg/x.tmp": "",
    "repo/cache/file2.txt": "",
    "repo/f.o": "",
    "repo/important.log": "",
    "repo/lib/.hidden": "",
    "repo/lib/fileb.txt": "",
    "repo/lib/logs": "",
    "repo/lib/old/b.log": "",
    "repo/lib/old/z.bak": "",
    "repo/lib/same/inside.txt": "",
    "repo/lib/space name.txt": "",
    "repo/main.c": "",
    "repo/same": "",
    "repo/space name.txt": "",
    "repo/vendor/README": "",
    "repo/vendor/file12.txt": "",
    "repo/vendor/fileb.txt": "",
    "repo/x.tmp": ""
   },
   "queries": [
    "lib/old/z.bak",
    "lib",
    "lib/fileb.txt",
    "build",
    "cache/cfg",
    "cache/cfg/x.tmp",
    "cache/cfg/!bang.txt",
    "build/",
    "lib/space name.txt",
    "main.c",
    "build/data.json",
    "cache/file2.txt",
    "cache/",
    "lib/same",
    "lib/old/",
    "lib/.hidden",
    "lib/same/inside.txt",
    "space name.txt",
    "lib/same/",
    "build/important.log",
    "lib/logs",
    "build/keep/.hidden",
    "cache/README",
    "important.log",
    "f.o",
    "same",
    "cache",
    "vendor/fileb.txt",
    "vendor/README",
    "build/keep",
    "vendor/file12.txt",
    "x.tmp",
    "build/keep/",
    "cache/cfg/",
    "lib/old/b.log",
    "vendor",
    "lib/old"
   ]
  },
  {
   "id": "v020",
   "family": "classes",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/docs",
    "repo/lib",
    "repo/lib/inner",
    "repo/lib/same",
    "repo/logs",
    "repo/logs/deep",
    "repo/logs/keep"
   ],
   "files": {
    "repo/!bang.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "file??.txt\n\\*.log\n\nspace name.txt\nfile??.txt\n",
    "repo/debug.log": "",
    "repo/docs/b.log": "",
    "repo/docs/fo": "",
    "repo/docs/foo": "",
    "repo/foobar": "",
    "repo/keep.txt": "",
    "repo/lib/build": "",
    "repo/lib/data.json": "",
    "repo/lib/file12.txt": "",
    "repo/lib/inner/!bang.txt": "",
    "repo/lib/inner/z.bak": "",
    "repo/lib/same/inside.txt": "",
    "repo/logs/a.txt": "",
    "repo/logs/deep/logs": "",
    "repo/logs/deep/notes.md": "",
    "repo/logs/fileé.txt": "",
    "repo/logs/keep/barfoo": "",
    "repo/logs/y.tmp": "",
    "repo/same": ""
   },
   "queries": [
    "lib/build",
    "docs/b.log",
    "logs/a.txt",
    "logs/fileé.txt",
    "docs/foo",
    "logs/keep",
    "lib/data.json",
    "same",
    "docs",
    "logs/deep/logs",
    "lib/same/inside.txt",
    "debug.log",
    "lib/inner/z.bak",
    "!bang.txt",
    "logs/deep/notes.md",
    "logs/keep/barfoo",
    "lib/inner",
    "lib/inner/!bang.txt",
    "logs/deep",
    "lib",
    "docs/fo",
    "logs/y.tmp",
    "lib/file12.txt",
    "logs",
    "lib/same",
    "keep.txt",
    "foobar"
   ]
  },
  {
   "id": "v021",
   "family": "wildcard",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/assets",
    "repo/assets/keep",
    "repo/pkg",
    "repo/pkg/cfg",
    "repo/pkg/old"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "fo*\nf*o\na**b\n",
    "repo/assets/b.log": "",
    "repo/assets/file1.txt": "",
    "repo/assets/keep/b.log": "",
    "repo/assets/y.tmp": "",
    "repo/f.o": "",
    "repo/file1.txt": "",
    "repo/file12.txt": "",
    "repo/pkg/cfg/barfoo": "",
    "repo/pkg/cfg/filea.txt": "",
    "repo/pkg/debug.log": "",
    "repo/pkg/f.o": "",
    "repo/pkg/old/b.log": ""
   },
   "queries": [
    "pkg/old",
    "assets/keep",
    "assets/",
    "pkg/f.o",
    "assets/y.tmp",
    "assets/file1.txt",
    "pkg/cfg",
    "f.o",
    "assets",
    "assets/keep/b.log",
    "assets/b.log",
    "pkg/debug.log",
    "assets/keep/",
    "file12.txt",
    "file1.txt",
    "pkg/cfg/barfoo",
    "pkg/",
    "pkg/old/",
    "pkg/cfg/filea.txt",
    "pkg/old/b.log",
    "pkg"
   ]
  },
  {
   "id": "v022",
   "family": "negation",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/deep",
    "repo/build/keep",
    "repo/out",
    "repo/src",
    "repo/src/deep",
    "repo/vendor",
    "repo/vendor/deep",
    "repo/vendor/old"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "keep/\n!keep/\nout**\n#hash.txt\n!vendor/deep/important.log\n\nbuild/\n*o\n!src/.hidden\n",
    "repo/barfoo": "",
    "repo/build/a.txt": "",
    "repo/build/deep/debug.log": "",
    "repo/build/deep/trail ": "",
    "repo/build/keep/build": "",
    "repo/out/b.log": "",
    "repo/src/.hidden": "",
    "repo/src/deep/space name.txt": "",
    "repo/src/filea.txt": "",
    "repo/src/fileé.txt": "",
    "repo/src/y.tmp": "",
    "repo/vendor/README": "",
    "repo/vendor/build": "",
    "repo/vendor/deep/important.log": "",
    "repo/vendor/foobar": "",
    "repo/vendor/old/file12.txt": "",
    "repo/y.tmp": ""
   },
   "queries": [
    "src/deep",
    "build/deep/debug.log",
    "out/b.log",
    "vendor/old",
    "src/filea.txt",
    "vendor",
    "build/",
    "src/deep/space name.txt",
    "vendor/build",
    "y.tmp",
    "vendor/deep/",
    "build/keep/build",
    "build/deep/trail ",
    "build",
    "src/y.tmp",
    "build/a.txt",
    "out/",
    "out",
    "vendor/deep/important.log",
    "build/deep/",
    "vendor/foobar",
    "vendor/",
    "src/.hidden",
    "vendor/old/file12.txt",
    "vendor/README",
    "build/deep",
    "barfoo",
    "build/keep",
    "src",
    "build/keep/",
    "vendor/deep",
    "src/fileé.txt"
   ]
  },
  {
   "id": "v023",
   "family": "hierarchy",
   "xdg": true,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/cache/cfg",
    "repo/cache/gen",
    "repo/data",
    "repo/docs",
    "repo/docs/old",
    "repo/lib",
    "repo/lib/same",
    "repo/pkg",
    "repo/pkg/gen",
    "xdg/git"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "cache/*/\nsame/\ndocs/\n",
    "repo/barfoo": "",
    "repo/cache/cfg/y.tmp": "",
    "repo/cache/file2.txt": "",
    "repo/cache/gen/.gitignore": "*/file12.txt\nbroken\\\n!fileé.txt\ngen/keep/\n**/*.md\n",
    "repo/cache/gen/file1.txt": "",
    "repo/cache/gen/file12.txt": "",
    "repo/cache/gen/fileé.txt": "",
    "repo/cache/keep.txt": "",
    "repo/cache/x.tmp": "",
    "repo/cache/y.tmp": "",
    "repo/data/y.tmp": "",
    "repo/docs/!bang.txt": "",
    "repo/docs/fileb.txt": "",
    "repo/docs/main.c": "",
    "repo/docs/old/.gitignore": "old/\r\n",
    "repo/docs/old/data.json": "",
    "repo/docs/old/f.o": "",
    "repo/docs/old/trail ": "",
    "repo/docs/trail ": "",
    "repo/fileb.txt": "",
    "repo/foobar": "",
    "repo/lib/same/inside.txt": "",
    "repo/pkg/gen/!bang.txt": "",
    "repo/pkg/gen/fileb.txt": "",
    "repo/pkg/gen/z.bak": "",
    "repo/pkg/notes.md": "",
    "repo/same": "",
    "xdg/git/config": "[core]\n\tautocrlf = false\n",
    "xdg/git/ignore": "*.json\n"
   },
   "queries": [
    "same",
    "pkg/gen/fileb.txt",
    "pkg/notes.md",
    "docs/old/trail ",
    "foobar",
    "docs/old/f.o",
    "pkg",
    "lib/",
    "cache/gen/file1.txt",
    "lib/same",
    "docs/main.c",
    "pkg/gen/!bang.txt",
    "docs/old/data.json",
    "docs/!bang.txt",
    "pkg/gen",
    "barfoo",
    "cache/keep.txt",
    "cache/cfg",
    "pkg/",
    "docs/trail ",
    "cache/gen/fileé.txt",
    "docs/fileb.txt",
    "docs/old/",
    "data",
    "cache/gen",
    "docs",
    "lib",
    "cache/y.tmp",
    "lib/same/inside.txt",
    "cache/file2.txt",
    "cache",
    "cache/",
    "cache/gen/file12.txt",
    "cache/cfg/y.tmp",
    "cache/x.tmp",
    "docs/old",
    "pkg/gen/z.bak",
    "data/y.tmp",
    "fileb.txt",
    "cache/cfg/"
   ]
  },
  {
   "id": "v024",
   "family": "anchoring",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/vendor",
    "repo/vendor/gen"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "/vendor/\n/*.o\n# comment vendor\n",
    "repo/a.txt": "",
    "repo/build/.hidden": "",
    "repo/build/fileb.txt": "",
    "repo/build/foo": "",
    "repo/file1.txt": "",
    "repo/trail ": "",
    "repo/vendor/.hidden": "",
    "repo/vendor/data.json": "",
    "repo/vendor/file2.txt": "",
    "repo/vendor/gen/file12.txt": "",
    "repo/vendor/gen/foo": "",
    "repo/vendor/gen/space name.txt": "",
    "repo/y.tmp": ""
   },
   "queries": [
    "vendor/file2.txt",
    "file1.txt",
    "a.txt",
    "vendor/",
    "vendor/gen/file12.txt",
    "vendor/gen",
    "vendor/data.json",
    "build/.hidden",
    "build/foo",
    "#hash.txt",
    "y.tmp",
    "vendor",
    "trail ",
    "vendor/gen/",
    "build",
    "vendor/.hidden",
    "vendor/gen/space name.txt",
    "build/fileb.txt",
    "vendor/gen/foo"
   ]
  },
  {
   "id": "v025",
   "family": "dironly",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/cache/inner",
    "repo/cache/old",
    "repo/logs",
    "repo/logs/cfg",
    "repo/logs/inner",
    "repo/pkg",
    "repo/pkg/inner"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "logs\\ \ncache/*/\nbuild/\n",
    "repo/README": "",
    "repo/build": "",
    "repo/cache/#hash.txt": "",
    "repo/cache/fileb.txt": "",
    "repo/cache/inner/b.log": "",
    "repo/cache/inner/keep.txt": "",
    "repo/cache/logs": "",
    "repo/cache/old/.hidden": "",
    "repo/cache/old/fileb.txt": "",
    "repo/logs/cfg/build": "",
    "repo/logs/inner/f.o": "",
    "repo/logs/main.c": "",
    "repo/logs/notes.md": "",
    "repo/main.c": "",
    "repo/pkg/debug.log": "",
    "repo/pkg/inner/debug.log": "",
    "repo/pkg/inner/foo": "",
    "repo/pkg/inner/z.bak": "",
    "repo/pkg/logs": ""
   },
   "queries": [
    "cache/inner/keep.txt",
    "cache/old",
    "README",
    "cache/old/.hidden",
    "cache/fileb.txt",
    "build",
    "cache/old/",
    "cache/inner/b.log",
    "logs",
    "pkg/inner",
    "logs/inner",
    "cache/logs",
    "pkg/inner/foo",
    "logs/notes.md",
    "logs/cfg/build",
    "cache/old/fileb.txt",
    "main.c",
    "pkg/inner/z.bak",
    "cache",
    "logs/cfg",
    "pkg/logs",
    "cache/inner",
    "pkg/debug.log",
    "logs/inner/f.o",
    "pkg/inner/debug.log",
    "logs/main.c",
    "cache/#hash.txt",
    "pkg"
   ]
  },
  {
   "id": "v026",
   "family": "classes",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/cfg",
    "repo/build/deep",
    "repo/dist",
    "repo/dist/deep",
    "repo/dist/keep",
    "repo/lib",
    "repo/lib/gen",
    "repo/lib/inner",
    "repo/vendor"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "file[^a].txt\nfile??.txt\n",
    "repo/a.txt": "",
    "repo/build/cfg/data.json": "",
    "repo/build/cfg/fileb.txt": "",
    "repo/build/cfg/important.log": "",
    "repo/build/deep/.hidden": "",
    "repo/build/deep/foobar": "",
    "repo/build/deep/space name.txt": "",
    "repo/build/important.log": "",
    "repo/dist/.hidden": "",
    "repo/dist/build": "",
    "repo/dist/data.json": "",
    "repo/dist/deep/!bang.txt": "",
    "repo/dist/deep/trail ": "",
    "repo/dist/keep/!bang.txt": "",
    "repo/dist/keep/README": "",
    "repo/dist/keep/file1.txt": "",
    "repo/dist/main.c": "",
    "repo/important.log": "",
    "repo/keep.txt": "",
    "repo/lib/gen/!bang.txt": "",
    "repo/lib/inner/trail ": "",
    "repo/lib/space name.txt": "",
    "repo/lib/z.bak": "",
    "repo/space name.txt": "",
    "repo/vendor/main.c": ""
   },
   "queries": [
    "dist/keep",
    "lib/space name.txt",
    "space name.txt",
    "build/cfg",
    "important.log",
    "dist",
    "build/cfg/",
    "lib/inner/trail ",
    "a.txt",
    "build/important.log",
    "dist/deep/trail ",
    "lib/gen/!bang.txt",
    "#hash.txt",
    "dist/keep/!bang.txt",
    "lib",
    "dist/main.c",
    "lib/inner",
    "lib/gen",
    "lib/z.bak",
    "dist/data.json",
    "dist/keep/README",
    "vendor/main.c",
    "build/cfg/data.json",
    "build/deep/foobar",
    "dist/deep/!bang.txt",
    "build/cfg/important.log",
    "dist/deep",
    "vendor",
    "dist/.hidden",
    "keep.txt",
    "vendor/",
    "dist/keep/file1.txt",
    "build/deep/space name.txt",
    "dist/build",
    "build",
    "build/deep",
    "dist/",
    "build/cfg/fileb.txt",
    "build/deep/.hidden"
   ]
  },
  {
   "id": "v027",
   "family": "wildcard",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/build",
    "repo/build/cfg",
    "repo/cache",
    "repo/lib",
    "repo/lib/same",
    "repo/pkg"
   ],
   "files": {
    "repo/#hash.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "*\n*/trail \n*/*/\n",
    "repo/README": "",
    "repo/a.txt": "",
    "repo/build/a.txt": "",
    "repo/build/cfg/build": "",
    "repo/build/cfg/data.json": "",
    "repo/build/cfg/trail ": "",
    "repo/build/main.c": "",
    "repo/build/y.tmp": "",
    "repo/cache/foo": "",
    "repo/data.json": "",
    "repo/debug.log": "",
    "repo/lib/same/inside.txt": "",
    "repo/pkg/!bang.txt": "",
    "repo/pkg/fileé.txt": "",
    "repo/pkg/trail ": "",
    "repo/pkg/z.bak": "",
    "repo/same": ""
   },
   "queries": [
    "#hash.txt",
    "pkg/trail ",
    "build/cfg/data.json",
    "pkg/fileé.txt",
    "lib/same/inside.txt",
    "build/y.tmp",
    "build/a.txt",
    "lib/same/",
    "build/cfg",
    "build/cfg/build",
    "data.json",
    "build/",
    "cache/foo",
    "cache",
    "build/cfg/trail ",
    "pkg/!bang.txt",
    "build",
    "debug.log",
    "lib",
    "pkg/z.bak",
    "same",
    "README",
    "pkg",
    "a.txt",
    "lib/same",
    "build/main.c"
   ]
  },
  {
   "id": "v028",
   "family": "negation",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/data",
    "repo/data/cfg",
    "repo/docs",
    "repo/lib",
    "repo/lib/same",
    "repo/logs",
    "repo/vendor",
    "repo/vendor/deep"
   ],
   "files": {
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "same/\nnotes.m?\na**b\n!a**b\nspace\\ name.txt\n!data/main.c\n/*.bak\n\n!lib/same/inside.txt\nvendor/**b\n",
    "repo/b.log": "",
    "repo/data/cfg/b.log": "",
    "repo/data/main.c": "",
    "repo/docs/b.log": "",
    "repo/docs/data.json": "",
    "repo/docs/foo": "",
    "repo/docs/foobar": "",
    "repo/foobar": "",
    "repo/lib/same/inside.txt": "",
    "repo/logs/main.c": "",
    "repo/logs/notes.md": "",
    "repo/same": "",
    "repo/space name.txt": "",
    "repo/vendor/README": "",
    "repo/vendor/data.json": "",
    "repo/vendor/deep/README": "",
    "repo/vendor/filea.txt": "",
    "repo/vendor/fo": "",
    "repo/x.tmp": "",
    "repo/y.tmp": ""
   },
   "queries": [
    "docs/b.log",
    "data",
    "same",
    "docs/foobar",
    "x.tmp",
    "docs/data.json",
    "docs/foo",
    "vendor/fo",
    "data/cfg",
    "logs/notes.md",
    "lib/same/inside.txt",
    "vendor/deep",
    "space name.txt",
    "lib/same",
    "vendor/README",
    "data/cfg/b.log",
    "foobar",
    "vendor/data.json",
    "vendor",
    "b.log",
    "lib",
    "lib/",
    "logs/main.c",
    "vendor/deep/README",
    "logs",
    "docs",
    "data/main.c",
    "y.tmp",
    "vendor/filea.txt"
   ]
  },
  {
   "id": "v029",
   "family": "hierarchy",
   "xdg": false,
   "dirs": [
    "home",
    "repo",
    "repo/.git",
    "repo/cache",
    "repo/cache/keep",
    "repo/docs",
    "repo/docs/cfg",
    "repo/lib",
    "repo/lib/same"
   ],
   "files": {
    "home/.gitconfig": "[core]\n\texcludesFile = home/custom-ignore\n",
    "home/custom-ignore": "# comment docs\ndocs/\nlogs/ \n*/\n",
    "repo/!bang.txt": "",
    "repo/.git/HEAD": "ref: refs/heads/main\n",
    "repo/.gitignore": "*.*\n/*.tmp\n# comment logs\n/lib/\n\nbuild/\n",
    "repo/cache/.gitignore": "\nsame/\ncfg/\n",
    "repo/cache/fileé.txt": "",
    "repo/cache/keep/b.log": "",
    "repo/cache/keep/foo": "",
    "repo/cache/keep/notes.md": "",
    "repo/docs/.gitignore": "a**b\n*.bak\n**.o\n",
    "repo/docs/cfg/.gitignore": "\\!bang.txt\n[unterminated\nspace\\ name.txt\n\\!bang.txt\n",
    "repo/docs/cfg/f.o": "",
    "repo/docs/cfg/keep.txt": "",
    "repo/docs/file12.txt": "",
    "repo/docs/file2.txt": "",
    "repo/docs/space name.txt": "",
    "repo/lib/same/inside.txt": "",
    "repo/same": "",
    "repo/trail ": "",
    "repo/z.bak": ""
   },
   "queries": [
    "docs/cfg/keep.txt",
    "same",
    "docs",
    "cache/keep/foo",
    "lib/same/inside.txt",
    "lib/",
    "z.bak",
    "lib/same",
    "docs/space name.txt",
    "cache",
    "cache/fileé.txt",
    "lib",
    "cache/keep",
    "docs/",
    "lib/same/",
    "trail ",
    "docs/cfg",
    "docs/file2.txt",
    "docs/cfg/f.o",
    "!bang.txt",
    "docs/file12.txt",
    "cache/keep/",
    "cache/keep/b.log",
    "cache/keep/notes.md"
   ]
  }
 ]
}
CASES_END
COPY --from=fetch --chown=1000:1000 /workspace /workspace
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "$BASE_SHA" \
 && test -z "$(git -C /workspace status --porcelain)"
ENV CARGO_HOME=/opt/cargo-home \
    CARGO_NET_OFFLINE=true \
    GOMODCACHE=/home/agent/go/pkg/mod \
    GOCACHE=/home/agent/.cache/go-build \
    GOPATH=/home/agent/go \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOFLAGS=-mod=mod \
    CGO_ENABLED=0 \
    PATH=/usr/local/go/bin:/opt/forge/bin:/usr/local/cargo/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    TZ=UTC
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
