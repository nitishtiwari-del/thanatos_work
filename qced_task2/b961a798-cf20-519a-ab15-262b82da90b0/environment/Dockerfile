# Agent image for man-microservice-api-spring-boot: microservice-api-spring-boot (Spring Boot 3.5.16) at its base
# commit in /workspace, JDK 21, Maven 3.9.11 and an offline Maven repository holding the original's dependency
# tree and the Quarkus 3.15.1 platform with the extensions listed in instruction.md.
FROM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS source
ARG REPO=https://github.com/jonashackt/microservice-api-spring-boot.git
ARG COMMIT=5260eb62fb2d53413ea2f4f4d643b188aca5881b
RUN set -eux; \
    git init -q /src; \
    git -C /src fetch -q --depth 1 "$REPO" "$COMMIT"; \
    git -C /src checkout -q --detach FETCH_HEAD; \
    test "$(git -C /src rev-parse HEAD)" = "$COMMIT"

FROM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237 AS cache
ENV MAVEN_OPTS="-Dmaven.repo.local=/opt/m2/repository"
COPY --from=source /src/ /restore/base/
# The original build and its test suite, so the Spring Boot application can be built, tested and run offline.
RUN cd /restore/base && rm -rf .git && mvn -B -ntp clean deploy -Dmaven.install.skip=true -Dmaven.deploy.skip=true && mvn -B -ntp spring-boot:help -Ddetail=false >/dev/null
# A throwaway Quarkus project that resolves the platform BOM, the Maven plugins and every cached extension.
RUN mkdir -p /restore/target/src/main/java/prefetch /restore/target/src/test/java/prefetch /restore/target/src/main/resources
COPY <<'EOF' /restore/target/pom.xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 http://maven.apache.org/xsd/maven-4.0.0.xsd">
  <modelVersion>4.0.0</modelVersion>
  <groupId>prefetch</groupId>
  <artifactId>prefetch</artifactId>
  <version>1</version>
  <properties>
    <maven.compiler.release>21</maven.compiler.release>
    <project.build.sourceEncoding>UTF-8</project.build.sourceEncoding>
    <quarkus.platform.version>3.15.1</quarkus.platform.version>
  </properties>
  <dependencyManagement>
    <dependencies>
      <dependency>
        <groupId>io.quarkus.platform</groupId>
        <artifactId>quarkus-bom</artifactId>
        <version>${quarkus.platform.version}</version>
        <type>pom</type>
        <scope>import</scope>
      </dependency>
    </dependencies>
  </dependencyManagement>
  <dependencies>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-arc</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-rest-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jackson</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-vertx-http</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-reactive-routes</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-undertow</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-orm-panache</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-hibernate-validator</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-jdbc-h2</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-security</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-elytron-security-properties-file</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-smallrye-health</artifactId></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-junit5</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.quarkus</groupId><artifactId>quarkus-test-security</artifactId><scope>test</scope></dependency>
    <dependency><groupId>io.rest-assured</groupId><artifactId>rest-assured</artifactId><scope>test</scope></dependency>
  </dependencies>
  <build>
    <plugins>
      <plugin>
        <groupId>io.quarkus.platform</groupId>
        <artifactId>quarkus-maven-plugin</artifactId>
        <version>${quarkus.platform.version}</version>
        <extensions>true</extensions>
        <executions>
          <execution>
            <goals><goal>build</goal><goal>generate-code</goal><goal>generate-code-tests</goal></goals>
          </execution>
        </executions>
      </plugin>
      <plugin>
        <artifactId>maven-compiler-plugin</artifactId>
        <version>3.13.0</version>
        <configuration><compilerArgs><arg>-parameters</arg></compilerArgs></configuration>
      </plugin>
      <plugin>
        <artifactId>maven-surefire-plugin</artifactId>
        <version>3.2.5</version>
        <configuration>
          <systemPropertyVariables>
            <java.util.logging.manager>org.jboss.logmanager.LogManager</java.util.logging.manager>
          </systemPropertyVariables>
        </configuration>
      </plugin>
    </plugins>
  </build>
</project>
EOF
COPY <<'EOF' /restore/target/src/main/java/prefetch/Item.java
package prefetch;

import io.quarkus.hibernate.orm.panache.PanacheEntity;
import jakarta.persistence.Entity;

@Entity
public class Item extends PanacheEntity {
    public String name;
}
EOF
COPY <<'EOF' /restore/target/src/main/java/prefetch/PingResource.java
package prefetch;

import jakarta.ws.rs.GET;
import jakarta.ws.rs.Path;

@Path("/ping")
public class PingResource {
    @GET
    public String ping() {
        return "pong";
    }
}
EOF
COPY <<'EOF' /restore/target/src/test/java/prefetch/PingTest.java
package prefetch;

import io.quarkus.test.junit.QuarkusTest;
import org.junit.jupiter.api.Test;

import static io.restassured.RestAssured.when;
import static org.hamcrest.Matchers.is;

@QuarkusTest
class PingTest {
    @Test
    void ping() {
        when().get("/ping").then().statusCode(200).body(is("pong"));
    }
}
EOF
COPY <<'EOF' /restore/target/src/main/resources/application.properties
quarkus.datasource.db-kind=h2
quarkus.datasource.jdbc.url=jdbc:h2:mem:prefetch
quarkus.hibernate-orm.database.generation=drop-and-create
quarkus.security.users.embedded.enabled=true
quarkus.security.users.embedded.plain-text=true
quarkus.security.users.embedded.users.u=p
EOF
# The full lifecycle (clean through deploy, with install and deploy skipped) caches its default plugins too.
RUN cd /restore/target && mvn -B -ntp clean deploy -Dmaven.install.skip=true -Dmaven.deploy.skip=true && mvn -B -ntp quarkus:help -Ddetail=false >/dev/null
# Groovy 5.0.3 test-scope artifacts: when a ported test suite pins a rest-assured
# newer than the Quarkus BOM default, the newer rest-assured transitively needs
# groovy 5.0.3 instead of the BOM-pinned 4.x. Seed them so an offline build still
# resolves. These artifacts are additive; nothing else in /opt/m2/repository changes.
RUN set -eux; cd /restore/target; for a in groovy groovy-xml groovy-json groovy-test; do \
      mvn -B -ntp org.apache.maven.plugins:maven-dependency-plugin:3.6.1:get \
        -Dartifact="org.apache.groovy:$a:5.0.3:jar" -Dtransitive=true; \
    done
RUN rm -rf /restore

FROM maven:3.9.11-eclipse-temurin-21@sha256:6fdc855a6ed81d288ca7ca37ac6ff5e9308b612485c0801d70b25a858c83d237
ENV DEBIAN_FRONTEND=noninteractive PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN apt-get update && apt-get install -y --no-install-recommends python3=3.12.3-0ubuntu2.1 git=1:2.43.0-1ubuntu7.4 curl=8.5.0-2ubuntu10.16 ca-certificates=20260816ubuntu0.24.04.1 bash=5.2.21-2ubuntu4 procps=2:4.0.4-4ubuntu3.3 tmux=3.4-1ubuntu0.2 \
    && rm -rf /var/lib/apt/lists/*
COPY --from=cache /opt/m2/repository/ /opt/m2/repository/
# Every Maven run, for any user, resolves from /opt/m2/repository and never goes online.
COPY <<'EOF' /usr/share/maven/conf/settings.xml
<settings xmlns="http://maven.apache.org/SETTINGS/1.2.0">
  <localRepository>/opt/m2/repository</localRepository>
  <offline>true</offline>
</settings>
EOF
# Some tools look for the user settings under /root/.m2; give every user the same offline settings there.
RUN chmod 755 /root && mkdir -p /root/.m2 && cp /usr/share/maven/conf/settings.xml /root/.m2/settings.xml \
    && chmod -R a+rX /root/.m2
COPY --from=source /src/ /workspace/
RUN chmod -R a+rwX /opt/m2 && git config --system --add safe.directory /workspace \
    && test -z "$(git -C /workspace status --porcelain)"
WORKDIR /workspace
ENTRYPOINT []
CMD ["bash"]
