package uk.gov.pay.ledger.healthcheck;

import com.codahale.metrics.health.HealthCheckRegistry;
import com.codahale.metrics.health.jvm.ThreadDeadlockHealthCheck;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import javax.sql.DataSource;
import software.amazon.awssdk.services.sqs.SqsClient;
import uk.gov.pay.ledger.app.LedgerConfig;

/**
 * The health checks of the original service: the database, the payment event queue and the JVM
 * deadlocks, in a shared registry both the application and the admin port answer from.
 */
@Configuration
public class HealthCheckConfiguration {

    @Bean
    public HealthCheckRegistry healthCheckRegistry(LedgerConfig config,
                                                   DataSource dataSource,
                                                   SqsClient sqsClient) {
        HealthCheckRegistry registry = new HealthCheckRegistry();
        registry.register("postgresql", new DatabaseHealthCheck(dataSource));
        registry.register("sqsQueue", new SQSHealthCheck(sqsClient, config));
        registry.register("deadlocks", new ThreadDeadlockHealthCheck());
        return registry;
    }
}
