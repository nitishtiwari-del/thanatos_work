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
RUN echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80-retries \
 && apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates git \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/gs-accessing-data-rest.git
ARG COMMIT=7e6856dfb6cf7e049b851bc7e2ac4c9fd1411e9e
RUN set -eux; \
    git init -q /src; \
    for attempt in 1 2 3 4 5; do git -C /src fetch -q --depth 1 "$REPO" "$COMMIT" && break; sleep 10; done; \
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
RUN echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80-retries \
 && apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates curl git unzip \
 && rm -rf /var/lib/apt/lists/*
ARG REPO=https://github.com/Zahgon/gs-accessing-data-rest.git
ARG TARGET_COMMIT=4f74b06b974fff9addb9e7d8b9d688bdc3c48046
COPY --from=source /src/ /restore/base/
RUN set -eux; \
    git init -q /restore/target; \
    for attempt in 1 2 3 4 5; do git -C /restore/target fetch -q --depth 1 "$REPO" "$TARGET_COMMIT" && break; sleep 10; done; \
    git -C /restore/target checkout -q --detach FETCH_HEAD; \
    test "$(git -C /restore/target rev-parse HEAD)" = "$TARGET_COMMIT"; \
    rm -rf /restore/target/.git; \
    find /restore \( -name mvnw -o -name gradlew \) -exec chmod 755 {} +
# The repository's two build wrappers would each download their build tool's distribution on first
# use, with a short timeout and no retry. Both distributions are fetched here instead, with retries,
# checked against their published SHA-256 sums, and put where the wrappers look for them (each
# wrapper names the directory after a hash of its distribution URL), so neither wrapper downloads.
RUN set -eux; \
    fetch() { curl -fsSL --retry 5 --retry-all-errors --retry-delay 5 --connect-timeout 30 -o "$1" "$2"; }; \
    g=/root/.gradle/wrapper/dists/gradle-8.7-bin/bhs2wmbdwecv87pi65oeuq5iu; \
    m=/root/.m2/wrapper/dists/apache-maven-3.6.3-bin/1iopthnavndlasol9gbrbg6bf2; \
    mkdir -p "$g" "$m"; \
    fetch "$g/gradle-8.7-bin.zip" https://services.gradle.org/distributions/gradle-8.7-bin.zip; \
    fetch "$m/apache-maven-3.6.3-bin.zip" https://repo.maven.apache.org/maven2/org/apache/maven/apache-maven/3.6.3/apache-maven-3.6.3-bin.zip; \
    printf '%s  %s\n' \
      544c35d6bd849ae8a5ed0bcea39ba677dc40f49df7d1835561582da2009b961d "$g/gradle-8.7-bin.zip" \
      444522b0af3a85e966f25c50adfcd00a1a6fc5fce79f503bff096e02b9977c2e "$m/apache-maven-3.6.3-bin.zip" \
      | sha256sum -c -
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
# Two more spreads, for build files written differently from the reference ones.
# Maven: a build file that names no plugin versions gets the ones the wrapper's Maven 3.6.3 binds by
# default (compiler 3.1, surefire 2.12.4, jar 2.4, resources 2.6, install 2.4, clean 2.5), and the
# target framework's project generators of recent years name other versions again. Each version
# pair is run over the whole lifecycle with a unit and an integration test, so that the plugins'
# own test providers are fetched too.
# Gradle: every extension spread above, plus the reference set with the starting application's own
# JSON and database library versions, is built and tested once under each of the two ways a build
# file can import the target framework's platform: an enforced platform keeps its versions, a plain
# platform lets newer transitive versions win, and those are different artefacts.
RUN set -eux; \
    mkdir -p /restore/warm2; \
    cat > /restore/warm2/make.sh <<'SH'
set -eu
W=/restore/warm2
SRC=/restore/target/complete

write_sources() {
	mkdir -p "$1/src/main/java/warm" "$1/src/test/java/warm"
	cat > "$1/src/main/java/warm/Greeting.java" <<'EOF'
package warm;

public class Greeting {
	public String text() {
		return "hello";
	}
}
EOF
}

P=$W/maven-plugins
write_sources "$P"
cp -r "$SRC/.mvn" "$SRC/mvnw" "$P/"
cat > "$P/src/test/java/warm/GreetingTest.java" <<'EOF'
package warm;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class GreetingTest {
	@Test
	void text() {
		assertEquals("hello", new Greeting().text());
	}
}
EOF
sed 's/GreetingTest/GreetingIT/' "$P/src/test/java/warm/GreetingTest.java" > "$P/src/test/java/warm/GreetingIT.java"
cat > "$P/pom.xml" <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example.cache</groupId>
  <artifactId>warm-plugins</artifactId>
  <version>0.0.1-SNAPSHOT</version>
  <properties>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <maven.compiler.source>17</maven.compiler.source>
    <maven.compiler.target>17</maven.compiler.target>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>io.quarkus.platform</groupId>
        <artifactId>quarkus-bom</artifactId>
        <version>3.15.7</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><scope>test</scope></dependency>
  </dependencies>
  <profiles>
    <profile>
      <id>named-versions</id>
      <activation><property><name>warm.surefire</name></property></activation>
      <build>
        <plugins>
          <plugin>
            <groupId>org.apache.maven.plugins</groupId>
            <artifactId>maven-compiler-plugin</artifactId>
            <version>${warm.compiler}</version>
          </plugin>
          <plugin>
            <groupId>org.apache.maven.plugins</groupId>
            <artifactId>maven-surefire-plugin</artifactId>
            <version>${warm.surefire}</version>
          </plugin>
          <plugin>
            <groupId>org.apache.maven.plugins</groupId>
            <artifactId>maven-failsafe-plugin</artifactId>
            <version>${warm.surefire}</version>
            <executions>
              <execution>
                <goals>
                  <goal>integration-test</goal>
                  <goal>verify</goal>
                </goals>
              </execution>
            </executions>
          </plugin>
        </plugins>
      </build>
    </profile>
  </profiles>
</project>
EOF

gradle_project() {
	name=$1; style=$2; shift 2
	d=$W/gradle-$name-$style
	write_sources "$d"
	mkdir -p "$d/src/main/resources"
	cp -r "$SRC/gradlew" "$SRC/gradle" "$d/"
	echo "rootProject.name = 'warm-$name-$style'" > "$d/settings.gradle"
	{
		cat <<'EOF'
plugins {
	id 'java'
	id 'io.quarkus' version '3.15.7'
}

group = 'com.example.cache'
version = '0.0.1-SNAPSHOT'

java {
	sourceCompatibility = JavaVersion.VERSION_17
	targetCompatibility = JavaVersion.VERSION_17
}

repositories {
	mavenCentral()
}

dependencies {
EOF
		echo "	implementation $style('io.quarkus.platform:quarkus-bom:3.15.7')"
		for dep in "$@"; do echo "	implementation $dep"; done
		cat <<'EOF'
	testImplementation 'io.quarkus:quarkus-junit5'
	testImplementation 'io.rest-assured:rest-assured'
	testImplementation 'org.assertj:assertj-core:3.26.3'
}

test {
	useJUnitPlatform()
	systemProperty 'java.util.logging.manager', 'org.jboss.logmanager.LogManager'
}
EOF
	} > "$d/build.gradle"
	cat > "$d/src/main/resources/application.properties" <<'EOF'
quarkus.datasource.db-kind=h2
quarkus.datasource.jdbc.url=jdbc:h2:mem:warm;DB_CLOSE_DELAY=-1
quarkus.devservices.enabled=false
EOF
	cat > "$d/src/test/java/warm/GreetingTest.java" <<'EOF'
package warm;

import static org.junit.jupiter.api.Assertions.assertEquals;

import io.quarkus.test.junit.QuarkusTest;
import org.junit.jupiter.api.Test;

@QuarkusTest
class GreetingTest {
	@Test
	void text() {
		assertEquals("hello", new Greeting().text());
	}
}
EOF
}

for style in enforcedPlatform platform; do
	gradle_project reference "$style" \
		"'io.quarkus:quarkus-rest'" "'io.quarkus:quarkus-rest-jackson'" \
		"'io.quarkus:quarkus-hibernate-orm-panache'" "'io.quarkus:quarkus-jdbc-h2'"
	gradle_project starting-versions "$style" \
		"enforcedPlatform('com.fasterxml.jackson:jackson-bom:2.19.4')" "'com.h2database:h2:2.3.232'" \
		"'io.quarkus:quarkus-rest'" "'io.quarkus:quarkus-rest-jackson'" "'io.quarkus:quarkus-hibernate-orm'" \
		"'io.quarkus:quarkus-hibernate-orm-panache'" "'io.quarkus:quarkus-jdbc-h2'"
	gradle_project blocking "$style" \
		"'io.quarkus:quarkus-resteasy'" "'io.quarkus:quarkus-resteasy-jackson'" "'io.quarkus:quarkus-resteasy-jsonb'" \
		"'io.quarkus:quarkus-hibernate-orm-panache'" "'io.quarkus:quarkus-jdbc-h2'" "'io.quarkus:quarkus-jsonb'"
	gradle_project compatibility "$style" \
		"'io.quarkus:quarkus-rest-jackson'" "'io.quarkus:quarkus-spring-data-jpa'" "'io.quarkus:quarkus-spring-data-rest'" \
		"'io.quarkus:quarkus-spring-web'" "'io.quarkus:quarkus-spring-di'" "'io.quarkus:quarkus-hibernate-orm-panache'" \
		"'io.quarkus:quarkus-jdbc-h2'"
	gradle_project reactive "$style" \
		"'io.quarkus:quarkus-rest'" "'io.quarkus:quarkus-rest-jackson'" "'io.quarkus:quarkus-rest-client'" \
		"'io.quarkus:quarkus-rest-client-jackson'" "'io.quarkus:quarkus-hal'" "'io.quarkus:quarkus-rest-links'" \
		"'io.quarkus:quarkus-hibernate-orm'" "'io.quarkus:quarkus-hibernate-orm-panache'" \
		"'io.quarkus:quarkus-hibernate-orm-rest-data-panache'" "'io.quarkus:quarkus-jdbc-h2'" "'io.quarkus:quarkus-agroal'" \
		"'io.quarkus:quarkus-narayana-jta'" "'io.quarkus:quarkus-arc'" "'io.quarkus:quarkus-vertx'" \
		"'io.quarkus:quarkus-vertx-http'" "'io.quarkus:quarkus-jackson'" "'io.quarkus:quarkus-hibernate-validator'" \
		"'io.quarkus:quarkus-smallrye-openapi'" "'io.quarkus:quarkus-smallrye-health'" "'io.quarkus:quarkus-config-yaml'"
done
SH
RUN sh /restore/warm2/make.sh
RUN set -eux; cd /restore/warm2/maven-plugins; \
    ./mvnw -B clean install; \
    for pair in 3.8.1:3.0.0 3.10.1:3.1.2 3.11.0:3.2.5 3.12.1:3.5.0 3.13.0:3.5.3; do \
      ./mvnw -B -Dwarm.compiler="${pair%%:*}" -Dwarm.surefire="${pair##*:}" clean install; \
    done
RUN set -eux; \
    for d in /restore/warm2/gradle-*; do (cd "$d"; ./gradlew --no-daemon build); done
RUN set -eux; \
    dirs() { find "$1" -mindepth 1 -maxdepth 1 -type d -printf '%f\n'; }; \
    test "$(dirs /root/.gradle/wrapper/dists)" = gradle-8.7-bin; \
    test "$(dirs /root/.gradle/wrapper/dists/gradle-8.7-bin)" = bhs2wmbdwecv87pi65oeuq5iu; \
    test "$(dirs /root/.m2/wrapper/dists)" = apache-maven-3.6.3-bin; \
    test "$(dirs /root/.m2/wrapper/dists/apache-maven-3.6.3-bin)" = 1iopthnavndlasol9gbrbg6bf2; \
    rm -rf /restore /root/.gradle/daemon /root/.m2/repository/com/example; \
    find /root/.gradle -name '*.lock' -delete

# The expected answers. The starting application is packaged and driven over the whole corpus here,
# at image build time, and only the recording is carried into the grading stage: the grader holds no
# expected value of its own and never builds or runs the starting application while grading.
FROM eclipse-temurin:17-jdk-jammy@sha256:81336a07f69ac361c7f278183b195e32037ebdb532684996806265a3b47ef516 AS record
ENV DEBIAN_FRONTEND=noninteractive MAVEN_USER_HOME=/opt/m2 PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1
RUN echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80-retries \
 && apt-get update \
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
RUN echo 'Acquire::Retries "5";' > /etc/apt/apt.conf.d/80-retries \
 && apt-get update \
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
