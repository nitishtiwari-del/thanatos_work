/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.api;

import java.io.OutputStream;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Response of a resource handler: a status, headers and an entity. The routing layer writes
 * the entity in the media type negotiated for the request. Entities that are written
 * directly to the response stream implement {@link Content}.
 */
public class ResourceResponse {

    /**
     * Entity that writes itself to the response stream. Used for generated files.
     */
    public interface Content {

        void writeTo(OutputStream output) throws Exception;

    }

    private int status = 200;
    private String mediaType;
    private Object entity;
    private final Map<String, String> headers = new LinkedHashMap<>();

    public static ResourceResponse ok() {
        return new ResourceResponse();
    }

    public static ResourceResponse ok(Object entity) {
        return new ResourceResponse().entity(entity);
    }

    public static ResourceResponse ok(Object entity, String mediaType) {
        return new ResourceResponse().entity(entity).type(mediaType);
    }

    public static ResourceResponse content(Content content, String mediaType) {
        return new ResourceResponse().entity(content).type(mediaType);
    }

    public static ResourceResponse status(int status) {
        ResourceResponse response = new ResourceResponse();
        response.status = status;
        return response;
    }

    public static ResourceResponse noContent() {
        return status(204);
    }

    public static ResourceResponse seeOther(String location) {
        return status(303).header("Location", location);
    }

    public int status() {
        return status;
    }

    public ResourceResponse type(String mediaType) {
        this.mediaType = mediaType;
        return this;
    }

    public String type() {
        return mediaType;
    }

    public ResourceResponse header(String name, String value) {
        headers.put(name, value);
        return this;
    }

    public Map<String, String> headers() {
        return headers;
    }

    public ResourceResponse entity(Object entity) {
        this.entity = entity;
        return this;
    }

    public Object entity() {
        return entity;
    }

}
