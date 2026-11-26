package uk.gov.pay.ledger.app;

import liquibase.integration.spring.SpringLiquibase;
import org.springframework.core.io.DefaultResourceLoader;
import org.springframework.jdbc.datasource.SimpleDriverDataSource;

import java.sql.Driver;
import java.util.Properties;

/**
 * Applies the service's database change log, as the original service's migration command does.
 */
public class DatabaseMigrator {

    private static final String CHANGELOG_FILE = "migrations.xml";

    private final LedgerConfig config;

    public DatabaseMigrator(LedgerConfig config) {
        this.config = config;
    }

    public void migrate() {
        DataSourceConfig dataSource = config.getDataSource();
        SimpleDriverDataSource migrationDataSource = new SimpleDriverDataSource();
        migrationDataSource.setUrl(dataSource.getUrl());
        migrationDataSource.setUsername(dataSource.getUser());
        migrationDataSource.setPassword(dataSource.getPassword());
        try {
            migrationDataSource.setDriverClass((Class<? extends Driver>) Class.forName("org.postgresql.Driver").asSubclass(Driver.class));
        } catch (ClassNotFoundException e) {
            throw new IllegalStateException("PostgreSQL driver not found", e);
        }
        Properties properties = new Properties();
        properties.setProperty("user", dataSource.getUser());
        properties.setProperty("password", dataSource.getPassword());
        migrationDataSource.setConnectionProperties(properties);
        try {
            SpringLiquibase liquibase = new SpringLiquibase();
            liquibase.setResourceLoader(new DefaultResourceLoader());
            liquibase.setDataSource(migrationDataSource);
            liquibase.setChangeLog("classpath:" + CHANGELOG_FILE);
            liquibase.afterPropertiesSet();
        } catch (Exception e) {
            throw new IllegalStateException("Error migrating database", e);
        }
    }
}
