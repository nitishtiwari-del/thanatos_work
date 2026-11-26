package uk.gov.pay.ledger.rule;

import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import software.amazon.awssdk.services.sqs.SqsClient;
import uk.gov.pay.ledger.extension.AppWithPostgresAndSqsExtension;
import uk.gov.pay.ledger.extension.ConfigOverride;

/**
 * Runs the service for a test, against the local PostgreSQL database and the in-process
 * stand-in for Amazon SQS, as the original service's build ran it for its pact tests.
 */
public class AppWithPostgresAndSqsRule extends AppWithPostgresAndSqsExtension {

    public AppWithPostgresAndSqsRule() {
        super();
    }

    public AppWithPostgresAndSqsRule(ConfigOverride... configOverrides) {
        super(configOverrides);
    }

    public NamedParameterJdbcTemplate getJdbcTemplate() {
        return super.getJdbcTemplate();
    }

    public SqsClient getSqsClient() {
        return super.getSqsClient();
    }
}

