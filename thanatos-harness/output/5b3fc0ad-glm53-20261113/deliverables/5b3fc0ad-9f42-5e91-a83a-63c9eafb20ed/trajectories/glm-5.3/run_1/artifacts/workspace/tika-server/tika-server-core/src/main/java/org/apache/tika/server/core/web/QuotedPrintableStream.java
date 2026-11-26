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

/**
 * The content of a multipart part that is written in the quoted-printable
 * encoding: every byte that the part escapes with {@code =} followed by two
 * hexadecimal digits becomes that byte, and an {@code =} at the end of a line
 * only continues the line.
 */
final class QuotedPrintableStream extends InputStream {

    private final InputStream stream;

    private int saved = -1;

    QuotedPrintableStream(InputStream stream) {
        this.stream = stream;
    }

    @Override
    public int read() throws IOException {
        int read = saved >= 0 ? saved : stream.read();
        saved = -1;
        if (read != '=') {
            return read;
        }
        int first = stream.read();
        if (first == '\r' || first == '\n') {
            // A soft line break: the byte that follows the line end replaces
            // the break.
            int next = stream.read();
            if (next == '\n' && first == '\r') {
                next = stream.read();
            }
            return next;
        }
        int second = stream.read();
        if (first < 0 || second < 0) {
            return -1;
        }
        int high = Character.digit(first, 16);
        int low = Character.digit(second, 16);
        if (high < 0 || low < 0) {
            saved = second;
            return first;
        }
        return (high << 4) + low;
    }

    @Override
    public void close() throws IOException {
        stream.close();
    }
}
