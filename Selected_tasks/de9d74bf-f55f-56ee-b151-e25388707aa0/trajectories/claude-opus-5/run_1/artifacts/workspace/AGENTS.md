# pay-ledger

The GOV.UK Pay ledger service: an event store fed by the payment event queue and by `POST /v1/event`,
projected into transactions, payouts, agreements and payment instruments, with search, CSV downloads,
reports, the event ticker and the redaction task on top.

## Shape of the code

* Spring Boot 3.5 on Java 25, Spring MVC on Jetty, Spring JDBC with Spring managed transactions,
  PostgreSQL, Liquibase, and the AWS SDK for SQS and SNS.
* `app` holds the entry point, the typed configuration, the admin port and the shared web components;
  every other package is a feature with its `resource`, `service`, `dao`, `model` and `entity` classes.
* `LedgerApp` dispatches the three commands the jar takes (`server`, `db migrate`,
  `waitOnDependencies`) and accepts and ignores a trailing configuration file argument.
* Configuration comes only from the environment: `application.yaml` maps the environment variables
  described in `README.MD` onto `LedgerConfig` and the Spring properties.

## Things that are easy to break

* The answers of the service are compared byte for byte by its consumers, so beware of anything that
  changes the order of the keys of a JSON answer. In particular `<parameters>false</parameters>` in the
  compiler configuration keeps the names of constructor parameters out of the class files: with them
  Jackson treats constructors as creators and orders properties differently.
* Query parameters are read by `QueryParamArgumentResolver`, which keeps the semantics the service has
  always had: an empty value falls back to the declared default, repeated parameters fill a collection,
  enums and booleans are read leniently, and a value that does not convert ends as a 404 (400 for an
  enum).
* Errors are turned into answers in `LedgerExceptionHandler` alone: `ErrorResponse` for the errors the
  service raises itself, `ErrorMessage` (`{"code":...,"message":...}`) for everything else.
* The links of a search answer are built from the `Host` header of the request by `RequestUri`, and the
  query string is encoded by `QueryStringEncoder`.
* `SqlParameters` converts entity and search values for the driver (enums to their name, zoned date
  times to offset date times) and refuses an empty list, which is not valid in an `IN` clause.

## Tests

`mvn verify` runs the unit tests with Surefire and the integration tests (`*IT`) with Failsafe. The
integration tests extend `IntegrationTest`, which starts the service with `@SpringBootTest` against the
PostgreSQL on this host (database `ledger`) with `FakeSqsClient` standing in for the payment event queue.
