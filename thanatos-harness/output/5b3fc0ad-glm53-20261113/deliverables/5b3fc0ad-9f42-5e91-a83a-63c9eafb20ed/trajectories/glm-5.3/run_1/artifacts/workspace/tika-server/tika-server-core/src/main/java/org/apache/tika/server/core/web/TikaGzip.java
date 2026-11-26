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
import java.io.OutputStream;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;
import java.util.function.Consumer;
import java.util.zip.GZIPInputStream;
import java.util.zip.GZIPOutputStream;

import org.springframework.http.HttpHeaders;

/**
 * The gzip encoding of the bodies that the server sends and receives. A
 * request that names {@code gzip} or {@code x-gzip} in its {@code Content-Encoding}
 * carries its body compressed and the server reads it decompressed. A request
 * that names {@code gzip} in its {@code Accept-Encoding} accepts a compressed
 * answer, and the server compresses an answer that reaches a thousand bytes,
 * saying so in its {@code Content-Encoding} and noting in {@code Vary} that
 * the encoding of the answer depends on what the request accepts.
 */
public final class TikaGzip {

    /**
     * The number of bytes of a body that the server compresses from on.
     */
    public static final int THRESHOLD = 1024;

    private static final String GZIP = "gzip";

    private static final String X_GZIP = "x-gzip";

    private static final String IDENTITY = "identity";

    private static final String WILDCARD = "*";

    /**
     * The entries of an {@code Accept-Encoding} header that refuse an encoding:
     * the quality of the entry is zero.
     */
    private static final Pattern ZERO_QUALITY = Pattern.compile(";\\s*q=0(?:\\.0+)?$");

    /**
     * The separators of the entries of an {@code Accept-Encoding} header.
     */
    private static final Pattern SEPARATORS = Pattern.compile("[,\\s]*,\\s*");

    private TikaGzip() {
    }

    /**
     * Whether the body of a request is compressed: the request names
     * {@code gzip} or {@code x-gzip} in its {@code Content-Encoding}.
     *
     * @param headers the headers of the request
     * @return {@code true} if the body is compressed
     */
    public static boolean compressedBody(HttpHeaders headers) {
        List<String> encoding = headers.get(HttpHeaders.CONTENT_ENCODING);
        return encoding != null && (encoding.contains(GZIP) || encoding.contains(X_GZIP));
    }

    /**
     * The stream that a request reads its body from, decompressed when the
     * request names a compression that the server reads.
     *
     * @param stream  the body of the request as the request sent it
     * @param headers the headers of the request
     * @return the body of the request, decompressed when it is compressed
     * @throws IOException if the compressed body cannot be read
     */
    public static InputStream body(InputStream stream, HttpHeaders headers) throws IOException {
        return compressedBody(headers) ? new GZIPInputStream(stream) : stream;
    }

    /**
     * The stream that a request reads its compressed body from.
     *
     * @param stream the body of the request as the request sent it
     * @return the body of the request decompressed
     * @throws IOException if the body cannot be read decompressed
     */
    public static OutputStream compressing(OutputStream stream, TikaResponseHeaders headers,
            AnswerCompression compression, Consumer<TikaResponseHeaders> onCompression) {
        return compression == null ? stream : new CompressingStream(stream, headers, compression, onCompression);
    }

    /**
     * The compression that the server answers a request with, as the entries
     * of its {@code Accept-Encoding} header select it: the encoding that the
     * answer is compressed with, and whether the answer is compressed
     * however short it is. The compression of a request that refuses the
     * identity encoding is forced, for the server may not answer such a
     * request without compressing.
     */
    public static final class AnswerCompression {

        private final String encoding;

        private final boolean forced;

        private AnswerCompression(String encoding, boolean forced) {
            this.encoding = encoding;
            this.forced = forced;
        }

        /**
         * The encoding that the answer is compressed with.
         *
         * @return {@code gzip} or {@code x-gzip}
         */
        public String getEncoding() {
            return encoding;
        }

        /**
         * Whether the answer is compressed however short it is.
         *
         * @return {@code true} when the compression does not wait for the
         *         answer to reach the threshold
         */
        public boolean isForced() {
            return forced;
        }
    }

    /**
     * The compression that the server answers a request with, as the entries
     * of its {@code Accept-Encoding} header select them: {@code gzip} or
     * {@code x-gzip} when the request accepts one, none when it accepts the
     * identity encoding alone, an error when it accepts none at all.
     *
     * @param headers the headers of the request
     * @return the compression of the answer, may be {@code null}
     * @throws IllegalStateException if the request accepts no encoding that
     *                               the server can answer it with
     */
    public static AnswerCompression answerCompression(HttpHeaders headers) {
        List<String> acceptEncoding = headers.get(HttpHeaders.ACCEPT_ENCODING);
        if (acceptEncoding == null) {
            return null;
        }
        List<String> refused = new ArrayList<>();
        List<String> accepted = new ArrayList<>();
        for (String value : acceptEncoding) {
            for (String entry : SEPARATORS.split(value.trim())) {
                Matcher zeroQuality = ZERO_QUALITY.matcher(entry);
                if (zeroQuality.find()) {
                    refused.add(entry.substring(0, zeroQuality.start()));
                } else {
                    int parameters = entry.indexOf(';');
                    accepted.add(parameters >= 0 ? entry.substring(0, parameters) : entry);
                }
            }
        }
        boolean identityAccepted =
                !refused.contains(IDENTITY) && (!refused.contains(WILDCARD) || accepted.contains(IDENTITY));
        boolean gzipAccepted = accepted.contains(GZIP) || (accepted.contains(WILDCARD) && !refused.contains(GZIP));
        boolean xGzipAccepted =
                accepted.contains(X_GZIP) || (accepted.contains(WILDCARD) && !refused.contains(X_GZIP));
        if (identityAccepted && !gzipAccepted && !xGzipAccepted) {
            return null;
        }
        if (gzipAccepted) {
            return new AnswerCompression(GZIP, !identityAccepted);
        }
        if (xGzipAccepted) {
            return new AnswerCompression(X_GZIP, !identityAccepted);
        }
        throw new IllegalStateException("No supported encoding was selected for compression");
    }

    /**
     * The stream that the server writes the body of its answer to, compressed
     * when the body reaches the threshold that the compression starts from.
     * The answer says what it is compressed with and that the compression
     * depends on what the request accepts only if it compresses.
     */
    private static final class CompressingStream extends OutputStream {

        private final TikaResponseHeaders headers;

        private final AnswerCompression compression;

        private final Consumer<TikaResponseHeaders> onCompression;

        private OutputStream stream;

        private ByteArrayOutputStream buffer;

        private CompressingStream(OutputStream stream, TikaResponseHeaders headers, AnswerCompression compression,
                Consumer<TikaResponseHeaders> onCompression) {
            this.stream = stream;
            this.headers = headers;
            this.compression = compression;
            this.onCompression = onCompression;
            this.buffer = new ByteArrayOutputStream(THRESHOLD + 1);
        }

        @Override
        public void write(int value) throws IOException {
            if (buffer != null && compression.isForced()) {
                compress();
            } else if (buffer != null) {
                buffer.write(value);
                if (buffer.size() >= THRESHOLD) {
                    compress();
                }
                return;
            }
            stream.write(value);
        }

        @Override
        public void write(byte[] bytes, int offset, int length) throws IOException {
            if (buffer != null && compression.isForced()) {
                compress();
            }
            while (buffer != null && length > 0) {
                int room = THRESHOLD - buffer.size();
                int chunk = Math.min(room, length);
                buffer.write(bytes, offset, chunk);
                offset += chunk;
                length -= chunk;
                if (buffer.size() >= THRESHOLD) {
                    compress();
                }
            }
            if (length > 0) {
                stream.write(bytes, offset, length);
            }
        }

        private void compress() throws IOException {
            headers.add(HttpHeaders.CONTENT_ENCODING, compression.getEncoding());
            headers.add(HttpHeaders.VARY, HttpHeaders.ACCEPT_ENCODING);
            onCompression.accept(headers);
            stream = new GZIPOutputStream(stream);
            if (buffer.size() > 0) {
                stream.write(buffer.toByteArray());
            }
            buffer = null;
        }

        @Override
        public void flush() throws IOException {
            stream.flush();
        }

        /**
         * Finishes the body: the bytes that did not reach the threshold are
         * written without compression, and the compression, when the body did
         * reach it, is finished.
         */
        @Override
        public void close() throws IOException {
            if (buffer != null) {
                stream.write(buffer.toByteArray());
                buffer = null;
            }
            stream.close();
        }
    }
}
