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

import java.util.LinkedHashMap;
import java.util.LinkedList;
import java.util.List;
import java.util.Map;

/**
 * A response that a resource method returns: the status that the request is
 * answered with, the entity that carries the body and the headers that the
 * response adds on top of what the server has already agreed on. A response
 * without a content type of its own carries the content type that the request
 * and the method negotiated.
 * <p>
 * The resources build responses with the static factory methods, the server
 * writes them with the {@code TikaServletResponse}.
 */
public final class TikaResponse {

    private int status = 200;

    private Object entity;

    private final Map<String, List<Object>> headers = new LinkedHashMap<>();

    private HttpMediaType type;

    private TikaResponse() {
    }

    /**
     * The status codes that a resource answers a request with.
     */
    public enum Status {

        /**
         * The request was answered with the body that it asked for.
         */
        OK(200),

        /**
         * The request was answered without a body.
         */
        NO_CONTENT(204),

        /**
         * The request was not well formed.
         */
        BAD_REQUEST(400),

        /**
         * The request asked for a path that no resource answers.
         */
        NOT_FOUND(404),

        /**
         * The server is not answering requests at the moment.
         */
        SERVICE_UNAVAILABLE(503);

        private final int code;

        Status(int code) {
            this.code = code;
        }

        /**
         * The status code of the answer.
         *
         * @return the code
         */
        public int getStatusCode() {
            return code;
        }
    }

    /**
     * A response that the request is answered with.
     *
     * @param status the status code of the response
     * @return the response
     */
    public static TikaResponse status(int status) {
        TikaResponse response = new TikaResponse();
        response.status = status;
        return response;
    }

    /**
     * A response that answers a request with the status that a resource
     * chose for it.
     *
     * @param status the status of the response
     * @return the response
     */
    public static TikaResponse status(Status status) {
        return status(status.getStatusCode());
    }

    /**
     * A response that answers the request with an entity and 200 OK.
     *
     * @param entity the entity of the response body
     * @return the response
     */
    public static TikaResponse ok(Object entity) {
        TikaResponse response = new TikaResponse();
        response.entity = entity;
        return response;
    }

    /**
     * Sets the entity of the response body.
     *
     * @param entity the entity, {@code null} for an empty body
     * @return this response
     */
    public TikaResponse entity(Object entity) {
        this.entity = entity;
        return this;
    }

    /**
     * Sets the content type of the response, overriding the one that the
     * request and the method negotiated.
     *
     * @param type the content type
     * @return this response
     */
    public TikaResponse type(HttpMediaType type) {
        this.type = type;
        return this;
    }

    /**
     * Sets the content type of the response, overriding the one that the
     * request and the method negotiated.
     *
     * @param type the content type, parsed as a media type
     * @return this response
     */
    public TikaResponse type(String type) {
        this.type = HttpMediaType.parse(type);
        return this;
    }

    /**
     * Adds a header to the response. A header that the response already carries
     * gains the value rather than replacing the ones it has.
     *
     * @param name the name of the header
     * @param value the value of the header
     * @return this response
     */
    public TikaResponse header(String name, Object value) {
        headers.computeIfAbsent(name, key -> new LinkedList<>()).add(value);
        return this;
    }

    /**
     * The status that the request is answered with.
     *
     * @return the status code
     */
    public int getStatus() {
        return status;
    }

    /**
     * The entity of the response body, {@code null} for an empty body.
     *
     * @return the entity
     */
    public Object getEntity() {
        return entity;
    }

    /**
     * The content type of the response, {@code null} if the response carries
     * the one that the request and the method negotiated.
     *
     * @return the content type
     */
    public HttpMediaType getType() {
        return type;
    }

    /**
     * The headers that the response adds, one list of values per header name,
     * in the order in which the response added them.
     *
     * @return the headers, never {@code null}
     */
    public Map<String, List<Object>> getHeaders() {
        return headers;
    }
}
