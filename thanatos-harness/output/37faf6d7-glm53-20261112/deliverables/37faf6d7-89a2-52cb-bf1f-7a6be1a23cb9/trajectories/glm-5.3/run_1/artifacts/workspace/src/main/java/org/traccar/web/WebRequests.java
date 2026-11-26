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

import io.helidon.common.context.Context;
import io.helidon.http.HeaderNames;
import io.helidon.webserver.http.ServerRequest;
import io.helidon.webserver.http.ServerResponse;

/**
 * Request information shared by the handlers of the web layer.
 */
public final class WebRequests {

    private WebRequests() {
    }

    /**
     * Method of the request.
     */
    public static String method(ServerRequest request) {
        return request.prologue().method().name();
    }

    /**
     * Media types the client accepts, or null when the request does not say.
     */
    public static String accept(ServerRequest request) {
        return request.headers().first(HeaderNames.ACCEPT).orElse(null);
    }

    /**
     * Address of the request as the original server reported it back to the client.
     */
    public static String requestUrl(ServerRequest request) {
        String authority = request.headers().first(HeaderNames.HOST).orElse("localhost");
        return "http://" + authority + request.path().rawPath();
    }

    /**
     * Counts the entity bytes a handler wrote for the request, which the request log
     * reports. Responses the server wrote on its own, without a handler, carry no count.
     */
    public static void countBytes(ServerRequest request, long count) {
        Context context = request.context();
        Counter counter = context.get(Counter.class).orElse(null);
        if (counter == null) {
            counter = new Counter();
            context.register(counter);
        }
        counter.value += count;
    }

    /**
     * Entity bytes the handlers of the request wrote, or null when they wrote none.
     */
    public static Long bytesSent(ServerRequest request) {
        Counter counter = request.context().get(Counter.class).orElse(null);
        return counter == null ? null : counter.value;
    }

    /**
     * Writes the entity of the response and counts the bytes it takes.
     */
    public static void send(ServerRequest request, ServerResponse response, byte[] entity) {
        countBytes(request, entity.length);
        response.send(entity);
    }

    /**
     * Writes a response without an entity.
     */
    public static void send(ServerRequest request, ServerResponse response) {
        countBytes(request, 0);
        response.send();
    }

    private static final class Counter {
        private long value;
    }

}
