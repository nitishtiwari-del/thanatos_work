#!/usr/bin/env bash

### #################################################################
### This script is used to bootstrap the environment for the workshop
### #################################################################

MICRONAUT_VERSION=4.8.3
LAUNCH_URL="https://launch.micronaut.io/create/default"
LAUNCH_OPTIONS="lang=JAVA&build=MAVEN&test=JUNIT&javaVersion=JDK_17&version=$MICRONAUT_VERSION&features=data-jpa&features=postgres&features=micronaut-test-rest-assured"

echo "### Removes all the generated files from the project"
rm -rf pom.xml \
  quarkus-app \
  micronaut-app \
  springboot-app

echo "### Bootstraps the Quarkus App"
curl --location --request GET "$LAUNCH_URL/io.containerapps.javaruntime.workshop.quarkus.quarkus-app?$LAUNCH_OPTIONS" --output quarkus-app.zip && unzip -o quarkus-app.zip -d quarkus-app && rm quarkus-app.zip

echo "### Bootstraps the Micronaut App"
curl --location --request GET "$LAUNCH_URL/io.containerapps.javaruntime.workshop.micronaut.micronaut-app?$LAUNCH_OPTIONS" --output micronaut-app.zip && unzip -o micronaut-app.zip -d micronaut-app && rm micronaut-app.zip

echo "### Bootstraps the Spring Boot App"
curl --location --request GET "$LAUNCH_URL/io.containerapps.javaruntime.workshop.springboot.springboot-app?$LAUNCH_OPTIONS&features=http-client" --output springboot-app.zip && unzip -o springboot-app.zip -d springboot-app && rm springboot-app.zip

echo "### Creates a Parent POM"
echo -e "<?xml version=\"1.0\"?>
<project xsi:schemaLocation=\"http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd\"
         xmlns=\"http://maven.apache.org/POM/4.0.0\"
         xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\">
  <modelVersion>4.0.0</modelVersion>
  <groupId>io.containerapps.javaruntime.workshop</groupId>
  <artifactId>parent</artifactId>
  <version>1.0.0-SNAPSHOT</version>
  <packaging>pom</packaging>
  <name>Azure Container Apps and Java Runtimes Workshop</name>
  
  <modules>
    <module>micronaut-app</module>
    <module>quarkus-app</module>
    <module>springboot-app</module>
  </modules>

</project>
" >> pom.xml


echo "### Adding .editorconfig file"
echo -e "# EditorConfig helps developers define and maintain consistent
# coding styles between different editors and IDEs
# editorconfig.org

root = true

[*]

# We recommend you to keep these unchanged
end_of_line = lf
charset = utf-8
trim_trailing_whitespace = true
insert_final_newline = true

# Change these settings to your own preference
indent_style = space
indent_size = 4

[*.{ts, tsx, js, jsx, json, css, scss, yml}]
indent_size = 2

[*.md]
trim_trailing_whitespace = false
max_line_length = 1024
" >> quarkus-app/.editorconfig

cp quarkus-app/.editorconfig micronaut-app/.editorconfig
cp quarkus-app/.editorconfig springboot-app/.editorconfig

echo "### Running all the Tests"
mvn test-compile
