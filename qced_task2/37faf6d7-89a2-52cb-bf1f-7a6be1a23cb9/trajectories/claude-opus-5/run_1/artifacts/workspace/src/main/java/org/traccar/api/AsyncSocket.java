/*
 * Copyright 2015 - 2026 Anton Tananaev (anton@traccar.org)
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

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import io.helidon.common.uri.UriQuery;
import io.helidon.http.Headers;
import io.helidon.http.HttpPrologue;
import io.helidon.http.ServerRequestHeaders;
import io.helidon.websocket.WsCloseCodes;
import io.helidon.websocket.WsListener;
import io.helidon.websocket.WsSession;
import io.helidon.websocket.WsUpgradeException;
import io.netty.util.Timeout;
import io.netty.util.Timer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.traccar.api.security.LoginService;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.SessionHelper;
import org.traccar.helper.model.PositionUtil;
import org.traccar.model.Device;
import org.traccar.model.Event;
import org.traccar.model.LogRecord;
import org.traccar.model.Position;
import org.traccar.session.ConnectionManager;
import org.traccar.storage.Storage;
import org.traccar.storage.StorageException;
import org.traccar.web.WebRequest;
import org.traccar.web.WebSession;
import org.traccar.web.WebSessionManager;

import jakarta.inject.Inject;
import java.nio.channels.ClosedChannelException;
import java.util.Collection;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.concurrent.TimeUnit;

public class AsyncSocket implements WsListener, ConnectionManager.UpdateListener {

    private static final Logger LOGGER = LoggerFactory.getLogger(AsyncSocket.class);

    private static final String KEY_DEVICES = "devices";
    private static final String KEY_POSITIONS = "positions";
    private static final String KEY_EVENTS = "events";
    private static final String KEY_LOGS = "logs";

    private final ObjectMapper objectMapper;
    private final ConnectionManager connectionManager;
    private final Storage storage;
    private final LoginService loginService;
    private final WebSessionManager sessionManager;
    private final Timer timer;
    private final long timeout;

    private long userId;
    private boolean includeLogs;
    private WsSession session;
    private Timeout idleTimeout;
    private volatile long lastActivity;

    @Inject
    public AsyncSocket(
            Config config, ObjectMapper objectMapper, ConnectionManager connectionManager, Storage storage,
            LoginService loginService, WebSessionManager sessionManager, Timer timer) {
        this.objectMapper = objectMapper;
        this.connectionManager = connectionManager;
        this.storage = storage;
        this.loginService = loginService;
        this.sessionManager = sessionManager;
        this.timer = timer;
        this.timeout = config.getLong(Keys.WEB_TIMEOUT);
    }

    @Override
    public Optional<Headers> onHttpUpgrade(
            HttpPrologue prologue, Headers headers) throws WsUpgradeException {
        UriQuery query = prologue.query();
        List<String> tokens = query.all("token", List::of);
        Long resolved = null;
        if (!tokens.isEmpty()) {
            try {
                resolved = loginService.login(tokens.getFirst()).getUser().getId();
            } catch (Exception e) {
                throw new WsUpgradeException("Authentication failed");
            }
        } else {
            WebRequest request = new WebRequest(
                    prologue.method().text(), prologue.uriPath().path(), query,
                    ServerRequestHeaders.create(headers), null, null, sessionManager);
            if (SessionHelper.isSessionOriginValid(request)) {
                WebSession webSession = request.getSession(false);
                resolved = (Long) webSession.getAttribute(SessionHelper.USER_ID_KEY);
            }
        }
        if (resolved == null) {
            throw new WsUpgradeException("Not authorized");
        }
        userId = resolved;
        return Optional.empty();
    }

    @Override
    public void onOpen(WsSession session) {
        this.session = session;
        try {
            Map<String, Collection<?>> data = new HashMap<>();
            data.put(KEY_POSITIONS, PositionUtil.getLatestPositions(storage, userId));
            sendData(data);
            connectionManager.addListener(userId, this);
            if (timeout > 0) {
                lastActivity = System.currentTimeMillis();
                scheduleIdleCheck();
            }
        } catch (StorageException e) {
            throw new RuntimeException(e);
        }
    }

    @Override
    public void onClose(WsSession session, int status, String reason) {
        connectionManager.removeListener(userId, this);
        if (idleTimeout != null) {
            idleTimeout.cancel();
        }
        this.session = null;
    }

    @Override
    public void onMessage(WsSession session, String message, boolean last) {
        lastActivity = System.currentTimeMillis();
        try {
            JsonNode json = objectMapper.readTree(message);
            if (json.hasNonNull("logs")) {
                includeLogs = json.get("logs").asBoolean();
            }
        } catch (JsonProcessingException e) {
            LOGGER.warn("Socket JSON parsing error", e);
        }
    }

    @Override
    public void onError(WsSession session, Throwable cause) {
        if (!(cause instanceof ClosedChannelException)) {
            LOGGER.warn("WebSocket error", cause);
        }
    }

    @Override
    public void onKeepalive() {
        sendData(new HashMap<>());
    }

    @Override
    public void onUpdateDevice(Device device) {
        sendData(Map.of(KEY_DEVICES, List.of(device)));
    }

    @Override
    public void onUpdatePosition(Position position) {
        sendData(Map.of(KEY_POSITIONS, List.of(position)));
    }

    @Override
    public void onUpdateEvent(Event event) {
        sendData(Map.of(KEY_EVENTS, List.of(event)));
    }

    @Override
    public void onUpdateLog(LogRecord record) {
        if (includeLogs) {
            sendData(Map.of(KEY_LOGS, List.of(record)));
        }
    }

    private void scheduleIdleCheck() {
        idleTimeout = timer.newTimeout(task -> {
            WsSession current = session;
            if (current != null) {
                if (System.currentTimeMillis() - lastActivity >= timeout) {
                    current.close(WsCloseCodes.NORMAL_CLOSE, "Idle timeout");
                } else {
                    scheduleIdleCheck();
                }
            }
        }, timeout, TimeUnit.MILLISECONDS);
    }

    private void sendData(Map<String, Collection<?>> data) {
        WsSession current = session;
        if (current != null) {
            try {
                current.send(objectMapper.writeValueAsString(data), true);
                lastActivity = System.currentTimeMillis();
            } catch (JsonProcessingException e) {
                LOGGER.warn("Socket JSON formatting error", e);
            }
        }
    }

}
