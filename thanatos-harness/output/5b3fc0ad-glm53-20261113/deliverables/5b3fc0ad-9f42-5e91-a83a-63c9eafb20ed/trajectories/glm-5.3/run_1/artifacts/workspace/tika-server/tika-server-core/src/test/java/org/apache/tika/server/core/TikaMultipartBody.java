/*
 * Licensed to the Apache Software Foundation (ASF) under one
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
package org.apache.tika.server.core;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

/**
 * The {@code multipart/form-data} body that the server tests send to the form
 * endpoints of the server: the parts that the body carries, each with the name
 * that it is known by, the type that it answers with and, when the test sends
 * a file, the file that it names in its content disposition.
 */
public class TikaMultipartBody {

    private static final String CRLF = "\r\n";

    private final List<Part> parts = new ArrayList<>();

    /**
     * A part of the body, named the way the endpoints of the server know it.
     *
     * @param name        the name that the part is known by
     * @param contentType the media type of the content of the part, may be {@code null}
     * @param content     the content of the part
     * @return the body with the part added
     */
    public TikaMultipartBody part(String name, String contentType, InputStream content) {
        return part(name, contentType, null, content);
    }

    /**
     * A part of the body, named the way the endpoints of the server know it
     * and, when the test sends a file, naming the file in its content
     * disposition.
     *
     * @param name        the name that the part is known by
     * @param contentType the media type of the content of the part, may be {@code null}
     * @param filename     the file that the part names, may be {@code null}
     * @param content     the content of the part
     * @return the body with the part added
     */
    public TikaMultipartBody part(String name, String contentType, String filename, InputStream content) {
        parts.add(new Part(name, contentType, filename, content));
        return this;
    }

    /**
     * The boundary that the parts of this body are separated by.
     *
     * @return the boundary of the body, never {@code null}
     */
    String boundary() {
        return "tika-multipart-boundary-" + UUID.randomUUID();
    }

    /**
     * The media type of the body, with the boundary that separates its parts.
     *
     * @param boundary the boundary that separates the parts
     * @return the media type of the body, never {@code null}
     */
    String contentType(String boundary) {
        return "multipart/form-data; boundary=" + boundary;
    }

    /**
     * The parts of the body as the request sends them.
     *
     * @param boundary the boundary that separates the parts
     * @return the bytes of the body
     * @throws IOException when the content of a part cannot be read
     */
    byte[] bytes(String boundary) throws IOException {
        ByteArrayOutputStream body = new ByteArrayOutputStream();
        for (Part part : parts) {
            body.write(("--" + boundary + CRLF).getBytes(StandardCharsets.UTF_8));
            body.write(("Content-Disposition: form-data; name=\"" + part.name + "\"" +
                    (part.filename == null ? "" : "; filename=\"" + part.filename + "\"") + CRLF)
                    .getBytes(StandardCharsets.UTF_8));
            if (part.contentType != null) {
                body.write(("Content-Type: " + part.contentType + CRLF).getBytes(StandardCharsets.UTF_8));
            }
            body.write(CRLF.getBytes(StandardCharsets.UTF_8));
            try (InputStream content = part.content) {
                byte[] buffer = new byte[8192];
                for (int read; (read = content.read(buffer)) >= 0; ) {
                    body.write(buffer, 0, read);
                }
            }
            body.write(CRLF.getBytes(StandardCharsets.UTF_8));
        }
        body.write(("--" + boundary + "--" + CRLF).getBytes(StandardCharsets.UTF_8));
        return body.toByteArray();
    }

    private static final class Part {

        private final String name;

        private final String contentType;

        private final String filename;

        private final InputStream content;

        private Part(String name, String contentType, String filename, InputStream content) {
            this.name = name;
            this.contentType = contentType;
            this.filename = filename;
            this.content = content;
        }
    }
}
