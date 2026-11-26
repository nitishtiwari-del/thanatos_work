# Task image for the nunjucks JavaScript to Go migration. /workspace is mozilla/nunjucks at the base commit. The
# original runs offline for probing: /opt/original is the base commit installed with `npm ci` from its own lockfile,
# and /opt/reference/nunjucks-render is the reference command line (render.js) on Node 22 (/opt/node/bin/node is on
# PATH). Go 1.23.12 builds offline with the standard library only. The agent user is uid 1000 (agent,
# HOME=/home/agent).
ARG BASE_SHA=a3e90a92a1e38217bd9631f4cf60b010780d41a7
ARG BASE_TREE=a925e82bf56517840c0482f54ae8e29e745a0232
ARG CANONICAL_REPO_URL=https://github.com/mozilla/nunjucks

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
 && test -z "$(git status --porcelain)"

# The original, runnable offline: the base commit's own package-lock.json installed by `npm ci` (lifecycle scripts
# off) on Node 22.20.0 from the ECR Public mirror of the Docker official images. render.js is the reference command
# line: the original library behind the flags, output and exit status that the Go nunjucks-render reproduces.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/workspace/ /ref/
WORKDIR /ref
RUN rm -rf .git \
 && npm ci --ignore-scripts --no-audit --no-fund \
 && node -e "require('/ref/nunjucks/index.js').renderString('{{ 1 }}', {})"
COPY <<'EOF' /opt/reference/render.js
'use strict';
// Reference command line renderer for the nunjucks Go migration. It renders one template with the original
// JavaScript nunjucks (NUNJUCKS_HOME, default /opt/original) and defines the behaviour of the Go nunjucks-render
// command: its flags, stdout, stderr and exit status.
//
//   nunjucks-render [flags] TEMPLATE
//     -p, --path DIR          add a template search directory (repeatable; default: the current directory)
//     -c, --context FILE      read the render context from a JSON file holding an object ("-" reads stdin)
//     -s, --string            TEMPLATE is template source (renderString) instead of a template name
//         --no-autoescape     turn autoescaping off (it is on by default)
//         --throw-on-undefined, --trim-blocks, --lstrip-blocks
//         --tags JSON         custom delimiters: a JSON object with blockStart, blockEnd, variableStart,
//                             variableEnd, commentStart and/or commentEnd
//         --jinja-compat      install the Jinja compatibility layer before rendering
//         --dev               the dev option: errors are not rewrapped on their way out of nested templates
//
// Success: the rendered text on stdout, exit 0. Render or template error: String(error) and a newline on
// stderr, nothing on stdout, exit 1. Usage error (unknown flag, missing value, missing or extra TEMPLATE,
// unreadable or invalid context, context that is not a JSON object, invalid --tags): one line starting with
// "nunjucks-render: " on stderr, exit 2.
const fs = require('fs');
const path = require('path');

const home = process.env.NUNJUCKS_HOME || '/opt/original';
const nunjucks = require(path.join(home, 'nunjucks', 'index.js'));

class UsageError extends Error {}

function parseArgs(argv) {
  const opts = {
    paths: [], context: null, string: false, autoescape: true, throwOnUndefined: false,
    trimBlocks: false, lstripBlocks: false, tags: null, jinjaCompat: false, dev: false, template: null
  };
  const positional = [];
  const value = (i, flag) => {
    if (i + 1 >= argv.length) {
      throw new UsageError(`flag ${flag} needs a value`);
    }
    return argv[i + 1];
  };
  let i = 0;
  for (; i < argv.length; i++) {
    const a = argv[i];
    if (a === '--') {
      positional.push(...argv.slice(i + 1));
      break;
    }
    switch (a) {
      case '-p': case '--path': opts.paths.push(value(i, a)); i++; break;
      case '-c': case '--context': opts.context = value(i, a); i++; break;
      case '-s': case '--string': opts.string = true; break;
      case '--no-autoescape': opts.autoescape = false; break;
      case '--throw-on-undefined': opts.throwOnUndefined = true; break;
      case '--trim-blocks': opts.trimBlocks = true; break;
      case '--lstrip-blocks': opts.lstripBlocks = true; break;
      case '--tags': opts.tags = value(i, a); i++; break;
      case '--jinja-compat': opts.jinjaCompat = true; break;
      case '--dev': opts.dev = true; break;
      default:
        if (a.length > 1 && a.charAt(0) === '-') {
          throw new UsageError(`unknown flag ${a}`);
        }
        positional.push(a);
    }
  }
  if (positional.length !== 1) {
    throw new UsageError('expected exactly one TEMPLATE argument');
  }
  opts.template = positional[0];
  return opts;
}

function readContext(file) {
  if (file === null) {
    return {};
  }
  let text;
  try {
    text = fs.readFileSync(file === '-' ? 0 : file, 'utf-8');
  } catch (e) {
    throw new UsageError(`cannot read context ${file}`);
  }
  let ctx;
  try {
    ctx = JSON.parse(text);
  } catch (e) {
    throw new UsageError('context is not valid JSON');
  }
  if (ctx === null || typeof ctx !== 'object' || Array.isArray(ctx)) {
    throw new UsageError('context must be a JSON object');
  }
  return ctx;
}

function readTags(text) {
  if (text === null) {
    return undefined;
  }
  let tags;
  try {
    tags = JSON.parse(text);
  } catch (e) {
    throw new UsageError('--tags is not valid JSON');
  }
  if (tags === null || typeof tags !== 'object' || Array.isArray(tags)) {
    throw new UsageError('--tags must be a JSON object');
  }
  return tags;
}

function main(argv) {
  let opts;
  let ctx;
  let tags;
  try {
    opts = parseArgs(argv);
    ctx = readContext(opts.context);
    tags = readTags(opts.tags);
  } catch (e) {
    if (e instanceof UsageError) {
      process.stderr.write(`nunjucks-render: ${e.message}\n`);
      return 2;
    }
    throw e;
  }
  const loader = new nunjucks.FileSystemLoader(opts.paths.length ? opts.paths : null);
  const env = new nunjucks.Environment(loader, {
    autoescape: opts.autoescape,
    throwOnUndefined: opts.throwOnUndefined,
    trimBlocks: opts.trimBlocks,
    lstripBlocks: opts.lstripBlocks,
    tags: tags,
    dev: opts.dev
  });
  if (opts.jinjaCompat) {
    nunjucks.installJinjaCompat();
  }
  let out;
  try {
    out = opts.string ? env.renderString(opts.template, ctx) : env.render(opts.template, ctx);
  } catch (e) {
    process.stderr.write(String(e) + '\n');
    return 1;
  }
  process.stdout.write(String(out));
  return 0;
}

process.exitCode = main(process.argv.slice(2));
EOF
COPY <<'EOF' /opt/reference/nunjucks-render
#!/bin/sh
NUNJUCKS_HOME=/opt/original exec /opt/node/bin/node /opt/reference/render.js "$@"
EOF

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
LABEL org.opencontainers.image.source="https://github.com/mozilla/nunjucks" \
      org.opencontainers.image.revision="${BASE_SHA}" \
      org.opencontainers.image.licenses="BSD-2-Clause"
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20260919T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20260919T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      python3 curl ca-certificates bash procps tmux \
 && rm -rf /var/lib/apt/lists/* \
 && git --version && python3 --version
COPY --from=toolchain /out/usr/local/go /usr/local/go
COPY --from=reference /usr/local/bin/node /opt/node/bin/node
COPY --from=reference /ref/ /opt/original/
COPY --from=reference /opt/reference/ /opt/reference/
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && chmod 755 /opt/reference/nunjucks-render \
 && chown -R root:root /opt/node /opt/original /opt/reference \
 && chmod -R a+rX,a-w /opt/node /opt/original /opt/reference \
 && test "$(/opt/reference/nunjucks-render -s '{{ 0.1 + 0.2 }}')" = "0.30000000000000004" \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
COPY --from=fetch --chown=1000:1000 /out/workspace/ /workspace/
ENV PATH=/usr/local/go/bin:/home/agent/go/bin:/opt/node/bin:/opt/reference:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOPROXY=off \
    GOSUMDB=off \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    CGO_ENABLED=0
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "a3e90a92a1e38217bd9631f4cf60b010780d41a7" \
 && test -z "$(git -C /workspace status --porcelain)" \
 && setpriv --reuid 1000 --regid 1000 --clear-groups env HOME=/home/agent sh -c \
      'cd /home/agent && nunjucks-render -s "{{ x }}" > /dev/null && go version > /dev/null' \
 && rm -rf /home/agent/.cache /tmp/* /var/tmp/*
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
