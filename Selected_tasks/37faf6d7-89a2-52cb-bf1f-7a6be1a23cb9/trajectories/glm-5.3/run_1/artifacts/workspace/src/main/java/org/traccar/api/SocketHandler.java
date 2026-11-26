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
package org.traccar.api;

import io.helidon.http.Header;
import io.helidon.http.HeaderNames;
import io.helidon.http.HeaderValues;
import io.helidon.http.Status;
import io.helidon.webserver.http.Handler;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;
import org.traccar.web.ErrorPage;
import org.traccar.web.WebRequests;

/**
 * Answers requests of the socket path the upgrader of the connection left to the server: requests
 * that do not ask for a connection, and requests whose handshake the endpoint does not accept.
 * The original server reported them as unsupported, and the ones that ask for the protocol
 * without the headers it requires as bad requests.
 */
public class SocketHandler implements Handler {

    public static final String PATH = "/api/socket";

    /**
     * Header the connection of a handshake asks for.
     */
    private static final Header CONNECTION_UPGRADE = HeaderValues.create(HeaderNames.CONNECTION, "Upgrade");

    @Override
    public void handle(ServerRequest request, ServerResponse response) {
        String method = WebRequests.method(request);
        if (method.equals("OPTIONS")) {
            response.header("Allow", "TRACE, OPTIONS");
            response.send();
            return;
        }
        String message = "HTTP method " + method + " is not supported by this URL";
        Status status = Status.METHOD_NOT_ALLOWED_405;
        if (asksForProtocol(request)) {
            if (!request.headers().containsToken(CONNECTION_UPGRADE)) {
                status = Status.BAD_REQUEST_400;
                message = "Invalid h2c upgrade headers";
            } else if (request.headers().get(HeaderNames.create("Sec-WebSocket-Key")) == null
                    && "13".equals(request.headers().first(HeaderNames.create("Sec-WebSocket-Version"))
                            .orElse(null))) {
                status = Status.BAD_REQUEST_400;
                message = "Missing request header 'Sec-WebSocket-Key'";
            }
        }
        ErrorPage.send(request, response, method, WebRequests.requestUrl(request), WebRequests.accept(request),
                status, message);
    }

    /**
     * Reports whether the request asks for the protocol the endpoint upgrades to.
     */
    private boolean asksForProtocol(ServerRequest request) {
        return request.headers().contains(HeaderNames.UPGRADE)
                && request.headers().get(HeaderNames.UPGRADE).value().equalsIgnoreCase("websocket");
    }

}
