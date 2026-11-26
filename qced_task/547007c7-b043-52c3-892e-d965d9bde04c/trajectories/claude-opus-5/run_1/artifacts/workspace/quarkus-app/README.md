# Azure Container Apps and Java Runtimes Workshop :: Quarkus

This project uses Micronaut, the framework for modular, easily testable microservice applications.

If you want to learn more about Micronaut, please visit its website: https://micronaut.io/ .

## Running the application in dev mode

You can run your application and have it restarted when its sources change using:
```shell script
./mvnw mn:run
```

## Packaging and running the application

The application can be packaged using:
```shell script
./mvnw package
```
It produces the `quarkus-app-1.0.0-SNAPSHOT.jar` file in the `target/` directory, which embeds all
the dependencies of the application.

The application is now runnable using `java -jar target/quarkus-app-1.0.0-SNAPSHOT.jar`.

## Creating a native executable

You can create a native executable using:
```shell script
./mvnw package -Dpackaging=native-image
```

You can then execute your native executable with: `./target/quarkus-app`

If you want to learn more about building native executables, please consult
https://micronaut-projects.github.io/micronaut-maven-plugin/latest/examples/package.html.

## Running the app locally with Docker

First package the app, then run these commands:

```sh
docker build -f src/main/docker/Dockerfile.jvm -t "$PROJECT/$QUARKUS_APP:latest" .

docker run -i --rm -p 8701:8701 \
  -e QUARKUS_DATASOURCE_USERNAME="$POSTGRES_DB_ADMIN" \
  -e QUARKUS_DATASOURCE_PASSWORD="$POSTGRES_DB_PWD" \
  -e QUARKUS_DATASOURCE_JDBC_URL="$POSTGRES_DB_CONNECT_STRING" \
  ${PROJECT}/${QUARKUS_APP}:latest
```

## Related Guides

- Micronaut Data Hibernate JPA ([guide](https://micronaut-projects.github.io/micronaut-data/latest/guide/#hibernate)): Access the database with JPA entities and repositories
- Micronaut Jackson Databind ([guide](https://micronaut-projects.github.io/micronaut-core/latest/guide/#jsonBinding)): JSON serialization support
- Micronaut JDBC Connection Pool ([guide](https://micronaut-projects.github.io/micronaut-sql/latest/guide/index.html#jdbc)): Connect to the PostgreSQL database via JDBC
- Micronaut HTTP Server ([guide](https://micronaut-projects.github.io/micronaut-core/latest/guide/#httpServer)): REST endpoint framework implementing routes with controllers
