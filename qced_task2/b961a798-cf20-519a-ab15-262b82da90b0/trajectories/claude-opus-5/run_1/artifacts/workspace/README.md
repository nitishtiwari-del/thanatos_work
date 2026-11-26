# microservice-api-spring-boot
[![Build Status](https://github.com/jonashackt/microservice-api-spring-boot/workflows/build-publish/badge.svg)](https://github.com/jonashackt/microservice-api-spring-boot/actions)
[![renovateenabled](https://img.shields.io/badge/renovate-enabled-yellow)](https://renovatebot.com)
[![versionquarkus](https://img.shields.io/badge/dynamic/xml?color=brightgreen&url=https://raw.githubusercontent.com/jonashackt/microservice-api-spring-boot/master/pom.xml&query=%2F%2A%5Blocal-name%28%29%3D%27project%27%5D%2F%2A%5Blocal-name%28%29%3D%27properties%27%5D%2F%2A%5Blocal-name%28%29%3D%27quarkus.platform.version%27%5D&label=quarkus)](https://github.com/quarkusio/quarkus)

Example project showing how to interact with a Nuxt.js / Vue.js based frontend (https://github.com/jonashackt/microservice-ui-nuxt-js) building a Quarkus microservice

```shell
┌────────────────────────────────┐
│                                │
│                                │
│    microservice-ui-nuxt-js     │
│                                │
│                                │
└───────────────┬────────────────┘
                │
                │
┌───────────────▼────────────────┐
│                                │
│                                │
│  microservice-api-spring-boot  │
│                                │
│                                │
└────────────────────────────────┘
```

The repository keeps its name, its package names and its API - only the framework underneath changed.


## The API

| Request                                | Answer                                                              |
|----------------------------------------|---------------------------------------------------------------------|
| `GET /api/hello`                       | the hello text                                                      |
| `POST /api/user/{lastName}/{firstName}`| `201` with the id of the stored user as a JSON number               |
| `GET /api/user/{id}`                   | the user as JSON, or `404` if there is none                         |
| `GET /api/secured`                     | the secured text, with the HTTP Basic user `sina` / `miller`        |
| `GET /actuator`                        | the exposed management endpoints                                    |
| `GET /actuator/health`                 | `{"status":"UP"}` - the health check of the load balancer           |

Percent-encoded names are decoded, so `POST /api/user/M%C3%BCller/Sina` stores `Sina Müller`.


## Build, test and run

The build needs JDK 21 and Maven:

```shell
# compile, run the tests and package the application
mvn package

# run the packaged application - it listens on http://localhost:8098
java -jar target/quarkus-app/quarkus-run.jar

# run only the tests
mvn test

# develop with live reload
mvn quarkus:dev
```

`mvn package` produces the Quarkus
[fast-jar](https://quarkus.io/guides/maven-tooling#fast-jar) layout in `target/quarkus-app`, so the
whole directory is needed to run the application - `quarkus-run.jar` is only its entry point.

A quick look around:

```shell
curl localhost:8098/api/hello
curl -i -X POST localhost:8098/api/user/Siegmund/Norbert
curl localhost:8098/api/user/1
curl -i localhost:8098/api/secured
curl -u sina:miller localhost:8098/api/secured
curl localhost:8098/actuator/health
```


## How the application is built

The application is a [Quarkus](https://quarkus.io) application on the
`io.quarkus.platform:quarkus-bom` platform:

* `quarkus-vertx-http` serves the HTTP API with [Vert.x web](https://vertx.io/docs/vertx-web/java/)
  routes,
* `quarkus-jackson` writes the JSON payloads,
* `quarkus-hibernate-orm-panache` with `quarkus-jdbc-h2` stores the users in an in-memory database,
* `quarkus-junit5` and REST Assured drive the tests.

The classes are the ones the API always had:

| Class                                                                                      | Role                                                        |
|--------------------------------------------------------------------------------------------|-------------------------------------------------------------|
| [BackendController](src/main/java/de/jonashackt/springbootvuejs/controller/BackendController.java) | the endpoints below `/api`                           |
| [UserRepository](src/main/java/de/jonashackt/springbootvuejs/repository/UserRepository.java)       | the Panache repository with the finders by name      |
| [User](src/main/java/de/jonashackt/springbootvuejs/domain/User.java)                               | the stored entity                                    |
| [UserNotFoundException](src/main/java/de/jonashackt/springbootvuejs/exception/UserNotFoundException.java) | answered with `404`                            |
| [MicroserviceApiApplication](src/main/java/de/jonashackt/springbootvuejs/MicroserviceApiApplication.java) | starts the application                         |

### The HTTP behaviour of the API

The API is used by a browser frontend from another origin and sits behind a load balancer, so its
answers are more than the endpoints above: cross-origin requests, the Basic challenge, the security
response headers, the error documents and the management endpoints all belong to its contract. They
are implemented as one explicit chain of Vert.x route handlers in
[de.jonashackt.springbootvuejs.web](src/main/java/de/jonashackt/springbootvuejs/web), wired together
by [HttpPipeline](src/main/java/de/jonashackt/springbootvuejs/web/HttpPipeline.java):

1. [RequestFirewall](src/main/java/de/jonashackt/springbootvuejs/web/RequestFirewall.java) rejects
   request lines the HTTP layer refuses and paths that are suspiciously encoded or segmented
   (`..` and `.` segments, `//`, `;`, `%2e`, `%25`, `%2f`, control characters, `TRACE`),
2. [SecurityHeaders](src/main/java/de/jonashackt/springbootvuejs/web/SecurityHeaders.java) adds the
   caching, MIME-sniffing, framing and XSS-protection headers,
3. [CrossOriginRequests](src/main/java/de/jonashackt/springbootvuejs/web/CrossOriginRequests.java)
   answers preflights, allows every origin for the methods an endpoint serves and rejects anything
   else as an invalid CORS request,
4. [HttpBasicAuthentication](src/main/java/de/jonashackt/springbootvuejs/web/HttpBasicAuthentication.java)
   reads the credentials and protects `/api/secured`,
5. [ApiRoutes](src/main/java/de/jonashackt/springbootvuejs/web/ApiRoutes.java) matches the path and
   the method, answers `OPTIONS` with the methods an endpoint serves and hands the request to
   [BackendController](src/main/java/de/jonashackt/springbootvuejs/controller/BackendController.java)
   or [ManagementEndpoints](src/main/java/de/jonashackt/springbootvuejs/web/ManagementEndpoints.java),
6. [ContentNegotiation](src/main/java/de/jonashackt/springbootvuejs/web/ContentNegotiation.java) and
   [Responses](src/main/java/de/jonashackt/springbootvuejs/web/Responses.java) pick the response
   media type from the `Accept` header, while
   [ErrorResponses](src/main/java/de/jonashackt/springbootvuejs/web/ErrorResponses.java) renders
   every error as a JSON error document, as the error page or without a body.

[ApiBehaviourTest](src/test/java/de/jonashackt/springbootvuejs/web/ApiBehaviourTest.java) covers
that behaviour, [BackendControllerTest](src/test/java/de/jonashackt/springbootvuejs/controller/BackendControllerTest.java)
the endpoints and [UserRepositoryTest](src/test/java/de/jonashackt/springbootvuejs/repository/UserRepositoryTest.java)
the repository.

### Configuration

Everything that can be configured is in
[application.properties](src/main/resources/application.properties): the port `8098` the frontend
proxies to, the credentials and realm of the secured endpoint and the in-memory database.


## Acting as API backend for Nuxt.js frontend

The frontend is deployed separately from the backend, which only acts as the API now - and that has
an implication on the backend: the browser sends its requests from another origin, so the API has to
answer cross-origin requests itself.

[CrossOriginRequests](src/main/java/de/jonashackt/springbootvuejs/web/CrossOriginRequests.java)
does that for all endpoints below `/api`:

* a simple cross-origin request is answered with `Access-Control-Allow-Origin: *` as long as it uses
  a method the endpoint serves - `GET`, `HEAD` and `POST` are the methods a browser may use without
  asking first,
* a preflight (`OPTIONS` with `Origin` and `Access-Control-Request-Method`) is answered right away
  with the allowed methods, the requested headers and `Access-Control-Max-Age: 1800`,
* everything else - an unknown path, a method the endpoint does not serve, a malformed `Origin` - is
  answered with `403 Invalid CORS request`,
* every answer carries `Vary: Origin, Access-Control-Request-Method, Access-Control-Request-Headers`,
  so caches keep the answers apart.

Requests from the API's own origin are no cross-origin requests at all and are answered without any
`Access-Control-*` header.


## GitHub Actions: Build, create Container Image with Paketo.io & Publish to GitHub Container Registry

Our [build-publish.yml](.github/workflows/build-publish.yml) builds and tests the application using
JDK 21. It also uses Paketo.io / Cloud Native Buildpacks to create a Container image (incl. a Paketo
cache image to speed up builds, see https://stackoverflow.com/a/66598693/4964553) and publish it to
GitHub Container Registry:

```yaml
name: build-publish

on: [push]

jobs:
  build-and-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6

      - name: Set up JDK 21
        uses: actions/setup-java@v5
        with:
          distribution: 'temurin'
          java-version: 21

      - name: Build with Maven
        run: mvn package --batch-mode --no-transfer-progress

  publish-to-gh-container-registry:
    needs: build-and-test
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v6

      - name: Login to GitHub Container Registry
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Install pack CLI via the official buildpack Action https://github.com/buildpacks/github-actions#setup-pack-cli-action
        uses: buildpacks/github-actions/setup-pack@v5.12.5

      - name: Build app with pack CLI & publish to GitHub Container Registry
        run: |
          pack build ghcr.io/jonashackt/microservice-api-spring-boot:latest \
              --builder paketobuildpacks/builder-jammy-base \
              --path . \
              --env "BP_OCI_SOURCE=https://github.com/jonashackt/microservice-api-spring-boot" \
              --env "BP_JVM_VERSION=21" \
              --env "BP_MAVEN_BUILT_ARTIFACT=target/quarkus-app" \
              --cache-image ghcr.io/jonashackt/microservice-api-spring-boot-paketo-cache-image:latest \
              --publish
```

`BP_MAVEN_BUILT_ARTIFACT` points the Paketo Java buildpack at the directory `mvn package` produces,
so the image contains the whole `quarkus-app` layout and starts it with `quarkus-run.jar`.


## Deploy to AWS Fargate with Pulumi

Using Pulumi we can create our AWS resources using vendor neutral Infrastructure-as-Code. So let's
create a Pulumi project using the Pulumi CLI:

```shell
mkdir deployment && cd deployment
pulumi new aws-typescript
```

Then inside our Pulumi program [index.ts](deployment/index.ts) we can use everything discovered in
https://github.com/jonashackt/pulumi-typescript-aws-fargate to deploy our app, which is already
packaged by Paketo.io and published at the GitHub Container Registry.

Now running a `pulumi up --stack dev` should launch our ECS Cluster, Security Groups, the
Loadbalancer and our Fargate Service (incl. TaskDefinition etc.). This is a whole bunch of services,
I prepared an Asciinema for this also:

[![asciicast](https://asciinema.org/a/411968.svg)](https://asciinema.org/a/411968)


## Solving the Restarting-Loop-Problem in Fargate with TargetGroup HealthChecks

The setup is great, but AWS keeps restarting my Tasks aka Containers all the time - so the
containers don't really get available, they are terminated all the time!

The problem is, we didn't define any healthchecks inside our Fargate Taskdefinitions. And the hello
world examples like https://www.pulumi.com/docs/tutorials/aws/ecs-fargate/ also don't show us how to
configure the correct health check urls.

Even the documentation at https://www.pulumi.com/docs/reference/pkg/nodejs/pulumi/awsx/lb/ doesn't
have an out-of-the-box example, although there are detailed docs about
[Manually Configuring Target Groups](https://www.pulumi.com/docs/guides/crosswalk/aws/elb/#manually-configuring-target-groups).

We need to extend our Pulumi program slightly here because of the need to define the health check
URL for our Fargate TaskDefinitions (see
https://stackoverflow.com/questions/67405335/pulumi-aws-ecs-fargate-tasks-caught-in-restart-loop-how-to-configure-loadbala):

```typescript
// The APIs port
const port = 8098;

// Create a ApplicationLoadBalancer to listen for requests and route them to the container.
const alb = new awsx.lb.ApplicationLoadBalancer("fargateAlb");

// Create TargetGroup & Listener manually (see https://www.pulumi.com/docs/reference/pkg/nodejs/pulumi/awsx/lb/)
// so that we can configure the TargetGroup HealthCheck as described in (https://www.pulumi.com/docs/guides/crosswalk/aws/elb/#manually-configuring-target-groups)
// otherwise our containers will be restarted every time, since the TargetGroup HealthChecks Status
// always goes to unhealthy
const albTargetGroup = alb.createTargetGroup("fargateAlbTargetGroup", {
    port: port,
    protocol: "HTTP",
    healthCheck: {
        // Use the health endpoint of the API
        path: "/actuator/health"
    }
});

const albListener = albTargetGroup.createListener("fargateAlbListener", { port: port, protocol: "HTTP" });

// Define Container image published to the GitHub Container Registry
const service = new awsx.ecs.FargateService("microservice-api-spring-boot", {
    taskDefinitionArgs: {
        containers: {
            microservice_api_spring_boot: {
                image: "ghcr.io/jonashackt/microservice-api-spring-boot:latest",
                memory: 768,
                portMappings: [ albListener ]
            },
        },
    },
    desiredCount: 2,
});
```

First we need to explicitely create an ApplicationLoadBalancer using
`const alb = new awsx.lb.ApplicationLoadBalancer("fargateAlb");`. From the `alb` variable we're able
to call `alb.createTargetGroup()`, where we can configure a health check path (see this for more
info https://www.pulumi.com/docs/guides/crosswalk/aws/elb/#manually-configuring-target-groups)!

After having created the `ApplicationTargetGroup` we need to create an `ApplicationListener`, which
we previously only needed to create in our hello world example. The `FargateService` stays the same
- except of explicitely using the `ApplicationListener` inside the `portMappings` defintion.

Now our Fargate Tasks stop beeing stopped and created over and over again. And inside our
TargetGroup we should see our healthy Fargate Containers:

![alb-targetGroup-health-checks-green-with-fargate-containers](screenshots/alb-targetGroup-health-checks-green-with-fargate-containers.png)


## GitHub Actions: Deploy to AWS Fargate using Pulumi

As already described here: https://github.com/jonashackt/azure-training-pulumi#pulumi-with-github-actions
there are some steps to take in order to use Pulumi with GitHub Actions.

https://www.pulumi.com/docs/guides/continuous-delivery/github-actions/

It's really cool to see that there's a Pulumi GitHub action project
https://github.com/pulumi/actions already ready for us.


#### Create needed GitHub Repository Secrets

First we need to create 3 new GitHub Repository Secrets (encrypted variables) in your repo under
`Settings/Secrets`.

We should start to create a new Pulumi Access Token `PULUMI_ACCESS_TOKEN` at
https://app.pulumi.com/jonashackt/settings/tokens

Now we need to create the AWS specific variables: `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`
(they need to be exactly named like this, see
https://www.pulumi.com/docs/intro/cloud-providers/aws/setup/#environment-variables). Create them all
as GitHub Repository Secrets.


#### Create GitHub Actions workflows

The deployment is triggered by hand with
[deploy-manual.yml](.github/workflows/deploy-manual.yml), the undeployment with
[undeploy-manual.yml](.github/workflows/undeploy-manual.yml). Both check out the repository, set up
a node environment for Pulumi, install the Pulumi CLI using the great
[pulumi/action-install-pulumi-cli](https://github.com/pulumi/action-install-pulumi-cli) and then run
`pulumi up` respectively `pulumi destroy` inside the [deployment](deployment) directory.

This makes for a really nice GitHub Actions workflow in the UI:

![github-actions-fullworkflow](screenshots/github-actions-fullworkflow.png)


#### How to force Pulumi to deploy always the newest 'latest' Container image?

If we only use `ghcr.io/jonashackt/microservice-api-spring-boot:latest` inside our
`awsx.ecs.FargateService` definition, Pulumi doesn't see any changes and thus doesn't deploy new
versions of the same Container image tag anymore.

But there's a `--force-new-deployment` in the AWS CLI (see https://stackoverflow.com/a/48572274/4964553)
- and also a boolean parameter `forceNewDeployment` inside the `aws.ecs.Service`
(https://www.pulumi.com/docs/reference/pkg/aws/ecs/service/), which our `awsx.ecs.FargateService`
inherits from:

> Enable to force a new task deployment of the service. This can be used to update tasks to use a
> newer Docker image with same image/tag combination (e.g. myimage:latest)

So let's use it inside our [deployment/index.ts](deployment/index.ts):

```javascript
// Define Container image published to the GitHub Container Registry
const service = new awsx.ecs.FargateService("microservice-api-spring-boot", {
    taskDefinitionArgs: {
        containers: {
            microservice_api_spring_boot: {
                image: "ghcr.io/jonashackt/microservice-api-spring-boot:latest",
                memory: 768,
                portMappings: [ albListener ]
            },
        },
    },
    desiredCount: 2,
    forceNewDeployment: true
});
```
