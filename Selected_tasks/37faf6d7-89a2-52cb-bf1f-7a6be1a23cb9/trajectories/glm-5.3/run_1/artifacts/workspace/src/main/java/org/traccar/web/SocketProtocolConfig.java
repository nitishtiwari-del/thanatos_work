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

import io.helidon.webserver.spi.ProtocolConfig;

/**
 * Configuration of the protocol the socket connections are upgraded to. It announces the protocol
 * to the server and carries the connections the endpoint opens, so the upgrader the provider
 * hands the server receives them.
 */
public class SocketProtocolConfig implements ProtocolConfig {

    private final SocketListenerFactory socketListenerFactory;

    public SocketProtocolConfig(SocketListenerFactory socketListenerFactory) {
        this.socketListenerFactory = socketListenerFactory;
    }

    public SocketListenerFactory socketListenerFactory() {
        return socketListenerFactory;
    }

    @Override
    public String type() {
        return SocketUpgrader.PROTOCOL;
    }

    @Override
    public String name() {
        return SocketUpgrader.PROTOCOL;
    }

}
