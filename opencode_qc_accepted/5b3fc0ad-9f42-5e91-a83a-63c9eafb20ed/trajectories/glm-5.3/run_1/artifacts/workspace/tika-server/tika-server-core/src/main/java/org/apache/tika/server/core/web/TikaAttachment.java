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

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.SequenceInputStream;
import java.nio.charset.StandardCharsets;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import org.springframework.http.HttpHeaders;

/**
 * A part of the body of a request: its content and the headers that the part
 * carries with it. The resources that read a form read the first part of the
 * body: its content is the document and its headers tell the server what to do
 * with it, on top of the headers of the request.
 */
public final class TikaAttachment {

    /**
     * Reads the first part of a multipart body: the bytes that the boundary
     * delimits and the headers that the part carries before them. The
     * boundary comes from the content type of the request, or, if the request
     * does not name one, from the line that the body starts with. The part
     * names the encoding that its content is written in and the server reads
     * the content with it.
     *
     * @param stream the body of the request, from its first byte on
     * @param contentType the media type of the body, with its boundary
     * @return the first part of the body, never {@code null}
     * @throws IOException if the body does not name a boundary that it follows
     */
    public static TikaAttachment firstPart(InputStream stream, String contentType) throws IOException {
        TikaMultipart multipart = new TikaMultipart(stream);
        String boundary = multipart.boundary(contentType);
        return multipart.firstPart(boundary);
    }

    private final InputStream content;

    private final HttpHeaders headers;

    TikaAttachment(InputStream content, HttpHeaders headers) {
        this.content = content;
        this.headers = headers;
    }

    /**
     * The content of the part.
     *
     * @return the content of the part, never {@code null}
     */
    public InputStream getContent() {
        return content;
    }

    /**
     * The headers that the part carries, looked up whatever their case is.
     *
     * @return the headers of the part, never {@code null}
     */
    public HttpHeaders getHeaders() {
        return headers;
    }

    private static final class TikaMultipart {

        private static final Pattern BOUNDARY_PATTERN = Pattern.compile("boundary\\s*=\\s*(\")?([^\";\\s]+)\\1?");

        private static final Pattern STREAM_BOUNDARY_PATTERN =
                Pattern.compile("--([^\\r\\n\\s]+)[\\r\\n]");

        private static final int LOOKAHEAD = 2048;

        private InputStream stream;

        TikaMultipart(InputStream stream) {
            this.stream = stream;
        }

        /**
         * The boundary that the body of the request follows: the one that its
         * content type names, or, if it names none, the one that the first
         * line of the body starts with.
         *
         * @param contentType the media type of the body
         * @return the boundary, {@code null} if the body names none
         * @throws IOException if the body cannot be read
         */
        String boundary(String contentType) throws IOException {
            if (contentType != null) {
                Matcher matcher = BOUNDARY_PATTERN.matcher(contentType);
                if (matcher.find()) {
                    return matcher.group(2);
                }
            }
            byte[] head = new byte[LOOKAHEAD];
            int length = 0;
            while (length < head.length) {
                int read = stream.read(head, length, head.length - length);
                if (read < 0) {
                    break;
                }
                length += read;
            }
            if (length > 0) {
                Matcher matcher = STREAM_BOUNDARY_PATTERN.matcher(new String(head, 0, length, StandardCharsets.UTF_8));
                if (matcher.find()) {
                    stream = new SequenceInputStream(new java.io.ByteArrayInputStream(head, 0, length), stream);
                    return matcher.group(1);
                }
                stream = new SequenceInputStream(new java.io.ByteArrayInputStream(head, 0, length), stream);
            }
            return null;
        }

        /**
         * The first part of the body: the headers that the part carries after
         * the first boundary line and the bytes that follow them, up to the
         * next boundary line.
         *
         * @param boundary the boundary that the body follows
         * @return the first part of the body, never {@code null}
         * @throws IOException if the body does not start with the boundary
         */
        TikaAttachment firstPart(String boundary) throws IOException {
            if (boundary == null) {
                throw new IOException("Couldn't determine the boundary from the message!");
            }
            String delimiter = "--" + boundary;
            String line = line();
            while (line != null && !line.startsWith(delimiter)) {
                line = line();
            }
            if (line == null) {
                throw new IOException("Couldn't determine the boundary from the message!");
            }
            HttpHeaders partHeaders = new HttpHeaders();
            String encoding = null;
            line = line();
            while (line != null && !line.isEmpty()) {
                int colon = line.indexOf(':');
                if (colon > 0) {
                    String name = line.substring(0, colon).trim();
                    String value = line.substring(colon + 1).trim();
                    partHeaders.add(name, value);
                    if ("Content-Transfer-Encoding".equalsIgnoreCase(name)) {
                        encoding = value;
                    }
                }
                line = line();
            }
            if (line == null) {
                return new TikaAttachment(new java.io.ByteArrayInputStream(new byte[0]), partHeaders);
            }
            return new TikaAttachment(transferEncoding(new PartStream(stream, boundary), encoding), partHeaders);
        }

        /**
         * The header lines of a part read into lines, without the line ends
         * that the body separates them with. A line that continues the one
         * before it, because it starts with a space or a tab, joins it.
         *
         * @return the next line of the body, {@code null} at its end
         * @throws IOException if the body cannot be read
         */
        private String line() throws IOException {
            ByteArrayOutputStream bytes = new ByteArrayOutputStream();
            int read = stream.read();
            while (read >= 0 && read != '\n') {
                if (read != '\r') {
                    bytes.write(read);
                }
                read = stream.read();
            }
            if (read < 0 && bytes.size() == 0) {
                return null;
            }
            return bytes.toString(StandardCharsets.UTF_8);
        }

        /**
         * The content of a part, read with the encoding that the part names.
         * The parts of a form write their content base64 encoded, printed
         * with byte escapes, or as it is.
         *
         * @param content  the content of the part as the body carries it
         * @param encoding the encoding that the part names
         * @return the content as the part means it, never {@code null}
         */
        private static InputStream transferEncoding(InputStream content, String encoding) {
            if ("base64".equalsIgnoreCase(encoding)) {
                return java.util.Base64.getMimeDecoder().wrap(content);
            }
            if ("quoted-printable".equalsIgnoreCase(encoding)) {
                return new QuotedPrintableStream(content);
            }
            return content;
        }
    }
}

