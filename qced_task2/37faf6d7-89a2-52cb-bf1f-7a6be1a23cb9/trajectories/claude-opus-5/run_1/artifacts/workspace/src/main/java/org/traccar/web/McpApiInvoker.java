/*
 * Copyright 2025 - 2026 Anton Tananaev (anton@traccar.org)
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

import io.helidon.common.uri.UriQuery;
import org.traccar.api.ApiDispatcher;
import org.traccar.api.ApiEntityWriter;
import org.traccar.api.ApiMediaTypes;
import org.traccar.api.ApiResult;
import org.traccar.api.ApiRoutes;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;
import java.util.StringJoiner;

/**
 * Invokes an API route in process, so that Model Context Protocol tools answer exactly like the API does.
 */
@Singleton
public class McpApiInvoker {

    private final ApiDispatcher dispatcher;
    private final ApiEntityWriter entityWriter;

    @Inject
    public McpApiInvoker(ApiDispatcher dispatcher, ApiEntityWriter entityWriter) {
        this.dispatcher = dispatcher;
        this.entityWriter = entityWriter;
    }

    public String get(String path, Map<String, Object> arguments, String authorization) {
        StringJoiner query = new StringJoiner("&");
        arguments.forEach((name, value) -> {
            List<?> values = value instanceof List<?> list ? list : List.of(value);
            values.forEach(item -> query.add(URLEncoder.encode(name, StandardCharsets.UTF_8)
                    + "=" + URLEncoder.encode(String.valueOf(item), StandardCharsets.UTF_8)));
        });

        WebRequest request = WebRequest.local(
                ApiRoutes.PREFIX + path, UriQuery.create(query.toString()),
                Map.of("Authorization", authorization, "Accept", ApiMediaTypes.JSON));

        ApiResult result = dispatcher.dispatch(request);
        ByteArrayOutputStream content = new ByteArrayOutputStream();
        try {
            entityWriter.write(content, result.response().getEntity());
        } catch (IOException e) {
            throw new UncheckedIOException(e);
        }
        String body = content.toString(StandardCharsets.UTF_8);
        int status = result.response().getStatus();
        if (status / 100 != 2) {
            throw new RuntimeException("Request failed with status " + status + ": " + body);
        }
        return body;
    }

}
