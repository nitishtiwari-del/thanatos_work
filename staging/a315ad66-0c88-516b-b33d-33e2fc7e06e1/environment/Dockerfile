FROM thanatos-verify-java:latest AS toolchain

FROM docker.io/library/rust:1.77-bookworm@sha256:83101f6985c93e1e6501b3375de188ee3d2cbb89968bcc91611591f9f447bd42

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /opt/java/openjdk /opt/java/openjdk
COPY --from=toolchain /usr/share/maven /usr/share/maven
ENV JAVA_HOME=/opt/java/openjdk
ENV MAVEN_HOME=/usr/share/maven
ENV MAVEN_OPTS=-Dmaven.repo.local=/root/.m2/repository
ENV PATH=/opt/java/openjdk/bin:/usr/share/maven/bin:$PATH

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /usr/share/maven/bin/mvn /usr/share/maven/bin/mvn.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /usr/share/maven/bin/mvn.real "$@"' \
        > /usr/share/maven/bin/mvn \
    && chmod 755 /usr/share/maven/bin/mvn

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
