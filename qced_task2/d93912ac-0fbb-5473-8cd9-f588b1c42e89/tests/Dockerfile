# Verifier image for the gs-accessing-data-rest migration, Spring Boot -> Quarkus
# (Harbor 0.24, separate verifier). Harbor builds it from tests/ because task.toml sets no [verifier.environment].docker_image;
# the image bundles tests/ at /tests. The agent never runs here: Harbor uploads the
# delivered workspace after the agent finishes.
# The stages up to the last one are shared with the other image; they are generated
# from one template, so keep any edit in both files.

# The starting code: this guide's repository at the task's base commit. Only that commit is
# fetched and .git is dropped, so no later history reaches the agent. The workflow directory is
# kept: moving it off the old framework's shared workflow is part of the task.
FROM eclipse-temurin:17-jdk-jammy@sha256:81336a07f69ac361c7f278183b195e32037ebdb532684996806265a3b47ef516 AS source
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates git \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/gs-accessing-data-rest.git
ARG COMMIT=7e6856dfb6cf7e049b851bc7e2ac4c9fd1411e9e
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    rm -rf /src/.git

# The offline dependency caches. Both projects of the starting tree and both projects of the
# finished tree are built over their whole lifecycle with each of the repository's two build tools,
# because the target framework resolves build-time and test-time artefacts that a dependency goal
# alone does not fetch. A generous spread of the target framework's extensions is resolved last, so
# that a solution reaching for a different extension than the reference one still builds with no
# network. Nothing but the caches is copied out of this stage.
FROM eclipse-temurin:17-jdk-jammy@sha256:81336a07f69ac361c7f278183b195e32037ebdb532684996806265a3b47ef516 AS cache
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates git unzip \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/gs-accessing-data-rest.git
ARG TARGET_COMMIT=4f74b06b974fff9addb9e7d8b9d688bdc3c48046
COPY --from=source /src/ /restore/base/
RUN set -eux; \
    git init -q /restore/target; \
    git -C /restore/target fetch -q --depth 1 "$REPO" "$TARGET_COMMIT"; \
    git -C /restore/target checkout -q --detach FETCH_HEAD; \
    test "$(git -C /restore/target rev-parse HEAD)" = "$TARGET_COMMIT"; \
    rm -rf /restore/target/.git; \
    find /restore \( -name mvnw -o -name gradlew \) -exec chmod 755 {} +
RUN set -eux; cd /restore/base/complete;   ./mvnw -B verify
RUN set -eux; cd /restore/base/initial;    ./mvnw -B verify
RUN set -eux; cd /restore/target/complete; ./mvnw -B verify
RUN set -eux; cd /restore/target/initial;  ./mvnw -B verify
RUN set -eux; cd /restore/base/complete;   ./gradlew --no-daemon build
RUN set -eux; cd /restore/base/initial;    ./gradlew --no-daemon build
RUN set -eux; cd /restore/target/complete; ./gradlew --no-daemon build
RUN set -eux; cd /restore/target/initial;  ./gradlew --no-daemon build
RUN set -eux; \
    mkdir -p /restore/warm/blocking/src/main/java /restore/warm/blocking/src/main/resources; \
    cp -r /restore/target/complete/.mvn /restore/target/complete/mvnw /restore/warm/blocking/; \
    cat > /restore/warm/blocking/pom.xml <<'POM'
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example.cache</groupId>
  <artifactId>warm-blocking</artifactId>
  <version>0.0.1-SNAPSHOT</version>
  <properties>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <maven.compiler.release>17</maven.compiler.release>
    <quarkus.platform.group-id>io.quarkus.platform</quarkus.platform.group-id>
    <quarkus.platform.artifact-id>quarkus-bom</quarkus.platform.artifact-id>
    <quarkus.platform.version>3.15.7</quarkus.platform.version>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>${quarkus.platform.artifact-id}</artifactId>
        <version>${quarkus.platform.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-resteasy</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-resteasy-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-resteasy-jsonb</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm-panache</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jdbc-h2</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jsonb</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5-mockito</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.rest-assured</groupId><artifactId>rest-assured</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.assertj</groupId><artifactId>assertj-core</artifactId><version>3.26.3</version><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>quarkus-maven-plugin</artifactId>
        <version>${quarkus.platform.version}</version>
        <extensions>true</extensions>
        <executions>
          <execution>
            <goals>
              <goal>build</goal>
              <goal>generate-code</goal>
              <goal>generate-code-tests</goal>
            </goals>
          </execution>
        </executions>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-failsafe-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
        <version>3.4.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-install-plugin</artifactId>
        <version>3.1.2</version>
      </plugin>
    </plugins>
  </build>
</project>
POM
RUN set -eux; cd /restore/warm/blocking; ./mvnw -B dependency:go-offline; ./mvnw -B -DskipTests package
RUN set -eux; \
    mkdir -p /restore/warm/compatibility/src/main/java /restore/warm/compatibility/src/main/resources; \
    cp -r /restore/target/complete/.mvn /restore/target/complete/mvnw /restore/warm/compatibility/; \
    cat > /restore/warm/compatibility/pom.xml <<'POM'
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example.cache</groupId>
  <artifactId>warm-compatibility</artifactId>
  <version>0.0.1-SNAPSHOT</version>
  <properties>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <maven.compiler.release>17</maven.compiler.release>
    <quarkus.platform.group-id>io.quarkus.platform</quarkus.platform.group-id>
    <quarkus.platform.artifact-id>quarkus-bom</quarkus.platform.artifact-id>
    <quarkus.platform.version>3.15.7</quarkus.platform.version>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>${quarkus.platform.artifact-id}</artifactId>
        <version>${quarkus.platform.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-spring-data-jpa</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-spring-data-rest</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-spring-web</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-spring-di</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm-panache</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jdbc-h2</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5-mockito</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.rest-assured</groupId><artifactId>rest-assured</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.assertj</groupId><artifactId>assertj-core</artifactId><version>3.26.3</version><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>quarkus-maven-plugin</artifactId>
        <version>${quarkus.platform.version}</version>
        <extensions>true</extensions>
        <executions>
          <execution>
            <goals>
              <goal>build</goal>
              <goal>generate-code</goal>
              <goal>generate-code-tests</goal>
            </goals>
          </execution>
        </executions>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-failsafe-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
        <version>3.4.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-install-plugin</artifactId>
        <version>3.1.2</version>
      </plugin>
    </plugins>
  </build>
</project>
POM
RUN set -eux; cd /restore/warm/compatibility; ./mvnw -B dependency:go-offline; ./mvnw -B -DskipTests package
RUN set -eux; \
    mkdir -p /restore/warm/reactive/src/main/java /restore/warm/reactive/src/main/resources; \
    cp -r /restore/target/complete/.mvn /restore/target/complete/mvnw /restore/warm/reactive/; \
    cat > /restore/warm/reactive/pom.xml <<'POM'
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example.cache</groupId>
  <artifactId>warm-reactive</artifactId>
  <version>0.0.1-SNAPSHOT</version>
  <properties>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <maven.compiler.release>17</maven.compiler.release>
    <quarkus.platform.group-id>io.quarkus.platform</quarkus.platform.group-id>
    <quarkus.platform.artifact-id>quarkus-bom</quarkus.platform.artifact-id>
    <quarkus.platform.version>3.15.7</quarkus.platform.version>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>${quarkus.platform.artifact-id}</artifactId>
        <version>${quarkus.platform.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-client</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-client-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-resteasy-reactive</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-resteasy-reactive-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hal</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-links</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm-panache</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm-rest-data-panache</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jdbc-h2</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-agroal</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-narayana-jta</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-arc</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-vertx</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-vertx-http</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-validator</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-smallrye-openapi</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-smallrye-health</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-config-yaml</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5-mockito</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.rest-assured</groupId><artifactId>rest-assured</artifactId><scope>test</scope></dependency>
    <dependency><groupId>org.assertj</groupId><artifactId>assertj-core</artifactId><version>3.26.3</version><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>${quarkus.platform.group-id}</groupId>
        <artifactId>quarkus-maven-plugin</artifactId>
        <version>${quarkus.platform.version}</version>
        <extensions>true</extensions>
        <executions>
          <execution>
            <goals>
              <goal>build</goal>
              <goal>generate-code</goal>
              <goal>generate-code-tests</goal>
            </goals>
          </execution>
        </executions>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-failsafe-plugin</artifactId>
        <version>3.5.2</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
        <version>3.4.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-resources-plugin</artifactId>
        <version>3.3.1</version>
      </plugin>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-install-plugin</artifactId>
        <version>3.1.2</version>
      </plugin>
    </plugins>
  </build>
</project>
POM
RUN set -eux; cd /restore/warm/reactive; ./mvnw -B dependency:go-offline; ./mvnw -B -DskipTests package
RUN set -eux; \
    rm -rf /restore /root/.gradle/daemon /root/.m2/repository/com/example; \
    find /root/.gradle -name '*.lock' -delete

# The expected answers. The starting application is packaged and driven over the whole corpus here,
# at image build time, and only the recording is carried into the grading stage: the grader holds no
# expected value of its own and never builds or runs the starting application while grading.
FROM eclipse-temurin:17-jdk-jammy@sha256:81336a07f69ac361c7f278183b195e32037ebdb532684996806265a3b47ef516 AS record
ENV DEBIAN_FRONTEND=noninteractive MAVEN_USER_HOME=/opt/m2 PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1
RUN apt-get update \
 && apt-get install -y --no-install-recommends python3 ca-certificates bash procps \
 && rm -rf /var/lib/apt/lists/*
COPY --from=cache /root/.m2/repository/ /opt/m2/repository/
COPY --from=cache /root/.m2/wrapper/    /opt/m2/wrapper/
RUN set -eux; \
    printf '%s\n' '<settings>' '  <localRepository>/opt/m2/repository</localRepository>' \
      '  <offline>true</offline>' '</settings>' > /opt/m2/settings.xml; \
    mkdir -p /root/.m2; cp /opt/m2/settings.xml /root/.m2/settings.xml; \
    for conf in /opt/m2/wrapper/dists/*/*/*/conf; do cp /opt/m2/settings.xml "$conf/settings.xml"; done
COPY --from=source /src/ /original/
COPY test_outputs.py /recorder/test_outputs.py
RUN set -eux; \
    find /original \( -name mvnw -o -name gradlew \) -exec chmod 755 {} +; \
    cd /original/complete; ./mvnw -o -B -DskipTests package; \
    mkdir -p /var/log/recording; \
    python3 -I /recorder/test_outputs.py record --port 8080 \
      --cwd /original/complete \
      --launch 'java -jar /original/complete/target/accessing-data-rest-complete-0.0.1-SNAPSHOT.jar --server.port={port}' \
      --log-dir /var/log/recording --startup 600 --timeout 120 \
      --out /opt/expected.json

FROM eclipse-temurin:17-jdk-jammy@sha256:81336a07f69ac361c7f278183b195e32037ebdb532684996806265a3b47ef516 AS verifier
ENV DEBIAN_FRONTEND=noninteractive \
    MAVEN_USER_HOME=/opt/m2 \
    GRADLE_USER_HOME=/opt/gradle \
    PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1
RUN apt-get update \
 && apt-get install -y --no-install-recommends python3 git curl ca-certificates bash procps unzip \
      util-linux \
 && rm -rf /var/lib/apt/lists/*
# The prefilled caches live outside every home directory, are writable by any account, and are
# reached three independent ways -- the user settings file, the build tool distribution's own global
# settings file, and the build tool's properties -- so that no build can resolve over a network
# whichever account it runs as.
COPY --from=cache /root/.m2/repository/ /opt/m2/repository/
COPY --from=cache /root/.m2/wrapper/    /opt/m2/wrapper/
COPY --from=cache /root/.gradle/        /opt/gradle/
RUN set -eux; \
    printf '%s\n' \
      '<settings>' \
      '  <localRepository>/opt/m2/repository</localRepository>' \
      '  <offline>true</offline>' \
      '</settings>' > /opt/m2/settings.xml; \
    found=0; \
    for conf in /opt/m2/wrapper/dists/*/*/*/conf; do \
      [ -d "$conf" ] || continue; \
      cp /opt/m2/settings.xml "$conf/settings.xml"; \
      found=$((found + 1)); \
    done; \
    [ "$found" -gt 0 ]; \
    printf '%s\n' \
      'org.gradle.offline=true' \
      'org.gradle.daemon=false' \
      'org.gradle.java.installations.auto-download=false' > /opt/gradle/gradle.properties; \
    useradd --uid 1000 --create-home --home-dir /home/agent --shell /bin/bash agent; \
    for home in /root /home/agent; do \
      mkdir -p "$home/.m2"; \
      cp /opt/m2/settings.xml "$home/.m2/settings.xml"; \
    done; \
    chown -R 1000:1000 /home/agent; \
    chmod -R a+rwX /opt/m2 /opt/gradle

# Harbor RewardKit in its own virtual environment: an exact pin whose whole dependency closure is
# hash-locked at build time, so the judge runs with no package index while grading. It needs a newer
# Python than the base image ships, so it gets a uv-managed one from the digest-pinned uv image.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install --no-cache 3.12; \
    mkdir -p /opt/rewardkit; \
    echo 'harbor-rewardkit==0.2.3' \
      | uv pip compile --no-cache --python 3.12 --generate-hashes - \
        -o /opt/rewardkit/requirements.lock; \
    uv venv --python 3.12 /opt/rewardkit/venv; \
    uv pip install --no-cache --python /opt/rewardkit/venv/bin/python --require-hashes \
      -r /opt/rewardkit/requirements.lock; \
    /opt/rewardkit/venv/bin/rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-python /opt/rewardkit
ENV UV_PYTHON_DOWNLOADS=never

# The recording and the starting code are readable by root alone: the delivery is built and run as
# the unprivileged account, which can reach neither. The starting code is kept only so that the
# judge can be shown what changed; it is never built here.
COPY --from=record /opt/expected.json /opt/expected.json
COPY --from=source /src/ /opt/original/
RUN set -eux; \
    chown -R root:root /opt/expected.json /opt/original; \
    chmod 600 /opt/expected.json; \
    chmod -R go-rwx /opt/original; \
    chmod 700 /opt/original; \
    mkdir -p /workspace /logs/verifier
COPY . /tests/
RUN chmod 755 /tests/test.sh
