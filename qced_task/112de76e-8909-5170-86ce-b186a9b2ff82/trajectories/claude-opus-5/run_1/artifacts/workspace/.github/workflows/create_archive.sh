#!/usr/bin/env bash

# Packages the command line tools built for one target into an archive.

set -o errexit -o nounset -o pipefail

TARGET="$1"

JSONNET_VERSION="v$(cargo metadata --format-version 1 --no-deps |
    sed -E -e 's/.*"name":"go-jsonnet","version":"([^"]+)".*/\1/')"

# GITHUB_REF is set by GH actions, see
# https://docs.github.com/en/actions/learn-github-actions/environment-variables#default-environment-variables

VERSION_SUFFIX=
if [[ ( "${GITHUB_REF_TYPE}" != 'branch' || "${GITHUB_REF_NAME}" != "prepare-release" ) &&
      ( "${GITHUB_REF_TYPE}" != 'tag' || "${GITHUB_REF_NAME}" != "${JSONNET_VERSION}" ) ]]; then
    >&2 echo 'WARNING: Jsonnet version in Cargo.toml does not match release ref. Adding commit suffix.'
    VERSION_SUFFIX="-${GITHUB_SHA:0:9}"
fi

ARCHIVE="go-jsonnet-${JSONNET_VERSION}${VERSION_SUFFIX}-${TARGET}.tar.gz"
tar -czf "${ARCHIVE}" -C "target/${TARGET}/release" jsonnet jsonnetfmt
ARCHIVE_SHA=$(shasum -a 256 "${ARCHIVE}" | awk '{print $1}')

echo "archive_sha256=${ARCHIVE_SHA}" >> "$GITHUB_OUTPUT"
echo "jsonnet_version=${JSONNET_VERSION}" >> "$GITHUB_OUTPUT"
echo "jsonnet_version_permanent=${JSONNET_VERSION}${VERSION_SUFFIX}" >> "$GITHUB_OUTPUT"
