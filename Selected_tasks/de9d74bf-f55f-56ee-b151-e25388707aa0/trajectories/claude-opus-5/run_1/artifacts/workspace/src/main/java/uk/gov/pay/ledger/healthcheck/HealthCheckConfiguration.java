package uk.gov.pay.ledger.healthcheck;

import com.codahale.metrics.health.HealthCheckRegistry;
import com.codahale.metrics.health.jvm.ThreadDeadlockHealthCheck;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

import javax.sql.DataSource;

@Configuration
public class HealthCheckConfiguration {

    @Bean
    public HealthCheckRegistry healthCheckRegistry(DataSource dataSource, SQSHealthCheck sqsHealthCheck) {
        HealthCheckRegistry registry = new HealthCheckRegistry();
        registry.register("postgresql", new DatabaseHealthCheck(dataSource));
        registry.register("sqsQueue", sqsHealthCheck);
        registry.register("deadlocks", new ThreadDeadlockHealthCheck());
        return registry;
    }
}
