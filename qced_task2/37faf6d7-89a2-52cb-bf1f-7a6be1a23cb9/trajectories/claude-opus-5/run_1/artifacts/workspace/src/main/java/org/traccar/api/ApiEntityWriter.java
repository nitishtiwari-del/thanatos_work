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
package org.traccar.api;

import com.fasterxml.jackson.databind.ObjectMapper;

import jakarta.inject.Inject;
import jakarta.inject.Singleton;
import java.io.IOException;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.stream.Stream;

/**
 * Writes the entity of an answer. Text is written as is, a stream as a JSON array and anything else as JSON.
 */
@Singleton
public class ApiEntityWriter {

    private final ObjectMapper objectMapper;

    @Inject
    public ApiEntityWriter(ObjectMapper objectMapper) {
        this.objectMapper = objectMapper;
    }

    public void write(OutputStream output, Object entity) throws IOException {
        if (entity == null) {
            return;
        }
        if (entity instanceof String text) {
            output.write(text.getBytes(StandardCharsets.UTF_8));
        } else if (entity instanceof byte[] bytes) {
            output.write(bytes);
        } else if (entity instanceof ApiStreamingOutput streaming) {
            streaming.write(output);
        } else if (entity instanceof Stream<?> stream) {
            try (stream; var generator = objectMapper.createGenerator(output)) {
                generator.writeStartArray();
                for (var iterator = stream.iterator(); iterator.hasNext();) {
                    objectMapper.writeValue(generator, iterator.next());
                }
                generator.writeEndArray();
            }
        } else {
            objectMapper.writeValue(output, entity);
        }
    }

}
