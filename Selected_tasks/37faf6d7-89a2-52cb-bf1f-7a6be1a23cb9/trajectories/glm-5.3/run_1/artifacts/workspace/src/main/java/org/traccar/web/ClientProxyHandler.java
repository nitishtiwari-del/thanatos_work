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

import io.helidon.http.HeaderNames;
import io.helidon.http.Status;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.traccar.helper.HttpClient;

import java.io.IOException;
import java.io.InputStream;
import java.net.InetAddress;
import java.net.UnknownHostException;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.CompletionException;

/**
 * Forwards requests of the client proxy path to the protocol that accepts them, the way the
 * original proxy did: with the address of this server added to the request and the answer
 * carried back to the client as it is.
 */
public class ClientProxyHandler implements Handler {

    public static final String PATH = "/client-proxy";

    /**
     * Headers that describe the connection the request arrived on, which a forwarded request
     * builds again for the connection it is sent on.
     */
    private static final Set<String> HOP_BY_HOP_HEADERS = Set.of(
            "connection", "keep-alive", "proxy-authenticate", "proxy-authorization", "te", "trailer",
            "transfer-encoding", "upgrade", "content-length", "host");

    private final HttpClient client;
    private final String target;
    private final String localName;

    public ClientProxyHandler(HttpClient client, int port) throws IOException {
        this.client = client;
        this.target = "http://localhost:" + port;
        this.localName = localName();
    }

    /**
     * Name the proxy identifies itself by, the way the original proxy did: the name of the
     * local host, or "localhost" when the name cannot be resolved.
     */
    private static String localName() {
        try {
            return InetAddress.getLocalHost().getHostName();
        } catch (UnknownHostException e) {
            return "localhost";
        }
    }

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        forward(request, response, request.path().rawPath());
    }

    /**
     * Sends the request to the protocol the proxy path belongs to. The root of the web
     * application is proxied as the proxy path itself.
     */
    public void forward(ServerRequest request, ServerResponse response, String path) {
        String method = WebRequests.method(request);
        byte[] body = new byte[0];
        if (!method.equals("GET") && !method.equals("HEAD")) {
            try (InputStream input = request.content().inputStream()) {
                body = input.readAllBytes();
            } catch (IOException e) {
                throw new RuntimeException(e);
            }
        }
        Map<String, String> headers = new LinkedHashMap<>();
        request.headers().forEach(header -> {
            String name = header.name().toLowerCase(Locale.ROOT);
            if (!HOP_BY_HOP_HEADERS.contains(name)) {
                headers.put(name, header.get());
            }
        });
        String host = request.headers().first(HeaderNames.HOST).orElse("localhost");
        headers.merge("via", "1.1 " + localName, (value, addition) -> value + ", " + addition);
        headers.merge("forwarded",
                "by=\"" + request.localPeer().host() + "\";for=\"" + request.remotePeer().host()
                        + "\";host=\"" + host + "\";proto=http",
                (value, addition) -> value + ", " + addition);
        String query = request.prologue().hasQuery() ? request.prologue().query().rawValue() : "";
        String url = target + path + (query.isEmpty() ? "" : "?" + query);
        try {
            HttpClient.Response answer = client.exchange(method, url, body, headers).join();
            response.status(answer.status());
            for (Map.Entry<String, List<String>> entry : answer.headers().entrySet()) {
                String name = entry.getKey();
                if (name != null && !HOP_BY_HOP_HEADERS.contains(name.toLowerCase(Locale.ROOT))) {
                    for (String value : entry.getValue()) {
                        response.header(name, value);
                    }
                }
            }
            WebRequests.send(request, response, answer.bytes());
        } catch (CompletionException e) {
            response.status(Status.BAD_GATEWAY_502);
            WebRequests.send(request, response);
        }
    }

}
