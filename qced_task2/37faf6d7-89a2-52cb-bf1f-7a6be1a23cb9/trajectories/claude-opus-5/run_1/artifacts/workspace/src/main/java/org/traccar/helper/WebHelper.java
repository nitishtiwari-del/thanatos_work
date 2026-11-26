/*
 * Copyright 2022 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.http.Status;
import io.helidon.webclient.api.HttpClientRequest;
import io.helidon.webclient.api.HttpClientResponse;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.web.WebRequest;

import java.net.InetAddress;
import java.net.UnknownHostException;
import java.util.List;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.Executor;
import java.util.function.Consumer;
import java.util.function.Supplier;

public final class WebHelper {

    private static final List<String> PROXY_HEADERS = List.of("CF-Connecting-IP", "X-Real-IP", "X-Forwarded-For");

    private WebHelper() {}

    public static String retrieveRemoteAddress(WebRequest request) {
        if (request != null) {
            for (String proxyHeader : PROXY_HEADERS) {
                String originalAddress = request.getHeader(proxyHeader);
                if (originalAddress != null && !originalAddress.isEmpty()) {
                    int delimiter = originalAddress.indexOf(",");
                    return delimiter > 0 ? originalAddress.substring(0, delimiter) : originalAddress;
                }
            }
            return request.getRemoteAddress();
        } else {
            return null;
        }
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
            return port == 80 ? "http://" + address : "http://" + address + ":" + port;
        }
    }

    /**
     * The web client is blocking, so requests that must not block the caller run on a virtual thread.
     */
    private static final Executor EXECUTOR = Thread::startVirtualThread;

    public static CompletableFuture<Void> post(
            HttpClientRequest request, Object entity, Consumer<HttpClientResponse> handler) {
        return CompletableFuture.runAsync(() -> {
            try (HttpClientResponse response = request.submit(entity)) {
                handler.accept(response);
            }
        }, EXECUTOR);
    }

    public static CompletableFuture<Void> get(HttpClientRequest request, Consumer<HttpClientResponse> handler) {
        return CompletableFuture.runAsync(() -> {
            try (HttpClientResponse response = request.request()) {
                handler.accept(response);
            }
        }, EXECUTOR);
    }

    /**
     * Fails unless the answer has a successful status, mirroring the checks of the forwarders.
     */
    public static void checkSuccess(HttpClientResponse response) {
        if (response.status().family() != Status.Family.SUCCESSFUL) {
            throw new RuntimeException("HTTP code " + response.status().code());
        }
    }

    public static <T> void requestAsync(Supplier<T> request, Consumer<T> handler, Consumer<Throwable> failure) {
        EXECUTOR.execute(() -> {
            try {
                handler.accept(request.get());
            } catch (RuntimeException e) {
                failure.accept(e);
            }
        });
    }

}
