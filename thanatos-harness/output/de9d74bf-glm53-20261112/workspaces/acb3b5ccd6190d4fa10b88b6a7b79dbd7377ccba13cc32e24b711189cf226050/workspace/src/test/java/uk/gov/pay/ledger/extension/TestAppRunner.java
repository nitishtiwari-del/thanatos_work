package uk.gov.pay.ledger.extension;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.builder.SpringApplicationBuilder;
import org.springframework.context.ConfigurableApplicationContext;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.datasource.SimpleDriverDataSource;
import software.amazon.awssdk.services.sqs.SqsClient;
import uk.gov.pay.ledger.app.DatabaseMigrator;
import uk.gov.pay.ledger.app.EnvironmentConfigFactory;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.rule.PostgresTestDocker;
import uk.gov.pay.ledger.rule.SqsTestDocker;

import java.io.File;
import java.io.IOException;
import java.net.ServerSocket;
import java.sql.Driver;
import java.util.ArrayList;
import java.util.List;
import java.util.Properties;

import static uk.gov.pay.ledger.rule.PostgresTestDocker.getConnectionUrl;
import static uk.gov.pay.ledger.rule.PostgresTestDocker.getDbPassword;
import static uk.gov.pay.ledger.rule.PostgresTestDocker.getDbUsername;
import static uk.gov.pay.ledger.rule.PostgresTestDocker.getOrCreate;

/**
 * Runs the service, as the original service's build ran it for its tests: against the local
 * PostgreSQL database and the in-process stand-in for Amazon SQS, applying the configuration
 * overrides each test asks for.
 */
public class TestAppRunner {

    private static final Logger logger = LoggerFactory.getLogger(TestAppRunner.class);

    private final ConfigurableApplicationContext applicationContext;
    private final NamedParameterJdbcTemplate jdbcTemplate;
    private final SqsClient sqsClient;
    private final int port;
    private final List<String> properties = new ArrayList<>();

    public TestAppRunner(ConfigOverride... configOverrides) {
        getOrCreate();

        sqsClient = SqsTestDocker.initialise(List.of("event-queue"));

        port = freePort();
        property("PORT", String.valueOf(port));
        property("ADMIN_PORT", String.valueOf(freePort()));
        property("BIND_HOST", "127.0.0.1");
        property("DB_HOST", "127.0.0.1");
        property("DB_NAME", "ledger_test");
        property("DB_USER", getDbUsername());
        property("DB_PASSWORD", getDbPassword());
        property("DB_SSL_OPTION", "");
        property("AWS_SQS_ENDPOINT", SqsTestDocker.getEndpoint());
        property("AWS_SQS_PAYMENT_EVENT_QUEUE_URL", SqsTestDocker.getQueueUrl("event-queue"));
        property("AWS_SQS_NON_STANDARD_SERVICE_ENDPOINT", "true");
        property("AWS_SQS_REGION", "region-1");
        property("AWS_SECRET_KEY", "x");
        property("AWS_ACCESS_KEY", "x");
        property("AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS", "0");
        property("AWS_SQS_MESSAGE_MAXIMUM_BATCH_SIZE", "10");
        property("SNS_ENABLED", "false");
        property("AWS_SNS_ENDPOINT", SqsTestDocker.getEndpoint());
        property("AWS_SNS_NON_STANDARD_SERVICE_ENDPOINT", "true");
        property("SNS_TOPIC_CARD_PAYMENT_EVENTS_ARN", "arn:aws:sns:region-1:123456789012:card-payment-events");
        property("SNS_TOPIC_CARD_PAYMENT_DISPUTE_EVENTS_ARN",
                "arn:aws:sns:region-1:123456789012:card-payment-dispute-events");
        for (ConfigOverride override : configOverrides) {
            property(override.getName(), override.getValue());
        }

        new DatabaseMigrator(EnvironmentConfigFactory.fromEnvironment()).migrate();

        applicationContext = new SpringApplicationBuilder(LedgerApp.class)
                .properties("spring.application.name=pay-ledger-test")
                .run();

        jdbcTemplate = new NamedParameterJdbcTemplate(dataSource());
        logger.info("Test service started on port {}", port);
    }

    public void stop() {
        properties.forEach(System::clearProperty);
        properties.clear();
        applicationContext.close();
    }

    /**
     * The service, with the port its application connector listens on.
     */
    public TestApp getAppRule() {
        return new TestApp(applicationContext, port);
    }

    public NamedParameterJdbcTemplate getJdbcTemplate() {
        return jdbcTemplate;
    }

    public SqsClient getSqsClient() {
        return sqsClient;
    }

    private void property(String name, String value) {
        System.setProperty(name, value);
        properties.add(name);
    }

    private SimpleDriverDataSource dataSource() {
        SimpleDriverDataSource dataSource = new SimpleDriverDataSource();
        dataSource.setUrl(getConnectionUrl());
        dataSource.setUsername(getDbUsername());
        dataSource.setPassword(getDbPassword());
        try {
            dataSource.setDriverClass((Class<? extends Driver>) Class.forName("org.postgresql.Driver")
                    .asSubclass(Driver.class));
        } catch (ClassNotFoundException e) {
            throw new IllegalStateException("PostgreSQL driver not found", e);
        }
        Properties properties = new Properties();
        properties.setProperty("user", getDbUsername());
        properties.setProperty("password", getDbPassword());
        dataSource.setConnectionProperties(properties);
        return dataSource;
    }

    /**
     * The running service of a test: its application port and its application class.
     */
    public record TestApp(ConfigurableApplicationContext applicationContext, int port) {

        public int getLocalPort() {
            return port;
        }

        public LedgerApp getApplication() {
            return (LedgerApp) applicationContext.getBean(LedgerApp.class);
        }
    }

    private static int freePort() {
        try (ServerSocket socket = new ServerSocket(0)) {
            socket.setReuseAddress(true);
            return socket.getLocalPort();
        } catch (IOException e) {
            throw new IllegalStateException("No free port available for the test service", e);
        }
    }
}
