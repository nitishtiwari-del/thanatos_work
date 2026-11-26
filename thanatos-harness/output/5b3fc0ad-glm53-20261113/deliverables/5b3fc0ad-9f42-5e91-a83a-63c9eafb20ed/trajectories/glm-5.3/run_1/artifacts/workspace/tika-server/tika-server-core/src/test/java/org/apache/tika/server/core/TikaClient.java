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

import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpRequest.BodyPublisher;
import java.net.http.HttpRequest.BodyPublishers;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

import javax.net.ssl.SSLContext;

import org.springframework.util.MultiValueMap;

/**
 * The client that the server tests ask the server with: it sends a request the
 * way a client would and hands the answer back with the status, the headers
 * and the body that the server sent.
 */
public class TikaClient {

    private HttpClient client = HttpClient.newHttpClient();

    private final String url;

    private final StringBuilder query = new StringBuilder();

    private final Map<String, List<String>> headers = new TreeMap<>(String.CASE_INSENSITIVE_ORDER);

    private TikaClient(String url) {
        this.url = url;
    }

    /**
     * A client that asks the server at the given address.
     *
     * @param url the address to ask
     * @return the client
     */
    public static TikaClient create(String url) {
        return new TikaClient(url);
    }

    /**
     * The address that this client asks.
     *
     * @return the address, never {@code null}
     */
    public String url() {
        return url;
    }

    /**
     * The type of the body that the request sends.
     *
     * @param contentType the media type of the body
     * @return this client
     */
    public TikaClient type(String contentType) {
        return header("Content-Type", contentType);
    }

    /**
     * The media types that the request accepts in the answer.
     *
     * @param mediaTypes the media types to accept
     * @return this client
     */
    public TikaClient accept(String... mediaTypes) {
        return header("Accept", String.join(",", mediaTypes));
    }

    /**
     * The encoding of the body that the request sends.
     *
     * @param encoding the encoding of the body
     * @return this client
     */
    public TikaClient encoding(String encoding) {
        return header("Content-Encoding", encoding);
    }

    /**
     * The encodings that the request accepts in the answer.
     *
     * @param encodings the encodings to accept
     * @return this client
     */
    public TikaClient acceptEncoding(String... encodings) {
        return header("Accept-Encoding", String.join(",", encodings));
    }

    /**
     * A header of the request, replacing the value that it carried.
     *
     * @param name  the name of the header
     * @param value the value of the header
     * @return this client
     */
    public TikaClient header(String name, Object value) {
        List<String> values = new ArrayList<>();
        values.add(String.valueOf(value));
        headers.put(name, values);
        return this;
    }

    /**
     * The headers of the request, added to the ones that it carried.
     *
     * @param headers the headers to ask with
     * @return this client
     */
    public TikaClient headers(MultiValueMap<String, String> headers) {
        for (Map.Entry<String, List<String>> entry : headers.entrySet()) {
            for (String value : entry.getValue()) {
                this.headers.computeIfAbsent(entry.getKey(), name -> new ArrayList<>()).add(value);
            }
        }
        return this;
    }

    /**
     * A parameter of the query of the address, encoded the way a client sends
     * it.
     *
     * @param name  the name of the parameter
     * @param value the value of the parameter
     * @return this client
     */
    public TikaClient query(String name, String value) {
        query.append(query.length() == 0 ? '?' : '&').append(name).append('=')
                .append(URLEncoder.encode(value, StandardCharsets.UTF_8));
        return this;
    }

    /**
     * The secure connection that the client asks over, with the keys and the
     * certificates that it trusts.
     *
     * @param context the secure context to ask with
     * @return this client
     */
    public TikaClient ssl(SSLContext context) {
        client = HttpClient.newBuilder().sslContext(context).build();
        return this;
    }

    /**
     * Asks the server to answer with the resource that the address names.
     *
     * @return the answer of the server
     * @throws IOException when the server cannot be asked
     */
    public Response get() throws IOException {
        return send("GET", BodyPublishers.noBody());
    }

    /**
     * Asks the server to store the body at the address that the request names.
     *
     * @param body the body to send, an {@link InputStream}, a {@code byte[]} or a {@link String}
     * @return the answer of the server
     * @throws IOException when the server cannot be asked
     */
    public Response put(Object body) throws IOException {
        return send("PUT", body);
    }

    /**
     * Asks the server to handle the body that the request sends.
     *
     * @param body the body to send, an {@link InputStream}, a {@code byte[]} or a {@link String}
     * @return the answer of the server
     * @throws IOException when the server cannot be asked
     */
    public Response post(Object body) throws IOException {
        return send("POST", body);
    }

    /**
     * Asks the server to delete what the address names.
     *
     * @return the answer of the server
     * @throws IOException when the server cannot be asked
     */
    public Response delete() throws IOException {
        return send("DELETE", BodyPublishers.noBody());
    }

    private Response send(String method, Object body) throws IOException {
        HttpRequest.Builder request = HttpRequest.newBuilder(URI.create(url + query));
        for (Map.Entry<String, List<String>> header : headers.entrySet()) {
            request.header(header.getKey(), String.join(",", header.getValue()));
        }
        if (body instanceof TikaMultipartBody) {
            TikaMultipartBody multipart = (TikaMultipartBody) body;
            String boundary = multipart.boundary();
            request.header("Content-Type", multipart.contentType(boundary));
            body = multipart.bytes(boundary);
        }
        try {
            return new Response(client.send(request.method(method, published(body)).build(),
                    HttpResponse.BodyHandlers.ofByteArray()));
        } catch (IOException e) {
            // the client that the JDK provides reports the failure of the
            // connection without the failure that caused it; the tests ask
            // for that failure by name
            Throwable failure = e.getCause() == null ? e : e.getCause();
            throw new IOException(failure.toString(), e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("Interrupted while waiting for the answer of the server", e);
        }
    }

    private static BodyPublisher published(Object body) throws IOException {
        if (body == null) {
            return BodyPublishers.noBody();
        }
        if (body instanceof InputStream) {
            try (InputStream stream = (InputStream) body) {
                return BodyPublishers.ofByteArray(stream.readAllBytes());
            }
        }
        if (body instanceof byte[]) {
            return BodyPublishers.ofByteArray((byte[]) body);
        }
        return BodyPublishers.ofString(String.valueOf(body), StandardCharsets.UTF_8);
    }

    /**
     * The answer of the server: the status, the headers and the body that it
     * sent, as the tests read them.
     */
    public static class Response {

        private final HttpResponse<byte[]> response;

        Response(HttpResponse<byte[]> response) {
            this.response = response;
        }

        /**
         * The status that the server answered with.
         *
         * @return the status code
         */
        public int getStatus() {
            return response.statusCode();
        }

        /**
         * The body of the answer, as a stream that the test reads.
         *
         * @return the body of the answer, never {@code null}
         */
        public InputStream getEntity() {
            return new ByteArrayInputStream(response.body());
        }

        /**
         * The first value of a header of the answer.
         *
         * @param name the name of the header
         * @return the first value, {@code null} if the answer carries none
         */
        public String getHeaderString(String name) {
            return response.headers().firstValue(name).orElse(null);
        }

        /**
         * The headers of the answer, whatever the case of their names is.
         *
         * @return the headers of the answer, never {@code null}
         */
        public Map<String, List<String>> getHeaders() {
            return response.headers().map();
        }
    }
}
