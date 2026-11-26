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
import java.util.UUID;
import java.util.zip.CRC32;
import java.util.zip.ZipEntry;
import java.util.zip.ZipException;
import java.util.zip.ZipOutputStream;

import org.apache.commons.compress.archivers.zip.ZipArchiveEntry;
import org.apache.commons.compress.archivers.zip.ZipArchiveOutputStream;

import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;

/**
 * Writes the files that a document holds as a zip archive: one entry per
 * file, named as the file is and carrying its content stored as it is. A
 * file whose name is taken already is named again with a prefix.
 */
public class ZipWriter implements TikaServerWriter<Map<String, byte[]>> {

    private static final String ZIP = "application/zip";

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return Map.class.isAssignableFrom(type) && HttpMediaTypes.intersectAny(HttpMediaTypes.parse(ZIP), mediaType);
    }

    @Override
    public void writeTo(Map<String, byte[]> parts, HttpMediaType mediaType, OutputStream entityStream)
            throws IOException {
        ZipArchiveOutputStream zip = new ZipArchiveOutputStream(entityStream);
        zip.setMethod(ZipArchiveOutputStream.STORED);
        for (Map.Entry<String, byte[]> entry : parts.entrySet()) {
            store(zip, entry.getKey(), entry.getValue());
        }
        zip.close();
    }

    private static void store(ZipArchiveOutputStream zip, String name, byte[] content) throws IOException {
        ZipEntry entry = new ZipEntry(name != null ? name : UUID.randomUUID().toString());
        entry.setMethod(ZipOutputStream.STORED);
        entry.setSize(content.length);
        CRC32 checksum = new CRC32();
        checksum.update(content);
        entry.setCrc(checksum.getValue());
        try {
            zip.putArchiveEntry(new ZipArchiveEntry(entry));
        } catch (ZipException ex) {
            if (name != null) {
                store(zip, "x-" + name, content);
                return;
            }
        }
        zip.write(content);
        zip.closeArchiveEntry();
    }
}
