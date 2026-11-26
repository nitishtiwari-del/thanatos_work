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
import io.helidon.common.media.type.MediaType;
import io.helidon.common.media.type.MediaTypes;
import io.helidon.http.HeaderNames;
import io.helidon.webclient.api.HttpClientRequest;
import io.helidon.webclient.api.WebClient;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.WebHelper;
import org.traccar.helper.model.AttributeUtil;
import org.traccar.session.cache.CacheManager;

import java.util.concurrent.CompletableFuture;

public class PositionForwarderJson implements PositionForwarder {

    private final String url;
    private final String header;

    private final WebClient client;
    private final ObjectMapper objectMapper;
    private final CacheManager cacheManager;

    public PositionForwarderJson(
            Config config, WebClient client, ObjectMapper objectMapper, CacheManager cacheManager) {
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

        HttpClientRequest request = client.post(url);

        MediaType mediaType = MediaTypes.APPLICATION_JSON;
        if (url.equals(this.url) && header != null && !header.isEmpty()) {
            for (String line: header.split("\\r?\\n")) {
                String[] values = line.split(":", 2);
                String headerName = values[0].trim();
                String headerValue = values[1].trim();
                if (headerName.equalsIgnoreCase(HeaderNames.CONTENT_TYPE.defaultCase())) {
                    mediaType = MediaTypes.create(headerValue);
                } else {
                    request.header(HeaderNames.create(headerName), headerValue);
                }
            }
        }
        request.contentType(mediaType);

        try {
            return WebHelper.post(
                    request, objectMapper.writeValueAsString(positionData), WebHelper::checkSuccess);
        } catch (JsonProcessingException e) {
            return CompletableFuture.failedFuture(e);
        }
    }

}
