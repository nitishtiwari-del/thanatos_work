package uk.gov.pay.ledger.app;

import org.springframework.boot.SpringBootConfiguration;
import org.springframework.boot.autoconfigure.EnableAutoConfiguration;
import org.springframework.context.annotation.Bean;
import uk.gov.pay.ledger.healthcheck.DatabaseStartupResource;

import javax.sql.DataSource;

/**
 * The context the database commands (db migrate, waitOnDependencies) run in: the data source, the
 * Liquibase changelog and nothing else of the service.
 */
@SpringBootConfiguration
@EnableAutoConfiguration
public class LedgerDatabaseCommands {

    @Bean
    public DatabaseStartupResource databaseStartupResource(DataSource dataSource) {
        return new DatabaseStartupResource(dataSource);
    }
}
