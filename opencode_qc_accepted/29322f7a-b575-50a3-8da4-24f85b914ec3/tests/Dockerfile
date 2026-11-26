# Grader image for kajalverma2026/chhoto-url-rust-to-go (Harbor 0.24). The first stages repeat
# environment/Dockerfile; keep both in sync.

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

FROM rust:1.96-slim-trixie@sha256:31ee7fc65186be7e0e0ccb3f2ca305f14e4739e7642a1ae65753aa5d7b874523 AS original
COPY --from=source /src/backend/ /original/
RUN set -eux; cd /original; cargo build --release --locked; install -D -m 755 target/release/chhoto-url /out/chhoto-url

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

# Recording: the original answers every case twice, as an unprivileged user; replies that differ between
# the two runs are dropped. Only the recording leaves this stage, never the original program.
FROM golang:1.27-trixie@sha256:af1bfc2614ebb1dbd31af514b78740fd678850e76498762b425ecee4c5c6ea80 AS recorder
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-brotli python3-zstandard \
    && rm -rf /var/lib/apt/lists/*
COPY --from=original /out/chhoto-url /opt/rec/original
COPY --from=source /src/frontend/ /opt/rec/frontend/
COPY test_outputs.py config.json /opt/rec/
RUN set -eux; cd /opt/rec; \
    useradd --create-home --uid 1000 --shell /bin/bash agent; \
    python3 test_outputs.py fixtures /opt/rec/frontend /opt/rec/fx; \
    python3 test_outputs.py cases /opt/rec/cases.json; \
    chown -R agent:agent /opt/rec; \
    su agent -c 'python3 /opt/rec/test_outputs.py drive /opt/rec/original /opt/rec/cases.json /opt/rec/rec1.json --root /opt/rec/fx'; \
    su agent -c 'python3 /opt/rec/test_outputs.py drive /opt/rec/original /opt/rec/cases.json /opt/rec/rec2.json --root /opt/rec/fx'; \
    python3 test_outputs.py stable /opt/rec/cases.json /opt/rec/rec1.json /opt/rec/rec2.json /opt/rec/expected.json

FROM golang:1.27-trixie@sha256:af1bfc2614ebb1dbd31af514b78740fd678850e76498762b425ecee4c5c6ea80
ENV DEBIAN_FRONTEND=noninteractive GOTOOLCHAIN=local PYTHONUNBUFFERED=1
RUN apt-get update && apt-get install -y --no-install-recommends \
        git curl ca-certificates bash procps tmux util-linux \
    && rm -rf /var/lib/apt/lists/*
# harbor-rewardkit 0.2.3 requires Python >= 3.12: a uv-managed CPython 3.12 becomes python3, and
# rewardkit's dependency closure (plus the brotli and zstandard decoders the comparison uses) is
# hash-locked into its own venv at build time, so grading needs no package index.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /usr/local/bin/
RUN set -eux; \
    UV_HTTP_TIMEOUT=600 UV_HTTP_RETRIES=10 UV_PYTHON_INSTALL_DIR=/opt/python uv python install 3.12 --install-dir /opt/python; \
    py=$(ls -d /opt/python/cpython-3.12.*/bin/python3.12 | head -n1); \
    ln -sf "$py" /usr/local/bin/python3; \
    ln -sf "$py" /usr/local/bin/python3.12; \
    python3 --version
ENV UV_PYTHON_DOWNLOADS=never LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; mkdir -p /opt/rewardkit; \
    printf 'harbor-rewardkit==0.2.3\nbrotli==1.1.0\nzstandard==0.23.0\n' \
      | UV_HTTP_TIMEOUT=600 uv pip compile --no-cache --python python3 --generate-hashes - -o /opt/rewardkit/requirements.lock; \
    uv venv --python python3 /opt/rewardkit/venv; \
    UV_HTTP_TIMEOUT=600 uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; \
    /opt/rewardkit/venv/bin/python -c 'import brotli, zstandard'
COPY --from=gomods /go/pkg/mod/ /go/pkg/mod/
# The recording and the cases are readable by root only; the fixtures are copied for each replay.
COPY --from=recorder --chmod=600 /opt/rec/expected.json /opt/rec/cases.json /opt/chhoto-grader/
COPY --from=recorder /opt/rec/fx/ /opt/chhoto-grader/fx/
# The starting code, for the judge's before/after diff. /workspace is emptied: the delivery is uploaded
# there, and a missing upload must grade as an empty delivery, never as the original code.
COPY --from=source /src/ /opt/original/
RUN set -eux; \
    chmod 700 /opt/chhoto-grader; \
    useradd --create-home --uid 1000 --shell /bin/bash agent; \
    rm -rf /workspace && mkdir /workspace; \
    chmod -R a+rwX /go
# Delegation traps: the Rust command names sit first on the delivery's PATH only, and record any call.
RUN set -eux; mkdir -p /var/lib/rust-trap /opt/rust-trap/bin; chmod 1733 /var/lib/rust-trap; \
    for n in cargo rustc rustup rustdoc rust-gdb rust-lldb; do \
      printf '#!/bin/sh\n: > "/var/lib/rust-trap/$(id -u).$$.%s"\necho "%s: Rust is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/rust-trap/bin/$n"; \
      chmod 755 "/opt/rust-trap/bin/$n"; \
    done
COPY . /tests/
RUN chmod 755 /tests/test.sh
WORKDIR /workspace
