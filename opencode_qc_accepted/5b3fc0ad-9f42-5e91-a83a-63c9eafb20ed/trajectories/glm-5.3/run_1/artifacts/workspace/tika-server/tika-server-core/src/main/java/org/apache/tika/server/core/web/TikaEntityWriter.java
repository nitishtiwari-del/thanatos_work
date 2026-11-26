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
package org.apache.tika.server.core.web;

import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.Reader;
import java.io.UnsupportedEncodingException;
import java.nio.charset.StandardCharsets;
import java.util.List;

import org.apache.tika.server.core.writer.TikaServerWriter;

/**
 * Writes the entity of a response to the body of the answer. The writers that
 * the server modules registered answer first, in the order in which they were
 * registered; an entity that none of them writes is written by the server's
 * own: a string as its characters and everything that streams as its bytes.
 * <p>
 * A string is written with the character set that the content type of the
 * response names if the platform knows it, otherwise with UTF-8, and the
 * answer then names the character set that it used instead.
 */
public final class TikaEntityWriter {

    private static final int WRITE_CHUNK = 4096;

    private static final String UTF_8 = StandardCharsets.UTF_8.name();

    private final List<Object> writers;

    /**
     * The writers that the server answers entities with.
     *
     * @param writers the registered writers, in the order in which they were registered
     */
    public TikaEntityWriter(List<Object> writers) {
        this.writers = writers;
    }

    /**
     * Whether one of the writers writes an entity of the given type with the
     * given media type.
     *
     * @param type      the type of the entity
     * @param mediaType the content type of the response
     * @return {@code true} if the entity can be written
     */
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        if (streams(type)) {
            return true;
        }
        for (Object writer : writers) {
            if (writer instanceof TikaServerWriter && ((TikaServerWriter<?>) writer).isWriteable(type, mediaType)) {
                return true;
            }
        }
        return type == String.class;
    }

    /**
     * Writes an entity to the body of the response.
     *
     * @param entity       the entity to write, never {@code null}
     * @param type         the type of the entity
     * @param mediaType    the content type of the response
     * @param headers      the headers of the response
     * @param entityStream the stream that the body is written to
     * @throws IOException if the entity cannot be written
     */
    public void writeTo(Object entity, Class<?> type, HttpMediaType mediaType, TikaResponseHeaders headers,
            OutputStream entityStream) throws IOException {
        if (entity instanceof TikaStreamingOutput) {
            ((TikaStreamingOutput) entity).write(entityStream);
        } else if (entity instanceof InputStream) {
            copy((InputStream) entity, entityStream);
        } else if (entity instanceof byte[]) {
            entityStream.write((byte[]) entity);
        } else if (entity instanceof Reader) {
            copy((Reader) entity, entityStream);
        } else if (entity instanceof File) {
            copy(new FileInputStream((File) entity), entityStream);
        } else if (entity instanceof String) {
            writeString((String) entity, mediaType, headers, entityStream);
        } else {
            for (Object writer : writers) {
                if (writer instanceof TikaServerWriter
                        && ((TikaServerWriter<?>) writer).isWriteable(type, mediaType)) {
                    writeWith((TikaServerWriter<Object>) writer, entity, mediaType, entityStream);
                    return;
                }
            }
            throw new IOException("No message body writer has been found for class " + type.getName()
                    + ", ContentType: " + mediaType);
        }
    }

    @SuppressWarnings("unchecked")
    private void writeWith(TikaServerWriter<Object> writer, Object entity, HttpMediaType mediaType,
            OutputStream entityStream) throws IOException {
        writer.writeTo(entity, mediaType, entityStream);
    }

    private boolean streams(Class<?> type) {
        return TikaStreamingOutput.class.isAssignableFrom(type) || InputStream.class.isAssignableFrom(type)
                || type == byte[].class || Reader.class.isAssignableFrom(type) || File.class.isAssignableFrom(type);
    }

    private void writeString(String entity, HttpMediaType mediaType, TikaResponseHeaders headers,
            OutputStream entityStream) throws IOException {
        byte[] bytes = entity.getBytes(encoding(mediaType, headers));
        int offset = 0;
        do {
            int chunk = Math.min(WRITE_CHUNK, bytes.length - offset);
            entityStream.write(bytes, offset, chunk);
            offset += chunk;
        } while (offset < bytes.length);
    }

    private void copy(InputStream stream, OutputStream entityStream) throws IOException {
        byte[] buffer = new byte[WRITE_CHUNK];
        int read;
        try {
            while ((read = stream.read(buffer)) >= 0) {
                entityStream.write(buffer, 0, read);
            }
        } finally {
            stream.close();
        }
    }

    private void copy(Reader reader, OutputStream entityStream) throws IOException {
        char[] buffer = new char[WRITE_CHUNK];
        int read;
        while ((read = reader.read(buffer)) >= 0) {
            entityStream.write(new String(buffer, 0, read).getBytes(UTF_8));
        }
        reader.close();
    }

    /**
     * The character set that the body of the response is written with: the one
     * that its content type names, if the platform knows it, otherwise the one
     * that the writer falls back to. The answer names the character set it
     * used when it could not use the one that the content type asked for.
     *
     * @param mediaType the content type of the response, {@code null} for none
     * @param headers   the headers of the response, {@code null} for none
     * @return the name of the character set, never {@code null}
     */
    static String encoding(HttpMediaType mediaType, TikaResponseHeaders headers) {
        String charset = mediaType == null ? null : mediaType.getParameter("charset");
        if (charset == null) {
            return UTF_8;
        }
        if (charset.length() > 1 && charset.startsWith("\"") && charset.endsWith("\"")) {
            charset = charset.substring(1, charset.length() - 1);
        }
        try {
            "0".getBytes(charset);
            return charset;
        } catch (UnsupportedEncodingException e) {
            if (headers != null) {
                headers.putSingle("Content-Type", mediaType.toString("charset") + ";charset=" + UTF_8);
            }
            return UTF_8;
        }
    }
}
