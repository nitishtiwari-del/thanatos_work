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

import io.helidon.http.Status;

import java.net.URI;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Answer of a resource: a status, headers and an optional entity. An entity is written as plain text when it is a
 * string, as a chunked JSON array when it is a stream, through its own writer when it is a {@link ApiStreamingOutput}
 * and as JSON otherwise.
 */
public final class ApiResponse {

    private final int status;
    private final Map<String, String> headers = new LinkedHashMap<>();

    private Object entity;
    private String contentType;

    private ApiResponse(int status, Object entity) {
        this.status = status;
        this.entity = entity;
    }

    public static ApiResponse ok() {
        return new ApiResponse(Status.OK_200.code(), null);
    }

    public static ApiResponse ok(Object entity) {
        return new ApiResponse(Status.OK_200.code(), entity);
    }

    public static ApiResponse ok(Object entity, String contentType) {
        return ok(entity).contentType(contentType);
    }

    public static ApiResponse accepted(Object entity) {
        return new ApiResponse(Status.ACCEPTED_202.code(), entity);
    }

    public static ApiResponse noContent() {
        return new ApiResponse(Status.NO_CONTENT_204.code(), null);
    }

    public static ApiResponse status(int status) {
        return new ApiResponse(status, null);
    }

    public static ApiResponse seeOther(URI location) {
        return new ApiResponse(Status.SEE_OTHER_303.code(), null).header("Location", location.toString());
    }

    public ApiResponse header(String name, String value) {
        headers.put(name, value);
        return this;
    }

    public ApiResponse contentType(String contentType) {
        this.contentType = contentType;
        return this;
    }

    public ApiResponse entity(Object entity) {
        this.entity = entity;
        return this;
    }

    public int getStatus() {
        return status;
    }

    public Map<String, String> getHeaders() {
        return headers;
    }

    public Object getEntity() {
        return entity;
    }

    public String getContentType() {
        return contentType;
    }

}
