FROM docker.io/eclipse-temurin:17-jdk-jammy@sha256:51d32af96fb8a13ffbc96c719d7b05447a04ca69f314627d64050a64ecd13057

ENV DEBIAN_FRONTEND=noninteractive

ENV JAVA_HOME=/opt/java/openjdk
ENV MAVEN_HOME=/usr/share/maven
ENV MAVEN_OPTS=-Dmaven.repo.local=/root/.m2/repository
ENV PATH=/opt/java/openjdk/bin:/usr/share/maven/bin:$PATH

WORKDIR /workspace

CMD ["/bin/sh"]
