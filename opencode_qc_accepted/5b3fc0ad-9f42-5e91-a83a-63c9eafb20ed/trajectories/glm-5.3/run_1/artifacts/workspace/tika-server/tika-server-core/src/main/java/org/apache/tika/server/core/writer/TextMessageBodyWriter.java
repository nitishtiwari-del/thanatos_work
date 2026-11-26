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

import org.apache.tika.metadata.Metadata;
import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;
import org.apache.tika.server.core.web.TikaWebException;

/**
 * Returns simple text string for a particular metadata value.
 * This assumes that the metadata object only has one key;
 * if there is more than one key or no keys, this will throw a webapp exception.
 * <p/>
 * This will choose the first value returned for the one key.
 */
public class TextMessageBodyWriter implements TikaServerWriter<Metadata> {

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return HttpMediaType.parse("text/plain").equals(mediaType) && Metadata.class.isAssignableFrom(type);
    }

    @Override
    public void writeTo(Metadata metadata, HttpMediaType mediaType, OutputStream entityStream) throws IOException {
        if (metadata.names().length != 1) {
            throw new TikaWebException("Metadata object must only have one entry!", 500);
        }
        Writer writer = new OutputStreamWriter(entityStream, UTF_8);
        for (String name : metadata.names()) {
            writer.write(metadata.get(name));
        }
        writer.flush();
    }
}
