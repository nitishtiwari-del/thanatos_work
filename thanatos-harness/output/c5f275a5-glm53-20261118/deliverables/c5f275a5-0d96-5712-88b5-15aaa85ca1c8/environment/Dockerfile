# Agent image for man-csvkit: wireservice/csvkit 2.2.0 (Python) at the task's base_commit in /workspace (a shallow
# clone of that one commit, clean, HEAD == base_commit) and Node.js 22 from the pinned base; the port uses Node.js
# built-in modules only (no npm packages are available offline). The original stays runnable for reference: the same
# commit is installed with its pinned dependency tree in /opt/csvkit-venv on Debian's CPython 3.11 (its tools in
# /opt/csvkit-venv/bin, its sources in /opt/csvkit-venv/lib/python3.11/site-packages). The original's tools are not
# on PATH, so `csvcut` and friends never shadow the port.

FROM node:22-bookworm-slim@sha256:e9f565d32859f0cbfb52125eafe8be39390f24dac302dc3cdf566e8ba3ab21ee AS source
ARG REPO=https://github.com/wireservice/csvkit.git
ARG COMMIT=bdd6e7e25b52cb52073c1a19dd0210cd85894871
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends git ca-certificates; \
    rm -rf /var/lib/apt/lists/*; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

FROM node:22-bookworm-slim@sha256:e9f565d32859f0cbfb52125eafe8be39390f24dac302dc3cdf566e8ba3ab21ee
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 python3-venv python3-pip sqlite3 git ca-certificates curl \
        procps tmux xz-utils bzip2; \
    rm -rf /var/lib/apt/lists/*; \
    python3 -c 'import sys; assert sys.version_info[:2] == (3, 11)'; \
    node --version | grep -q '^v22\.'; \
    userdel --remove node; useradd --create-home --uid 1000 --shell /bin/bash agent
COPY --from=source /src/ /workspace/
# The original at the same commit with the dependency versions it was recorded with.
RUN set -eux; \
    python3 -m venv /opt/csvkit-venv; \
    cp -a /workspace /tmp/csvkit-src; rm -rf /tmp/csvkit-src/.git; \
    printf '%s\n' agate==1.14.2 agate-dbf==0.2.4 agate-excel==0.4.3 agate-sql==0.7.3 babel==2.18.0 dbfread==2.0.7 \
        et_xmlfile==2.0.0 isodate==0.7.2 leather==0.4.1 olefile==0.47 openpyxl==3.1.5 parsedatetime==2.6 \
        python-slugify==9.1.3 pytimeparse==1.1.10 SQLAlchemy==2.1.8 text-unidecode==1.3 typing_extensions==4.16.0 \
        xlrd==2.0.2 > /tmp/constraints.txt; \
    /opt/csvkit-venv/bin/pip install --no-cache-dir -c /tmp/constraints.txt /tmp/csvkit-src; \
    rm -rf /tmp/csvkit-src /tmp/constraints.txt; \
    /opt/csvkit-venv/bin/csvcut --version | grep -q '2\.2\.0'; \
    find /opt/csvkit-venv -name __pycache__ -prune -exec rm -rf {} +; \
    chmod -R a+rX,a-w /opt/csvkit-venv; \
    chmod -R a+rwX /workspace; \
    git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
