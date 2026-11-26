/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.apache.tika.server.core.writer;

import static java.nio.charset.StandardCharsets.UTF_8;

import java.io.IOException;
import java.io.OutputStream;
import java.io.OutputStreamWriter;
import java.io.Writer;
import java.util.Map;

import com.fasterxml.jackson.databind.ObjectMapper;

import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;

/**
 * Writes the json object that a resource built itself, pretty printed.
 */
public class JSONObjWriter implements TikaServerWriter<Map<String, Object>> {

    private static final String JSON = "application/json";

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return Map.class.isAssignableFrom(type)
                && HttpMediaTypes.intersectAny(HttpMediaTypes.parse(JSON), mediaType);
    }

    @Override
    public void writeTo(Map<String, Object> map, HttpMediaType mediaType, OutputStream entityStream)
            throws IOException {
        try (Writer writer = new OutputStreamWriter(entityStream, UTF_8)) {
            new ObjectMapper().writerWithDefaultPrettyPrinter().writeValue(writer, map);
        }
    }
}
