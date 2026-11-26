# Agent environment for kajalverma2026/chhoto-url-rust-to-go (Harbor 0.24). tests/Dockerfile repeats the
# first stages; keep both in sync.

# Starting code: https://github.com/Zahgon/chhoto-url-mig at the task's base_commit. Only that commit is
# fetched and .git is dropped, so later history never reaches the agent.
FROM rust:1.96-slim-trixie@sha256:31ee7fc65186be7e0e0ccb3f2ca305f14e4739e7642a1ae65753aa5d7b874523 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/chhoto-url-mig.git
ARG COMMIT=7d36ccbd585bd326adfff45982bb0a4d760287c1
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github; \
    find /src -name .DS_Store -delete

# The original server, built from the starting code with its own release profile. Its crate downloads
# and build tree stay in this stage.
FROM rust:1.96-slim-trixie@sha256:31ee7fc65186be7e0e0ccb3f2ca305f14e4739e7642a1ae65753aa5d7b874523 AS original
COPY --from=source /src/backend/ /original/
RUN set -eux; cd /original; cargo build --release --locked; install -D -m 755 target/release/chhoto-url /out/chhoto-url

# Offline Go module cache: SQLite drivers (pure Go and cgo), argon2 and other x/ packages, compression,
# cookies/sessions and a router, each at a pinned version verified against the Go checksum database.
# A scratch program imports them and `go mod tidy` fills the cache with everything a later offline
# `go mod tidy` needs, test dependencies of dependencies included.
FROM golang:1.27-trixie@sha256:af1bfc2614ebb1dbd31af514b78740fd678850e76498762b425ecee4c5c6ea80 AS gomods
ENV GOTOOLCHAIN=local
RUN set -eux; mkdir /tmp/mods; cd /tmp/mods; go mod init scratch; \
    go get modernc.org/sqlite@v1.62.0 github.com/mattn/go-sqlite3@v1.14.53 golang.org/x/crypto@v0.58.0 \
      golang.org/x/text@v0.44.0 golang.org/x/net@v0.62.0 github.com/andybalholm/brotli@v1.3.0 \
      github.com/klauspost/compress@v1.20.4 github.com/gorilla/securecookie@v1.1.2 \
      github.com/gorilla/sessions@v1.4.0 github.com/go-chi/chi/v5@v5.5.0; \
    { echo 'package main'; echo 'import ('; \
      for p in modernc.org/sqlite github.com/mattn/go-sqlite3 golang.org/x/crypto/argon2 golang.org/x/crypto/blake2b \
        golang.org/x/crypto/chacha20poly1305 golang.org/x/text/encoding/htmlindex golang.org/x/text/encoding/charmap \
        golang.org/x/text/encoding/japanese golang.org/x/text/encoding/korean golang.org/x/text/encoding/simplifiedchinese \
        golang.org/x/text/encoding/traditionalchinese golang.org/x/text/encoding/unicode golang.org/x/text/unicode/norm \
        golang.org/x/text/language golang.org/x/net/idna golang.org/x/net/publicsuffix github.com/andybalholm/brotli \
        github.com/klauspost/compress/zstd github.com/klauspost/compress/gzip github.com/klauspost/compress/zlib \
        github.com/klauspost/compress/flate github.com/gorilla/securecookie github.com/gorilla/sessions \
        github.com/go-chi/chi/v5 github.com/go-chi/chi/v5/middleware; do echo "_ \"$p\""; done; \
      echo ')'; echo 'func main() {}'; } > main.go; \
    go mod tidy; go mod download all; go build ./...; \
    go mod graph | tr ' ' '\n' | grep '@' | grep -Ev '^(go|toolchain)@' | sort -u | xargs -n 40 go mod download; \
    cat go.mod; \
    # Versions go only consulted (a .info/.mod without a .zip, e.g. a release newer than the pins) are
    # dropped from each version list, so an offline `go get`/`go mod tidy` of an unversioned import
    # resolves to a version whose source is in the cache, whatever upstream has released since.
    cd /go/pkg/mod/cache/download; \
    find . -name list | while read -r l; do d="${l%/list}"; \
      for v in $(cat "$l"); do if [ -f "$d/$v.zip" ]; then echo "$v"; fi; done > "$l.new"; mv "$l.new" "$l"; \
    done

FROM golang:1.27-trixie@sha256:af1bfc2614ebb1dbd31af514b78740fd678850e76498762b425ecee4c5c6ea80 AS environment
ENV DEBIAN_FRONTEND=noninteractive GOTOOLCHAIN=local GOSUMDB=off GOFLAGS=-mod=mod \
    GOPROXY=file:///go/pkg/mod/cache/download
RUN apt-get update && apt-get install -y --no-install-recommends \
        git curl ca-certificates bash procps tmux python3 sqlite3 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=gomods /go/pkg/mod/ /go/pkg/mod/
COPY --from=original /out/chhoto-url /opt/original/chhoto-url
COPY --from=source /src/ /workspace/
RUN set -eux; \
    useradd --create-home --uid 1000 --shell /bin/bash agent; \
    chmod -R a+rwX /go; \
    chmod 755 /opt/original /opt/original/chhoto-url; \
    chown -R agent:agent /workspace; \
    su agent -c 'cd /tmp && mkdir probe && cd probe && cp -r /workspace/frontend . \
      && CHHOTO_DB_URL=/tmp/probe/urls.sqlite CHHOTO_LISTEN_ADDRESS=127.0.0.1 CHHOTO_LISTEN_PORT=4567 \
         timeout 5 /opt/original/chhoto-url >/tmp/probe/log 2>&1 & sleep 2; \
         curl -fsS http://127.0.0.1:4567/api/version | grep -q "Chhoto URL v"'; \
    rm -rf /tmp/probe; \
    for imports in 'modernc.org/sqlite golang.org/x/crypto/argon2' 'github.com/mattn/go-sqlite3 golang.org/x/net/idna' \
        'github.com/andybalholm/brotli github.com/klauspost/compress/zstd golang.org/x/text/encoding/htmlindex' \
        'github.com/gorilla/sessions github.com/go-chi/chi/v5'; do \
      su agent -c "rm -rf /tmp/gocheck && mkdir /tmp/gocheck && cd /tmp/gocheck && go mod init check >/dev/null 2>&1 \
        && { echo 'package main'; for p in $imports; do echo \"import _ \\\"\$p\\\"\"; done; echo 'func main() {}'; } > main.go \
        && go mod tidy && go build ./..."; \
    done; \
    rm -rf /tmp/gocheck
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
