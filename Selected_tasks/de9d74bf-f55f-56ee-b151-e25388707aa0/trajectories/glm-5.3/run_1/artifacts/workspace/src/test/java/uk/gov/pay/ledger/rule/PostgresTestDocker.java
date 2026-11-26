package uk.gov.pay.ledger.rule;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.sql.Connection;
import java.sql.SQLException;
import java.sql.Statement;

import static java.sql.DriverManager.getConnection;

/**
 * The local PostgreSQL of the build, where the original service's build used a PostgreSQL
 * container: one database is created on the local server for the tests and its connection
 * details are shared by every test.
 */
public class PostgresTestDocker {

    private static final Logger logger = LoggerFactory.getLogger(PostgresTestDocker.class);

    private static final String DB_HOST = "127.0.0.1";
    private static final int DB_PORT = 5432;
    private static final String DB_NAME = "ledger_test";
    private static final String DB_USERNAME = "postgres";
    private static final String DB_PASSWORD = "postgres";
    private static final String SERVER_URL = "jdbc:postgresql://" + DB_HOST + ":" + DB_PORT + "/postgres";
    private static boolean created;

    public static synchronized void getOrCreate() {
        try {
            if (!created) {
                logger.info("Creating PostgreSQL database {}", DB_NAME);
                createDatabase();
                created = true;
            }
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
    }

    public static String getConnectionUrl() {
        return "jdbc:postgresql://" + DB_HOST + ":" + DB_PORT + "/" + DB_NAME;
    }

    public static synchronized void stopContainer() {
        // the local server outlives the tests, so the database is dropped to make it
        // unreachable; the next test run creates it again
        try (Connection connection = getConnection(SERVER_URL, DB_USERNAME, DB_PASSWORD);
             Statement statement = connection.createStatement()) {
            statement.execute("DROP DATABASE IF EXISTS " + DB_NAME + " WITH (FORCE)");
        } catch (SQLException e) {
            throw new RuntimeException(e);
        }
        created = false;
    }

    private static void createDatabase() {
        try (Connection connection = getConnection(SERVER_URL, DB_USERNAME, DB_PASSWORD);
             Statement statement = connection.createStatement()) {
            statement.execute("DROP DATABASE IF EXISTS " + DB_NAME + " WITH (FORCE)");
            statement.execute("CREATE DATABASE " + DB_NAME + " WITH owner=" + DB_USERNAME);
        } catch (SQLException e) {
            throw new RuntimeException(e);
        }
    }

    public static String getDbPassword() {
        return DB_PASSWORD;
    }

    public static String getDbUsername() {
        return DB_USERNAME;
    }
}

