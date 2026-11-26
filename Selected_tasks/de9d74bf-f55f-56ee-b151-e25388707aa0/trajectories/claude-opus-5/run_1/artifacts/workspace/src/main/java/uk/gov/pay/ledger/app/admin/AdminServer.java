package uk.gov.pay.ledger.app.admin;

import com.codahale.metrics.health.HealthCheckRegistry;
import io.prometheus.client.CollectorRegistry;
import io.prometheus.client.servlet.jakarta.exporter.MetricsServlet;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.boot.autoconfigure.condition.ConditionalOnWebApplication;
import org.springframework.boot.autoconfigure.web.ServerProperties;
import org.springframework.boot.web.embedded.jetty.JettyServletWebServerFactory;
import org.springframework.boot.web.server.WebServer;
import org.springframework.context.SmartLifecycle;
import org.springframework.stereotype.Component;
import uk.gov.pay.ledger.app.LedgerConfig;

/**
 * The admin port, which serves the operational pages of the service next to but separately from the
 * application port.
 */
@Component
@ConditionalOnWebApplication(type = ConditionalOnWebApplication.Type.SERVLET)
public class AdminServer implements SmartLifecycle {

    private static final Logger LOGGER = LoggerFactory.getLogger(AdminServer.class);

    private final WebServer webServer;
    private boolean running;

    public AdminServer(LedgerConfig ledgerConfig,
                       ServerProperties serverProperties,
                       HealthCheckRegistry healthCheckRegistry,
                       CollectorRegistry collectorRegistry) {
        JettyServletWebServerFactory factory = new JettyServletWebServerFactory(ledgerConfig.getAdminPort());
        factory.setAddress(serverProperties.getAddress());
        this.webServer = factory.getWebServer(servletContext -> {
            servletContext.addServlet("ping", new PingServlet()).addMapping("/ping");
            servletContext.addServlet("healthcheck", new HealthCheckServlet(healthCheckRegistry))
                    .addMapping("/healthcheck");
            servletContext.addServlet("prometheusMetrics", new MetricsServlet(collectorRegistry))
                    .addMapping("/metrics");
        });
    }

    @Override
    public void start() {
        webServer.start();
        running = true;
        LOGGER.info("Admin port listening on {}", webServer.getPort());
    }

    @Override
    public void stop() {
        webServer.stop();
        running = false;
    }

    @Override
    public boolean isRunning() {
        return running;
    }
}
