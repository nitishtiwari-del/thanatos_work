FROM docker.io/eclipse-temurin:17-jdk-jammy@sha256:51d32af96fb8a13ffbc96c719d7b05447a04ca69f314627d64050a64ecd13057

ENV DEBIAN_FRONTEND=noninteractive

ENV JAVA_HOME=/opt/java/openjdk
ENV GRADLE_HOME=/opt/gradle/gradle-8.12
ENV PATH=/opt/java/openjdk/bin:/opt/gradle/gradle-8.12/bin:$PATH

ENV FORGE_BUILD_TRACE=/logs/verifier/build.trace
RUN mkdir -p /logs/verifier

# The build trace exists only because the target build tool is wrapped here. An
# agent that controls this environment can suppress it, so C7-BUILD-ORDER is a
# recorded agent-side signal rather than a tamper-proof one.
RUN mv /opt/gradle/gradle-8.12/bin/gradle /opt/gradle/gradle-8.12/bin/gradle.real \
    && printf '%s\n' \
        '#!/bin/sh' \
        'printf "%s\t%s\n" "$0" "$*" >> "${FORGE_BUILD_TRACE:-/dev/null}"' \
        'exec /opt/gradle/gradle-8.12/bin/gradle.real "$@"' \
        > /opt/gradle/gradle-8.12/bin/gradle \
    && chmod 755 /opt/gradle/gradle-8.12/bin/gradle

WORKDIR /workspace

COPY workspace/ /workspace/

CMD ["/bin/sh"]
