/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.apache.tika.server.core;

import java.io.IOException;
import java.util.HashMap;
import java.util.Map;

import jakarta.servlet.http.HttpServletRequest;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import jakarta.servlet.http.HttpServletResponse;

import org.eclipse.jetty.server.ConnectionFactory;
import org.eclipse.jetty.server.Connector;
import org.eclipse.jetty.server.HttpConnectionFactory;
import org.eclipse.jetty.server.Server;
import org.eclipse.jetty.server.ServerConnector;
import org.eclipse.jetty.server.handler.ContextHandler;

import org.springframework.boot.SpringBootConfiguration;
import org.springframework.boot.autoconfigure.EnableAutoConfiguration;
import org.springframework.boot.builder.SpringApplicationBuilder;
import org.springframework.boot.web.embedded.jetty.JettyServletWebServerFactory;
import org.springframework.boot.web.server.WebServerFactoryCustomizer;
import org.springframework.context.ConfigurableApplicationContext;
import org.springframework.context.annotation.Bean;
import org.springframework.core.Ordered;
import org.springframework.core.annotation.Order;
import org.springframework.web.HttpRequestHandler;
import org.springframework.web.servlet.HandlerExecutionChain;
import org.springframework.web.servlet.HandlerMapping;
import org.springframework.web.servlet.config.annotation.EnableWebMvc;

import org.apache.tika.server.core.web.TikaCorsFilter;
import org.apache.tika.server.core.web.TikaEntityWriter;
import org.apache.tika.server.core.web.TikaJettyErrorHandler;
import org.apache.tika.server.core.web.TikaRequestDispatcher;
import org.apache.tika.server.core.web.TikaRouteRegistry;
import org.apache.tika.server.core.web.TikaUriCompliance;

/**
 * The Spring Boot server of a deployment: it starts the web server that hands
 * every request over to the routing of the server, and it wires the pieces
 * that the deployment brought: the resources that answer the requests, the
 * writers that write the answers, the cross-origin rules that the deployment
 * allows and the exception handling that it asks for.
 * <p>
 * The answer of a request is written by the dispatcher alone: the routing, the
 * negotiation and the writing of the bodies are its own, so that the server
 * answers the requests the way the deployment configured it, whatever the
 * requests ask for.
 */
@SpringBootConfiguration
@EnableAutoConfiguration
@EnableWebMvc
public class TikaServerConfiguration {

    private static final Logger LOG = LoggerFactory.getLogger(TikaServerConfiguration.class);

    /**
     * Starts the web server of a deployment.
     *
     * @param serverDetails    what the deployment brings to its server
     * @param tikaServerConfig the configuration of the deployment
     * @return the running server
     */
    public static ConfigurableApplicationContext start(TikaServerProcess.ServerDetails serverDetails,
            TikaServerConfig tikaServerConfig) {
        Map<String, Object> properties = new HashMap<>();
        properties.put("server.address", tikaServerConfig.getHost());
        properties.put("server.port", tikaServerConfig.getPort());
        // the server answers the options and the trace of a request itself,
        // as it answers every other method
        properties.put("spring.mvc.dispatch-options-request", true);
        properties.put("spring.mvc.dispatch-trace-request", true);
        // the server reads the parts of a form body itself: the wrapping of
        // the web server would take the body away from it
        properties.put("spring.servlet.multipart.enabled", false);
        TlsConfig tlsConfig = tikaServerConfig.getTlsConfig();
        if (tlsConfig.isActive()) {
            LOG.warn("The TLS configuration is in BETA and might change dramatically in future releases.");
            properties.putAll(tls(tlsConfig));
        }
        return new SpringApplicationBuilder(TikaServerConfiguration.class)
                .properties(properties)
                .initializers(context -> context.getBeanFactory()
                        .registerSingleton("serverDetails", serverDetails))
                .run();
    }

    @Bean
    public TikaRouteRegistry routeRegistry(TikaServerProcess.ServerDetails serverDetails) {
        return TikaRouteRegistry.create(serverDetails.getResources(), new ProduceTypeResourceComparator());
    }

    @Bean
    public TikaEntityWriter entityWriter(TikaServerProcess.ServerDetails serverDetails) {
        return new TikaEntityWriter(serverDetails.getWriters());
    }

    @Bean
    public TikaRequestDispatcher requestDispatcher(TikaServerProcess.ServerDetails serverDetails,
            TikaRouteRegistry registry, TikaEntityWriter entityWriter) {
        TikaCorsFilter corsFilter = serverDetails.getAllowOrigins() == null ? null
                : new TikaCorsFilter(serverDetails.getAllowOrigins(), registry);
        return new TikaRequestDispatcher(registry, entityWriter, parseExceptionMapper(serverDetails), corsFilter);
    }

    private static TikaServerParseExceptionMapper parseExceptionMapper(TikaServerProcess.ServerDetails serverDetails) {
        for (Object provider : serverDetails.getWriters()) {
            if (provider instanceof TikaServerParseExceptionMapper) {
                return (TikaServerParseExceptionMapper) provider;
            }
        }
        return null;
    }

    /**
     * The properties of the web server that serve the requests securely, as
     * the TLS configuration of the deployment describes them: the keys that
     * the server answers with, the certificates that it asks the client for
     * and the store that it trusts them from.
     *
     * @param tlsConfig the TLS configuration of the deployment
     * @return the secure server properties
     */
    private static Map<String, Object> tls(TlsConfig tlsConfig) {
        Map<String, Object> properties = new HashMap<>();
        properties.put("server.ssl.key-store", tlsConfig.getKeyStoreFile());
        properties.put("server.ssl.key-store-password", tlsConfig.getKeyStorePassword());
        properties.put("server.ssl.key-store-type", tlsConfig.getKeyStoreType());
        if (tlsConfig.getTrustStoreFile() != null) {
            properties.put("server.ssl.trust-store", tlsConfig.getTrustStoreFile());
            properties.put("server.ssl.trust-store-password", tlsConfig.getTrustStorePassword());
            properties.put("server.ssl.trust-store-type", tlsConfig.getTrustStoreType());
        }
        if (tlsConfig.isClientAuthenticationRequired()) {
            properties.put("server.ssl.client-auth", "need");
        } else if (tlsConfig.isClientAuthenticationWanted()) {
            properties.put("server.ssl.client-auth", "want");
        }
        return properties;
    }

    /**
     * The web server of the deployment: the way that it reads the paths of the
     * requests and the page that it answers the requests that it cannot even
     * read with are the ones that the requests of the server expect, so that
     * the routing of the server answers every request that reaches it the way
     * the requests expect it, and so that the web server answers the few
     * requests that never reach the routing on its own.
     *
     * @return the web server of the deployment
     */
    @Bean
    public WebServerFactoryCustomizer<JettyServletWebServerFactory> webServer() {
        return factory -> factory.addServerCustomizers(TikaServerConfiguration::configure);
    }

    private static void configure(Server server) {
        for (Connector connector : server.getConnectors()) {
            if (!(connector instanceof ServerConnector)) {
                continue;
            }
            ServerConnector serverConnector = (ServerConnector) connector;
            for (ConnectionFactory connectionFactory : serverConnector.getConnectionFactories()) {
                if (connectionFactory instanceof HttpConnectionFactory) {
                    ((HttpConnectionFactory) connectionFactory).getHttpConfiguration()
                            .setUriCompliance(TikaUriCompliance.compliance());
                }
            }
        }
        TikaJettyErrorHandler errorHandler = new TikaJettyErrorHandler();
        server.setErrorHandler(errorHandler);
        for (ContextHandler context : server.getDescendants(ContextHandler.class)) {
            context.setErrorHandler(errorHandler);
        }
    }

    /**
     * The handler that the server answers every request with: it hands the
     * request over to the dispatcher of the server, which routes it and writes
     * the answer. No request is left for the web server to answer.
     *
     * @param dispatcher the routing and the writing of the answers
     * @return the handler of every request
     */
    @Bean
    public HttpRequestHandler serverHandler(TikaRequestDispatcher dispatcher) {
        return (request, response) -> dispatcher.dispatch(request, response);
    }

    /**
     * The mapping that hands every request to the handler of the server: the
     * routing of the server decides which request reaches which resource, so
     * the mapping itself asks no question about the request, not even the
     * ones that the web server would answer on its own, such as the options of
     * a request or the cross-origin rules that a browser asks for before it
     * sends one.
     *
     * @param handler the handler of every request
     * @return the mapping of every request
     */
    @Bean
    @Order(Ordered.HIGHEST_PRECEDENCE)
    public HandlerMapping serverHandlerMapping(HttpRequestHandler handler) {
        return new HandlerMapping() {
            @Override
            public HandlerExecutionChain getHandler(HttpServletRequest request) {
                return new HandlerExecutionChain(handler);
            }
        };
    }
}
