package uk.gov.pay.ledger.extension;

import org.junit.jupiter.api.extension.AfterAllCallback;
import org.junit.jupiter.api.extension.BeforeAllCallback;
import org.junit.jupiter.api.extension.ExtensionContext;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import software.amazon.awssdk.services.sqs.SqsClient;

/**
 * Runs the service for an integration test, as the original service's build ran it for its
 * tests: against the local PostgreSQL database and the in-process stand-in for Amazon SQS,
 * with the configuration overrides the test asks for.
 */
public class AppWithPostgresAndSqsExtension implements BeforeAllCallback, AfterAllCallback {

    private final TestAppRunner runner;

    public AppWithPostgresAndSqsExtension() {
        this(new ConfigOverride[0]);
    }

    public AppWithPostgresAndSqsExtension(ConfigOverride... configOverrides) {
        runner = new TestAppRunner(configOverrides);
    }

    @Override
    public void beforeAll(ExtensionContext context) {
        // the service is started when the extension is created, as the original service's test
        // support did, so that a test can use it as soon as its class is initialised
    }

    @Override
    public void afterAll(ExtensionContext context) {
        runner.stop();
    }

    public TestAppRunner.TestApp getAppRule() {
        return runner.getAppRule();
    }

    public NamedParameterJdbcTemplate getJdbcTemplate() {
        return runner.getJdbcTemplate();
    }

    public SqsClient getSqsClient() {
        return runner.getSqsClient();
    }
}

