package uk.gov.pay.ledger.app;

import com.codahale.metrics.MetricRegistry;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.zaxxer.hikari.HikariConfig;
import com.zaxxer.hikari.HikariDataSource;
import jakarta.validation.Validation;
import jakarta.validation.Validator;
import jakarta.validation.ValidatorFactory;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.jdbc.core.namedparam.NamedParameterJdbcTemplate;
import org.springframework.jdbc.datasource.DataSourceTransactionManager;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.support.TransactionTemplate;
import software.amazon.awssdk.auth.credentials.AwsBasicCredentials;
import software.amazon.awssdk.auth.credentials.StaticCredentialsProvider;
import software.amazon.awssdk.http.apache5.Apache5HttpClient;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.sns.SnsClient;
import software.amazon.awssdk.services.sns.SnsClientBuilder;
import software.amazon.awssdk.services.sqs.SqsClient;
import software.amazon.awssdk.services.sqs.SqsClientBuilder;
import uk.gov.pay.ledger.app.config.SnsConfig;
import uk.gov.pay.ledger.app.config.SqsConfig;
import uk.gov.pay.ledger.queue.sqs.SqsQueueService;

import java.time.InstantSource;

/**
 * The service's components as Spring beans: the typed configuration, the database pool and
 * access, the shared object mapper and validator, and the Amazon SDK clients for the payment
 * event queue and the event publisher.
 */
@Configuration
public class LedgerConfiguration {

    @Bean
    public LedgerConfig ledgerConfig() {
        return EnvironmentConfigFactory.fromEnvironment();
    }

    @Bean
    public HikariDataSource dataSource(LedgerConfig config) {
        DataSourceConfig dataSourceConfig = config.getDataSource();
        HikariConfig hikariConfig = new HikariConfig();
        hikariConfig.setJdbcUrl(dataSourceConfig.getUrl());
        hikariConfig.setUsername(dataSourceConfig.getUser());
        hikariConfig.setPassword(dataSourceConfig.getPassword());
        hikariConfig.setMinimumIdle(dataSourceConfig.getMinSize());
        hikariConfig.setMaximumPoolSize(dataSourceConfig.getMaxSize());
        return new HikariDataSource(hikariConfig);
    }

    @Bean
    public NamedParameterJdbcTemplate jdbcTemplate(HikariDataSource dataSource) {
        return new NamedParameterJdbcTemplate(dataSource);
    }

    @Bean
    public PlatformTransactionManager transactionManager(HikariDataSource dataSource) {
        return new DataSourceTransactionManager(dataSource);
    }

    @Bean
    public TransactionTemplate transactionTemplate(PlatformTransactionManager transactionManager) {
        return new TransactionTemplate(transactionManager);
    }

    @Bean
    public MetricRegistry metricRegistry() {
        return new MetricRegistry();
    }

    @Bean
    public ObjectMapper objectMapper() {
        ObjectMapper objectMapper = new ObjectMapper();
        objectMapper.findAndRegisterModules();
        return objectMapper;
    }

    @Bean(destroyMethod = "close")
    public ValidatorFactory validatorFactory() {
        return Validation.buildDefaultValidatorFactory();
    }

    @Bean
    public Validator validator(ValidatorFactory validatorFactory) {
        return validatorFactory.getValidator();
    }

    @Bean(destroyMethod = "close")
    public SqsClient sqsClient(LedgerConfig config) {
        SqsConfig sqsConfig = config.getSqsConfig();
        SqsClientBuilder clientBuilder = SqsClient.builder()
                .httpClient(Apache5HttpClient.create());

        if (sqsConfig.isNonStandardServiceEndpoint()) {
            clientBuilder
                    .credentialsProvider(StaticCredentialsProvider.create(AwsBasicCredentials.create(
                            sqsConfig.getAccessKey(), sqsConfig.getSecretKey())))
                    .endpointOverride(sqsConfig.getEndpoint())
                    .region(Region.of(sqsConfig.getRegion()));
        } else {
            clientBuilder.region(Region.of(sqsConfig.getRegion()));
        }
        return clientBuilder.build();
    }

    @Bean(destroyMethod = "close")
    public SnsClient snsClient(LedgerConfig config) {
        SnsConfig snsConfig = config.getSnsConfig();
        SnsClientBuilder clientBuilder = SnsClient.builder()
                .region(Region.of(snsConfig.getRegion()));

        if (snsConfig.isNonStandardServiceEndpoint()) {
            clientBuilder
                    .endpointOverride(snsConfig.getEndpoint())
                    .credentialsProvider(StaticCredentialsProvider.create(AwsBasicCredentials.create(
                            snsConfig.getAccessKey(), snsConfig.getSecretKey())));
        }
        return clientBuilder.build();
    }

    @Bean
    public SqsQueueService sqsQueueService(SqsClient sqsClient, LedgerConfig config) {
        return new SqsQueueService(sqsClient,
                config.getSqsConfig().getMessageMaximumWaitTimeInSeconds(),
                config.getSqsConfig().getMessageMaximumBatchSize());
    }

    @Bean
    public InstantSource instantSource() {
        return InstantSource.system();
    }
}
