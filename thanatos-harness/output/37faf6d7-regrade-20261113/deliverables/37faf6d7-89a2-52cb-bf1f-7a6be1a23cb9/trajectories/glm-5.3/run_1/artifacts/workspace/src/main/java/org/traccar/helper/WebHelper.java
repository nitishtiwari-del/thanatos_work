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

import java.net.InetAddress;
import java.net.UnknownHostException;
import java.util.List;
import java.util.function.Function;

public final class WebHelper {

    private static final List<String> PROXY_HEADERS = List.of("CF-Connecting-IP", "X-Real-IP", "X-Forwarded-For");

    private WebHelper() {}

    /**
     * Resolves the client address, preferring the proxy headers set by fronting proxies.
     */
    public static String retrieveRemoteAddress(
            Function<String, String> headerGetter, String remoteAddress) {
        for (String proxyHeader : PROXY_HEADERS) {
            String originalAddress = headerGetter.apply(proxyHeader);
            if (originalAddress != null && !originalAddress.isEmpty()) {
                int delimiter = originalAddress.indexOf(",");
                return delimiter > 0 ? originalAddress.substring(0, delimiter) : originalAddress;
            }
        }
        return remoteAddress;
    }

    public static String retrieveWebUrl(Config config) {
        if (config.hasKey(Keys.WEB_URL)) {
            return config.getString(Keys.WEB_URL).replaceAll("/$", "");
        } else {
            String address;
            try {
                address = config.getString(Keys.WEB_ADDRESS, InetAddress.getLocalHost().getHostAddress());
            } catch (UnknownHostException e) {
                address = "localhost";
            }
            int port = config.getInteger(Keys.WEB_PORT);
            return "http://" + address + (port > 0 ? ":" + port : "");
        }
    }

}
