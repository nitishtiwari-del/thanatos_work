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

import java.io.IOException;
import java.io.InputStream;
import java.io.PushbackInputStream;
import java.nio.charset.StandardCharsets;

/**
 * The content of one part of a multipart body: the bytes between the headers
 * of the part and the line that closes it. The body separates the content from
 * the closing boundary line with a line end, and that line end is not part of
 * the content.
 */
final class PartStream extends InputStream {

    private final PushbackInputStream stream;

    private final byte[] boundary;

    private boolean closed;

    PartStream(InputStream stream, String boundary) {
        this.stream = new PushbackInputStream(stream, 4096);
        this.boundary = ("\r\n--" + boundary).getBytes(StandardCharsets.ISO_8859_1);
    }

    @Override
    public int read() throws IOException {
        if (closed) {
            return -1;
        }
        int read = stream.read();
        if (read < 0 || read != boundary[0]) {
            return read;
        }
        // The byte may start the line end that closes the part: look ahead and
        // put back what does not belong to it.
        int matched = 1;
        while (matched < boundary.length) {
            int next = stream.read();
            if (next != boundary[matched]) {
                if (next >= 0) {
                    stream.unread(next);
                }
                stream.unread(boundary, 1, matched - 1);
                return read;
            }
            matched++;
        }
        closed = true;
        return -1;
    }

    @Override
    public int read(byte[] target, int offset, int length) throws IOException {
        int read = 0;
        int next;
        while (read < length && (next = read()) >= 0) {
            target[offset + read++] = (byte) next;
        }
        return read == 0 && length > 0 ? -1 : read;
    }

    @Override
    public void close() throws IOException {
        closed = true;
        stream.close();
    }
}
