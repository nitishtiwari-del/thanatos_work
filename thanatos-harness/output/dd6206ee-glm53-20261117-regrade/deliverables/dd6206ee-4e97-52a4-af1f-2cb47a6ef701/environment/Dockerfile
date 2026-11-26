# No npm, no network. Node is for probing the original only: the delivered tree, its build and its runtime must not
# use it. The image user is root; the agent user is uid 1000.
ARG BASE_SHA=7a9a953f2554b58eabeb44e458dce2ccdfe2133b
ARG BASE_TREE=47adb20f5258178114ca36773d5d5bd1e298c1e8
ARG CANONICAL_REPO_URL=https://github.com/basitalisandhu/dev-mcp-servers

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

# The original program, runnable offline: the base commit's own workspaces installed by `npm ci` from its
# package-lock.json and built by `npm run build` (TypeScript to dist/), on Node 22.20.0, exactly as the verifier
# image builds its reference copy. The node image comes from the ECR Public mirror of the Docker official images.
FROM public.ecr.aws/docker/library/node:22.20.0-bookworm-slim@sha256:b21fe589dfbe5cc39365d0544b9be3f1f33f55f3c86c87a76ff65a02f8f5848e AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/workspace/ /ref/
WORKDIR /ref
RUN rm -rf .git \
 && npm ci --ignore-scripts --no-audit --no-fund \
 && npm run build \
 && for p in packages/*/; do test -f "${p}dist/index.js"; done \
 && node scripts/check-server-json.mjs
# The reference of the Go server.json checker: the original script with its package.json and npm checks replaced by
# the OCI and Go layout checks of the migrated repository. /opt/reference/check-server-json runs it from the current
# directory (a repository root).
COPY <<'EOF' /opt/reference/check-server-json.mjs
// Reference for the Go server.json checker: the original scripts/check-server-json.mjs with its
// package.json and npm checks replaced by the OCI and Go layout checks the migrated repository states.
// Run with the repository root as working directory; REF_REQUIRE names a file inside the original's
// node_modules tree so that ajv and ajv-formats resolve from it.
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";

const require = createRequire(process.env.REF_REQUIRE);
const Ajv = require("ajv");
const addFormats = require("ajv-formats");

const root = process.cwd();
const schema = JSON.parse(readFileSync(join(root, "scripts", "server.schema.json"), "utf8"));
const ajv = new Ajv({ allErrors: true, strict: false });
addFormats(ajv);
const validate = ajv.compile(schema);

let failures = 0;
for (const name of readdirSync(join(root, "packages")).sort()) {
  const dir = join(root, "packages", name);
  let server;
  try {
    server = JSON.parse(readFileSync(join(dir, "server.json"), "utf8"));
  } catch (err) {
    console.error(`${name}: ${err.message}`);
    failures++;
    continue;
  }
  const problems = [];
  if (!validate(server)) problems.push(...validate.errors.map((e) => `${e.instancePath || "/"} ${e.message}`));
  if (server.name !== `io.github.basitalisandhu/${name}`) problems.push(`name should be io.github.basitalisandhu/${name}`);
  const oci = (server.packages ?? []).find((p) => p.registryType === "oci");
  if (!oci) problems.push("no oci package entry");
  else {
    const want = `ghcr.io/basitalisandhu/mcp-${name}:${server.version}`;
    if (oci.identifier !== want) problems.push(`oci identifier ${oci.identifier} should be ${want}`);
    if (oci.transport?.type !== "stdio") problems.push("transport must be stdio");
  }
  if (server.repository?.subfolder !== `packages/${name}`) problems.push(`repository.subfolder should be packages/${name}`);
  const cmd = join(dir, "cmd", `mcp-${name}`);
  if (!existsSync(cmd) || !readdirSync(cmd).some((f) => f.endsWith(".go"))) problems.push(`packages/${name}/cmd/mcp-${name} must hold the server's main package`);
  if (problems.length) {
    failures++;
    console.error(`${name}:\n  ${problems.join("\n  ")}`);
  } else {
    console.log(`${name}: ok (${server.description.length}/100 chars)`);
  }
}
if (failures) {
  console.error(`${failures} server.json file(s) failed`);
  process.exit(1);
}
EOF
COPY <<'EOF' /opt/reference/check-server-json
#!/bin/sh
REF_REQUIRE=/opt/original/package.json exec /opt/node/bin/node /opt/reference/check-server-json.mjs "$@"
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
RUN mkdir -p /out/opt/goproxy/gopkg.in/yaml.v3/@v /out/opt/goproxy/gopkg.in/check.v1/@v \
 && cd /out/opt/goproxy/gopkg.in/yaml.v3/@v \
 && for f in v3.0.1.info v3.0.1.mod v3.0.1.zip; do curl -fsSL --retry 5 --retry-all-errors -o "$f" "https://proxy.golang.org/gopkg.in/yaml.v3/@v/$f"; done \
 && printf '%s\n' \
      "0cdb0c9ac8c3b25dbd420a86ab27debfa469a8b48ee10560224704c2852ac6c0  v3.0.1.info" \
      "21579860a20306fcf43b1bd234d1fba319499c77611b71c05f9bf3ba90dab939  v3.0.1.mod" \
      "aab8fbc4e6300ea08e6afe1caea18a21c90c79f489f52c53e2f20431f1a9a015  v3.0.1.zip" \
    | sha256sum -c - \
 && printf 'v3.0.1\n' > list \
 && cd /out/opt/goproxy/gopkg.in/check.v1/@v \
 && V=v0.0.0-20161208181325-20d25e280405 \
 && for f in "${V}.info" "${V}.mod" "${V}.zip"; do curl -fsSL --retry 5 --retry-all-errors -o "$f" "https://proxy.golang.org/gopkg.in/check.v1/@v/$f"; done \
 && printf '%s\n' \
      "b4a754245203665d2bdcde7344c31c244d5ed74ffbe523997b0b31b19522723b  ${V}.info" \
      "5c306e0d633cd66a11b40e2e5fbbc6da42110db7d72ea3c1524ceb45ee40c33f  ${V}.mod" \
      "4e1817f964ca34e545b81afda0325a5e89cf58de2e413d8207c0afddd0fdc15c  ${V}.zip" \
    | sha256sum -c - \
 && printf '%s\n' "${V}" > list

FROM debian:bookworm-slim@sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587 AS runtime
ARG BASE_SHA
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
LABEL org.opencontainers.image.source="https://github.com/basitalisandhu/dev-mcp-servers" \
      org.opencontainers.image.revision="${BASE_SHA}" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.base.name="docker.io/library/debian:bookworm-slim" \
      org.opencontainers.image.base.digest="sha256:7c7b2c966bc9ee8cedfeef67e0e279108992c77681fa595db4a9d65c06ccc587"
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
COPY --from=toolchain /out/opt/goproxy /opt/goproxy
COPY --from=reference /usr/local/bin/node /opt/node/bin/node
COPY --from=reference /ref/ /opt/original/
COPY --from=reference /opt/reference/ /opt/reference/
RUN groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent \
 && chmod 755 /opt/reference/check-server-json \
 && chown -R root:root /opt/node /opt/original /opt/reference \
 && chmod -R a+rX,a-w /opt/node /opt/original /opt/reference \
 && /opt/node/bin/node --version \
 && for p in /opt/original/packages/*/; do test -f "${p}dist/index.js"; done \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
COPY --from=fetch --chown=1000:1000 /out/workspace/ /workspace/
ENV PATH=/usr/local/go/bin:/home/agent/go/bin:/opt/node/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    GOPROXY=file:///opt/goproxy \
    GOSUMDB=off \
    GOFLAGS=-mod=readonly \
    GOTOOLCHAIN=local \
    GOTELEMETRY=off \
    CGO_ENABLED=0
RUN git config --system --add safe.directory /workspace \
 && test "$(git -C /workspace rev-parse HEAD)" = "7a9a953f2554b58eabeb44e458dce2ccdfe2133b" \
 && test -z "$(git -C /workspace status --porcelain)"
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
