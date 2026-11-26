# Agent image for man-harmonica: upstream charmbracelet/harmonica at the task's base_commit in /workspace (a shallow
# clone of that one commit, clean, HEAD == base_commit), JDK 21 and Maven 3.9.9 from the pinned base, the Go 1.23.12
# toolchain (to run the original library, its tests and its examples), tmux, and offline caches: the Maven
# repository /opt/m2 (Maven's configured local repository, offline, with JUnit Jupiter 5.10.1 and the build, test,
# jar, install and Checkstyle plugins, with the site skin its report goal needs) and the Go module cache /opt/go with the examples' modules. Both caches live
# outside /root and are readable and writable by every user, so an agent that runs as a normal user can use them.

FROM golang:1.23.12@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS source
ARG REPO=https://github.com/charmbracelet/harmonica.git
ARG COMMIT=0ff76e405449b47bd60f1df4820d880081692d3c
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# Go modules the original examples need, so `go run ./particle` works offline in examples/.
FROM golang:1.23.12@sha256:167053a2bb901972bf2c1611f8f52c44d5fe7e762e5cab213708d82c421614db AS gomods
COPY --from=source /src/ /src/
RUN set -eux; cd /src/examples; go mod download; go build -o /dev/null ./particle ./spring/tui

# Maven repository for the Java build: a throwaway project that uses the cached plugin and JUnit versions.
FROM maven:3.9.9-eclipse-temurin-21@sha256:3a4ab3276a087bf276f79cae96b1af04f53731bec53fb2e651aca79e4b10211e AS m2
RUN set -eux; \
    mkdir -p /seed/src/main/java/seed /seed/src/test/java/seed; \
    printf '%s\n' 'package seed;' 'public final class Seed { public static int one() { return 1; } }' \
        > /seed/src/main/java/seed/Seed.java; \
    printf '%s\n' 'package seed;' 'import org.junit.jupiter.api.Test;' 'import org.junit.jupiter.params.ParameterizedTest;' \
        'import org.junit.jupiter.params.provider.ValueSource;' 'import static org.junit.jupiter.api.Assertions.assertEquals;' \
        'class SeedTest { @Test void one() { assertEquals(1, Seed.one()); }' \
        '  @ParameterizedTest @ValueSource(ints = {1}) void p(int v) { assertEquals(v, Seed.one()); } }' \
        > /seed/src/test/java/seed/SeedTest.java; \
    printf '%s\n' '<project xmlns="http://maven.apache.org/POM/4.0.0"><modelVersion>4.0.0</modelVersion>' \
        '<groupId>seed</groupId><artifactId>seed</artifactId><version>1</version>' \
        '<properties><maven.compiler.release>17</maven.compiler.release><project.build.sourceEncoding>UTF-8</project.build.sourceEncoding></properties>' \
        '<dependencies><dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><version>5.10.1</version><scope>test</scope></dependency></dependencies>' \
        '<build><plugins>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-compiler-plugin</artifactId><version>3.13.0</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-surefire-plugin</artifactId><version>3.2.5</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-jar-plugin</artifactId><version>3.4.1</version></plugin>' \
        '<plugin><groupId>org.apache.maven.plugins</groupId><artifactId>maven-checkstyle-plugin</artifactId><version>3.3.1</version></plugin>' \
        '</plugins></build></project>' > /seed/pom.xml; \
    cd /seed; \
    mvn -B -q -Dmaven.repo.local=/opt/m2 clean install checkstyle:check -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -Dmaven.repo.local=/opt/m2 checkstyle:check -Dcheckstyle.config.location=google_checks.xml -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -Dmaven.repo.local=/opt/m2 checkstyle:checkstyle -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -o -Dmaven.repo.local=/opt/m2 checkstyle:checkstyle -Dcheckstyle.failOnViolation=false; \
    mvn -B -q -o -Dmaven.repo.local=/opt/m2 clean verify; \
    rm -rf /opt/m2/seed

FROM maven:3.9.9-eclipse-temurin-21@sha256:3a4ab3276a087bf276f79cae96b1af04f53731bec53fb2e651aca79e4b10211e AS environment
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    GOPATH=/opt/go GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod GOTELEMETRY=off \
    PATH=/usr/local/go/bin:/opt/go/bin:/opt/java/openjdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    TERM=xterm-256color
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps tmux; \
    rm -rf /var/lib/apt/lists/*
COPY --from=source /usr/local/go/ /usr/local/go/
COPY --from=gomods /go/pkg/mod/ /opt/go/pkg/mod/
COPY --from=m2 /opt/m2/ /opt/m2/
RUN printf '%s\n' '<settings><localRepository>/opt/m2</localRepository><offline>true</offline></settings>' \
        > /usr/share/maven/conf/settings.xml \
    && chmod -R a+rwX /opt/m2 /opt/go /opt/go/pkg/mod
COPY --from=source /src/ /workspace/
RUN git config --system --add safe.directory /workspace
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
