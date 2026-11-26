# Verifier image for nest-rest-typeorm-boilerplate-express (Harbor 0.24 separate verifier). Harbor builds it
# from tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at
# /tests. The stages up to `environment` repeat environment/Dockerfile, so this image builds from public
# sources alone and the delivery is installed offline from the same npm cache, Node and MariaDB the agent
# worked with. Keep them in sync with environment/Dockerfile.
# The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).

# Starting code: msanvarov/nest-rest-typeorm-boilerplate at the task's base_commit. Only that commit is fetched and
# .git is dropped, so later upstream history never reaches the agent.
FROM node:22-trixie@sha256:77d0c7953e80648137a237496c8edbcb3a14bedc5c5298b93a6d0dfa6c3e1271 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates=20250419+deb13u1 git=1:2.47.3-0+deb13u1 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/msanvarov/nest-rest-typeorm-boilerplate.git
ARG COMMIT=c528b47f91583a0017a8b388dfde405d700799fc
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git /src/.github

# Offline npm cache: the starting code's own lockfile (installed as is; it needs --legacy-peer-deps), the
# Express-side packages a port needs, resolved the way `npm uninstall`/`npm install` resolve them next to the
# starting lockfile and on their own (packuments plus tarballs), each pinned to the version that was latest when
# the task was built (2026-10-23), and an exact list of package versions so that lockfiles built from those
# choices install offline.
FROM node:22-trixie@sha256:77d0c7953e80648137a237496c8edbcb3a14bedc5c5298b93a6d0dfa6c3e1271 AS cache
ENV DEBIAN_FRONTEND=noninteractive npm_config_cache=/opt/npm-cache npm_config_update_notifier=false \
    npm_config_fund=false npm_config_audit=false npm_config_legacy_peer_deps=true
COPY --from=source /src/ /restore/base/
RUN cd /restore/base && npm ci --ignore-scripts
RUN set -eux; \
    mkdir /restore/target; \
    cp /restore/base/package.json /restore/base/package-lock.json /restore/target/; \
    cd /restore/target; \
    npm uninstall --package-lock-only --ignore-scripts \
      @fastify/helmet @fastify/rate-limit @fastify/static @nestjs/cli @nestjs/common @nestjs/config @nestjs/core \
      @nestjs/jwt @nestjs/passport @nestjs/platform-fastify @nestjs/schematics @nestjs/serve-static @nestjs/swagger \
      @nestjs/testing @nestjs/typeorm fastify nest-winston rxjs ts-loader; \
    npm install --package-lock-only --ignore-scripts express@4.22.3 express-rate-limit@8.7.1 helmet@8.3.0 \
      swagger-ui-dist@5.34.0 js-yaml@5.5.0 jsonwebtoken@9.0.3 dotenv@18.0.9 copyfiles@2.4.1 nodemon@3.1.14 \
      @types/express@4.17.25 @types/jsonwebtoken@9.0.10 @types/passport@1.0.17 @types/js-yaml@4.0.9 \
      @types/swagger-ui-dist@3.30.6; \
    npm ci --ignore-scripts
RUN set -eux; \
    mkdir /restore/latest; \
    cd /restore/latest; \
    npm init -y >/dev/null; \
    npm install --ignore-scripts \
      express@5.3.0 body-parser@2.4.0 cors@2.8.6 helmet@8.3.0 express-rate-limit@8.7.1 swagger-ui-express@5.0.1 \
      swagger-ui-dist@5.34.0 js-yaml@5.5.0 yaml@2.9.1 jsonwebtoken@9.0.3 passport@0.7.0 passport-jwt@4.0.1 \
      dotenv@18.0.9 joi@18.3.0 secure-json-parse@4.1.1 qs@6.16.1 http-errors@2.0.1 morgan@1.12.1 compression@1.8.2 \
      class-validator@0.15.1 class-transformer@0.5.1 typeorm@1.1.2 mysql2@3.24.6 reflect-metadata@0.2.2 \
      winston@3.19.0 winston-daily-rotate-file@5.0.0 @modelcontextprotocol/sdk@1.32.1 zod@4.6.7 gravatar@1.8.2 \
      @casl/ability@7.0.2 \
      @types/express@5.0.6 @types/cors@2.8.19 @types/body-parser@1.19.6 @types/js-yaml@4.0.9 \
      @types/swagger-ui-express@4.1.8 @types/swagger-ui-dist@3.30.6 @types/jsonwebtoken@9.0.10 @types/passport@1.0.17 \
      @types/passport-jwt@4.0.1 @types/http-errors@2.0.5 @types/morgan@1.9.10 @types/compression@1.8.1 \
      @types/qs@6.15.1 @types/supertest@7.2.1 @types/node@26.6.5 supertest@7.3.1 copyfiles@2.4.1 rimraf@6.1.3 \
      nodemon@3.1.14 ts-node@10.9.2 tsx@4.23.15 tsconfig-paths@4.2.0
RUN npm cache add \
      @types/express-serve-static-core@4.19.9 @types/express@4.17.25 @types/js-yaml@4.0.9 @types/mime@1.3.5 \
      @types/send@0.17.6 @types/serve-static@1.15.10 @types/swagger-ui-dist@3.30.6 array-flatten@1.1.1 \
      body-parser@1.20.6 brace-expansion@1.1.18 cliui@7.0.4 content-type@2.1.0 cookie-signature@1.0.7 copyfiles@2.4.1 \
      core-util-is@1.0.3 destroy@1.2.0 express-rate-limit@7.5.1 express-rate-limit@8.7.0 express@4.22.2 \
      finalhandler@1.3.2 fresh@0.5.2 has-flag@3.0.0 iconv-lite@0.4.24 ignore-by-default@1.0.1 ip-address@10.7.0 \
      isarray@0.0.1 isarray@1.0.0 js-yaml@4.3.2 media-typer@0.3.0 merge-descriptors@1.0.3 mime@1.6.0 mkdirp@1.0.4 \
      negotiator@1.1.0 nodemon@3.1.14 noms@0.0.0 path-to-regexp@0.1.13 process-nextick-args@2.0.1 pstree.remy@1.1.8 \
      raw-body@2.5.3 readable-stream@1.0.34 readable-stream@2.3.8 send@0.19.2 serve-static@1.16.3 \
      simple-update-notifier@2.0.0 string_decoder@0.10.31 string_decoder@1.1.1 supports-color@5.5.0 through2@2.0.5 \
      touch@3.1.1 type-is@1.6.18 undefsafe@2.0.5 untildify@4.0.0 xtend@4.0.2 yargs-parser@20.2.9 yargs@16.2.2
# Writable for any user (COPY keeps the modes), so the non-root agent (uid 1000) can install from it offline.
RUN chmod -R a+rwX /opt/npm-cache

FROM node:22-trixie@sha256:77d0c7953e80648137a237496c8edbcb3a14bedc5c5298b93a6d0dfa6c3e1271 AS environment
ENV DEBIAN_FRONTEND=noninteractive npm_config_cache=/opt/npm-cache npm_config_offline=true \
    npm_config_update_notifier=false npm_config_fund=false npm_config_audit=false \
    npm_config_legacy_peer_deps=true PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 TZ=UTC
RUN apt-get update && apt-get install -y --no-install-recommends python3=3.13.5-1 git=1:2.47.3-0+deb13u1 curl=8.14.1-2+deb13u7 ca-certificates=20250419+deb13u1 bash=5.2.37-2+b10 procps=2:4.0.4-9 tmux=3.5a-3 mariadb-server=1:11.8.6-0+deb13u1 mariadb-client=1:11.8.6-0+deb13u1 && rm -rf /var/lib/apt/lists/*
RUN python3 -c "import sys; assert sys.version_info >= (3, 12), sys.version"
# Local MariaDB 11.8 (the service's MySQL-compatible database): start it with `mysqld_safe --user=mysql &`;
# the OS root user logs in as the database root over the local socket (`mariadb`), and the service connects
# over TCP with the DB_* variables of .env.example once a matching account exists.
RUN test -d /var/lib/mysql/mysql
# The non-root agent (uid 1000, `node` in this image) can do the same: the data and socket directories are writable
# for any user, so `mysqld_safe --user=mysql &` also starts it unprivileged, and `mariadb` run as uid 1000 logs in
# over the local socket as an all-privileges account.
RUN set -eux; \
    install -d -m 0777 -o mysql -g root /run/mysqld; \
    (mysqld_safe --user=mysql >/dev/null 2>&1 &); \
    for i in $(seq 120); do mariadb-admin ping >/dev/null 2>&1 && break; sleep 0.5; done; \
    mariadb -e "CREATE USER 'node'@'localhost' IDENTIFIED VIA unix_socket; GRANT ALL PRIVILEGES ON *.* TO 'node'@'localhost' WITH GRANT OPTION"; \
    mariadb-admin shutdown; \
    while pgrep -x mariadbd >/dev/null; do sleep 0.5; done; \
    chmod -R a+rwX /var/lib/mysql
COPY --from=cache /opt/npm-cache/ /opt/npm-cache/
# COPY creates the target directory itself as 755; make it writable for the non-root agent as well.
RUN chmod a+rwx /opt/npm-cache
# The starting code with its dependencies installed, so the original service builds and runs as delivered; a
# pristine copy stays at /opt/original for side-by-side comparison.
COPY --from=cache /restore/base/ /workspace/
RUN cp -a /workspace /opt/original && chown -R 1000:1000 /opt/original
# Pin executable bits: packaging can drop the +x mode, which makes every script
# probe exit 126 and lets a checker pass vacuously.
RUN find /workspace /opt/original -type f \( -name '*.sh' -o -name 'entrypoint*' \) -not -path '*/node_modules/*' -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]

FROM environment
# The delivery is installed and run as this unprivileged account; it may write to the npm cache only.
RUN useradd --system --uid 10001 --create-home --shell /bin/bash delivery && chmod -R a+rwX /opt/npm-cache
# The original service (/workspace still holds the starting code with its dependencies) is built and run
# once, here, through the whole probe matrix against a seeded MariaDB database. Its normalised answers are
# stored root-only, and the original is locked away (root-only, dependencies removed), so at grade time it is
# never running and the delivery, run as `delivery`, can neither read, start nor proxy it.
COPY config.json test_outputs.py /opt/recorder/
RUN set -eux; \
    TASK_ORIGINAL=/workspace REWARDKIT_LOG_DIR=/tmp/record-logs python3 /opt/recorder/test_outputs.py --record; \
    mariadb-admin --protocol=socket shutdown; \
    rm -rf /tmp/record-logs /opt/recorder /workspace/node_modules /workspace/dist /opt/original; \
    chmod 700 /workspace /opt/recorded
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original (starting) code for the judge's before/after diff, kept root-only. /workspace is emptied: the
# delivery is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN cp -a /workspace /opt/original && rm -rf /workspace && mkdir /workspace
COPY . /tests/
RUN chmod 755 /tests/test.sh
