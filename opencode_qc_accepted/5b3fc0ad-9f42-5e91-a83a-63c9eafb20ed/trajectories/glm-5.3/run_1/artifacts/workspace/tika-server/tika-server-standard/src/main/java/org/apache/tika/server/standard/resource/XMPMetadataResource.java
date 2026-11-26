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
package org.apache.tika.server.standard.resource;

import org.springframework.http.HttpHeaders;
import org.springframework.http.MediaType;
import org.springframework.util.MultiValueMap;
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
import java.io.InputStream;


import org.apache.tika.metadata.Metadata;
import org.apache.tika.server.core.resource.MetadataResource;
import org.apache.tika.server.core.resource.TikaResource;
import org.apache.tika.server.core.resource.TikaServerResource;

public class XMPMetadataResource extends MetadataResource implements TikaServerResource {

    @PutMapping(value = "{field}", produces = {"application/rdf+xml"})
    @Override
    public TikaResponse getMetadataField(InputStream is, HttpHeaders httpHeaders, TikaUriInfo info, @PathVariable("field") String field) throws Exception {
        return super.getMetadataField(is, httpHeaders, info, field);
    }

    @PostMapping(value = "form", consumes = {"multipart/form-data"}, produces = {"application/rdf+xml"})
    public TikaResponse getMetadataFromMultipart(TikaAttachment att, TikaUriInfo info) throws Exception {
        return TikaResponse
                .ok(parseMetadata(att.getContent(), new Metadata(), att.getHeaders(), info));

    }

    @PutMapping(produces = {"application/rdf+xml"})
    public TikaResponse getMetadata(InputStream is, HttpHeaders httpHeaders, TikaUriInfo info) throws Exception {
        Metadata metadata = new Metadata();
        return TikaResponse
                .ok(parseMetadata(TikaResource.getInputStream(is, metadata, httpHeaders, info), metadata, httpHeaders, info));

    }
}

