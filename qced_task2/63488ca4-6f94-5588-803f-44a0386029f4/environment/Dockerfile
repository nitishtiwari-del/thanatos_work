# Starting code: upstream cdimascio/dotenv-java at the task's base_commit, with its git history cut to that one commit
# (HEAD == base_commit, clean tree), so later upstream history never reaches the agent. Node.js 22 comes from the pinned
# base image; the target needs no npm packages, so the image works offline. There is deliberately no JDK in this image.
FROM node@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/cdimascio/dotenv-java.git
ARG COMMIT=f96c2ecd95994f8af7b73924404dfdab734e4f03
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

FROM node@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_OFFLINE=true NPM_CONFIG_UPDATE_NOTIFIER=false
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*; \
    test "$(node --version)" = "v22.23.2"; \
    ! command -v java
COPY --from=source /src/ /workspace/
RUN chmod -R a+rwX /workspace && git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
