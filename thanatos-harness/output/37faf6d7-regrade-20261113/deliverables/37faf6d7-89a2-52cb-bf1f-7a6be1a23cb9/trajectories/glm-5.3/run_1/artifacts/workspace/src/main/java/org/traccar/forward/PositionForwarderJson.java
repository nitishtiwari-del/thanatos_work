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
package org.traccar.forward;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.HttpClient;
import org.traccar.helper.model.AttributeUtil;
import org.traccar.session.cache.CacheManager;

import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.CompletableFuture;

public class PositionForwarderJson implements PositionForwarder {

    private final String url;
    private final String header;

    private final HttpClient client;
    private final ObjectMapper objectMapper;
    private final CacheManager cacheManager;

    public PositionForwarderJson(
            Config config, HttpClient client, ObjectMapper objectMapper, CacheManager cacheManager) {
        this.client = client;
        this.objectMapper = objectMapper;
        this.cacheManager = cacheManager;
        this.url = config.getString(Keys.FORWARD_URL);
        this.header = config.getString(Keys.FORWARD_HEADER);
    }

    @Override
    public CompletableFuture<Void> forward(PositionData positionData) {
        String url = AttributeUtil.lookup(cacheManager, Keys.FORWARD_URL, positionData.getDevice().getId());
        if (url.isBlank()) {
            return CompletableFuture.completedFuture(null);
        }

        Map<String, String> headers = new HashMap<>();
        String mediaType = "application/json";
        if (url.equals(this.url) && header != null && !header.isEmpty()) {
            for (String line: header.split("\\r?\\n")) {
                String[] values = line.split(":", 2);
                String headerName = values[0].trim();
                String headerValue = values[1].trim();
                if (headerName.equals("Content-Type")) {
                    mediaType = headerValue;
                } else {
                    headers.put(headerName, headerValue);
                }
            }
        }

        try {
            var entity = new HttpClient.Entity(mediaType, objectMapper.writeValueAsString(positionData).getBytes(
                    java.nio.charset.StandardCharsets.UTF_8));
            var future = new CompletableFuture<Void>();
            client.post(url, entity, headers).whenComplete((response, throwable) -> {
                if (throwable != null) {
                    future.completeExceptionally(throwable);
                } else if (response.isSuccessful()) {
                    future.complete(null);
                } else {
                    future.completeExceptionally(new RuntimeException("HTTP code " + response.status()));
                }
            });
            return future;
        } catch (JsonProcessingException e) {
            return CompletableFuture.failedFuture(e);
        }
    }

}
