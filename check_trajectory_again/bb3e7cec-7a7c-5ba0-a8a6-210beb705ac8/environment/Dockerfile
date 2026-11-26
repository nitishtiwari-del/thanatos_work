# Agent image: the upstream spring-boot-jwt repository at its base commit in /workspace, the Node 24
# runtime the migration targets, and an offline npm cache holding the packages the target service
# needs so the task can be built and run without network access.

# Only the base commit is fetched and .git is dropped, so later upstream history never reaches the
# agent; .github stays so its CI and Dependabot configuration can be migrated.
FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584 AS source
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates git && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/murraco/spring-boot-jwt.git
ARG COMMIT=a9d9b9bb6f7f2c27b0f060b9b5caf05e88b6d416
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git

# Offline npm cache: the packages the migrated Node service and its test suite depend on, plus every
# version they resolve to, pinned, so a later `npm ci`/`npm install` runs with --offline.
FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584 AS cache
ENV npm_config_cache=/opt/npm-cache
RUN set -eux; mkdir -p /tmp/seed; cd /tmp/seed; npm init -y >/dev/null 2>&1; \
    npm install --no-audit --no-fund --save \
      express@4.22.2 jsonwebtoken@9.0.3 bcryptjs@2.4.3 swagger-ui-express@5.0.1 supertest@7.2.2; \
    npm cache add \
      @noble/hashes@1.8.0 @paralleldrive/cuid2@2.3.1 @scarf/scarf@1.4.0 accepts@1.3.8 \
      array-flatten@1.1.1 asap@2.0.6 asynckit@0.4.0 bcryptjs@2.4.3 body-parser@1.20.6 \
      buffer-equal-constant-time@1.0.1 bytes@3.1.2 call-bind-apply-helpers@1.0.2 call-bound@1.0.4 \
      combined-stream@1.0.8 component-emitter@1.3.1 content-disposition@0.5.4 content-type@1.0.5 \
      cookie-signature@1.0.7 cookie-signature@1.2.2 cookie@0.7.2 cookiejar@2.1.4 debug@2.6.9 debug@4.4.3 \
      delayed-stream@1.0.0 depd@2.0.0 destroy@1.2.0 dezalgo@1.0.4 dunder-proto@1.0.1 \
      ecdsa-sig-formatter@1.0.11 ee-first@1.1.1 encodeurl@2.0.0 es-define-property@1.0.1 es-errors@1.3.0 \
      es-object-atoms@1.1.2 es-set-tostringtag@2.1.0 escape-html@1.0.3 etag@1.8.1 express@4.22.2 \
      fast-safe-stringify@2.1.1 finalhandler@1.3.2 form-data@4.0.6 formidable@3.5.4 forwarded@0.2.0 \
      fresh@0.5.2 function-bind@1.1.2 get-intrinsic@1.3.0 get-proto@1.0.1 gopd@1.2.0 has-symbols@1.1.0 \
      has-tostringtag@1.0.2 hasown@2.0.4 http-errors@2.0.1 iconv-lite@0.4.24 inherits@2.0.4 \
      ipaddr.js@1.9.1 jsonwebtoken@9.0.3 jwa@2.0.1 jws@4.0.1 lodash.includes@4.3.0 \
      lodash.isboolean@3.0.3 lodash.isinteger@4.0.4 lodash.isnumber@3.0.3 lodash.isplainobject@4.0.6 \
      lodash.isstring@4.0.1 lodash.once@4.1.1 math-intrinsics@1.1.0 media-typer@0.3.0 \
      merge-descriptors@1.0.3 methods@1.1.2 mime-db@1.52.0 mime-types@2.1.35 mime@1.6.0 mime@2.6.0 \
      ms@2.0.0 ms@2.1.3 negotiator@0.6.3 object-inspect@1.13.4 on-finished@2.4.1 once@1.4.0 \
      parseurl@1.3.3 path-to-regexp@0.1.13 proxy-addr@2.0.7 qs@6.15.3 range-parser@1.2.1 raw-body@2.5.3 \
      safe-buffer@5.2.1 safer-buffer@2.1.2 semver@7.8.5 send@0.19.2 serve-static@1.16.3 \
      setprototypeof@1.2.0 side-channel-list@1.0.1 side-channel-map@1.0.1 side-channel-weakmap@1.0.2 \
      side-channel@1.1.1 statuses@2.0.2 superagent@10.3.0 supertest@7.2.2 swagger-ui-dist@5.32.14 \
      swagger-ui-express@5.0.1 toidentifier@1.0.1 type-is@1.6.18 unpipe@1.0.0 utils-merge@1.0.1 \
      vary@1.1.2 wrappy@1.0.2; \
    rm -rf /tmp/seed

FROM node:24-bookworm@sha256:934240a162082fd8b8a2f90cd5114446443f1eba1c5378f6687167ca405e6584
ENV DEBIAN_FRONTEND=noninteractive NODE_ENV=production \
    npm_config_cache=/opt/npm-cache npm_config_offline=true npm_config_audit=false npm_config_fund=false
RUN apt-get update && apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux \
    && rm -rf /var/lib/apt/lists/*
COPY --from=cache /opt/npm-cache /opt/npm-cache
COPY --from=source /src/ /workspace/
RUN find /workspace -type f \( -name '*.sh' -o -name 'mvnw' \) -exec chmod 755 {} +
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
