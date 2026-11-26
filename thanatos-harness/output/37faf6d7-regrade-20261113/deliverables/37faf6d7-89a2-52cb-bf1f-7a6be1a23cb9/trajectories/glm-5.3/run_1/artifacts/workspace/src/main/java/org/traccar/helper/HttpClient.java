/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.helper;

import org.traccar.config.Config;
import org.traccar.config.Keys;

import jakarta.json.Json;
import jakarta.json.JsonReader;
import jakarta.json.JsonValue;
import java.io.IOException;
import java.io.StringReader;
import java.net.Authenticator;
import java.net.InetSocketAddress;
import java.net.PasswordAuthentication;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpRequest;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.List;
import java.util.Map;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.CompletionException;
import java.util.function.Consumer;

/**
 * Shared HTTP client used for all outgoing requests: geocoding providers, notifications,
 * event forwarding and other integrations. Built on the JDK HTTP client, so no request is
 * ever served by it - it is only used to talk to external services.
 */
public class HttpClient {

    public record Entity(String mediaType, byte[] content) {

        public static Entity json(byte[] content) {
            return new Entity("application/json", content);
        }

        public static Entity json(String content) {
            return new Entity("application/json", content.getBytes(StandardCharsets.UTF_8));
        }

        public static Entity form(Map<String, String> values) {
            StringBuilder builder = new StringBuilder();
            for (Map.Entry<String, String> entry : values.entrySet()) {
                if (!builder.isEmpty()) {
                    builder.append('&');
                }
                builder.append(encode(entry.getKey())).append('=').append(encode(entry.getValue()));
            }
            return new Entity(
                    "application/x-www-form-urlencoded", builder.toString().getBytes(StandardCharsets.UTF_8));
        }

        public static Entity text(String mediaType, String content) {
            return new Entity(mediaType, content.getBytes(StandardCharsets.UTF_8));
        }

        private static String encode(String value) {
            return URLEncoder.encode(value, StandardCharsets.UTF_8);
        }

    }

    public static class Response {

        private final int status;
        private final Map<String, List<String>> headers;
        private final byte[] body;

        public Response(int status, Map<String, List<String>> headers, byte[] body) {
            this.status = status;
            this.headers = headers;
            this.body = body;
        }

        public int status() {
            return status;
        }

        public Map<String, List<String>> headers() {
            return headers;
        }

        public boolean isSuccessful() {
            return status >= 200 && status < 300;
        }

        public String header(String name) {
            List<String> values = headers.entrySet().stream()
                    .filter(entry -> entry.getKey() != null && entry.getKey().equalsIgnoreCase(name))
                    .map(Map.Entry::getValue)
                    .findFirst().orElse(List.of());
            return values.isEmpty() ? null : values.get(0);
        }

        public byte[] bytes() {
            return body;
        }

        public String text() {
            return new String(body, StandardCharsets.UTF_8);
        }

        public JsonValue json() throws IOException {
            try (JsonReader reader = Json.createReader(new StringReader(text()))) {
                return reader.readValue();
            } catch (RuntimeException e) {
                throw new IOException(e);
            }
        }

    }

    private final java.net.http.HttpClient client;
    private final int readTimeout;

    public HttpClient(Config config) {
        this(
                config.getInteger(Keys.CLIENT_CONNECT_TIMEOUT),
                config.getInteger(Keys.CLIENT_READ_TIMEOUT));
    }

    public HttpClient(int connectTimeout, int readTimeout) {
        this(connectTimeout, readTimeout, null);
    }

    /**
     * Creates the client, routing every request through the proxy the address names, with the
     * credentials of the proxy address when it carries any.
     */
    public HttpClient(int connectTimeout, int readTimeout, URI proxy) {
        java.net.http.HttpClient.Builder builder = java.net.http.HttpClient.newBuilder()
                .connectTimeout(Duration.ofMillis(connectTimeout))
                .followRedirects(java.net.http.HttpClient.Redirect.NORMAL);
        if (proxy != null) {
            int port = proxy.getPort();
            if (port <= 0) {
                port = proxy.getScheme() != null && proxy.getScheme().equals("https") ? 443 : 80;
            }
            builder.proxy(java.net.ProxySelector.of(
                    new InetSocketAddress(proxy.getHost(), port)));
            String credentials = proxy.getUserInfo();
            if (credentials != null) {
                String[] secret = credentials.split(":", 2);
                builder.authenticator(new Authenticator() {
                    @Override
                    protected PasswordAuthentication getPasswordAuthentication() {
                        return new PasswordAuthentication(
                                secret[0], secret.length > 1 ? secret[1].toCharArray() : new char[0]);
                    }
                });
            }
        }
        client = builder.build();
        this.readTimeout = readTimeout;
    }

    public CompletableFuture<Response> get(String url) {
        return send(HttpRequest.newBuilder(URI.create(url)).GET(), Map.of());
    }

    public CompletableFuture<Response> get(String url, Map<String, String> headers) {
        return send(HttpRequest.newBuilder(URI.create(url)).GET(), headers);
    }

    /**
     * Sends a request of the given method, relaying the body it carries. Used by the client
     * proxy, which forwards the requests of the web application as they are.
     */
    public CompletableFuture<Response> exchange(
            String method, String url, byte[] body, Map<String, String> headers) {
        HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(url))
                .method(method, body == null || method.equals("GET") || method.equals("HEAD")
                        ? HttpRequest.BodyPublishers.noBody() : HttpRequest.BodyPublishers.ofByteArray(body));
        return send(builder, headers);
    }

    public CompletableFuture<Response> post(String url, Entity entity) {
        return post(url, entity, Map.of());
    }

    public CompletableFuture<Response> post(String url, Entity entity, Map<String, String> headers) {
        HttpRequest.BodyPublisher publisher = entity == null
                ? HttpRequest.BodyPublishers.noBody()
                : HttpRequest.BodyPublishers.ofByteArray(entity.content());
        HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(url)).POST(publisher);
        if (entity != null) {
            builder.header("Content-Type", entity.mediaType());
        }
        return send(builder, headers);
    }

    private CompletableFuture<Response> send(HttpRequest.Builder builder, Map<String, String> headers) {
        for (Map.Entry<String, String> header : headers.entrySet()) {
            builder.header(header.getKey(), header.getValue());
        }
        builder.timeout(Duration.ofMillis(readTimeout));
        HttpRequest request = builder.build();
        CompletableFuture<Response> future = new CompletableFuture<>();
        client.sendAsync(request, java.net.http.HttpResponse.BodyHandlers.ofByteArray())
                .whenComplete((response, throwable) -> {
                    if (throwable == null) {
                        future.complete(new Response(
                                response.statusCode(), response.headers().map(), response.body()));
                    } else {
                        future.completeExceptionally(throwable);
                    }
                });
        return future;
    }

    public Response getBlocking(String url) throws IOException {
        try {
            return get(url).join();
        } catch (CompletionException e) {
            throw unwrap(e);
        }
    }

    public Response postBlocking(String url, Entity entity) throws IOException {
        try {
            return post(url, entity).join();
        } catch (CompletionException e) {
            throw unwrap(e);
        }
    }

    public Response postBlocking(String url, Entity entity, Map<String, String> headers) throws IOException {
        try {
            return post(url, entity, headers).join();
        } catch (CompletionException e) {
            throw unwrap(e);
        }
    }

    /**
     * Posts the entity and lets the caller inspect the response, failing the returned future with
     * the failure of the inspection.
     */
    public CompletableFuture<Void> post(
            String url, Entity entity, Map<String, String> headers, Consumer<Response> handler) {
        CompletableFuture<Void> future = new CompletableFuture<>();
        post(url, entity, headers).whenComplete((response, throwable) -> {
            if (throwable != null) {
                future.completeExceptionally(throwable);
            } else {
                try {
                    handler.accept(response);
                    future.complete(null);
                } catch (Exception e) {
                    future.completeExceptionally(e);
                }
            }
        });
        return future;
    }

    private IOException unwrap(CompletionException e) {
        Throwable cause = e.getCause() == null ? e : e.getCause();
        if (cause instanceof IOException ioException) {
            return ioException;
        }
        return new IOException(cause);
    }

}
