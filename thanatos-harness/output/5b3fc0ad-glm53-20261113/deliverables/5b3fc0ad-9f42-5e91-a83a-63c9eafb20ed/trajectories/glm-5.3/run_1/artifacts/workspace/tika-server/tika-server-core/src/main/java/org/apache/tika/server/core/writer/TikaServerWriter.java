/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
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

import java.io.IOException;
import java.io.OutputStream;

import org.apache.tika.server.core.web.HttpMediaType;

/**
 * Writes one kind of response entity. Implementations are loaded from the
 * {@code TikaServerWriter} service loader files so that server modules can
 * offer writers of their own.
 *
 * @param <T> the type of the entity that this writer writes
 */
public interface TikaServerWriter<T> {

    /**
     * Checks whether this writer can write an entity of the given type with
     * the given media type.
     *
     * @param type the type of the entity
     * @param mediaType the media type of the response
     * @return {@code true} if this writer can write the entity
     */
    boolean isWriteable(Class<?> type, HttpMediaType mediaType);

    /**
     * Writes an entity to the body of the response.
     *
     * @param object the entity to write
     * @param mediaType the media type of the response
     * @param entityStream the stream to write the entity to
     * @throws IOException if the entity cannot be written
     */
    void writeTo(T object, HttpMediaType mediaType, OutputStream entityStream) throws IOException;
}
