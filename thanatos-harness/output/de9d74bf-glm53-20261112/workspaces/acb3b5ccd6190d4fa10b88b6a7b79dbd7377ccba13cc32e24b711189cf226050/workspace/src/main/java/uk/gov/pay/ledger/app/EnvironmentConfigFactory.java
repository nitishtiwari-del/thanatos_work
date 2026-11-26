package uk.gov.pay.ledger.app;

import uk.gov.pay.ledger.app.config.ExpungeOrRedactHistoricalDataConfig;
import uk.gov.pay.ledger.app.config.QueueMessageReceiverConfig;
import uk.gov.pay.ledger.app.config.ReportingConfig;
import uk.gov.pay.ledger.app.config.SnsConfig;
import uk.gov.pay.ledger.app.config.SqsConfig;

import java.net.URI;

/**
 * Builds the typed service configuration from the environment variables read by the
 * original service's configuration file, with the same defaults. A Java system property
 * of the same name takes precedence over the environment variable.
 */
public class EnvironmentConfigFactory {

    private EnvironmentConfigFactory() {
    }

    public static LedgerConfig fromEnvironment() {
        String databaseUrl = "jdbc:postgresql://" + env("DB_HOST") + "/" + env("DB_NAME", "ledger")
                + "?sslfactory=org.postgresql.ssl.DefaultJavaSSLFactory&" + env("DB_SSL_OPTION", "");

        return new LedgerConfig(
                env("BIND_HOST", "127.0.0.1"),
                intEnv("PORT", 8080),
                intEnv("ADMIN_PORT", 0),
                new DataSourceConfig(databaseUrl, env("DB_USER"), env("DB_PASSWORD"), 4, 8),
                new SqsConfig(
                        booleanEnv("AWS_SQS_NON_STANDARD_SERVICE_ENDPOINT", false),
                        isEmpty(env("AWS_SQS_ENDPOINT", "")) ? null : URI.create(env("AWS_SQS_ENDPOINT", "")),
                        env("AWS_SQS_REGION"),
                        env("AWS_SECRET_KEY"),
                        env("AWS_ACCESS_KEY"),
                        env("AWS_SQS_PAYMENT_EVENT_QUEUE_URL"),
                        intEnv("AWS_SQS_MESSAGE_MAXIMUM_WAIT_TIME_IN_SECONDS", 20),
                        intEnv("AWS_SQS_MESSAGE_MAXIMUM_BATCH_SIZE", 10)),
                new SnsConfig(
                        booleanEnv("SNS_ENABLED", false),
                        booleanEnv("AWS_SNS_NON_STANDARD_SERVICE_ENDPOINT", false),
                        isEmpty(env("AWS_SNS_ENDPOINT", "")) ? null : URI.create(env("AWS_SNS_ENDPOINT", "")),
                        env("AWS_SECRET_KEY"),
                        env("AWS_ACCESS_KEY"),
                        env("AWS_SNS_REGION", "eu-west-1"),
                        env("SNS_TOPIC_CARD_PAYMENT_EVENTS_ARN"),
                        env("SNS_TOPIC_CARD_PAYMENT_DISPUTE_EVENTS_ARN"),
                        booleanEnv("PUBLISH_CARD_PAYMENT_EVENTS_TO_SNS", false),
                        booleanEnv("PUBLISH_CARD_PAYMENT_DISPUTE_EVENTS_TO_SNS", false)),
                new QueueMessageReceiverConfig(
                        booleanEnv("BACKGROUND_PROCESSING_ENABLED", true),
                        intEnv("QUEUE_MESSAGE_RECEIVER_THREAD_DELAY_IN_MILLISECONDS", 1),
                        intEnv("QUEUE_MESSAGE_RECEIVER_NUMBER_OF_THREADS", 1),
                        intEnv("QUEUE_MESSAGE_RETRY_DELAY_IN_SECONDS", 900)),
                new ReportingConfig(
                        intEnv("STREAMING_CSV_PAGE_SIZE", 5000),
                        intEnv("REPORTING_SEARCH_QUERY_TIMEOUT_IN_SECONDS", 55)),
                isEmpty(env("ECS_CONTAINER_METADATA_URI_V4", "")) ? null
                        : URI.create(env("ECS_CONTAINER_METADATA_URI_V4", "")),
                new ExpungeOrRedactHistoricalDataConfig(
                        booleanEnv("EXPUNGE_AND_REDACT_HISTORICAL_DATA_ENABLED", false),
                        intEnv("EXPUNGE_OR_REDACT_DATA_OLDER_THAN_DAYS", 2555),
                        intEnv("EXPUNGE_NO_OF_TRANSACTIONS_PER_TASK_RUN", 2500)));
    }

    private static String env(String name) {
        String value = System.getProperty(name);
        return value == null ? System.getenv(name) : value;
    }

    private static String env(String name, String defaultValue) {
        String value = System.getProperty(name);
        if (value == null || value.isEmpty()) {
            value = System.getenv(name);
        }
        return value == null || value.isEmpty() ? defaultValue : value;
    }

    private static int intEnv(String name, int defaultValue) {
        String value = System.getProperty(name);
        if (value == null || value.isEmpty()) {
            value = System.getenv(name);
        }
        return value == null || value.isEmpty() ? defaultValue : Integer.parseInt(value);
    }

    private static boolean booleanEnv(String name, boolean defaultValue) {
        String value = System.getProperty(name);
        if (value == null || value.isEmpty()) {
            value = System.getenv(name);
        }
        return value == null || value.isEmpty() ? defaultValue : Boolean.parseBoolean(value);
    }

    private static boolean isEmpty(String value) {
        return value == null || value.isEmpty();
    }
}
