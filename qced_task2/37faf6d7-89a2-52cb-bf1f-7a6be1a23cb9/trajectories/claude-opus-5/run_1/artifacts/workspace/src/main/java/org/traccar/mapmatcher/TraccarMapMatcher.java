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
package org.traccar.mapmatcher;

import io.helidon.webclient.api.WebClient;
import org.traccar.helper.WebHelper;

import jakarta.json.JsonObject;

public class TraccarMapMatcher implements MapMatcher {

    private final WebClient client;
    private final String url;
    private final String key;

    public TraccarMapMatcher(WebClient client, String url, String key) {
        this.client = client;
        this.url = url != null ? url : "https://geocoder.traccar.org/snap";
        this.key = key;
    }

    @Override
    public void getPoint(
            double latitude, double longitude, MapMatcherCallback callback) {

        WebHelper.requestAsync(
                () -> client.get(url)
                        .queryParam("lat", String.valueOf(latitude))
                        .queryParam("lon", String.valueOf(longitude))
                        .queryParam("key", key)
                        .requestEntity(JsonObject.class),
                json -> {
                    if (json.containsKey("lat") && json.containsKey("lon")) {
                        callback.onSuccess(
                                json.getJsonNumber("lat").doubleValue(),
                                json.getJsonNumber("lon").doubleValue());
                    } else {
                        callback.onFailure(new IllegalStateException("Empty map matcher response"));
                    }
                },
                callback::onFailure);
    }

}
