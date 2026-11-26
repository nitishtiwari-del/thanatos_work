FROM node:20-bookworm-slim

ARG USERNAME=app
ARG USER_UID=1000
ARG USER_GID=$USER_UID

LABEL com.github.actions.name="Bump My Version" \
    com.github.actions.description="Bump version of a project." \
    com.github.actions.icon="chevrons-up" \
    com.github.actions.color="blue" \
    maintainer="@coordt" \
    org.opencontainers.image.authors="Calloway Project https://github.com/callowayproject" \
    org.opencontainers.image.created=2026-11-01T15:09:04Z \
    org.opencontainers.image.url=https://github.com/callowayproject/bump-my-version \
    org.opencontainers.image.documentation=https://callowayproject.github.io/bump-my-version \
    org.opencontainers.image.source=https://github.com/callowayproject/bump-my-version \
    org.opencontainers.image.version=1.8.1 \
    org.opencontainers.image.licenses=MIT

RUN apt-get update \
    && apt-get install --no-install-recommends --yes git \
    && rm -rf /var/lib/apt/lists/*

# Add a non-root user and group, reusing the ones the base image may provide.
RUN (getent group $USER_GID || groupadd --gid $USER_GID $USERNAME) \
    && (getent passwd $USER_UID || useradd --uid $USER_UID --gid $USER_GID -m $USERNAME)

WORKDIR /app
COPY package.json /app/package.json
COPY bin /app/bin
COPY src /app/src

# No dependencies to install: the command runs on the Node standard library only.
RUN npm install --global /app

USER $USER_UID
WORKDIR /project

ENTRYPOINT ["bump-my-version"]
