# syntax=docker/dockerfile:1
#
# One image per server. Build any of the ten with:
#   docker build --build-arg SERVER=jwt-tools -t mcp-jwt-tools .
# and run it on stdio (no port is opened):
#   docker run --rm -i mcp-jwt-tools
#
# The base images are multi-arch; the Go toolchain builds a static binary (CGO disabled),
# so the runtime image is a plain Alpine with no interpreter or runtime to install.

# Build on the runner's own platform; the Go cross-build targets the image's platform.
ARG GO_IMAGE=golang:1.23-alpine
ARG RUNTIME_IMAGE=alpine:3.20

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build
ARG SERVER
ARG VERSION=0.0.0-dev
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY internal/ internal/
COPY packages/ packages/
RUN if [ -z "${SERVER}" ] || [ ! -f "packages/${SERVER}/cmd/mcp-${SERVER}/main.go" ]; then \
      echo "Set --build-arg SERVER to one of: $(ls packages | tr '\n' ' ')" >&2; exit 1; \
    fi
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
      -o "/out/mcp-${SERVER}" \
      "./packages/${SERVER}/cmd/mcp-${SERVER}"

FROM ${RUNTIME_IMAGE}
ARG SERVER
ARG VERSION=0.0.0-dev
LABEL org.opencontainers.image.title="mcp-${SERVER}" \
      org.opencontainers.image.description="MCP server ${SERVER} from dev-mcp-servers, stdio transport" \
      org.opencontainers.image.source="https://github.com/basitalisandhu/dev-mcp-servers" \
      org.opencontainers.image.url="https://github.com/basitalisandhu/dev-mcp-servers/tree/main/packages/${SERVER}" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}" \
      io.modelcontextprotocol.server.name="io.github.basitalisandhu/${SERVER}"
# git-insights shells out to git. Mount the repository at /repo; only that tree is marked safe for the
# container's non-root user, whose uid usually differs from the owner of the mounted files.
RUN if [ "${SERVER}" = "git-insights" ]; then \
      apk add --no-cache git \
      && git config --system --add safe.directory /repo \
      && git config --system --add safe.directory '/repo/*'; \
    fi
COPY --from=build /out/mcp-${SERVER} /usr/local/bin/mcp-server
# The server name arrives as a build arg; the wrapper runs the matching binary at startup.
RUN printf '#!/bin/sh\nexec /usr/local/bin/mcp-server\n' > /usr/local/bin/entrypoint \
      && chmod 0755 /usr/local/bin/entrypoint
USER 65534:65534
ENTRYPOINT ["/usr/local/bin/entrypoint"]

