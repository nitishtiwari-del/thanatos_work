FROM thanatos-verify-java:latest AS toolchain

FROM docker.io/library/rust:1.77-bookworm@sha256:83101f6985c93e1e6501b3375de188ee3d2cbb89968bcc91611591f9f447bd42

ENV DEBIAN_FRONTEND=noninteractive

COPY --from=toolchain /opt/java/openjdk /opt/java/openjdk
COPY --from=toolchain /usr/share/maven /usr/share/maven
ENV JAVA_HOME=/opt/java/openjdk
ENV MAVEN_HOME=/usr/share/maven
ENV MAVEN_OPTS=-Dmaven.repo.local=/root/.m2/repository
ENV PATH=/opt/java/openjdk/bin:/usr/share/maven/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
