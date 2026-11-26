package uk.gov.pay.ledger.support;

import org.springframework.boot.test.context.TestConfiguration;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Primary;
import software.amazon.awssdk.services.sns.SnsClient;

import static org.mockito.Mockito.mock;

/**
 * Replaces the queue and the topics the service talks to with stand-ins that stay in this process.
 */
@TestConfiguration
public class AwsStandIns {

    @Bean
    @Primary
    public FakeSqsClient standInSqsClient() {
        return new FakeSqsClient();
    }

    @Bean
    @Primary
    public SnsClient standInSnsClient() {
        return mock(SnsClient.class);
    }
}
