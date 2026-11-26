package uk.gov.pay.ledger.healthcheck;

import com.codahale.metrics.health.HealthCheck;

import javax.sql.DataSource;
import java.sql.Connection;
import java.sql.SQLException;
import java.sql.Statement;

public class DatabaseHealthCheck extends HealthCheck {

    private static final String VALIDATION_QUERY = "SELECT '1'";

    private final DataSource dataSource;

    public DatabaseHealthCheck(DataSource dataSource) {
        this.dataSource = dataSource;
    }

    @Override
    protected Result check() {
        try (Connection connection = dataSource.getConnection();
             Statement statement = connection.createStatement()) {
            statement.execute(VALIDATION_QUERY);
            return Result.healthy();
        } catch (SQLException e) {
            return Result.unhealthy(e);
        }
    }
}
