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
package org.apache.tika.server.standard.writer;

import static java.nio.charset.StandardCharsets.UTF_8;

import java.io.IOException;
import java.io.OutputStream;
import java.io.OutputStreamWriter;
import java.io.Writer;

import org.apache.tika.exception.TikaException;
import org.apache.tika.metadata.Metadata;
import org.apache.tika.server.core.writer.TikaServerWriter;
import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.xmp.XMPMetadata;

/**
 * Writes the metadata of a document as xmp: an rdf document that names the
 * properties that the metadata carries. The media type of the response has
 * to be exactly {@code application/rdf+xml}.
 */
public class XMPMessageBodyWriter implements TikaServerWriter<Metadata> {

    private static final HttpMediaType RDF_XML = HttpMediaType.parse("application/rdf+xml");

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return RDF_XML.equals(mediaType) && Metadata.class.isAssignableFrom(type);
    }

    @Override
    public void writeTo(Metadata metadata, HttpMediaType mediaType, OutputStream entityStream) throws IOException {
        try {
            Writer writer = new OutputStreamWriter(entityStream, UTF_8);
            XMPMetadata xmp = new XMPMetadata(metadata);
            writer.write(xmp.toString());
            writer.flush();
        } catch (TikaException e) {
            throw new IOException(e);
        }
        entityStream.flush();
    }
}
