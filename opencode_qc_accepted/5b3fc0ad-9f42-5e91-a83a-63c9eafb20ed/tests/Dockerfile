# Verifier image for the Apache Tika server migration CXF -> Spring Boot 3 (Harbor 0.24 separate verifier). Harbor
# builds it from tests/ because task.toml sets no [verifier.environment].docker_image; the image bundles tests/ at
# /tests. The first two stages repeat environment/Dockerfile (keep them in sync), so this image builds from public
# sources alone. The agent never runs here: Harbor uploads the agent's /workspace after the agent finishes.

FROM alpine/git:v2.49.1@sha256:c0280cf9572316299b08544065d3bf35db65043d5e3963982ec50647d2746e26 AS source
ARG REPO=https://github.com/apache/tika.git
ARG COMMIT=f82f5d34ffab24069ca222fe4f8888a9d07f9062
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 --no-tags "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"; \
    test -z "$(git -C /src status --porcelain)"

# The offline Maven repository and the original server. JVM-only work runs on the build platform.
FROM --platform=$BUILDPLATFORM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS deps
ENV MAVEN_OPTS="-Xmx3g"
COPY --from=source /src/ /build/tika/
# 1. Every module the server modules need, built and installed, with the build's own plugins (checkstyle, rat,
#    forbiddenapis, compiler, jar, shade, surefire) resolved; the original server jar is kept as it is.
RUN set -eux; \
    cd /build/tika; \
    mvn -B -q -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -DskipTests \
        -pl tika-server/tika-server-standard,tika-server/tika-server-eval,tika-server/tika-server-client -am install; \
    mkdir -p /opt/tika-original; \
    cp tika-server/tika-server-standard/target/tika-server-standard-3.3.3.jar /opt/tika-original/; \
    cp tika-server/tika-server-eval/target/tika-server-eval-3.3.3.jar /opt/tika-original/
# 2. The server modules' own tests, so that their test dependencies and the surefire providers are in the cache.
RUN set -eux; \
    cd /build/tika; \
    mvn -B -q -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -Dtest=TikaVersionTest -Dsurefire.failIfNoSpecifiedTests=false \
        -pl tika-server/tika-server-core test
# 3. Spring Boot 3.5.16 for the migration: the BOM, the web starters with each embedded server, the test,
#    JSON, validation and log4j2 starters and the Spring Boot Maven plugin, and the server modules' dependencies
#    under that BOM, resolved by a small project built and tested in tika's parent, so its plugin versions are the
#    ones the server modules use; once with Spring Boot's BOM alone and once with tika-parent's BOMs imported
#    first, so either way of combining them resolves offline.
COPY <<'WARM_POM' /build/warm/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>org.apache.tika</groupId>
    <artifactId>tika-parent</artifactId>
    <version>3.3.3</version>
    <relativePath>../tika/tika-parent/pom.xml</relativePath>
  </parent>
  <groupId>offline.warm</groupId>
  <artifactId>warm</artifactId>
  <version>1</version>
  <properties>
    <maven.compiler.release>17</maven.compiler.release>
    <spring-boot.version>3.5.16</spring-boot.version>
    <checkstyle.skip>true</checkstyle.skip>
    <rat.skip>true</rat.skip>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>org.junit</groupId>
        <artifactId>junit-bom</artifactId>
        <version>${junit5.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
      <dependency>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-dependencies</artifactId>
        <version>${spring-boot.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-web</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-jetty</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-undertow</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-tomcat</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-json</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-validation</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-log4j2</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-logging</artifactId></dependency>
    <dependency><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-test</artifactId><scope>test</scope></dependency>
    <!-- the server modules' own dependencies, at the versions Spring Boot's BOM gives them -->
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-core</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-translate</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-langdetect-optimaize</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-serialization</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-handler-boilerpipe</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-parser-digest-commons</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-parser-zip-commons</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-parsers-standard-package</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-xmp</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-emitter-fs</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-eval-core</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-langdetect-opennlp</artifactId><version>3.3.3</version></dependency>
    <dependency><groupId>org.apache.tika</groupId><artifactId>tika-core</artifactId><version>3.3.3</version><type>test-jar</type><scope>test</scope></dependency>
    <dependency><groupId>org.apache.commons</groupId><artifactId>commons-csv</artifactId></dependency>
    <dependency><groupId>commons-cli</groupId><artifactId>commons-cli</artifactId></dependency>
    <dependency><groupId>org.apache.commons</groupId><artifactId>commons-lang3</artifactId></dependency>
    <dependency><groupId>org.slf4j</groupId><artifactId>jcl-over-slf4j</artifactId></dependency>
    <dependency><groupId>org.apache.logging.log4j</groupId><artifactId>log4j-core</artifactId></dependency>
    <dependency><groupId>org.apache.logging.log4j</groupId><artifactId>log4j-slf4j2-impl</artifactId></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <artifactId>maven-shade-plugin</artifactId>
        <version>${maven.shade.version}</version>
        <dependencies>
          <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-maven-plugin</artifactId>
            <version>${spring-boot.version}</version>
          </dependency>
        </dependencies>
        <executions>
          <execution>
            <phase>package</phase>
            <goals><goal>shade</goal></goals>
            <configuration>
              <createDependencyReducedPom>false</createDependencyReducedPom>
              <filters>
                <filter>
                  <artifact>*:*</artifact>
                  <excludes>
                    <exclude>META-INF/*.SF</exclude>
                    <exclude>META-INF/*.DSA</exclude>
                    <exclude>META-INF/*.RSA</exclude>
                  </excludes>
                </filter>
              </filters>
              <transformers>
                <transformer implementation="org.springframework.boot.maven.PropertiesMergingResourceTransformer">
                  <resource>META-INF/spring.factories</resource>
                </transformer>
              </transformers>
            </configuration>
          </execution>
        </executions>
      </plugin>
      <plugin>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-maven-plugin</artifactId>
        <version>${spring-boot.version}</version>
        <executions>
          <execution>
            <goals><goal>repackage</goal></goals>
            <configuration><classifier>boot</classifier><mainClass>warm.App</mainClass></configuration>
          </execution>
        </executions>
      </plugin>
    </plugins>
  </build>
</project>
WARM_POM
COPY <<'WARM_MAIN' /build/warm/src/main/java/warm/App.java
package warm;

public final class App {
    public static void main(String[] args) {
        System.out.println(org.springframework.boot.SpringApplication.class.getName());
    }
}
WARM_MAIN
COPY <<'WARM_TEST' /build/warm/src/test/java/warm/AppTest.java
package warm;

import org.junit.jupiter.api.Test;

class AppTest {
    @Test
    void runs() {
        App.main(new String[0]);
    }
}
WARM_TEST
RUN set -eux; \
    cd /build/warm; \
    mvn -B -q -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -Denforcer.skip package; \
    mvn -B -q -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -Denforcer.skip dependency:go-offline; \
    boms=''; \
    for b in org.bouncycastle:bc-jdk18on-bom:bouncycastle com.fasterxml.jackson:jackson-bom:jackson io.netty:netty-bom:netty \
             org.apache.logging.log4j:log4j-bom:log4j2 org.eclipse.jetty:jetty-bom:jetty org.slf4j:slf4j-bom:slf4j; do \
      g="${b%%:*}"; r="${b#*:}"; a="${r%%:*}"; v="${r#*:}"; \
      boms="$boms<dependency><groupId>$g</groupId><artifactId>$a</artifactId><version>\${$v.version}</version><type>pom</type><scope>import</scope></dependency>"; \
    done; \
    sed -e "s|<dependencyManagement>\n*  *<dependencies>|&|" pom.xml | awk -v boms="$boms" '/<dependencyManagement>/{print; getline; print; print boms; next} {print}' > pom-tika.xml; \
    sed -i 's|<properties>|<properties><jetty.version>12.0.36</jetty.version>|' pom-tika.xml; \
    grep -q 'jackson-bom' pom-tika.xml; \
    mvn -B -q -f pom-tika.xml -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -Denforcer.skip package; \
    mvn -B -q -f pom-tika.xml -Dmaven.repo.local=/opt/m2/repository -Dossindex.skip -Denforcer.skip dependency:go-offline; \
    rm -rf /opt/m2/repository/offline /opt/m2/repository/org/apache/tika/tika-server-core /opt/m2/repository/org/apache/tika/tika-server-standard \
        /opt/m2/repository/org/apache/tika/tika-server-eval /opt/m2/repository/org/apache/tika/tika-server-client /opt/m2/repository/org/apache/tika/tika-server; \
    find /opt/m2/repository -name '_remote.repositories' -delete; \
    find /opt/m2/repository -name '*.lastUpdated' -delete

# Recording: the original server (CXF, built from the base commit above) answers the corpus twice; the answers are
# kept root-only. The original server is not part of the final image.
FROM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS record
ENV DEBIAN_FRONTEND=noninteractive
RUN set -eux; \
    apt-get update -qq; \
    apt-get install -y -qq --no-install-recommends python3=3.12.3-0ubuntu2.1 > /dev/null; \
    rm -rf /var/lib/apt/lists/*
COPY --from=deps /opt/tika-original /opt/tika-original
COPY --from=source /src/ /build/tika/
COPY . /tests/
# The test documents of the corpus, copied from the Tika repository at the base commit (their SHA-256 is checked).
RUN set -eux; \
    python3 -I -c 'import json, os, shutil; c = json.load(open("/tests/config.json")); os.makedirs("/opt/tika-corpus/docs"); [shutil.copyfile("/build/tika/" + d["path"], "/opt/tika-corpus/docs/" + n) for n, d in c["documents"].items()]'; \
    GRADER_LOGS=/tmp/record-logs python3 -I /tests/test_outputs.py --record

FROM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237
ENV DEBIAN_FRONTEND=noninteractive
RUN set -eux; \
    apt-get update -qq; \
    apt-get install -y -qq --no-install-recommends python3=3.12.3-0ubuntu2.1 git=1:2.43.0-1ubuntu7.4 util-linux=2.39.3-9ubuntu6.3 > /dev/null; \
    rm -rf /var/lib/apt/lists/*
# Harbor RewardKit, pre-resolved so test.sh runs `uvx --offline` without PyPI access at grading time.
COPY --from=ghcr.io/astral-sh/uv:0.9.5@sha256:f459f6f73a8c4ef5d69f4e6fbbdb8af751d6fa40ec34b39a1ab469acd6e289b7 /uv /uvx /bin/
ENV UV_CACHE_DIR=/opt/uv-cache UV_PYTHON_INSTALL_DIR=/opt/uv-python LITELLM_LOCAL_MODEL_COST_MAP=True
RUN set -eux; \
    uv python install 3.12.12; \
    UV_PYTHON=3.12.12 uvx --from 'harbor-rewardkit==0.2.3' rewardkit --help >/dev/null; \
    chmod -R a+rX /opt/uv-cache /opt/uv-python
COPY --from=deps /opt/m2 /opt/m2
COPY --from=record /opt/tika-recordings /opt/tika-recordings
COPY --from=record /opt/tika-corpus /opt/tika-corpus
COPY . /tests/
# The delivery is built and its server runs as the unprivileged grader user (uid 1000), offline, with Maven's
# repository at /opt/m2/repository; the recordings and the corpus documents stay root-only.
RUN set -eux; \
    usermod -l grader -d /home/grader -m ubuntu; \
    groupmod -n grader ubuntu; \
    test "$(id -u grader)" = 1000; \
    sed -i '0,/settings-1\.2\.0\.xsd">/s//&\n  <localRepository>\/opt\/m2\/repository<\/localRepository>\n  <offline>true<\/offline>/' /usr/share/maven/conf/settings.xml; \
    grep -qx '  <localRepository>/opt/m2/repository</localRepository>' /usr/share/maven/conf/settings.xml; \
    chown -R grader:grader /opt/m2; \
    chmod -R a+rwX /opt/m2; \
    chown -R root:root /opt/tika-recordings /opt/tika-corpus; \
    chmod -R go-rwx /opt/tika-recordings /opt/tika-corpus; \
    test -s /opt/tika-recordings/recordings.json; \
    test ! -e /opt/tika-original; \
    test ! -e /opt/m2/repository/org/apache/tika/tika-server-core; \
    chmod 755 /tests/test.sh
WORKDIR /tests
