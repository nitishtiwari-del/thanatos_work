package uk.gov.pay.ledger.app.config;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import software.amazon.awssdk.auth.credentials.AwsBasicCredentials;
import software.amazon.awssdk.auth.credentials.StaticCredentialsProvider;
import software.amazon.awssdk.http.apache5.Apache5HttpClient;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.sns.SnsClient;
import software.amazon.awssdk.services.sns.SnsClientBuilder;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.SqsClientBuilder;
import uk.gov.pay.ledger.app.LedgerConfig;

import java.net.URI;

@Configuration
public class AwsConfiguration {

    @Bean
    public SqsClient sqsClient(LedgerConfig ledgerConfig) {
        SqsClientBuilder clientBuilder = SqsClient
                .builder()
                .httpClient(Apache5HttpClient.create());

        if (ledgerConfig.getSqsConfig().isNonStandardServiceEndpoint()) {

            AwsBasicCredentials basicAWSCredentials = AwsBasicCredentials
                    .create(ledgerConfig.getSqsConfig().getAccessKey(),
                            ledgerConfig.getSqsConfig().getSecretKey());

            clientBuilder
                    .credentialsProvider(StaticCredentialsProvider.create(basicAWSCredentials))
                    .endpointOverride(URI.create(ledgerConfig.getSqsConfig().getEndpoint()))
                    .region(Region.of(ledgerConfig.getSqsConfig().getRegion()));
        } else {
            // uses AWS SDK's DefaultAWSCredentialsProviderChain to obtain credentials
            clientBuilder.region(Region.of(ledgerConfig.getSqsConfig().getRegion()));
        }

        return clientBuilder.build();
    }

    @Bean
    public SnsClient snsClient(LedgerConfig ledgerConfig) {
        SnsClientBuilder clientBuilder = SnsClient
                .builder()
                .region(Region.of(ledgerConfig.getSnsConfig().getRegion()));

        if (ledgerConfig.getSnsConfig().isNonStandardServiceEndpoint()) {
            clientBuilder
                    .endpointOverride(ledgerConfig.getSnsConfig().getEndpoint())
                    .credentialsProvider(
                            StaticCredentialsProvider.create(
                                    AwsBasicCredentials.create(
                                            ledgerConfig.getSnsConfig().getAccessKey(),
                                            ledgerConfig.getSnsConfig().getSecretKey()
                                    )
                            )
                    );
        }

        return clientBuilder.build();
    }
}
