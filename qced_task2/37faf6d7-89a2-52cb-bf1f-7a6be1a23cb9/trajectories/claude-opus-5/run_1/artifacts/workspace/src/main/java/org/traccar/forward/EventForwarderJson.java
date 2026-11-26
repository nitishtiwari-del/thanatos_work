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
import io.helidon.common.media.type.MediaTypes;
import io.helidon.http.HeaderNames;
import io.helidon.webclient.api.HttpClientRequest;
import io.helidon.webclient.api.WebClient;
import org.traccar.config.Config;
import org.traccar.config.Keys;
import org.traccar.helper.WebHelper;

import java.util.concurrent.CompletableFuture;

public class EventForwarderJson implements EventForwarder {

    private final String url;
    private final String header;

    private final WebClient client;
    private final ObjectMapper objectMapper;

    public EventForwarderJson(Config config, WebClient client, ObjectMapper objectMapper) {
        this.client = client;
        this.objectMapper = objectMapper;
        url = config.getString(Keys.EVENT_FORWARD_URL);
        header = config.getString(Keys.EVENT_FORWARD_HEADERS);
    }

    @Override
    public CompletableFuture<Void> forward(EventData eventData) {
        HttpClientRequest request = client.post(url).contentType(MediaTypes.APPLICATION_JSON);

        if (header != null && !header.isEmpty()) {
            for (String line: header.split("\\r?\\n")) {
                String[] values = line.split(":", 2);
                request.header(HeaderNames.create(values[0].trim()), values[1].trim());
            }
        }

        try {
            return WebHelper.post(
                    request, objectMapper.writeValueAsString(eventData), WebHelper::checkSuccess);
        } catch (JsonProcessingException e) {
            return CompletableFuture.failedFuture(e);
        }
    }

}
