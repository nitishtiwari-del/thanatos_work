# Agent environment for xesina/golang-realworld-echo-to-gin (Harbor 0.24). tests/Dockerfile repeats these stages; keep both in sync.

# Starting code: https://github.com/Zahgon/golang-echo-realworld-example-app at the task's base_commit. Only that commit is fetched and .git is dropped,
# so the reference commit and later history never reach the agent.
FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/golang-echo-realworld-example-app.git
ARG COMMIT=e578590b51e93440c5bdfdb5a98578679c0ee383
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline module cache for the starting code and for the migration target. The base module graph is
# downloaded as is; the target graph is the base go.mod with the target requirements applied by
# `go get`, so both resolve offline later. No target go.mod or source enters any later stage.
FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS modcache
ENV GOPATH=/go GOMODCACHE=/go/pkg/mod GOTOOLCHAIN=local GOFLAGS=-mod=mod
COPY --from=source /src/ /restore/base/
RUN set -eux; cd /restore/base; go mod download all
RUN set -eux; \
    cp -a /restore/base /restore/target; \
    cd /restore/target; \
    go get github.com/alecthomas/template@v0.0.0-20190718012654-fb15b899a751 github.com/dgrijalva/jwt-go@v3.2.0+incompatible github.com/gin-contrib/cors@v1.7.8 github.com/gin-gonic/gin@v1.12.0 github.com/gosimple/slug@v1.5.0 github.com/jinzhu/gorm@v1.9.8 github.com/stretchr/testify@v1.11.1 github.com/swaggo/files@v1.0.1 github.com/swaggo/gin-swagger@v1.6.1 github.com/swaggo/swag@v1.8.12 golang.org/x/crypto@v0.55.0 gopkg.in/go-playground/validator.v9@v9.28.0 github.com/KyleBanks/depth@v1.2.1 github.com/PuerkitoBio/purell@v1.1.1 github.com/PuerkitoBio/urlesc@v0.0.0-20170810143723-de5bf2ad4578 github.com/bytedance/gopkg@v0.1.4 github.com/bytedance/sonic@v1.15.2 github.com/bytedance/sonic/loader@v0.5.1 github.com/cloudwego/base64x@v0.1.7 github.com/davecgh/go-spew@v1.1.1 github.com/gabriel-vasile/mimetype@v1.4.13 github.com/gin-contrib/sse@v1.1.1 github.com/go-openapi/jsonpointer@v0.19.5 github.com/go-openapi/jsonreference@v0.19.6 github.com/go-openapi/spec@v0.20.4 github.com/go-openapi/swag@v0.19.15 github.com/go-playground/locales@v0.14.1 github.com/go-playground/universal-translator@v0.18.1 github.com/go-playground/validator/v10@v10.30.3 github.com/goccy/go-json@v0.10.6 github.com/goccy/go-yaml@v1.19.2 github.com/jinzhu/inflection@v0.0.0-20180308033659-04140366298a github.com/josharian/intern@v1.0.0 github.com/json-iterator/go@v1.1.12 github.com/klauspost/cpuid/v2@v2.4.0 github.com/leodido/go-urn@v1.4.0 github.com/mailru/easyjson@v0.7.6 github.com/mattn/go-isatty@v0.0.23 github.com/mattn/go-sqlite3@v1.10.0 github.com/modern-go/concurrent@v0.0.0-20180306012644-bacd9c7ef1dd github.com/modern-go/reflect2@v1.0.2 github.com/pelletier/go-toml/v2@v2.4.3 github.com/pmezard/go-difflib@v1.0.0 github.com/quic-go/qpack@v0.6.0 github.com/quic-go/quic-go@v0.60.0 github.com/rainycape/unidecode@v0.0.0-20150907023854-cb7f23ec59be github.com/twitchyliquid64/golang-asm@v0.15.1 github.com/ugorji/go/codec@v1.3.1 go.mongodb.org/mongo-driver/v2@v2.8.0 golang.org/x/arch@v0.29.0 golang.org/x/net@v0.57.0 golang.org/x/sys@v0.47.0 golang.org/x/text@v0.41.0 golang.org/x/tools@v0.48.0 google.golang.org/protobuf@v1.36.11 gopkg.in/go-playground/assert.v1@v1.2.1 gopkg.in/yaml.v2@v2.4.0 gopkg.in/yaml.v3@v3.0.1; \
    go mod download all
RUN chmod -R a+rX /go/pkg/mod

FROM golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437 AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    GOPATH=/go GOMODCACHE=/go/pkg/mod GOFLAGS=-mod=mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
RUN apt-get update && apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux && rm -rf /var/lib/apt/lists/*
COPY --from=modcache /go/pkg/mod/ /go/pkg/mod/
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'entrypoint*' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# Harbor RewardKit in its own venv: exact pin, full dependency closure hash-locked at build time, so
# test.sh runs it with no PyPI access while grading.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
# harbor-rewardkit needs Python >= 3.12; the task's own interpreter may be older, so rewardkit gets a
# uv-managed CPython 3.12 (resolved by the digest-pinned uv) while the hidden tests keep using python3.
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; uv python install --no-cache 3.12; mkdir -p /opt/rewardkit; echo 'harbor-rewardkit==0.2.3' | uv pip compile --no-cache --python 3.12 --generate-hashes - -o /opt/rewardkit/requirements.lock; uv venv --python 3.12 /opt/rewardkit/venv; uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes -r /opt/rewardkit/requirements.lock; /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; chmod -R a+rX /opt/uv-python /opt/rewardkit
ENV UV_PYTHON_DOWNLOADS=never
# The original (starting) code for the judge's before/after diff. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
