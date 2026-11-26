# Verifier image for the RealWorld Spring Boot 2.6 -> Micronaut 4 migration (Harbor 0.24 separate verifier). Harbor
# builds it from tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at
# /tests. The stages `fetch` and `deps` repeat environment/Dockerfile (the base tree, JDK 17, the Gradle 7.4
# distribution and the offline Gradle user home, the original service jar), so this image builds from public sources
# alone. Keep them in sync with environment/Dockerfile. The agent never runs here: Harbor uploads the agent's
# /workspace after the agent finishes ([[artifacts]]).
ARG BASE_SHA=ee17e31aafe733d98c4853c8b9a74d7f2f6c924a
ARG BASE_TREE=3938658872ad216fe45033f4698c66febd80be76
ARG BASE_TAR_SHA256=b97b3e9f9a35868d0b0487eff598f8d352dbd04f382c746e66d5b49bc33f004f
ARG CANONICAL_REPO_URL=https://github.com/gothinkster/spring-boot-realworld-example-app

FROM --platform=$BUILDPLATFORM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS fetch
ARG BASE_SHA
ARG BASE_TREE
ARG BASE_TAR_SHA256
ARG CANONICAL_REPO_URL
SHELL ["/bin/sh", "-o", "pipefail", "-c"]
WORKDIR /src
RUN git init -q . \
 && git fetch --depth=1 --no-tags "$CANONICAL_REPO_URL" "$BASE_SHA" \
 && test "$(git rev-parse FETCH_HEAD)" = "$BASE_SHA" \
 && test "$(git rev-parse 'FETCH_HEAD^{tree}')" = "$BASE_TREE" \
 && printf '%s\n' '* -text -eol -ident -filter -working-tree-encoding -export-subst -export-ignore' > "$(git rev-parse --git-dir)/info/attributes" \
 && git -c core.autocrlf=false -c tar.umask=0022 archive --format=tar --prefix=workspace/ -o /base.tar FETCH_HEAD \
 && printf '%s  %s\n' "$BASE_TAR_SHA256" /base.tar | sha256sum -c - \
 && mkdir -p /out \
 && tar -xf /base.tar -C /out \
 && rm -f /base.tar "$(git rev-parse --git-dir)/FETCH_HEAD" \
 && mv /src/.git /out/workspace/.git \
 && cd /out/workspace \
 && git update-ref refs/heads/main "$BASE_SHA" \
 && git symbolic-ref HEAD refs/heads/main \
 && git read-tree HEAD \
 && test "$(git rev-parse HEAD)" = "$BASE_SHA" \
 && test -z "$(git status --porcelain --untracked-files=all)"

# The offline Gradle user home: the Gradle 7.4 wrapper distribution, the base build (with its tests and the DGS code
# generator) and a throwaway Micronaut project that resolves the platform modules, annotation processors, test
# libraries and the Spotless formatter. Network is used here only.
FROM eclipse-temurin:17-jdk-noble@sha256:78dde986267ae7cac62fe7ef624c2a5cee2036b6822933d39fd3870618b91526 AS deps
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV GRADLE_USER_HOME=/build/gradle-home GRADLE_OPTS="-Xmx1536m -Dorg.gradle.daemon=false -Dorg.gradle.internal.repository.max.retries=12 -Dorg.gradle.internal.repository.initial.backoff=2000 -Dorg.gradle.internal.http.connectionTimeout=120000 -Dorg.gradle.internal.http.socketTimeout=120000"
COPY --from=fetch /out/workspace /build/base
COPY <<'SEED' /build/seed/cache-all.gradle
allprojects {
    tasks.register('cacheAll') {
        def resolvable = project.configurations.findAll { it.canBeResolved }
        doLast {
            resolvable.each { configuration ->
                configuration.incoming.artifactView { lenient = true }.files.files
            }
        }
    }
}
SEED
COPY <<'SEED' /build/seed/port/settings.gradle
rootProject.name = 'realworld'
SEED
COPY <<'SEED' /build/seed/port/gradle.properties
org.gradle.jvmargs=--add-exports=jdk.compiler/com.sun.tools.javac.api=ALL-UNNAMED \
  --add-exports=jdk.compiler/com.sun.tools.javac.code=ALL-UNNAMED \
  --add-exports=jdk.compiler/com.sun.tools.javac.file=ALL-UNNAMED \
  --add-exports=jdk.compiler/com.sun.tools.javac.parser=ALL-UNNAMED \
  --add-exports=jdk.compiler/com.sun.tools.javac.tree=ALL-UNNAMED \
  --add-exports=jdk.compiler/com.sun.tools.javac.util=ALL-UNNAMED
SEED
COPY <<'SEED' /build/seed/port/build.gradle
plugins {
    id 'java'
    id 'application'
    id "com.diffplug.spotless" version "6.2.1"
}

sourceCompatibility = '17'
targetCompatibility = '17'

spotless {
    java {
        target 'src/**/*.java'
        googleJavaFormat()
    }
}

repositories {
    mavenCentral()
}

def micronautPlatform = 'io.micronaut.platform:micronaut-platform:4.10.22'

configurations {
    extras
}

dependencies {
    annotationProcessor 'org.projectlombok:lombok:1.18.42'
    annotationProcessor platform(micronautPlatform)
    annotationProcessor 'io.micronaut:micronaut-inject-java'
    annotationProcessor 'io.micronaut.validation:micronaut-validation-processor'
    annotationProcessor 'io.micronaut.serde:micronaut-serde-processor'
    annotationProcessor 'io.micronaut:micronaut-http-validation'
    compileOnly 'org.projectlombok:lombok:1.18.42'

    implementation platform(micronautPlatform)
    implementation 'io.micronaut:micronaut-http-server-netty'
    implementation 'io.micronaut:micronaut-jackson-databind'
    implementation 'io.micronaut.sql:micronaut-jdbc-hikari'
    implementation 'org.hibernate.validator:hibernate-validator:8.0.2.Final'
    implementation 'org.mybatis:mybatis:3.5.9'
    implementation('org.flywaydb:flyway-core') { version { strictly '8.0.5' } }
    implementation('com.graphql-java:graphql-java') { version { strictly '17.3' } }
    implementation('io.jsonwebtoken:jjwt-api') { version { strictly '0.11.2' } }
    runtimeOnly('io.jsonwebtoken:jjwt-impl') { version { strictly '0.11.2' } }
    runtimeOnly('io.jsonwebtoken:jjwt-jackson') { version { strictly '0.11.2' } }
    implementation 'joda-time:joda-time:2.10.13'
    implementation 'org.xerial:sqlite-jdbc:3.36.0.3'
    implementation 'org.mindrot:jbcrypt:0.4'
    runtimeOnly 'ch.qos.logback:logback-classic'
    runtimeOnly 'org.yaml:snakeyaml'

    testAnnotationProcessor 'org.projectlombok:lombok:1.18.42'
    testAnnotationProcessor platform(micronautPlatform)
    testAnnotationProcessor 'io.micronaut:micronaut-inject-java'
    testCompileOnly 'org.projectlombok:lombok:1.18.42'
    testImplementation 'io.micronaut.test:micronaut-test-junit5'
    testImplementation 'io.micronaut.test:micronaut-test-rest-assured'
    testImplementation 'io.micronaut:micronaut-http-client'
    testImplementation 'org.junit.jupiter:junit-jupiter-api'
    testImplementation 'org.junit.jupiter:junit-jupiter-params'
    testImplementation 'org.mockito:mockito-core'
    testImplementation 'org.mockito:mockito-junit-jupiter'
    testImplementation 'org.hamcrest:hamcrest'
    testImplementation 'org.assertj:assertj-core'
    testImplementation 'io.rest-assured:rest-assured:4.5.1'
    testImplementation 'io.rest-assured:json-path:4.5.1'
    testRuntimeOnly 'org.junit.jupiter:junit-jupiter-engine'
    testRuntimeOnly 'org.junit.platform:junit-platform-launcher'

    // Further Micronaut modules a port may choose (each resolved with the platform's own versions).
    extras platform(micronautPlatform)
    extras 'io.micronaut:micronaut-runtime'
    extras 'io.micronaut:micronaut-http-client'
    extras 'io.micronaut:micronaut-management'
    extras 'io.micronaut:micronaut-jackson-databind'
    extras 'io.micronaut.validation:micronaut-validation'
    extras 'io.micronaut.serde:micronaut-serde-jackson'
    extras 'io.micronaut.security:micronaut-security'
    extras 'io.micronaut.security:micronaut-security-jwt'
    extras 'io.micronaut.security:micronaut-security-annotations'
    extras 'io.micronaut.sql:micronaut-jdbc-hikari'
    extras 'io.micronaut.flyway:micronaut-flyway'
    extras 'io.micronaut.graphql:micronaut-graphql'
    extras 'io.micronaut.reactor:micronaut-reactor'
    extras 'io.micronaut.test:micronaut-test-junit5'
    extras 'io.micronaut.test:micronaut-test-rest-assured'
    extras 'org.flywaydb:flyway-core'
    extras 'com.graphql-java:graphql-java'
    extras 'ch.qos.logback:logback-classic'
    extras 'org.yaml:snakeyaml'
}

application {
    mainClass = 'seed.Application'
}

tasks.withType(JavaCompile).configureEach {
    options.encoding = 'UTF-8'
    options.compilerArgs.add('-parameters')
}

tasks.named('test') {
    useJUnitPlatform()
}
SEED
COPY <<'SEED' /build/seed/port/src/main/java/seed/Application.java
package seed;

import io.micronaut.http.annotation.Controller;
import io.micronaut.http.annotation.Get;
import io.micronaut.runtime.Micronaut;
import jakarta.validation.constraints.NotBlank;
import lombok.Value;

@Controller("/seed")
public class Application {
  public static void main(String[] args) {
    Micronaut.run(Application.class, args);
  }

  @Get
  public Answer get() {
    return new Answer("seed");
  }

  @Value
  public static class Answer {
    @NotBlank String name;
  }
}
SEED
COPY <<'SEED' /build/seed/port/src/test/java/seed/ApplicationTest.java
package seed;

import static org.junit.jupiter.api.Assertions.assertTrue;

import io.micronaut.runtime.server.EmbeddedServer;
import io.micronaut.test.extensions.junit5.annotation.MicronautTest;
import jakarta.inject.Inject;
import org.junit.jupiter.api.Test;

@MicronautTest
public class ApplicationTest {
  @Inject EmbeddedServer server;

  @Test
  public void starts() {
    assertTrue(server.isRunning());
  }
}
SEED
WORKDIR /build/base
RUN ./gradlew --no-daemon -q -I /build/seed/cache-all.gradle bootJar testClasses cacheAll \
 && cp build/libs/base-0.0.1-SNAPSHOT.jar /build/realworld-original.jar \
 && rm -rf build .gradle \
 && cp -a gradlew gradle /build/seed/port/ \
 && cd /build/seed/port \
 && ./gradlew --no-daemon -q -I /build/seed/cache-all.gradle spotlessApply installDist test cacheAll \
 && rm -rf /build/gradle-home/daemon /build/gradle-home/.tmp /build/gradle-home/caches/journal-1/file-access.bin \
 && find /build/gradle-home -name '*.lock' -delete \
 && test -s /build/realworld-original.jar

FROM eclipse-temurin:17-jdk-noble@sha256:78dde986267ae7cac62fe7ef624c2a5cee2036b6822933d39fd3870618b91526
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 LANG=C.UTF-8
RUN apt-get update \
 && apt-get install -y --no-install-recommends git python3 procps \
 && rm -rf /var/lib/apt/lists/* \
 && userdel --remove ubuntu \
 && groupadd --gid 1000 agent \
 && useradd --uid 1000 --gid 1000 --home-dir /home/agent --create-home --shell /bin/bash agent \
 && mkdir /workspace
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time (python3 is 3.12).
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The delivery is built, tested and run as agent (uid 1000) with the same offline Gradle user home as the task image.
COPY --from=deps --chown=1000:1000 /build/gradle-home /home/agent/.gradle
COPY --chown=1000:1000 <<'INIT' /home/agent/.gradle/init.d/offline.gradle
gradle.startParameter.offline = true
INIT
COPY --from=deps /build/realworld-original.jar /opt/original/realworld-original.jar
COPY . /tests/
RUN chmod 755 /tests/test.sh
# Record the original over the corpus (twice, must agree) into a root-only directory, then replace the original
# runtime with traps that record each call in /var/lib/original-trap: the jar at its task-image path becomes a jar
# whose main class only records the call, and `run-original` (first on the PATH of the delivered build, tests and
# services, and at /usr/local/bin) does the same.
COPY <<'JAVA' /opt/original-trap/src/Trap.java
import java.nio.file.Files;
import java.nio.file.Path;

public final class Trap {
  public static void main(String[] args) throws Exception {
    long pid = ProcessHandle.current().pid();
    Files.createFile(Path.of("/var/lib/original-trap", System.getProperty("user.name") + "." + pid + ".jar"));
    System.err.println("realworld-original.jar: the original service is not available to the delivery");
    System.exit(127);
  }
}
JAVA
RUN set -eux; \
    nice -n 19 python3 -I /tests/test_outputs.py --record; \
    rm -f /opt/original/realworld-original.jar; \
    mkdir -p /var/lib/original-trap /opt/original-trap/bin /opt/original-trap/classes; \
    chmod 1733 /var/lib/original-trap; \
    javac -d /opt/original-trap/classes /opt/original-trap/src/Trap.java; \
    printf 'Main-Class: Trap\n' > /opt/original-trap/manifest.txt; \
    jar cfm /opt/original/realworld-original.jar /opt/original-trap/manifest.txt -C /opt/original-trap/classes .; \
    printf '#!/bin/sh\n: > "/var/lib/original-trap/$(id -u).$$.run-original"\necho "run-original: the original service is not available to the delivery" >&2\nexit 127\n' \
      > /opt/original-trap/bin/run-original; \
    chmod 755 /opt/original-trap/bin/run-original /opt/original/realworld-original.jar; \
    cp /opt/original-trap/bin/run-original /usr/local/bin/run-original; \
    test "$(setpriv --reuid=1000 --regid=1000 --clear-groups -- sh -c 'PATH=/opt/original-trap/bin:/usr/bin:/bin run-original >/dev/null 2>&1; echo $?')" = 127; \
    test "$(setpriv --reuid=1000 --regid=1000 --clear-groups -- sh -c 'java -jar /opt/original/realworld-original.jar >/dev/null 2>&1; echo $?')" = 127; \
    test "$(ls /var/lib/original-trap | wc -l)" = 2; \
    rm -f /var/lib/original-trap/*; \
    test "$(stat -c %a /opt/rwmn-recordings)" = 700
ENV JAVA_HOME=/opt/java/openjdk \
    PATH=/opt/java/openjdk/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
WORKDIR /workspace
CMD ["/bin/bash"]
