/*
 * Copyright 2016 - 2022 Anton Tananaev (anton@traccar.org)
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
package org.traccar.geolocation;

import io.helidon.webclient.api.WebClient;
import org.traccar.helper.WebHelper;
import org.traccar.model.Network;

import jakarta.json.JsonObject;

public class UniversalGeolocationProvider implements GeolocationProvider {

    private final WebClient client;
    private final String url;

    public UniversalGeolocationProvider(WebClient client, String url, String key) {
        this.client = client;
        this.url = url + "?key=" + key;
    }

    @Override
    public void getLocation(Network network, final LocationProviderCallback callback) {
        WebHelper.requestAsync(
                () -> client.post(url).submit(network, JsonObject.class).entity(),
                json -> {
                    if (json.containsKey("error")) {
                        callback.onFailure(
                                new GeolocationException(json.getJsonObject("error").getString("message")));
                    } else {
                        JsonObject location = json.getJsonObject("location");
                        callback.onSuccess(
                                location.getJsonNumber("lat").doubleValue(),
                                location.getJsonNumber("lng").doubleValue(),
                                json.getJsonNumber("accuracy").doubleValue());
                    }
                },
                callback::onFailure);
    }

}
