/*
 * Copyright 2022 Anton Tananaev (anton@traccar.org)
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
package org.traccar.forward;

import com.fasterxml.jackson.databind.ObjectMapper;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.HttpClient;

import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.CompletableFuture;

public class EventForwarderJson implements EventForwarder {

    private final String url;
    private final String header;

    private final HttpClient client;
    private final ObjectMapper objectMapper = new ObjectMapper();

    public EventForwarderJson(Config config, HttpClient client) {
        this.client = client;
        url = config.getString(Keys.EVENT_FORWARD_URL);
        header = config.getString(Keys.EVENT_FORWARD_HEADERS);
    }

    @Override
    public CompletableFuture<Void> forward(EventData eventData) {
        Map<String, String> headers = new HashMap<>();

        if (header != null && !header.isEmpty()) {
            for (String line: header.split("\\r?\\n")) {
                String[] values = line.split(":", 2);
                headers.put(values[0].trim(), values[1].trim());
            }
        }

        var future = new CompletableFuture<Void>();
        try {
            client.post(url, HttpClient.Entity.json(objectMapper.writeValueAsString(eventData)), headers)
                    .whenComplete((response, throwable) -> {
                        if (throwable != null) {
                            future.completeExceptionally(throwable);
                        } else if (response.isSuccessful()) {
                            future.complete(null);
                        } else {
                            future.completeExceptionally(new RuntimeException("HTTP code " + response.status()));
                        }
                    });
        } catch (Exception e) {
            future.completeExceptionally(e);
        }
        return future;
    }

}
