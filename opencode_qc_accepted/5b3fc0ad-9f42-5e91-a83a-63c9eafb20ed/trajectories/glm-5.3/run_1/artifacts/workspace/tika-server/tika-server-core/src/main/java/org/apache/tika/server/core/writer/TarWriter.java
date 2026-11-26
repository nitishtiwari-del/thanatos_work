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

import java.io.IOException;
import java.io.OutputStream;
import java.util.Map;

import org.apache.commons.compress.archivers.tar.TarArchiveEntry;
import org.apache.commons.compress.archivers.tar.TarArchiveOutputStream;

import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;

/**
 * Writes the files that a document holds as a tar archive: one entry per
 * file, named as the file is and carrying its content.
 */
public class TarWriter implements TikaServerWriter<Map<String, byte[]>> {

    private static final String TAR = "application/x-tar";

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return Map.class.isAssignableFrom(type) && HttpMediaTypes.intersectAny(HttpMediaTypes.parse(TAR), mediaType);
    }

    @Override
    public void writeTo(Map<String, byte[]> parts, HttpMediaType mediaType, OutputStream entityStream)
            throws IOException {
        TarArchiveOutputStream tar = new TarArchiveOutputStream(entityStream);
        for (Map.Entry<String, byte[]> entry : parts.entrySet()) {
            TarArchiveEntry tarEntry = new TarArchiveEntry(entry.getKey());
            tarEntry.setSize(entry.getValue().length);
            tar.putArchiveEntry(tarEntry);
            tar.write(entry.getValue());
            tar.closeArchiveEntry();
        }
        tar.close();
    }
}
