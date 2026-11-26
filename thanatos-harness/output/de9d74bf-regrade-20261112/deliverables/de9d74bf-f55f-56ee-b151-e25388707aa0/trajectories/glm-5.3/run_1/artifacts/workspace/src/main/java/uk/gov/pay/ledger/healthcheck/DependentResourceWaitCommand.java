package uk.gov.pay.ledger.healthcheck;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import uk.gov.pay.ledger.app.LedgerConfig;
import uk.gov.pay.ledger.app.DataSourceConfig;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.SQLException;

/**
 * Waits for the database to accept connections, as the original service's waitOnDependencies
 * command does: it tries to connect, and waits five seconds longer than it last did between
 * attempts, until the database answers.
 */
public class DependentResourceWaitCommand {

    private static final Logger LOGGER = LoggerFactory.getLogger(DependentResourceWaitCommand.class);
    private static final long SECONDS_BETWEEN_ATTEMPTS = 5;

    private final String databaseUrl;
    private final String databaseUser;
    private final String databasePassword;

    public DependentResourceWaitCommand(LedgerConfig configuration) {
        DataSourceConfig dataSourceFactory = configuration.getDataSource();
        this.databaseUrl = dataSourceFactory.getUrl();
        this.databaseUser = dataSourceFactory.getUser();
        this.databasePassword = dataSourceFactory.getPassword();
    }

    public void checkAndWaitForResource() {
        long secondsToWait = 0;
        while (!isAvailable()) {
            secondsToWait += SECONDS_BETWEEN_ATTEMPTS;
            LOGGER.info("Waiting for {} seconds until {} is available ...", secondsToWait, this);
            try {
                Thread.sleep(java.time.Duration.ofSeconds(secondsToWait).toMillis());
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new IllegalStateException("Interrupted while waiting for the database", e);
            }
        }
        LOGGER.info("{} available.", this);
    }

    private boolean isAvailable() {
        try (Connection connection = DriverManager.getConnection(databaseUrl, databaseUser, databasePassword)) {
            return true;
        } catch (SQLException e) {
            LOGGER.warn("Unable to connect to database: {}", e.getMessage());
            return false;
        }
    }

    @Override
    public String toString() {
        return "DatabaseStartupResource[url=%s, user=%s]".formatted(databaseUrl, databaseUser);
    }
}
