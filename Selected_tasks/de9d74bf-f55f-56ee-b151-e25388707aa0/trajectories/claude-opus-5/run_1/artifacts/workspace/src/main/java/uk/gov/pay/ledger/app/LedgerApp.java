package uk.gov.pay.ledger.app;

import org.springframework.boot.WebApplicationType;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.context.properties.ConfigurationPropertiesScan;
import org.springframework.boot.builder.SpringApplicationBuilder;
import org.springframework.context.ConfigurableApplicationContext;
import uk.gov.pay.ledger.healthcheck.DatabaseStartupResource;

@SpringBootApplication(scanBasePackages = "uk.gov.pay.ledger")
@ConfigurationPropertiesScan("uk.gov.pay.ledger")
public class LedgerApp {

    private static final String SERVER_COMMAND = "server";
    private static final String DB_COMMAND = "db";
    private static final String MIGRATE_SUB_COMMAND = "migrate";
    private static final String WAIT_ON_DEPENDENCIES_COMMAND = "waitOnDependencies";
    private static final String MIGRATION_PROFILE = "migration";

    public static void main(String[] args) {
        // the service is configured entirely from the environment, so a trailing configuration file
        // argument is accepted and ignored
        if (isCommand(args, SERVER_COMMAND)) {
            runServer();
        } else if (isCommand(args, DB_COMMAND, MIGRATE_SUB_COMMAND)) {
            migrateDatabase();
        } else if (isCommand(args, WAIT_ON_DEPENDENCIES_COMMAND)) {
            waitOnDependencies();
        } else {
            System.err.println("usage: <command> [configuration file]\n"
                    + "commands: " + SERVER_COMMAND
                    + ", " + DB_COMMAND + " " + MIGRATE_SUB_COMMAND
                    + ", " + WAIT_ON_DEPENDENCIES_COMMAND);
            System.exit(1);
        }
    }

    private static void runServer() {
        new SpringApplicationBuilder(LedgerApp.class).run();
    }

    private static void migrateDatabase() {
        // Liquibase applies the changelog while the context of the migration profile starts
        databaseCommandApplication().profiles(MIGRATION_PROFILE).run().close();
    }

    private static void waitOnDependencies() {
        try (ConfigurableApplicationContext context = databaseCommandApplication().run()) {
            context.getBean(DatabaseStartupResource.class).waitUntilAvailable();
        }
    }

    private static SpringApplicationBuilder databaseCommandApplication() {
        return new SpringApplicationBuilder(LedgerDatabaseCommands.class)
                .web(WebApplicationType.NONE);
    }

    private static boolean isCommand(String[] args, String... command) {
        if (args.length < command.length) {
            return false;
        }
        for (int i = 0; i < command.length; i++) {
            if (!command[i].equals(args[i])) {
                return false;
            }
        }
        return true;
    }
}
