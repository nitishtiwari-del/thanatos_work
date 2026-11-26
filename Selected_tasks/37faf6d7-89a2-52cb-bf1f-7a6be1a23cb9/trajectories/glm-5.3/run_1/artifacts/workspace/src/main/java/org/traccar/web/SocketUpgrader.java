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

import io.helidon.http.Header;
import io.helidon.http.HeaderName;
import io.helidon.http.HeaderNames;
import io.helidon.http.HeaderValues;
import io.helidon.http.Headers;
import io.helidon.http.HttpPrologue;
import io.helidon.http.ServerResponseHeaders;
import io.helidon.http.Status;
import io.helidon.http.WritableHeaders;
import io.helidon.webserver.ConnectionContext;
import io.helidon.webserver.http1.spi.Http1RoutedUpgrade;
import io.helidon.webserver.http1.spi.Http1RoutedUpgrader;
import io.helidon.webserver.http1.spi.Http1UpgradeResponse;
import io.helidon.webserver.http1.spi.Http1UpgradeResult;
import io.helidon.webserver.spi.ServerConnection;
import io.helidon.webserver.websocket.WsConnection;
import io.helidon.websocket.WsListener;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.Base64;
import java.util.Optional;

/**
 * Upgrades the requests of the socket endpoint to the connections of the web application. The
 * handshake follows the original server: requests the endpoint does not accept are answered by
 * the request handling of the server, and a request without a user gets an empty response, as the
 * original reported a request the endpoint refused to open a connection for.
 */
public class SocketUpgrader implements Http1RoutedUpgrader {

    private static final Logger LOGGER = LoggerFactory.getLogger(SocketUpgrader.class);

    public static final String PROTOCOL = "websocket";

    /**
     * Name of the header the version of a handshake carries.
     */
    private static final HeaderName VERSION_NAME = HeaderNames.create("Sec-WebSocket-Version");

    /**
     * Name of the header the key of a handshake carries.
     */
    private static final HeaderName KEY_NAME = HeaderNames.create("Sec-WebSocket-Key");

    /**
     * Name of the header the accept key of a handshake is answered with.
     */
    private static final HeaderName ACCEPT_NAME = HeaderNames.create("Sec-WebSocket-Accept");

    /**
     * Value the version of a handshake has to carry.
     */
    private static final String SUPPORTED_VERSION = "13";

    /**
     * GUID the accept key of a handshake is derived from.
     */
    private static final String KEY_GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11";

    /**
     * Header the connection of a handshake asks for.
     */
    private static final Header CONNECTION_UPGRADE = HeaderValues.create(HeaderNames.CONNECTION, "Upgrade");

    private final SocketListenerFactory socketListenerFactory;

    public SocketUpgrader(SocketListenerFactory socketListenerFactory) {
        this.socketListenerFactory = socketListenerFactory;
    }

    @Override
    public String supportedProtocol() {
        return PROTOCOL;
    }

    /**
     * The original server routed the upgrade of its connections itself, so connections it did not
     * route are left to the request handling of the server.
     */
    @Override
    public ServerConnection upgrade(
            ConnectionContext context, HttpPrologue prologue, WritableHeaders<?> requestHeaders) {
        return null;
    }

    @Override
    public Optional<Http1RoutedUpgrade> routedUpgrade(
            ConnectionContext context, HttpPrologue prologue, WritableHeaders<?> requestHeaders) {
        if (!prologue.uriPath().rawPath().equals("/api/socket") || !isUpgrade(requestHeaders)) {
            return Optional.empty();
        }
        if (!requestHeaders.first(VERSION_NAME).map(SUPPORTED_VERSION::equals).orElse(false)) {
            return Optional.empty();
        }
        if (requestHeaders.get(KEY_NAME) == null) {
            return Optional.empty();
        }
        String key = requestHeaders.get(KEY_NAME).get();
        return Optional.of((response, headers) ->
                upgrade(context, prologue, headers, key, response));
    }

    /**
     * Answers the handshake the way the original answered it: a request without a user gets an
     * empty response, and a request of a user opens the connection.
     */
    private Http1UpgradeResult upgrade(
            ConnectionContext context, HttpPrologue prologue, Headers headers, String key,
            Http1UpgradeResponse response) {
        WsListener listener = socketListenerFactory.create(prologue, headers);
        if (listener == null) {
            response.send(Status.OK_200);
            return Http1UpgradeResult.responded();
        }
        response.sendSwitchingProtocols(acceptHeaders(key));
        return Http1UpgradeResult.upgraded(
                WsConnection.create(context, prologue, headers, key, listener));
    }

    /**
     * Headers the handshake of a connection the endpoint accepts is answered with.
     */
    private ServerResponseHeaders acceptHeaders(String key) {
        ServerResponseHeaders headers = ServerResponseHeaders.create();
        headers.set(HeaderValues.create(HeaderNames.UPGRADE, PROTOCOL));
        headers.set(HeaderValues.createCached(HeaderNames.CONNECTION, "Upgrade"));
        headers.set(HeaderValues.create(ACCEPT_NAME, acceptKey(key)));
        return headers;
    }

    /**
     * Key the handshake answers with, derived from the key the request carries.
     */
    private String acceptKey(String key) {
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-1");
            digest.update((key + KEY_GUID).getBytes(StandardCharsets.US_ASCII));
            return Base64.getEncoder().encodeToString(digest.digest());
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    /**
     * Reports whether the request asks for the protocol the endpoint upgrades to.
     */
    private boolean isUpgrade(Headers headers) {
        return headers.contains(HeaderNames.UPGRADE)
                && headers.get(HeaderNames.UPGRADE).value().equalsIgnoreCase(PROTOCOL)
                && headers.containsToken(CONNECTION_UPGRADE);
    }

}
