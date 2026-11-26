package uk.gov.pay.ledger.healthcheck;

import com.codahale.metrics.health.HealthCheck;

import javax.sql.DataSource;
import java.sql.Connection;
import java.sql.ResultSet;
import java.sql.Statement;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;

/**
 * The database health check of the original service: a connection is taken from the pool, the
 * validation query is run on it and it must report itself valid, all within the original
 * service's validation timeout, whose message a failing check reports.
 */
public class DatabaseHealthCheck extends HealthCheck {

    private static final String VALIDATION_QUERY = "SELECT '1'";
    private static final int VALIDATION_TIMEOUT_SECONDS = 2;
    private static final String TIMEOUT_MESSAGE = "Unable to successfully check in 2 seconds";

    private final DataSource dataSource;
    private final ExecutorService executor = Executors.newSingleThreadExecutor();

    public DatabaseHealthCheck(DataSource dataSource) {
        this.dataSource = dataSource;
    }

    @Override
    protected Result check() {
        Future<Result> check = executor.submit((Callable<Result>) () -> {
            try (Connection connection = dataSource.getConnection();
                 Statement statement = connection.createStatement()) {
                statement.execute(VALIDATION_QUERY);
                ResultSet results = statement.getResultSet();
                results.next();
                if (!connection.isValid(VALIDATION_TIMEOUT_SECONDS)) {
                    return Result.unhealthy("Connection::isValid returned false.");
                }
                return Result.healthy();
            }
        });
        try {
            return check.get(VALIDATION_TIMEOUT_SECONDS, TimeUnit.SECONDS);
        } catch (Exception e) {
            return Result.unhealthy(TIMEOUT_MESSAGE);
        } finally {
            check.cancel(true);
        }
    }
}
