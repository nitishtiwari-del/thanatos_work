package uk.gov.pay.ledger.healthcheck;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import javax.sql.DataSource;
import java.sql.Connection;
import java.sql.SQLException;
import java.time.Duration;

/**
 * Waits for the database to accept connections, for the waitOnDependencies command.
 */
public class DatabaseStartupResource {

    private static final Logger LOGGER = LoggerFactory.getLogger(DatabaseStartupResource.class);
    private static final Duration WAIT_BETWEEN_ATTEMPTS = Duration.ofSeconds(5);
    private static final String NAME = "Postgres";

    private final DataSource dataSource;

    public DatabaseStartupResource(DataSource dataSource) {
        this.dataSource = dataSource;
    }

    public void waitUntilAvailable() {
        while (!isAvailable()) {
            LOGGER.info("Waiting for {} seconds until {} is available ...",
                    WAIT_BETWEEN_ATTEMPTS.toSeconds(), NAME);
            sleep();
        }
        LOGGER.info("{} available.", NAME);
    }

    public boolean isAvailable() {
        try (Connection connection = dataSource.getConnection()) {
            return connection.isValid((int) WAIT_BETWEEN_ATTEMPTS.toSeconds());
        } catch (SQLException e) {
            LOGGER.warn("{} is not available - {}", NAME, e.getMessage());
            return false;
        }
    }

    private void sleep() {
        try {
            Thread.sleep(WAIT_BETWEEN_ATTEMPTS);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }
}
