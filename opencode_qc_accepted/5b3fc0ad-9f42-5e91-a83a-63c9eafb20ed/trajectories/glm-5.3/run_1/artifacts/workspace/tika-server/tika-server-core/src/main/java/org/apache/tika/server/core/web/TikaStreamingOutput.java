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
import java.io.OutputStream;

/**
 * The entity of a response that streams: the body is written when the response
 * is sent, not when the resource method returns. The parsers build their text
 * handlers on top of the stream that the response hands them.
 */
@FunctionalInterface
public interface TikaStreamingOutput {

    /**
     * Writes the body of the response.
     *
     * @param output the stream that the body is written to
     * @throws IOException if the body cannot be written
     */
    void write(OutputStream output) throws IOException;
}
