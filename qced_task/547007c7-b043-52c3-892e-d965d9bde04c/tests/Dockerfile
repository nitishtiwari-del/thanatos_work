# Verifier image for the aca-java-runtimes-workshop migration to Micronaut 4.8.3 (Harbor 0.24 separate verifier).
# Harbor builds it from tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles
# tests/ at /tests. The stages up to `environment` repeat environment/Dockerfile verbatim (apart from this header
# and the stage name), so this image builds from public sources alone. Keep them in sync with environment/Dockerfile.
# The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes ([[artifacts]]).
# Agent environment for the aca-java-runtimes-workshop springboot-app Spring Boot to Micronaut migration.
ARG BASE_COMMIT=1d37814eee77c349522694567acfc45ac2713035
ARG TARGET_SET_COMMIT=7afb9c5f4e6c101d25f29aeb921c32f72672ac9a

FROM maven@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS fetch
ARG BASE_COMMIT
ARG TARGET_SET_COMMIT
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
WORKDIR /src
# The original at base_commit, and the Micronaut dependency set of the target tree (used only to fill the
# Maven repository in the warm stage; no file of that tree enters the final image).
RUN git init -q workspace \
 && git -C workspace fetch -q --depth=1 --no-tags https://github.com/Azure/aca-java-runtimes-workshop "$BASE_COMMIT" \
 && git -C workspace -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && test "$(git -C workspace rev-parse HEAD)" = "$BASE_COMMIT" \
 && rm -rf workspace/.git \
 && git init -q target \
 && git -C target fetch -q --depth=1 --no-tags https://github.com/Zahgon/aca-java-runtimes-workshop "$TARGET_SET_COMMIT" \
 && git -C target -c advice.detachedHead=false checkout -q FETCH_HEAD \
 && mv target/springboot-app /src/target-set \
 && rm -rf /src/target

FROM maven@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS warm
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
COPY --from=fetch /src/workspace /src/original
COPY --from=fetch /src/target-set /src/target-set
COPY <<'POM' /src/alternatives/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>io.micronaut.platform</groupId>
    <artifactId>micronaut-parent</artifactId>
    <version>4.8.3</version>
  </parent>
  <groupId>warm</groupId>
  <artifactId>alternatives</artifactId>
  <version>1</version>
  <packaging>${packaging}</packaging>
  <properties>
    <packaging>jar</packaging>
    <jdk.version>17</jdk.version>
    <release.version>17</release.version>
    <micronaut.runtime>netty</micronaut.runtime>
    <exec.mainClass>warm.Main</exec.mainClass>
  </properties>
  <dependencies>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-inject</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-runtime</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-http-server-netty</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-http-client</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-jackson-databind</artifactId></dependency>
    <dependency><groupId>io.micronaut.serde</groupId><artifactId>micronaut-serde-jackson</artifactId></dependency>
    <dependency><groupId>io.micronaut.data</groupId><artifactId>micronaut-data-hibernate-jpa</artifactId></dependency>
    <dependency><groupId>io.micronaut.data</groupId><artifactId>micronaut-data-jdbc</artifactId></dependency>
    <dependency><groupId>io.micronaut.data</groupId><artifactId>micronaut-data-tx-hibernate</artifactId></dependency>
    <dependency><groupId>io.micronaut.sql</groupId><artifactId>micronaut-jdbc-hikari</artifactId></dependency>
    <dependency><groupId>io.micronaut.sql</groupId><artifactId>micronaut-hibernate-jpa</artifactId></dependency>
    <dependency><groupId>io.micronaut.validation</groupId><artifactId>micronaut-validation</artifactId></dependency>
    <dependency><groupId>io.micronaut.beanvalidation</groupId><artifactId>micronaut-hibernate-validator</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-management</artifactId></dependency>
    <dependency><groupId>jakarta.annotation</groupId><artifactId>jakarta.annotation-api</artifactId></dependency>
    <dependency><groupId>jakarta.persistence</groupId><artifactId>jakarta.persistence-api</artifactId></dependency>
    <dependency><groupId>org.yaml</groupId><artifactId>snakeyaml</artifactId><scope>runtime</scope></dependency>
    <dependency><groupId>ch.qos.logback</groupId><artifactId>logback-classic</artifactId><scope>runtime</scope></dependency>
    <dependency><groupId>org.postgresql</groupId><artifactId>postgresql</artifactId><scope>runtime</scope></dependency>
    <dependency><groupId>io.micronaut.test</groupId><artifactId>micronaut-test-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.micronaut.test</groupId><artifactId>micronaut-test-rest-assured</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter-api</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter-engine</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter-params</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.assertj</groupId><artifactId>assertj-core</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.mockito</groupId><artifactId>mockito-core</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.testcontainers</groupId><artifactId>junit-jupiter</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.testcontainers</groupId><artifactId>postgresql</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.testcontainers</groupId><artifactId>testcontainers</artifactId><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>io.micronaut.maven</groupId>
        <artifactId>micronaut-maven-plugin</artifactId>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <configuration>
          <annotationProcessorPaths combine.self="override">
            <path><groupId>io.micronaut</groupId><artifactId>micronaut-inject-java</artifactId><version>${micronaut.core.version}</version></path>
            <path><groupId>io.micronaut</groupId><artifactId>micronaut-http-validation</artifactId><version>${micronaut.core.version}</version></path>
            <path><groupId>io.micronaut.data</groupId><artifactId>micronaut-data-processor</artifactId><version>${micronaut.data.version}</version></path>
            <path><groupId>io.micronaut.serde</groupId><artifactId>micronaut-serde-processor</artifactId><version>${micronaut.serialization.version}</version></path>
            <path><groupId>io.micronaut.validation</groupId><artifactId>micronaut-validation-processor</artifactId><version>${micronaut.validation.version}</version></path>
          </annotationProcessorPaths>
        </configuration>
      </plugin>
    </plugins>
  </build>
</project>
POM
COPY <<'MAIN' /src/alternatives/src/main/java/warm/Main.java
package warm;

public class Main {
    public static void main(String[] args) {
        io.micronaut.runtime.Micronaut.run(Main.class, args);
    }
}
MAIN
COPY <<'TEST' /src/alternatives/src/test/java/warm/MainTest.java
package warm;

import org.junit.jupiter.api.Test;

import static org.assertj.core.api.Assertions.assertThat;

class MainTest {
    @Test
    void loads() {
        assertThat(new Main()).isNotNull();
    }
}
TEST
# Spring Boot closure of the original application (build, test classpath and the Maven wrapper distribution).
RUN cd /src/original/springboot-app \
 && ./mvnw -B -q -v \
 && mvn -B -q dependency:go-offline \
 && mvn -B -q package -DskipTests \
 && test -f target/springboot-app-1.0.0-SNAPSHOT.jar
# Quarkus 3.10 and Micronaut 3.8.8 closures of the original quarkus-app and micronaut-app, so the originals can be
# built and run offline as well.
RUN cd /src/original/quarkus-app \
 && mvn -B -q package -DskipTests \
 && test -f target/quarkus-app/quarkus-run.jar \
 && cd /src/original/micronaut-app \
 && mvn -B -q package -DskipTests \
 && test -f target/micronaut-app-0.1.jar
# Micronaut 4.8.3 closure: the target dependency set, then the common alternatives (with a test run so the
# JUnit 5 surefire provider is cached).
RUN cd /src/target-set \
 && mvn -B -q dependency:go-offline \
 && mvn -B -q package -DskipTests \
 && mvn -B -q dependency:list -DincludeScope=test \
 && cd /src/alternatives \
 && mvn -B -q dependency:go-offline \
 && mvn -B -q package \
 && mvn -B -q dependency:tree
# A Micronaut 4.8.3 project on the parent's default configuration (its default annotation processor path) through
# `mvn install`, so the verify and install phases resolve offline; and the original root project's docs module.
COPY <<'POM' /src/defaults/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>io.micronaut.platform</groupId>
    <artifactId>micronaut-parent</artifactId>
    <version>4.8.3</version>
  </parent>
  <groupId>warm</groupId>
  <artifactId>defaults</artifactId>
  <version>1</version>
  <packaging>${packaging}</packaging>
  <properties>
    <packaging>jar</packaging>
    <jdk.version>17</jdk.version>
    <release.version>17</release.version>
    <micronaut.runtime>netty</micronaut.runtime>
    <exec.mainClass>warm.Main</exec.mainClass>
  </properties>
  <dependencies>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-inject</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-runtime</artifactId></dependency>
    <dependency><groupId>io.micronaut</groupId><artifactId>micronaut-http-server-netty</artifactId></dependency>
    <dependency><groupId>io.micronaut.serde</groupId><artifactId>micronaut-serde-jackson</artifactId></dependency>
    <dependency><groupId>ch.qos.logback</groupId><artifactId>logback-classic</artifactId><scope>runtime</scope></dependency>
    <dependency><groupId>io.micronaut.test</groupId><artifactId>micronaut-test-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter-api</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter-engine</artifactId><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>io.micronaut.maven</groupId>
        <artifactId>micronaut-maven-plugin</artifactId>
      </plugin>
    </plugins>
  </build>
</project>
POM
COPY <<'MAIN' /src/defaults/src/main/java/warm/Main.java
package warm;

public class Main {
    public static void main(String[] args) {
        io.micronaut.runtime.Micronaut.run(Main.class, args);
    }
}
MAIN
COPY <<'TEST' /src/defaults/src/test/java/warm/MainTest.java
package warm;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertNotNull;

class MainTest {
    @Test
    void loads() {
        assertNotNull(new Main());
    }
}
TEST
RUN cd /src/defaults \
 && mvn -B -q install \
 && test -d /root/.m2/repository/io/micronaut/micronaut-graal \
 && test -d /root/.m2/repository/org/apache/maven/plugins/maven-failsafe-plugin \
 && cd /src/original/docs \
 && mvn -B -q dependency:go-offline \
 && mvn -B -q package \
 && test -d /root/.m2/repository/org/asciidoctor/asciidoctor-maven-plugin \
 && rm -rf /root/.m2/repository/io/containerapps /root/.m2/repository/warm
# The originals' test runs (their Surefire JUnit Platform providers): the tests themselves need Docker, which the
# build has not, so their failures are ignored here; only the resolution matters.
RUN for app in springboot-app quarkus-app micronaut-app; do \
      (cd /src/original/$app && mvn -B -q test -Dmaven.test.failure.ignore=true) || exit 1; \
    done \
 && test -d /root/.m2/repository/org/apache/maven/surefire/surefire-junit-platform/2.22.2 \
 && test -d /root/.m2/repository/org/apache/maven/surefire/surefire-junit-platform/3.2.5 \
 && rm -rf /root/.m2/repository/io/containerapps
# Usable by every user: the agent runs unprivileged and builds against this repository.
RUN chmod -R a+rwX /root/.m2

FROM maven@sha256:e4a7ace3dc0d645ed97f8d9ad0b0d3f0b14fa8d150138f27f116d7105a639b82 AS environment
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
 && apt-get install -y --no-install-recommends postgresql-common=257build1.1 \
 && sed -i 's/^#\?\s*create_main_cluster.*/create_main_cluster = false/' /etc/postgresql-common/createcluster.conf \
 && apt-get install -y --no-install-recommends postgresql-16=16.15-0ubuntu0.24.04.1 postgresql-client-16=16.15-0ubuntu0.24.04.1 \
    python3=3.12.3-0ubuntu2.1 \
 && rm -rf /var/lib/apt/lists/* \
 && git config --system --add safe.directory '*'
# MAVEN_CONFIG is where the base image's entrypoint copies its reference files; keep it off /root as well.
ENV PATH=/usr/lib/postgresql/16/bin:$PATH MAVEN_USER_HOME=/opt/m2 MAVEN_CONFIG=/opt/m2

# The Maven repository lives outside /root, owned by the unprivileged uid-1000 user (`ubuntu`) the agent runs as and
# writable by every user; Maven's global settings point every user at it.
COPY --from=warm --chown=1000:1000 /root/.m2 /opt/m2
COPY --from=fetch /src/workspace /workspace
# Shells that reset PATH (su, login shells) still find the JDK and the PostgreSQL server tools.
RUN test ! -e /workspace/.git \
 && test ! -e /opt/m2/repository/io/containerapps \
 && test "$(getent passwd 1000 | cut -d: -f1)" = ubuntu \
 && sed -i '0,/settings-1\.2\.0\.xsd">/s//&\n  <localRepository>\/opt\/m2\/repository<\/localRepository>/' /usr/share/maven/conf/settings.xml \
 && grep -qx '  <localRepository>/opt/m2/repository</localRepository>' /usr/share/maven/conf/settings.xml \
 && chmod a+rwx /opt/m2 \
 && for tool in /opt/java/openjdk/bin/* /usr/lib/postgresql/16/bin/*; do \
      test -e "/usr/local/bin/${tool##*/}" || ln -s "$tool" "/usr/local/bin/${tool##*/}"; \
    done \
 && install -d -m 1777 /var/run/postgresql \
 && find /tmp -mindepth 1 -delete

COPY --chmod=755 <<'START_POSTGRES' /usr/local/bin/start-postgres
#!/usr/bin/env bash
# Start a local PostgreSQL 16 server on 127.0.0.1:5432 with the database postgres, user postgres and
# password "password". The data directory is created on first use: $PGDATA, else /var/lib/postgresql/data when
# run as root (the server then runs as the postgres user), else /tmp/postgresql-<uid> for any other user.
set -euo pipefail
if pg_isready -h 127.0.0.1 -p 5432 >/dev/null 2>&1; then
  echo "PostgreSQL ready on 127.0.0.1:5432 (database postgres, user postgres, password password)"
  exit 0
fi
if [ "$(id -u)" = 0 ]; then
  data="${PGDATA:-/var/lib/postgresql/data}"
  mkdir -p "$data" /var/run/postgresql
  chown postgres:postgres "$data"
  exec runuser -u postgres -- env PGDATA="$data" /usr/local/bin/start-postgres "$@"
fi
data="${PGDATA:-/tmp/postgresql-$(id -u)}"
mkdir -p "$data"
if [ ! -s "$data/PG_VERSION" ]; then
  pwfile="$(mktemp)"
  printf 'password\n' > "$pwfile"
  initdb -D "$data" -U postgres --pwfile="$pwfile" --auth=scram-sha-256 --encoding=UTF8 --no-locale >/dev/null
  rm -f "$pwfile"
fi
pg_ctl -D "$data" -l "$data/server.log" -o "-h 127.0.0.1 -p 5432 -k /var/run/postgresql" -w start >/dev/null
echo "PostgreSQL ready on 127.0.0.1:5432 (database postgres, user postgres, password password)"
START_POSTGRES

WORKDIR /workspace

FROM environment
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_DOWNLOADS=never UV_PYTHON=python3 LITELLM_LOCAL_MODEL_COST_MAP=True
RUN uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null && chmod -R a+rX /opt/uv-cache
# The original (starting) code goes to /opt/original: its three applications are built offline here and are the
# reference the delivery is compared with; it is also the judge's before/after diff. Only root can read it, and the
# delivery is built and run as the unprivileged `grader` user (Maven repository: a copy of /opt/m2/repository,
# selected by its user settings), so delivered code can neither read nor wrap the original. /workspace is emptied: the delivery
# is uploaded there, and a missing upload must grade as an empty delivery, never as the original code.
RUN useradd -m -s /bin/bash grader \
 && mkdir /home/grader/.m2 && cp -a /opt/m2/repository /home/grader/.m2/repository \
 && printf '<settings>\n  <localRepository>/home/grader/.m2/repository</localRepository>\n</settings>\n' > /home/grader/.m2/settings.xml \
 && chown -R grader:grader /home/grader/.m2 \
 && cp -a /workspace /opt/original \
 && cd /opt/original/springboot-app && mvn -o -B -q package -DskipTests \
 && cd /opt/original/quarkus-app && mvn -o -B -q package -DskipTests \
 && cd /opt/original/micronaut-app && mvn -o -B -q package -DskipTests \
 && test -f /opt/original/springboot-app/target/springboot-app-1.0.0-SNAPSHOT.jar \
 && test -f /opt/original/quarkus-app/target/quarkus-app/quarkus-run.jar \
 && test -f /opt/original/micronaut-app/target/micronaut-app-0.1.jar \
 && chmod 700 /opt/original \
 && rm -rf /workspace \
 && mkdir /workspace
COPY . /tests/
RUN chmod 700 /tests && chmod 755 /tests/test.sh
WORKDIR /
