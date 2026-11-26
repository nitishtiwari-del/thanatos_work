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
package org.traccar.web;

import io.helidon.http.HeaderName;
import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webclient.api.HttpClientRequest;
import io.helidon.webclient.api.HttpClientResponse;
import io.helidon.webclient.api.WebClient;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.io.IOException;
import java.io.InputStream;
import java.io.UncheckedIOException;
import java.net.URI;
import java.util.Set;

/**
 * Forwards client requests to the protocol port of the client application.
 */
public class ClientProxyHandler implements Handler {

    private static final Logger LOGGER = LoggerFactory.getLogger(ClientProxyHandler.class);

    private static final String PATH = "/client-proxy/";

    private static final Set<HeaderName> HOP_BY_HOP_HEADERS = Set.of(
            HeaderNames.CONNECTION, HeaderNames.create("Keep-Alive"), HeaderNames.PROXY_AUTHENTICATE,
            HeaderNames.PROXY_AUTHORIZATION, HeaderNames.create("TE"), HeaderNames.TRAILER,
            HeaderNames.TRANSFER_ENCODING, HeaderNames.UPGRADE, HeaderNames.HOST);

    private final WebClient client;
    private final String target;

    public ClientProxyHandler(WebClient client, int port) {
        this.client = client;
        this.target = "http://localhost:" + port;
    }

    private static HttpClientResponse send(ServerRequest request, HttpClientRequest proxyRequest) {
        if (!request.content().hasEntity()) {
            return proxyRequest.request();
        }
        return proxyRequest.outputStream(output -> {
            try (InputStream input = request.content().inputStream()) {
                input.transferTo(output);
            }
            output.close();
        });
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        String path = request.path().absolute().path();
        if (!path.startsWith(PATH)) {
            path = PATH;
        }
        String query = request.query().rawValue();
        URI uri = URI.create(target + path + (query.isEmpty() ? "" : "?" + query));

        HttpClientRequest proxyRequest = client.method(request.prologue().method()).uri(uri);
        request.headers().forEach(header -> {
            if (!HOP_BY_HOP_HEADERS.contains(header.headerName())) {
                proxyRequest.header(header);
            }
        });
        proxyRequest.header(HeaderNames.VIA, "1.1 " + request.authority());
        proxyRequest.header(HeaderNames.create("Forwarded"), "by=\"" + request.localPeer().host()
                + "\";for=\"" + request.remotePeer().host()
                + "\";host=\"" + request.authority() + "\";proto=http");

        try (HttpClientResponse proxyResponse = send(request, proxyRequest)) {
            response.status(proxyResponse.status());
            proxyResponse.headers().forEach(header -> {
                if (!HOP_BY_HOP_HEADERS.contains(header.headerName())
                        && !header.headerName().equals(HeaderNames.CONTENT_LENGTH)) {
                    response.header(header);
                }
            });
            byte[] content = proxyResponse.entity().hasEntity()
                    ? proxyResponse.inputStream().readAllBytes() : new byte[0];
            response.send(content);
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        } catch (RuntimeException e) {
            LOGGER.warn("Client proxy error", e);
            response.status(Status.BAD_GATEWAY_502);
            response.send();
        }
    }

}
