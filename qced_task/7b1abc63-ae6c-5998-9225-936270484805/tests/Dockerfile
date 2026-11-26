# Verifier image for the ignored Rust to Go rewrite (Harbor 0.24 separate verifier; Harbor builds it from tests/).
# The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).
ARG BASE_SHA=b9667fcc188a3cf504dc27be17a7ebabb5c6b1ca
ARG BASE_TREE=aba565d0f55f0668599d1b09a1ecc2f4f58987f8
ARG REPO_URL=https://github.com/ryanmab/ignored

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
RUN git init -q /src \
 && cd /src \
 && git fetch -q --depth=1 --no-tags "$REPO_URL" "$BASE_SHA" \
 && git -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && rm -rf /src/.git

FROM rust:1.90-slim-bookworm@sha256:64232e656c058f4468e8d024e990acff04f0fd5a5c0a88a574dc37773d7325c9 AS reference
COPY --from=fetch /src /build/ignored
RUN mkdir -p /build/ignored/examples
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
RUN cd /build/ignored \
 && cargo build --locked --release --example verdict \
 && install -D -m 0700 target/release/examples/verdict /out/verdict

FROM golang:1.25.5-bookworm@sha256:d9132cce84391efab786495288756d60e1da215b1f94e87860aeefc3d4c45b6d
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TZ=UTC GOTOOLCHAIN=local
RUN rm -f /etc/apt/sources.list.d/debian.sources /etc/apt/sources.list \
 && printf 'Types: deb\nURIs: http://snapshot.debian.org/archive/debian/20261001T000000Z\nSuites: bookworm\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n\nTypes: deb\nURIs: http://snapshot.debian.org/archive/debian-security/20261001T000000Z\nSuites: bookworm-security\nComponents: main\nSigned-By: /usr/share/keyrings/debian-archive-keyring.gpg\nCheck-Valid-Until: no\n' > /etc/apt/sources.list.d/snapshot.sources \
 && apt-get -o Acquire::Retries=3 update \
 && apt-get install -y --no-install-recommends python3=3.11.2-1+b1 git=1:2.39.5-0+deb12u3 curl=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 bash=5.2.15-2+b13 procps=2:4.0.2-3 tmux=3.3a-3 gcc=4:12.2.0-3 libc6-dev=2.36-9+deb12u14 \
 && rm -rf /var/lib/apt/lists/*
# Two unprivileged users: grader (uid 1000) runs every delivered build, test and command; refrun (uid 1001) runs only
# the reference CLI. refrun shares grader's passwd home so home discovery answers the same, and only refrun's group
# may execute the reference, so delivered code can never run the original.
RUN groupadd --gid 1000 grader \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/grader --shell /bin/bash grader \
 && groupadd --gid 1001 refrun \
 && useradd --uid 1001 --gid 1001 --no-create-home --home-dir /home/grader --shell /usr/sbin/nologin refrun \
 && mkdir -p /opt/forge/ref /opt/forge/trip /logs/verifier \
 && for name in git git-check-ignore cargo rustc rustup rustdoc verdict ignored-verdict-ref; do \
      printf '#!/bin/sh\nprintf "%%s %%s\\n" "$0" "$*" >> /tmp/forge-tripwire.log\nexit 127\n' > "/opt/forge/trip/$name"; \
      chmod 0755 "/opt/forge/trip/$name"; \
    done
COPY --from=reference /out/verdict /opt/forge/ref/verdict
RUN chown 0:1001 /opt/forge/ref/verdict && chmod 0750 /opt/forge/ref/verdict && chmod 0755 /opt/forge/ref
COPY --from=fetch /src /opt/original
# Warm the Go build cache for the standard library, with and without cgo and -race, as the grader user.
RUN install -d -o 1000 -g 1000 /opt/forge/gocache /tmp/warm \
 && setpriv --reuid=1000 --regid=1000 --init-groups env HOME=/tmp/warm GOCACHE=/opt/forge/gocache CGO_ENABLED=0 \
      /usr/local/go/bin/go build std \
 && setpriv --reuid=1000 --regid=1000 --init-groups env HOME=/tmp/warm GOCACHE=/opt/forge/gocache CGO_ENABLED=1 \
      /usr/local/go/bin/go build -race std \
 && rm -rf /tmp/warm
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
