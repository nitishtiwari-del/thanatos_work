package uk.gov.pay.ledger.app.admin;

import com.codahale.metrics.health.HealthCheck;
import com.codahale.metrics.health.HealthCheckRegistry;
import com.codahale.metrics.json.HealthCheckModule;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.ObjectWriter;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.io.IOException;
import java.io.OutputStream;
import java.util.SortedMap;

/**
 * Answers the health check of the admin port, with the result of every check the service registers.
 */
public class HealthCheckServlet extends HttpServlet {

    private static final String CONTENT_TYPE = "application/json";
    private static final String CACHE_CONTROL = "must-revalidate,no-cache,no-store";

    private final HealthCheckRegistry healthCheckRegistry;
    private final ObjectWriter writer;

    public HealthCheckServlet(HealthCheckRegistry healthCheckRegistry) {
        this.healthCheckRegistry = healthCheckRegistry;
        this.writer = new ObjectMapper().registerModule(new HealthCheckModule()).writer();
    }

    @Override
    protected void doGet(HttpServletRequest request, HttpServletResponse response) throws IOException {
        SortedMap<String, HealthCheck.Result> results = healthCheckRegistry.runHealthChecks();

        response.setStatus(isAllHealthy(results) ? HttpServletResponse.SC_OK
                : HttpServletResponse.SC_INTERNAL_SERVER_ERROR);
        response.setHeader("Cache-Control", CACHE_CONTROL);
        response.setContentType(CONTENT_TYPE);
        try (OutputStream output = response.getOutputStream()) {
            writer.writeValue(output, results);
        }
    }

    private boolean isAllHealthy(SortedMap<String, HealthCheck.Result> results) {
        return results.values().stream().allMatch(HealthCheck.Result::isHealthy);
    }
}
