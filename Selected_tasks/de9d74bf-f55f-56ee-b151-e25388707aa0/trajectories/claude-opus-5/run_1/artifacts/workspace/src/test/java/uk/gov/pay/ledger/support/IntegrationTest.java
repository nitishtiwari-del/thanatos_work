package uk.gov.pay.ledger.support;

import org.junit.jupiter.api.BeforeEach;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.web.server.LocalServerPort;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.test.context.ActiveProfiles;
import software.amazon.awssdk.services.sqs.SqsClient;
import uk.gov.pay.ledger.app.LedgerApp;
import uk.gov.pay.ledger.util.DatabaseTestHelper;

import static uk.gov.pay.ledger.util.DatabaseTestHelper.aDatabaseTestHelper;

/**
 * The service running against the PostgreSQL database on this host, with an in-process stand-in for the
 * payment event queue and for the topics it publishes to.
 */
@SpringBootTest(webEnvironment = SpringBootTest.WebEnvironment.RANDOM_PORT,
        classes = {LedgerApp.class, AwsStandIns.class})
@ActiveProfiles("test")
public abstract class IntegrationTest {

    @LocalServerPort
    protected int port;

    @Autowired
    protected NamedParameterJdbcTemplate jdbcTemplate;

    @Autowired
    protected SqsClient sqsClient;

    protected DatabaseTestHelper databaseTestHelper;

    @BeforeEach
    void setUpIntegrationTest() {
        databaseTestHelper = aDatabaseTestHelper(jdbcTemplate);
        fakeSqsClient().clear();
    }

    protected FakeSqsClient fakeSqsClient() {
        return (FakeSqsClient) sqsClient;
    }
}
