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

import io.helidon.http.Headers;
import io.helidon.http.HttpPrologue;
import io.helidon.websocket.WsListener;

/**
 * Connections of the socket endpoint. The request of an upgrade is handed to the factory, which
 * reads the credentials of the user the way the original read them: an API token of the request
 * or the session of the cookie. A request without a user gets no connection.
 */
public interface SocketListenerFactory {

    /**
     * Listener of the connection of the user the request carries, or null when the request
     * carries no valid credentials.
     */
    WsListener create(HttpPrologue prologue, Headers headers);

}
