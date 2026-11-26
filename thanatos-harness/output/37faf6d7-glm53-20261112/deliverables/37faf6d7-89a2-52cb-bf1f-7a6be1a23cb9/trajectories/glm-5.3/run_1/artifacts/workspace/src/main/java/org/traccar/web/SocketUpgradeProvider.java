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

import io.helidon.webserver.ProtocolConfigs;
import io.helidon.webserver.http1.spi.Http1Upgrader;
import io.helidon.webserver.http1.spi.Http1UpgradeProvider;

/**
 * Creates the upgrader of the socket connections. The server asks the providers of the protocols
 * it is configured for, so the upgrader is handed the connections the configuration carries.
 */
public class SocketUpgradeProvider implements Http1UpgradeProvider<SocketProtocolConfig> {

    @Override
    public String protocolType() {
        return SocketUpgrader.PROTOCOL;
    }

    @Override
    public Class<SocketProtocolConfig> protocolConfigType() {
        return SocketProtocolConfig.class;
    }

    @Override
    public Http1Upgrader create(SocketProtocolConfig config, ProtocolConfigs protocolConfigs) {
        return new SocketUpgrader(config.socketListenerFactory());
    }

}
