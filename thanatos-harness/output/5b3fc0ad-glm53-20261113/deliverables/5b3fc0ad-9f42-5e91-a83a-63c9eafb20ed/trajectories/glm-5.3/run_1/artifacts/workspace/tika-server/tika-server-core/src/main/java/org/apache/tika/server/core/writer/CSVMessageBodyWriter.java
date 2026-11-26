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

import static java.nio.charset.StandardCharsets.UTF_8;

import java.io.IOException;
import java.io.OutputStream;
import java.io.OutputStreamWriter;
import java.util.ArrayList;
import java.util.Arrays;

import org.apache.commons.csv.CSVFormat;
import org.apache.commons.csv.CSVPrinter;

import org.apache.tika.metadata.Metadata;
import org.apache.tika.server.core.web.HttpMediaType;
import org.apache.tika.server.core.web.HttpMediaTypes;

/**
 * Writes the metadata of a document as a row per property: the name of the
 * property first, its values following it.
 */
public class CSVMessageBodyWriter implements TikaServerWriter<Metadata> {

    private static final String CSV = "text/csv";

    @Override
    public boolean isWriteable(Class<?> type, HttpMediaType mediaType) {
        return Metadata.class.isAssignableFrom(type)
                && HttpMediaTypes.intersectAny(HttpMediaTypes.parse(CSV), mediaType);
    }

    @Override
    public void writeTo(Metadata metadata, HttpMediaType mediaType, OutputStream entityStream) throws IOException {
        CSVPrinter writer = new CSVPrinter(new OutputStreamWriter(entityStream, UTF_8), CSVFormat.EXCEL);
        for (String name : metadata.names()) {
            String[] values = metadata.getValues(name);
            ArrayList<String> record = new ArrayList<>(values.length + 1);
            record.add(name);
            record.addAll(Arrays.asList(values));
            writer.printRecord(record);
        }
        writer.flush();
    }
}
