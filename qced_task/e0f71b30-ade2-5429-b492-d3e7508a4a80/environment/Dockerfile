# Task image for the JSONata JavaScript to Go migration. /workspace is jsonata-js/jsonata at the base commit.
# Go 1.23 is the toolchain (standard library only, no network). Node 22 and the original library are installed
# read-only for probing: /opt/reference/jsonata runs the original library behind the command line the Go port
# provides. The image user is root; the harness's agent user is uid 1000.
ARG BASE_SHA=98f23c5307cd2d99d62a04ead6a620705634330c
ARG BASE_TREE=b8d70e1c5900575031de41b948538da72664826d
ARG CANONICAL_REPO_URL=https://github.com/jsonata-js/jsonata

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /out/workspace
RUN git init -q . \
 && git remote add origin "$CANONICAL_REPO_URL" \
 && git -c core.autocrlf=false fetch --depth=1 --no-tags origin "$BASE_SHA" \
 && git -c core.autocrlf=false -c advice.detachedHead=false checkout -q --detach FETCH_HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'HEAD^{tree}')" = "$BASE_TREE" \
 && git remote remove origin \
 && git gc -q --prune=now \
 && test -z "$(git status --porcelain)" \
 && mkdir -p /out/original \
 && git archive --format=tar HEAD | tar -xf - -C /out/original

# Node 22.20.0 from the ECR Public mirror of the Docker official images.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS node

FROM --platform=$BUILDPLATFORM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS toolchain
ARG TARGETOS
ARG TARGETARCH
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
WORKDIR /fetch
RUN case "${TARGETARCH}" in \
      amd64) GO_SHA256=d3847fef834e9db11bf64e3fb34db9c04db14e068eeb064f49af747010454f90 ;; \
      arm64) GO_SHA256=52ce172f96e21da53b1ae9079808560d49b02ac86cecfa457217597f9bc28ab3 ;; \
      *) echo "unsupported TARGETARCH ${TARGETARCH}" >&2; exit 1 ;; \
    esac \
 && curl -fsSL --retry 5 --retry-all-errors -o go.tar.gz "https://dl.google.com/go/go1.23.12.${TARGETOS}-${TARGETARCH}.tar.gz" \
 && printf '%s  %s\n' "${GO_SHA256}" go.tar.gz | sha256sum -c - \
 && mkdir -p /out/usr/local \
 && tar -C /out/usr/local -xzf go.tar.gz \
 && rm go.tar.gz

FROM debian:bookworm-slim@sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587 AS runtime
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
LABEL org.opencontainers.image.source="https://github.com/jsonata-js/jsonata" \
      org.opencontainers.image.revision="${BASE_SHA}" \
      org.opencontainers.image.licenses="MIT"
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20260919T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20260919T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      python3 ca-certificates bash procps tmux \
 && rm -rf /var/lib/apt/lists/* \
 && git --version && python3 --version
COPY --from=toolchain /out/usr/local/go /usr/local/go
COPY --from=node /usr/local/bin/node /opt/node/bin/node
COPY --from=fetch /out/original/ /opt/original/
# The reference command line: the original library (/opt/original/src/jsonata.js) behind the `jsonata` command
# line that the Go port provides.
COPY <<'EOF' /opt/reference/jsonata-cli.js
#!/usr/bin/env node
// Reference command line for the JSONata JavaScript library (src/jsonata.js of the original repository).
// It defines the `jsonata` command that the Go port provides:
//
//   jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
//
//   -i, --input FILE      read the input document (JSON) from FILE; "-" reads standard input.
//                         Without -i the expression is evaluated with no input document.
//   -b, --bindings JSON   a JSON object; each member is bound as a variable ($name).
//   --ast                 print the expression's syntax tree (the library's ast()) instead of evaluating it.
//   --recover             compile in recovery mode; with --ast, print {"ast": ..., "errors": ...}.
//
// Success: the result as one line of JSON on stdout (nothing when the result is undefined), exit 0.
// A JSONata error (compile or evaluation): one line of JSON on stderr with the error's code, position, token,
// value and message (members that are undefined are left out), exit 1.
// Usage errors and unreadable or malformed input or bindings: a message on stderr, exit 2.
// A failure that is not a JSONata error (the host runtime's own exceptions): "jsonata: internal error", exit 3.
// Function values (lambdas and built-ins) are written as empty strings wherever they appear in printed JSON,
// and members named "stack" (host stack traces) are left out.
"use strict";

const fs = require("fs");

function isFunction(v) {
    return typeof v === "function" || (v !== null && typeof v === "object" && (v._jsonata_function === true || v._jsonata_lambda === true));
}

// Function values print as empty strings; the host's stack traces (`stack` members) are left out.
function replacer(key, value) {
    if (key === "stack") {
        return undefined;
    }
    return isFunction(value) ? "" : value;
}

function usage(message) {
    return { status: 2, stdout: "", stderr: "jsonata: " + message + "\nusage: jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION\n" };
}

function parseArgs(argv) {
    const opts = { input: undefined, bindings: undefined, ast: false, recover: false, expression: undefined };
    for (let i = 0; i < argv.length; i++) {
        const arg = argv[i];
        if (arg === "-i" || arg === "--input" || arg === "-b" || arg === "--bindings") {
            if (i + 1 >= argv.length) {
                return { error: "option " + arg + " needs a value" };
            }
            if (arg === "-i" || arg === "--input") {
                opts.input = argv[++i];
            } else {
                opts.bindings = argv[++i];
            }
        } else if (arg === "--ast") {
            opts.ast = true;
        } else if (arg === "--recover") {
            opts.recover = true;
        } else if (arg === "--") {
            if (opts.expression !== undefined || i + 2 !== argv.length) {
                return { error: "exactly one expression is required" };
            }
            opts.expression = argv[++i];
        } else {
            if (opts.expression !== undefined) {
                return { error: "exactly one expression is required" };
            }
            opts.expression = arg;
        }
    }
    if (opts.expression === undefined) {
        return { error: "exactly one expression is required" };
    }
    return { opts };
}

function errorLine(err) {
    const out = {};
    for (const key of ["code", "position", "token", "value", "message"]) {
        if (typeof err[key] !== "undefined") {
            out[key] = err[key];
        }
    }
    return JSON.stringify(out, replacer) + "\n";
}

const internal = { status: 3, stdout: "", stderr: "jsonata: internal error\n" };

// run executes one command line; jsonata is the library's entry function, readStdin returns standard input.
async function run(jsonata, argv, readStdin) {
    const parsed = parseArgs(argv);
    if (parsed.error) {
        return usage(parsed.error);
    }
    const opts = parsed.opts;
    let input;
    if (opts.input !== undefined) {
        let text;
        try {
            text = opts.input === "-" ? readStdin() : fs.readFileSync(opts.input, "utf8");
        } catch (e) {
            return usage("cannot read input " + opts.input);
        }
        try {
            input = JSON.parse(text);
        } catch (e) {
            return usage("input is not valid JSON");
        }
    }
    let bindings;
    if (opts.bindings !== undefined) {
        try {
            bindings = JSON.parse(opts.bindings);
        } catch (e) {
            return usage("bindings are not valid JSON");
        }
        if (bindings === null || typeof bindings !== "object" || Array.isArray(bindings)) {
            return usage("bindings must be a JSON object");
        }
    }
    let expr;
    try {
        expr = jsonata(opts.expression, opts.recover ? { recover: true } : undefined);
    } catch (err) {
        if (err === null || typeof err !== "object" || typeof err.code !== "string") {
            return internal;
        }
        return { status: 1, stdout: "", stderr: errorLine(err) };
    }
    if (opts.ast) {
        const tree = opts.recover ? { ast: expr.ast(), errors: expr.errors() } : expr.ast();
        try {
            return { status: 0, stdout: JSON.stringify(tree, replacer) + "\n", stderr: "" };
        } catch (e) {
            return internal;
        }
    }
    let result;
    try {
        result = await expr.evaluate(input, bindings);
    } catch (err) {
        if (err === null || typeof err !== "object" || typeof err.code !== "string") {
            return internal;
        }
        try {
            return { status: 1, stdout: "", stderr: errorLine(err) };
        } catch (e) {
            return internal;
        }
    }
    if (typeof result === "undefined") {
        return { status: 0, stdout: "", stderr: "" };
    }
    let text;
    try {
        text = JSON.stringify(result, replacer);
    } catch (e) {
        return internal;
    }
    return { status: 0, stdout: (typeof text === "undefined" ? "" : text + "\n"), stderr: "" };
}

module.exports = { run };

if (require.main === module) {
    const lib = process.env.JSONATA_ORIGINAL || "/opt/original/src/jsonata.js";
    const jsonata = require(lib);
    run(jsonata, process.argv.slice(2), () => fs.readFileSync(0, "utf8")).then((r) => {
        process.stdout.write(r.stdout);
        process.stderr.write(r.stderr);
        process.exitCode = r.status;
    });
}
EOF
COPY <<'EOF' /opt/reference/jsonata
#!/bin/sh
exec /opt/node/bin/node /opt/reference/jsonata-cli.js "$@"
EOF
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && chmod 755 /opt/reference/jsonata \
 && chown -R root:root /opt/node /opt/original /opt/reference \
 && chmod -R a+rX,a-w /opt/node /opt/original /opt/reference \
 && /opt/node/bin/node --version \
 && test "$(/opt/reference/jsonata '$sum([1,2,3])')" = 6 \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
COPY --from=fetch --chown=1000:1000 /out/workspace/ /workspace/
ENV PATH=/usr/local/go/bin:/home/agent/go/bin:/opt/reference:/opt/node/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    CGO_ENABLED=0 \
    TZ=UTC
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "98f23c5307cd2d99d62a04ead6a620705634330c" \
 && test -z "$(git -C /workspace status --porcelain)" \
 && rm -rf /tmp/* /var/tmp/*
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
