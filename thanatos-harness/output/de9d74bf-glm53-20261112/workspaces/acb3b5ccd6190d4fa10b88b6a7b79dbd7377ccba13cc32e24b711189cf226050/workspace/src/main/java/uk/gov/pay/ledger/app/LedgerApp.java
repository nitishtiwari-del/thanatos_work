package uk.gov.pay.ledger.app;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.boot.autoconfigure.jdbc.DataSourceAutoConfiguration;
import org.springframework.boot.autoconfigure.jdbc.JdbcTemplateAutoConfiguration;
import org.springframework.boot.autoconfigure.orm.jpa.HibernateJpaAutoConfiguration;
import org.springframework.boot.autoconfigure.liquibase.LiquibaseAutoConfiguration;
import org.springframework.boot.autoconfigure.web.servlet.error.ErrorMvcAutoConfiguration;
import uk.gov.pay.ledger.healthcheck.DependentResourceWaitCommand;

import java.util.ArrayList;
import java.util.List;

/**
 * The pay-ledger service, taking the commands the original service takes: <code>server</code>
 * runs it, <code>db migrate</code> applies the database change log and exits, and
 * <code>waitOnDependencies</code> returns once the configured database accepts connections. A
 * trailing configuration file argument is accepted and ignored, as the service is configured
 * only through environment variables.
 */
@SpringBootApplication(scanBasePackages = "uk.gov.pay.ledger",
        exclude = {ErrorMvcAutoConfiguration.class, DataSourceAutoConfiguration.class,
                JdbcTemplateAutoConfiguration.class, HibernateJpaAutoConfiguration.class,
                LiquibaseAutoConfiguration.class})
public class LedgerApp {

    private static final Logger LOGGER = LoggerFactory.getLogger(LedgerApp.class);

    public static void main(String[] arguments) {
        List<String> args = new ArrayList<>(List.of(arguments));
        args.removeIf(arg -> arg.endsWith(".yml") || arg.endsWith(".yaml") || arg.endsWith(".json"));

        if (args.isEmpty() || "server".equals(args.get(0))) {
            SpringApplication.run(LedgerApp.class, args.toArray(String[]::new));
            return;
        }
        if (args.size() == 2 && "db".equals(args.get(0)) && "migrate".equals(args.get(1))) {
            new DatabaseMigrator(EnvironmentConfigFactory.fromEnvironment()).migrate();
            return;
        }
        if ("waitOnDependencies".equals(args.get(0))) {
            new DependentResourceWaitCommand(EnvironmentConfigFactory.fromEnvironment())
                    .checkAndWaitForResource();
            return;
        }
        System.err.println("usage: java -jar pay-ledger.jar [server|db migrate|waitOnDependencies] [config.yml]");
        System.exit(1);
    }
}
