# Verifier image for the java-html-sanitizer Java to Go migration (Harbor 0.24 separate verifier); it bundles tests/ at
# /tests. Grading is differential: while this image is built, the original library (the base commit built with Maven
# 3.9.11 on JDK 21, run through reference/HtmlSanitizeCli.java, the same reference command line the agent image has
# at /opt/reference) sanitizes every corpus case of config.json in three separate JVMs (grader/Record.java), and
# grader/merge_recordings.py keeps its stdout, stderr and exit status per case in /opt/expected.json, readable by root
# only, marking the cases on which the runs disagree as unstable. Java is not part of the final image. At grading time
# the delivered command is built and run as the unprivileged user `grader` (uid 1000) in the same case directories;
# JVM-family command names are traps that record any call.
# The agent never runs here: Harbor uploads the agent's /workspace afterwards.
ARG BASE_SHA=5bd41a32f6f8a85ea9329335e8182727f17e7d56
ARG BASE_TREE=21e06d88c542a758486a81422b7a600baeb1dba9
ARG CANONICAL_REPO_URL=https://github.com/OWASP/java-html-sanitizer

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /src
RUN git init -q . \
 && git fetch --depth=1 --no-tags "$CANONICAL_REPO_URL" "$BASE_SHA" \
 && test "$(git rev-parse FETCH_HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'FETCH_HEAD^{tree}')" = "$BASE_TREE" \
 && mkdir -p /out/repo \
 && git -c core.autocrlf=false archive --format=tar FETCH_HEAD | tar -xf - -C /out/repo

# The grader sources (the corpus, the reference command line, the recorder and the merge step) are the
# source_files of config.json.
FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS sources
COPY config.json /grader/config.json
RUN python3 -c 'import json, pathlib; c = json.loads(pathlib.Path("/grader/config.json").read_text()); [(pathlib.Path("/grader", p).parent.mkdir(parents=True, exist_ok=True), pathlib.Path("/grader", p).write_text(s, encoding="utf-8")) for p, s in c["source_files"].items()]'

# The oracle: the base commit's Maven reactor built (tests compiled, not run) with Maven 3.9.11 on Temurin JDK 21 (ECR
# Public mirror of the Docker official image). Each recording is a separate JVM.
FROM public.ecr.aws/docker/library/maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS reference
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /out/repo/ /ref/
WORKDIR /ref
RUN mvn -B -q -DskipTests -Dmaven.javadoc.skip=true -Dspotbugs.skip=true -Dgpg.skip=true -Dinvoker.skip=true install
COPY --from=sources /grader/ /grader/
RUN cp=/ref/owasp-java-html-sanitizer/target/owasp-java-html-sanitizer-20261011.1.jar:/ref/examples/target/examples-20261011.1.jar \
 && javac --release 17 -Xlint:-options -cp "$cp" -d /grader/classes \
      /grader/reference/HtmlSanitizeCli.java /grader/grader/Record.java \
 && mkdir -p /rec \
 && for run in 1 2 3; do \
      CASE_ROOT=/tmp/ohsn-cases java -cp "$cp:/grader/classes" Record /grader/corpus/cases.json "/rec/run-$run.json" \
        || exit 1; \
      find /tmp/ohsn-cases -mindepth 1 -delete; \
    done \
 && test -s /rec/run-3.json

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258 AS recordings
COPY --from=reference /rec/ /rec/
COPY --from=sources /grader/grader/merge_recordings.py /merge_recordings.py
RUN python3 /merge_recordings.py /opt/expected.json /rec/run-1.json /rec/run-2.json /rec/run-3.json

FROM golang:1.23.12-bookworm@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS go

FROM python:3.12-slim-bookworm@sha256:34386ef0cb081344d7ec1c103ba398e6e9f64e9ab3a1509accc92a4e24a07258
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1
RUN rm -f /etc/apt/sources.list.d/* \
 && printf '%s\n' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian/20261015T000000Z bookworm main' \
      'deb [check-valid-until=no] http://snapshot.debian.org/archive/debian-security/20261015T000000Z bookworm-security main' \
      > /etc/apt/sources.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends git=1:2.39.5-0+deb12u3 git-man=1:2.39.5-0+deb12u3 \
      procps=2:4.0.2-3 curl=7.88.1-10+deb12u15 libcurl4=7.88.1-10+deb12u15 ca-certificates=20250419~deb12u1 \
 && find /var/lib/apt/lists -mindepth 1 -delete \
 && setpriv --version > /dev/null
COPY --from=go /usr/local/go /usr/local/go
COPY --from=recordings /opt/expected.json /opt/expected.json
# The delivered build and command run as `grader` (uid 1000); the recordings and /tests stay root-only.
# JVM-family command names are traps: no JDK is installed here, and any call by the delivered build or command is
# recorded in /var/lib/java-trap (the work handed to the original Java is an absent migration).
RUN useradd --uid 1000 --create-home --shell /bin/bash grader \
 && chown root:root /opt/expected.json && chmod 600 /opt/expected.json \
 && mkdir -p /var/lib/java-trap /opt/java-trap/bin /opt/java/openjdk/bin && chmod 1733 /var/lib/java-trap \
 && for n in java javac javaw jshell jar jrunscript jdeps jlink jpackage mvn mvnw gradle gradlew kotlin kotlinc scala groovy jbang; do \
      printf '#!/bin/sh\n: > "/var/lib/java-trap/$(id -u).$$.%s"\necho "%s: a JVM is not available to the delivery" >&2\nexit 127\n' "$n" "$n" > "/opt/java-trap/bin/$n" \
      && chmod 755 "/opt/java-trap/bin/$n" && cp "/opt/java-trap/bin/$n" "/usr/local/bin/$n"; \
    done \
 && cp /opt/java-trap/bin/java /opt/java-trap/bin/javac /opt/java-trap/bin/jshell /opt/java/openjdk/bin/ \
 && /usr/local/go/bin/go version \
 && find / -xdev -type f -perm /6000 -exec chmod a-s {} +
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original repository at the base commit: the original side of the judge's before/after diff. /workspace is
# emptied: the delivery is uploaded there, and a missing upload must grade as an empty delivery.
COPY --from=fetch /out/repo/ /opt/original/
RUN chmod -R go-rwx /opt/original && mkdir -p /workspace
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /tests
CMD ["/bin/bash"]
