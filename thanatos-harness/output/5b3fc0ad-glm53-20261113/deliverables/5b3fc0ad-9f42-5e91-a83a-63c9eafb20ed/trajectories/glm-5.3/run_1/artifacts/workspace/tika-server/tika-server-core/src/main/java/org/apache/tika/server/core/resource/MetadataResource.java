/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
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
package org.apache.tika.server.core.resource;

import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.util.LinkedMultiValueMap;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.apache.tika.server.core.web.TikaAttachment;
import org.apache.tika.server.core.web.TikaContentDisposition;
import org.apache.tika.server.core.web.TikaResponse;
import org.apache.tika.server.core.web.TikaStreamingOutput;
import org.apache.tika.server.core.web.TikaUriInfo;
import org.apache.tika.server.core.web.TikaWebException;
import static org.apache.tika.server.core.resource.TikaResource.fillMetadata;
import static org.apache.tika.server.core.resource.TikaResource.fillParseContext;

import java.io.IOException;
import java.io.InputStream;

import org.springframework.util.MultiValueMap;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import org.apache.tika.extractor.DocumentSelector;
import org.apache.tika.language.detect.LanguageHandler;
import org.apache.tika.metadata.Metadata;
import org.apache.tika.parser.ParseContext;
import org.apache.tika.parser.Parser;


@RequestMapping(value = "/meta")
public class MetadataResource {
    private static final Logger LOG = LoggerFactory.getLogger(MetadataResource.class);

    @PostMapping(value = "form", consumes = {"multipart/form-data"}, produces = {"text/csv","application/json"})
    public TikaResponse getMetadataFromMultipart(TikaAttachment att, TikaUriInfo info) throws Exception {
        return TikaResponse
                .ok(parseMetadata(att.getContent(), new Metadata(), att.getHeaders(), info));

    }

    @PutMapping(produces = {"text/csv","application/json"})
    public TikaResponse getMetadata(InputStream is, HttpHeaders httpHeaders, TikaUriInfo info) throws Exception {
        Metadata metadata = new Metadata();
        return TikaResponse
                .ok(parseMetadata(TikaResource.getInputStream(is, metadata, httpHeaders, info), metadata, httpHeaders, info));

    }

    /**
     * Get a specific metadata field. If the input stream cannot be parsed, but a
     * value was found for the given metadata field, then the value of the field
     * is returned as part of a 200 OK response; otherwise a
     * {@link TikaResponse.Status#BAD_REQUEST} is generated. If the stream
     * was successfully parsed but the specific metadata field was not found, then a
     * {@link TikaResponse.Status#NOT_FOUND} is returned.
     * <p/>
     * Note that this method handles multivalue fields and returns possibly more
     * metadata value than requested.
     * <p/>
     * If you want XMP, you must be careful to specify the exact XMP key.
     * For example, "Author" will return nothing, but "dc:creator" will return the correct value.
     *
     * @param is          inputstream
     * @param httpHeaders httpheaders
     * @param info        info
     * @param field       the tika metadata field name
     * @return one of {@link TikaResponse.Status#OK},
     * {@link TikaResponse.Status#NOT_FOUND}, or
     * {@link TikaResponse.Status#BAD_REQUEST}
     * @throws Exception
     */
    @PutMapping(value = "{field}", produces = {"text/csv","application/json","text/plain"})
    public TikaResponse getMetadataField(InputStream is, HttpHeaders httpHeaders, TikaUriInfo info, @PathVariable("field") String field) throws Exception {

        // use BAD request to indicate that we may not have had enough data to
        // process the request
        TikaResponse.Status defaultErrorResponse = TikaResponse.Status.BAD_REQUEST;
        Metadata metadata = new Metadata();
        boolean success = false;
        try {
            parseMetadata(TikaResource.getInputStream(is, metadata, httpHeaders, info), metadata, httpHeaders, info);
            // once we've parsed the document successfully, we should use NOT_FOUND
            // if we did not see the field
            defaultErrorResponse = TikaResponse.Status.NOT_FOUND;
            success = true;
        } catch (Exception e) {
            LOG.info("Failed to process field {}", field, e);
        }

        if (success == false || metadata.get(field) == null) {
            return TikaResponse
                    .status(defaultErrorResponse)
                    .entity("Failed to get metadata field " + field);

        }

        // remove fields we don't care about for the response
        for (String name : metadata.names()) {
            if (!field.equals(name)) {
                metadata.remove(name);
            }
        }
        return TikaResponse
                .ok(metadata);

    }

    protected Metadata parseMetadata(InputStream is, Metadata metadata, MultiValueMap<String, String> httpHeaders, TikaUriInfo info) throws IOException {
        final ParseContext context = new ParseContext();
        Parser parser = TikaResource.createParser();
        fillMetadata(parser, metadata, httpHeaders);
        fillParseContext(httpHeaders, metadata, context);
        //no need to parse embedded docs
        context.set(DocumentSelector.class, metadata1 -> false);

        TikaResource.logRequest(LOG, "/meta", metadata);
        TikaResource.parse(parser, LOG, info.getPath(), is, new LanguageHandler() {
            public void endDocument() {
                metadata.set("language", getLanguage().getLanguage());
            }
        }, metadata, context);
        return metadata;
    }
}

