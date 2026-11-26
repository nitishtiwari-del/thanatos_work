# Agent environment for zahgon/go-gin-clean-starter_-gin-to-chi (Harbor 0.24). Harbor builds it
# because task.toml sets no [environment].docker_image. tests/Dockerfile repeats the source and
# module-cache stages; keep both in sync.
FROM golang:1.26.0-bookworm@sha256:2a0ba12e116687098780d3ce700f9ce3cb340783779646aafbabed748fa6677c
RUN apt-get update && apt-get install -y --no-install-recommends \
        git curl ca-certificates bash procps tmux jq postgresql \
    && rm -rf /var/lib/apt/lists/*
# tmux starts its server in non-UTF-8 mode without a locale and then rewrites the U+241E field
# separator libtmux splits on, which makes the agent's terminal tool raise
# "zip() argument 2 is shorter than argument 1" and exit before its first action. The official
# python images bake this and pass; the golang images set no locale and fail.
ENV LANG=C.UTF-8
ENV GOTOOLCHAIN=local CGO_ENABLED=1
# The agent runs unprivileged, as uid 1000 with no sudo, so the account exists here and everything
# the instruction promises is prepared for it: its membership of `postgres` lets it put a server
# socket in /var/run/postgresql, and the server programs (`initdb`, `pg_ctl`), which Debian keeps
# out of PATH, are on it.
RUN useradd -m -u 1000 -s /bin/bash agent && usermod -aG postgres agent
ENV PATH=$PATH:/usr/lib/postgresql/15/bin

ARG REPO=https://github.com/Zahgon/go-gin-clean-starter_.git
ARG BASE=bd68156a6bfc2be8bd8b7633ccab43bfde52232b
ARG GOLDEN=0e026c6fc39ac657d76d82526a813a17999fde79

# A PostgreSQL the application can actually boot against, with the uuid-ossp extension its entity
# defaults need. Nothing in this image starts it; the agent may, to replay requests against the
# service. The hidden suite does not use it — it runs on in-memory SQLite.
RUN install -d -o 1000 -g 1000 -m 700 /opt/pgdata \
    && runuser -u agent -- initdb -D /opt/pgdata -U postgres -E UTF8 \
        --auth-local=trust --auth-host=trust >/dev/null \
    && printf "port = 5432\nlisten_addresses = 'localhost'\nunix_socket_directories = '/var/run/postgresql'\n" \
        >> /opt/pgdata/postgresql.conf \
    && runuser -u agent -- pg_ctl -D /opt/pgdata -l /tmp/pg-setup.log -w start \
    && runuser -u agent -- createdb -h /var/run/postgresql -p 5432 -U postgres go_gin_clean_starter \
    && runuser -u agent -- psql -h /var/run/postgresql -p 5432 -U postgres -d go_gin_clean_starter -q \
        -c 'CREATE EXTENSION IF NOT EXISTS "uuid-ossp"' \
    && runuser -u agent -- pg_ctl -D /opt/pgdata -w stop \
    && rm -f /tmp/pg-setup.log

# The target module set, read from a throwaway shallow fetch of the golden commit that this same
# step deletes, so neither the golden tree nor the golden commit object reaches the image.
RUN mkdir /tmp/golden && cd /tmp/golden \
    && git init -q && git fetch -q --depth 1 "$REPO" "$GOLDEN" \
    && git -c advice.detachedHead=false checkout -q "$GOLDEN" \
    && go mod download \
    && cd / && rm -rf /tmp/golden

# /workspace is the repository at the base commit: a shallow fetch of that single commit, so HEAD is
# metadata.base_commit, the tree is clean and no later commit is an object of it; the fetch names the
# URL inline, so no remote is left behind.
RUN mkdir /tmp/base && cd /tmp/base \
    && git init -q && git fetch -q --depth 1 "$REPO" "$BASE" \
    && git -c advice.detachedHead=false checkout -q "$BASE" \
    && go mod download && go mod tidy && git checkout -q -- . \
    && mv /tmp/base /workspace \
    && test "$(git -C /workspace rev-parse HEAD)" = "$BASE" \
    && test -z "$(git -C /workspace status --porcelain)" \
    && cd /workspace && go build ./... && go vet ./...

# Offline from here on: the module cache above is the only module proxy (so `go get` and
# `go mod tidy` resolve from it), and it was checked against go.sum as it was filled, so the checksum
# database, unreachable without network, is not consulted either.
ENV GOPROXY=file:///go/pkg/mod/cache/download GOSUMDB=off GOFLAGS=-mod=mod

# A .env the application can boot with. It is gitignored at the base commit, so it is in no patch and
# the repository ships without one; the deployment contract still reads it.
RUN printf '%s\n' 'APP_NAME=Go.Gin.Template' 'IS_LOGGER=true' 'DB_HOST=localhost' 'DB_USER=postgres' \
        'DB_PASS=postgres' 'DB_NAME=go_gin_clean_starter' 'DB_PORT=5432' 'NGINX_PORT=80' \
        'GOLANG_PORT=8888' 'APP_ENV=localhost' 'JWT_SECRET=harbor-task-secret' \
        'SMTP_HOST=smtp.gmail.com' 'SMTP_PORT=587' \
        'SMTP_SENDER_NAME="Go.Gin.Template <no-reply@testing.com>"' \
        'SMTP_AUTH_EMAIL=no-reply@testing.com' 'SMTP_AUTH_PASSWORD=unused' > /workspace/.env

# uid 1000 owns what it is told to work with: the repository, so it can edit it and run `go mod
# tidy`; and the module cache, which is the only module proxy here. The build and vet above ran as
# root, so they run once more as that account, both to warm its own cache and to prove here that the
# offline build the instruction asks for works unprivileged.
RUN chown -R 1000:1000 /workspace /go/pkg/mod \
    && cd /workspace \
    && test -z "$(runuser -u agent -- git status --porcelain)" \
    && runuser -u agent -- /usr/local/go/bin/go build ./... \
    && runuser -u agent -- /usr/local/go/bin/go vet ./... \
    && runuser -u agent -- /usr/local/go/bin/go test -count=1 \
        ./modules/auth/tests/... ./modules/user/tests/...
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
