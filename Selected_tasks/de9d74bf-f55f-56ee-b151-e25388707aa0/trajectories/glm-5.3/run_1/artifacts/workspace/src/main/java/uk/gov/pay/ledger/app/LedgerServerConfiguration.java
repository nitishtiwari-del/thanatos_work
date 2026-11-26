package uk.gov.pay.ledger.app;

import com.codahale.metrics.health.HealthCheck;
import com.codahale.metrics.health.HealthCheckRegistry;
import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.servlet.DispatcherType;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.eclipse.jetty.ee10.servlet.ServletContextHandler;
import org.eclipse.jetty.ee10.servlet.ServletHolder;
import org.eclipse.jetty.server.Server;
import org.eclipse.jetty.server.ServerConnector;
import org.eclipse.jetty.server.handler.ContextHandlerCollection;
import org.springframework.boot.web.embedded.jetty.JettyServletWebServerFactory;
import org.springframework.boot.web.server.WebServerFactoryCustomizer;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import uk.gov.pay.ledger.web.AllowedMethodsFilter;
import uk.gov.pay.ledger.web.CacheControlFilter;
import uk.gov.pay.ledger.web.FragmentTargetHandler;

import java.io.IOException;
import java.util.EnumSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The Jetty server of the service: the application port serving the resources, and the admin
 * port serving the liveness and health answers of the original service's admin context, both
 * rejecting the HTTP methods the original service does not allow.
 */
@Configuration
public class LedgerServerConfiguration {

    private final LedgerConfig config;

    public LedgerServerConfiguration(LedgerConfig config) {
        this.config = config;
    }

    @Bean
    public WebServerFactoryCustomizer<JettyServletWebServerFactory> jettyCustomizer(
            HealthCheckRegistry healthChecks, ObjectMapper objectMapper) {
        return factory -> {
            try {
                factory.setAddress(java.net.InetAddress.getByName(config.getBindHost()));
            } catch (java.net.UnknownHostException e) {
                throw new IllegalStateException("Unknown bind host " + config.getBindHost(), e);
            }
            factory.setPort(config.getPort());
            factory.addServerCustomizers(server -> {
                addAdminConnector(server, healthChecks, objectMapper);
                for (org.eclipse.jetty.server.Connector connector : server.getConnectors()) {
                    for (org.eclipse.jetty.server.ConnectionFactory connectionFactory : connector.getConnectionFactories()) {
                        if (connectionFactory instanceof org.eclipse.jetty.server.HttpConnectionFactory http) {
                            http.getHttpConfiguration().setSendServerVersion(false);
                            http.getHttpConfiguration().setUriCompliance(org.eclipse.jetty.http.UriCompliance.RFC3986);
                        }
                    }
                }
            });
        };
    }

    private void addAdminConnector(Server server, HealthCheckRegistry healthChecks, ObjectMapper objectMapper) {
        ServerConnector applicationConnector = (ServerConnector) server.getConnectors()[0];
        applicationConnector.setName("application");

        ServerConnector adminConnector = new ServerConnector(server);
        adminConnector.setHost(config.getBindHost());
        adminConnector.setPort(config.getAdminPort());
        adminConnector.setName("admin");
        server.addConnector(adminConnector);

        ContextHandlerCollection contexts = contextsOf(server);
        ServletContextHandler applicationContext = applicationContextOf(contexts);
        applicationContext.setVirtualHosts(List.of("@application"));

        applicationContext.addFilter(
                new org.eclipse.jetty.ee10.servlet.FilterHolder(new AllowedMethodsFilter()), "/*",
                EnumSet.of(DispatcherType.REQUEST));

        ServletContextHandler adminContext = new ServletContextHandler(ServletContextHandler.NO_SESSIONS);
        adminContext.setContextPath("/");
        adminContext.setVirtualHosts(List.of("@admin"));

        adminContext.addFilter(
                new org.eclipse.jetty.ee10.servlet.FilterHolder(new CacheControlFilter()), "/*",
                EnumSet.of(DispatcherType.REQUEST));
        adminContext.addFilter(
                new org.eclipse.jetty.ee10.servlet.FilterHolder(new AllowedMethodsFilter()), "/*",
                EnumSet.of(DispatcherType.REQUEST));
        adminContext.addServlet(new ServletHolder(new PingServlet()), "/ping");
        adminContext.addServlet(new ServletHolder(new HealthCheckServlet(healthChecks, objectMapper)), "/healthcheck");

        // the answers of both ports are compressed as the original service compresses them
        java.util.List<org.eclipse.jetty.server.Handler> handlers = new java.util.ArrayList<>(contexts.getHandlers());
        handlers.remove(applicationContext);
        handlers.add(gzip(applicationContext));
        handlers.add(gzip(adminContext));
        contexts.setHandlers(handlers.toArray(org.eclipse.jetty.server.Handler[]::new));

        org.eclipse.jetty.server.handler.ErrorHandler errorHandler =
                new org.eclipse.jetty.server.handler.ErrorHandler();
        errorHandler.setShowStacks(false);
        server.addBean(errorHandler);
        for (org.eclipse.jetty.server.Handler handler : contexts.getHandlers()) {
            ServletContextHandler context = servletContextOf(handler);
            if (context instanceof org.eclipse.jetty.ee10.webapp.WebAppContext webAppContext) {
                webAppContext.setConfigurations(java.util.Arrays.stream(webAppContext.getConfigurations().toArray())
                        .filter(configuration -> !isErrorPageConfiguration(configuration))
                        .toArray(org.eclipse.jetty.ee10.webapp.Configuration[]::new));
            }
            if (context != null) {
                context.setErrorHandler(errorHandler);
            }
        }
    }

    /**
     * The configuration the embedded factory adds to the application context to install its own
     * error handler, which answers method errors the servlet container never would.
     */
    private static boolean isErrorPageConfiguration(
            org.eclipse.jetty.ee10.webapp.Configuration configuration) {
        return configuration.getClass().getName()
                .equals("org.springframework.boot.web.embedded.jetty.JettyServletWebServerFactory$1");
    }

    private ContextHandlerCollection contextsOf(Server server) {
        if (server.getHandler() instanceof FragmentTargetHandler fragmentTargetHandler
                && fragmentTargetHandler.getHandler() instanceof ContextHandlerCollection contexts) {
            return contexts;
        }
        if (server.getHandler() instanceof ContextHandlerCollection contexts) {
            return wrapWithFragmentTargetHandler(server, contexts);
        }
        ContextHandlerCollection contexts = new ContextHandlerCollection();
        contexts.addHandler(server.getHandler());
        return wrapWithFragmentTargetHandler(server, contexts);
    }

    private ContextHandlerCollection wrapWithFragmentTargetHandler(Server server,
                                                                   ContextHandlerCollection contexts) {
        FragmentTargetHandler fragmentTargetHandler = new FragmentTargetHandler();
        fragmentTargetHandler.setHandler(contexts);
        server.setHandler(fragmentTargetHandler);
        return contexts;
    }

    /**
     * The compression of the answers of one context, as the original service compresses them:
     * every method and media type of an answer of at least the original's minimum entity size,
     * when the client accepts it.
     */
    private static org.eclipse.jetty.server.Handler gzip(ServletContextHandler context) {
        org.eclipse.jetty.server.handler.gzip.GzipHandler gzip =
                new org.eclipse.jetty.server.handler.gzip.GzipHandler();
        gzip.setMinGzipSize(256);
        gzip.setInflateBufferSize(8 * 1024);
        gzip.setDeflaterPool(new org.eclipse.jetty.util.compression.DeflaterPool(
                1024, java.util.zip.Deflater.DEFAULT_COMPRESSION, true));
        gzip.setHandler(context);
        return gzip;
    }

    private ServletContextHandler applicationContextOf(ContextHandlerCollection contexts) {
        for (org.eclipse.jetty.server.Handler handler : contexts.getHandlers()) {
            ServletContextHandler context = servletContextOf(handler);
            if (context != null) {
                return context;
            }
        }
        throw new IllegalStateException("The application context handler was not found");
    }

    private ServletContextHandler servletContextOf(org.eclipse.jetty.server.Handler handler) {
        while (handler != null) {
            if (handler instanceof ServletContextHandler context) {
                return context;
            }
            handler = handler instanceof org.eclipse.jetty.server.Handler.Singleton singleton
                    ? singleton.getHandler() : null;
        }
        return null;
    }

    /**
     * The liveness answer of the admin port.
     */
    static class PingServlet extends HttpServlet {
        @Override
        protected void doGet(HttpServletRequest request, HttpServletResponse response) throws IOException {
            response.setContentType("text/plain");
            response.getWriter().print("pong\n");
        }
    }

    /**
     * The health answers of the admin port: each registered health check with whether it is
     * healthy, how long it took and when it was taken, in name order.
     */
    static class HealthCheckServlet extends HttpServlet {
        private final HealthCheckRegistry healthChecks;
        private final ObjectMapper objectMapper;

        HealthCheckServlet(HealthCheckRegistry healthChecks, ObjectMapper objectMapper) {
            this.healthChecks = healthChecks;
            this.objectMapper = objectMapper;
        }

        @Override
        protected void doGet(HttpServletRequest request, HttpServletResponse response) throws IOException {
            Map<String, Map<String, Object>> results = new LinkedHashMap<>();
            healthChecks.getNames().stream().sorted().forEach(name ->
                    results.put(name, resultOf(healthChecks.runHealthCheck(name))));
            response.setContentType("application/json");
            objectMapper.writeValue(response.getWriter(), results);
        }

        private Map<String, Object> resultOf(HealthCheck.Result result) {
            Map<String, Object> values = new LinkedHashMap<>();
            values.put("healthy", result.isHealthy());
            values.put("duration", result.getDuration());
            values.put("timestamp", result.getTimestamp());
            return values;
        }
    }
}

