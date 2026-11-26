# Agent image for man-linkfinder: the upstream LinkFinder (Python) at its base commit in /workspace, with Node.js 22
# and an offline npm cache so the JavaScript port can be built and its one runtime dependency installed without a
# network. python3 runs the original for comparison; the basic tools match the harness requirements.

# Starting code: upstream LinkFinder at the task's base_commit, git history cut to that commit.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a AS source
ARG REPO=https://github.com/GerbenJavado/LinkFinder.git
ARG COMMIT=1debac5dace4724fd6187c06f133578dae51c86f
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    git -C /src -c gc.reflogExpire=now reflog expire --all; \
    test -z "$(git -C /src status --porcelain)"

# Node.js 22 (the target runtime, from the base image), python3 (Debian bookworm, runs the original for comparison)
# and the basic tools. An offline npm cache carries js-beautify 2.0.3, the one dependency the JavaScript port needs.
FROM node:22-bookworm@sha256:0557ac14e0d45d02ed563067b82856ca5e7aa3437fa28d98d4350ea9c3d9494a
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 NPM_CONFIG_UPDATE_NOTIFIER=false
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-pip git curl ca-certificates bash procps tmux \
    && rm -rf /var/lib/apt/lists/*
# Prime an offline npm cache with js-beautify 2.0.3 and its dependency tree. `npm ci` on a pinned lockfile caches the
# exact tarballs a lockfile install needs; `npm install` without a lockfile also caches the registry metadata, so a
# fresh package.json resolves and installs with `npm install --offline` too. Both seed projects are written here and
# removed in the same step. The cache is writable by every user, since npm writes its index and logs there.
RUN <<'SEED'
set -eu
mkdir -p /opt/npm-seed /opt/npm-seed-ranges
cat > /opt/npm-seed/package.json <<'JSON'
{
  "name": "linkfinder-js",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "js-beautify": "2.0.3"
  }
}
JSON
cat > /opt/npm-seed/package-lock.json <<'JSON'
{
  "name": "linkfinder-js",
  "version": "1.0.0",
  "lockfileVersion": 3,
  "requires": true,
  "packages": {
    "": {
      "name": "linkfinder-js",
      "version": "1.0.0",
      "license": "MIT",
      "dependencies": {
        "js-beautify": "2.0.3"
      },
      "bin": {
        "linkfinder": "linkfinder.js"
      },
      "engines": {
        "node": "22.x"
      }
    },
    "node_modules/@one-ini/wasm": {
      "version": "0.2.1",
      "resolved": "https://registry.npmjs.org/@one-ini/wasm/-/wasm-0.2.1.tgz",
      "integrity": "sha512-TUqERXGNTifZ9y2g3wPxQrw3HpHv/02DsW3D90T9x0hhonrL1ZqpSmNrU2XkoIq0fP1N6gZfVQzy2Fw1ZvGBNg==",
      "license": "MIT"
    },
    "node_modules/abbrev": {
      "version": "5.0.0",
      "resolved": "https://registry.npmjs.org/abbrev/-/abbrev-5.0.0.tgz",
      "integrity": "sha512-/XrFJgzQQQHpti1raDJC6m4ws6aNktmjBlhk8Fdlk7LwCEuDoieEJJY9OFHjfiFJFFRM2tK+Ky/IsfbbmlMu1w==",
      "license": "ISC",
      "engines": {
        "node": "^22.22.2 || ^24.15.0 || >=26.0.0"
      }
    },
    "node_modules/balanced-match": {
      "version": "4.0.4",
      "resolved": "https://registry.npmjs.org/balanced-match/-/balanced-match-4.0.4.tgz",
      "integrity": "sha512-BLrgEcRTwX2o6gGxGOCNyMvGSp35YofuYzw9h1IMTRmKqttAZZVU67bdb9Pr2vUHA8+j3i2tJfjO6C6+4myGTA==",
      "license": "MIT",
      "engines": {
        "node": "18 || 20 || >=22"
      }
    },
    "node_modules/brace-expansion": {
      "version": "5.0.12",
      "resolved": "https://registry.npmjs.org/brace-expansion/-/brace-expansion-5.0.12.tgz",
      "integrity": "sha512-YovQ3rzhaLMIrDjNDMkNS01tea93qhEhG5xy8f6+R0l+dw3Ki+5sCoIoI942iuLZTHWogWktgwVDhU09iNEimQ==",
      "license": "MIT",
      "dependencies": {
        "balanced-match": "^4.0.2"
      },
      "engines": {
        "node": "20 || >=22"
      }
    },
    "node_modules/commander": {
      "version": "14.0.3",
      "resolved": "https://registry.npmjs.org/commander/-/commander-14.0.3.tgz",
      "integrity": "sha512-H+y0Jo/T1RZ9qPP4Eh1pkcQcLRglraJaSLoyOtHxu6AapkjWVCy2Sit1QQ4x3Dng8qDlSsZEet7g5Pq06MvTgw==",
      "license": "MIT",
      "engines": {
        "node": ">=20"
      }
    },
    "node_modules/config-chain": {
      "version": "1.1.13",
      "resolved": "https://registry.npmjs.org/config-chain/-/config-chain-1.1.13.tgz",
      "integrity": "sha512-qj+f8APARXHrM0hraqXYb2/bOVSV4PvJQlNZ/DVj0QrmNM2q2euizkeuVckQ57J+W0mRH6Hvi+k50M4Jul2VRQ==",
      "license": "MIT",
      "dependencies": {
        "ini": "^1.3.4",
        "proto-list": "~1.2.1"
      }
    },
    "node_modules/editorconfig": {
      "version": "3.0.2",
      "resolved": "https://registry.npmjs.org/editorconfig/-/editorconfig-3.0.2.tgz",
      "integrity": "sha512-T0ix8GhtxyKVfUFEcvdNDt3YGqlwkFHbD4/5bgFUDgFmxhI/cSRAeJ87/Sz//Cq8Eam6JX/e23RkoFO71P7aAA==",
      "license": "MIT",
      "dependencies": {
        "@one-ini/wasm": "0.2.1",
        "commander": "^14.0.3",
        "minimatch": "~10.2.4",
        "semver": "^7.7.4"
      },
      "bin": {
        "editorconfig": "bin/editorconfig"
      },
      "engines": {
        "node": ">=20"
      }
    },
    "node_modules/glob": {
      "version": "13.0.6",
      "resolved": "https://registry.npmjs.org/glob/-/glob-13.0.6.tgz",
      "integrity": "sha512-Wjlyrolmm8uDpm/ogGyXZXb1Z+Ca2B8NbJwqBVg0axK9GbBeoS7yGV6vjXnYdGm6X53iehEuxxbyiKp8QmN4Vw==",
      "license": "BlueOak-1.0.0",
      "dependencies": {
        "minimatch": "^10.2.2",
        "minipass": "^7.1.3",
        "path-scurry": "^2.0.2"
      },
      "engines": {
        "node": "18 || 20 || >=22"
      },
      "funding": {
        "url": "https://github.com/sponsors/isaacs"
      }
    },
    "node_modules/ini": {
      "version": "1.3.8",
      "resolved": "https://registry.npmjs.org/ini/-/ini-1.3.8.tgz",
      "integrity": "sha512-JV/yugV2uzW5iMRSiZAyDtQd+nxtUnjeLt0acNdw98kKLrvuRVyB80tsREOE7yvGVgalhZ6RNXCmEHkUKBKxew==",
      "license": "ISC"
    },
    "node_modules/js-beautify": {
      "version": "2.0.3",
      "resolved": "https://registry.npmjs.org/js-beautify/-/js-beautify-2.0.3.tgz",
      "integrity": "sha512-cyFbh3tkPhknnTD/0bLf0T0yy2ZIbqL05mttzbt4y1Zfr7NxqXQZ62dkBLKs3oHH/lpjmDRAnciJiSUyOy8XwQ==",
      "license": "MIT",
      "dependencies": {
        "config-chain": "^1.1.13",
        "editorconfig": "^3.0.2",
        "glob": "^13.0.6",
        "js-cookie": "^3.0.8",
        "nopt": "^10.0.1"
      },
      "bin": {
        "css-beautify": "js/bin/css-beautify.js",
        "html-beautify": "js/bin/html-beautify.js",
        "js-beautify": "js/bin/js-beautify.js"
      },
      "engines": {
        "node": ">=14"
      }
    },
    "node_modules/js-cookie": {
      "version": "3.0.8",
      "resolved": "https://registry.npmjs.org/js-cookie/-/js-cookie-3.0.8.tgz",
      "integrity": "sha512-yeJd4aNAdYZQjaon2bpD/Gb0B/omw7HQOsynXXcOiWVCacbBcPlgn8S/d1X6blFSaHao7ozqtW7NZW19xpCtIw==",
      "license": "MIT"
    },
    "node_modules/lru-cache": {
      "version": "11.5.3",
      "resolved": "https://registry.npmjs.org/lru-cache/-/lru-cache-11.5.3.tgz",
      "integrity": "sha512-U4N8FgzmWxc8k1VH8Kr6lQg18U7Fjvby6wXHVRX/ZZ7IwWbRMgrRbP0Wrb5q5NVinryp4SQampHKdvtecItxUg==",
      "license": "BlueOak-1.0.0",
      "engines": {
        "node": "20 || >=22"
      }
    },
    "node_modules/minimatch": {
      "version": "10.2.6",
      "resolved": "https://registry.npmjs.org/minimatch/-/minimatch-10.2.6.tgz",
      "integrity": "sha512-vpLQEs+VLCr1nU0BXS07maYoFwlDAH0gngQuuttxIwutDFEMHq2blX+8vpgxDdK3J1PwjCJiep77OitTZ4Ll1A==",
      "license": "BlueOak-1.0.0",
      "dependencies": {
        "brace-expansion": "^5.0.8"
      },
      "engines": {
        "node": "18 || 20 || >=22"
      },
      "funding": {
        "url": "https://github.com/sponsors/isaacs"
      }
    },
    "node_modules/minipass": {
      "version": "7.1.3",
      "resolved": "https://registry.npmjs.org/minipass/-/minipass-7.1.3.tgz",
      "integrity": "sha512-tEBHqDnIoM/1rXME1zgka9g6Q2lcoCkxHLuc7ODJ5BxbP5d4c2Z5cGgtXAku59200Cx7diuHTOYfSBD8n6mm8A==",
      "license": "BlueOak-1.0.0",
      "engines": {
        "node": ">=16 || 14 >=14.17"
      }
    },
    "node_modules/nopt": {
      "version": "10.0.1",
      "resolved": "https://registry.npmjs.org/nopt/-/nopt-10.0.1.tgz",
      "integrity": "sha512-df3sBr/6ax9hSGuC3CspvLlbnX8cP5L5nZwXF8cGN8l0zSWR6BvzmQ6jPUKjvo6+/xdpkNvEcucBNUdBeeV13g==",
      "license": "ISC",
      "dependencies": {
        "abbrev": "^5.0.0"
      },
      "bin": {
        "nopt": "bin/nopt.js"
      },
      "engines": {
        "node": "^22.22.2 || ^24.15.0 || >=26.0.0"
      }
    },
    "node_modules/path-scurry": {
      "version": "2.0.2",
      "resolved": "https://registry.npmjs.org/path-scurry/-/path-scurry-2.0.2.tgz",
      "integrity": "sha512-3O/iVVsJAPsOnpwWIeD+d6z/7PmqApyQePUtCndjatj/9I5LylHvt5qluFaBT3I5h3r1ejfR056c+FCv+NnNXg==",
      "license": "BlueOak-1.0.0",
      "dependencies": {
        "lru-cache": "^11.0.0",
        "minipass": "^7.1.2"
      },
      "engines": {
        "node": "18 || 20 || >=22"
      },
      "funding": {
        "url": "https://github.com/sponsors/isaacs"
      }
    },
    "node_modules/proto-list": {
      "version": "1.2.4",
      "resolved": "https://registry.npmjs.org/proto-list/-/proto-list-1.2.4.tgz",
      "integrity": "sha512-vtK/94akxsTMhe0/cbfpR+syPuszcuwhqVjJq26CuNDgFGj682oRBXOP5MJpv2r7JtE8MsiepGIqvvOTBwn2vA==",
      "license": "ISC"
    },
    "node_modules/semver": {
      "version": "7.8.5",
      "resolved": "https://registry.npmjs.org/semver/-/semver-7.8.5.tgz",
      "integrity": "sha512-Y7/KDsb8LjooZpwaqGyulO6DQlksgCncchHGk+sZIY4SBvUocMBEFH5Ur1fI4dV+Jvl0w6cjvucaIi40puRioA==",
      "license": "ISC",
      "bin": {
        "semver": "bin/semver.js"
      },
      "engines": {
        "node": ">=10"
      }
    }
  }
}
JSON
cat > /opt/npm-seed-ranges/package.json <<'JSON'
{
  "name": "linkfinder-js-ranges",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "js-beautify": "2.0.3"
  }
}
JSON
cd /opt/npm-seed
npm ci --cache /opt/npm-cache --prefer-online --ignore-scripts >/dev/null 2>&1
cd /opt/npm-seed-ranges
npm install --cache /opt/npm-cache --prefer-online --ignore-scripts --no-audit --no-fund >/dev/null 2>&1
npm view --cache /opt/npm-cache js-beautify@2.0.3 version >/dev/null 2>&1
rm -rf /opt/npm-seed /opt/npm-seed-ranges
SEED
ENV npm_config_cache=/opt/npm-cache
RUN npm config set cache /opt/npm-cache --global && chmod -R a+rwX /opt/npm-cache
COPY --from=source --chown=1000:1000 /src/ /workspace/
RUN git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
