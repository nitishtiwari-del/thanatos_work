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
package org.apache.tika.server.core.web;

import java.util.Collections;
import java.util.List;

import org.springframework.util.MultiValueMap;

/**
 * The result of the routing: the method that answers a request, together with
 * the values that its path template read and the media type that the response
 * carries, or the error that the request is answered with, together with the
 * HTTP methods that the server answers with. The routing result is what the
 * server hands around: the mapping that routes the request returns it, the
 * adapter that answers the request executes it.
 */
public final class TikaRoute {

    private final TikaRouteMethod method;

    private final MultiValueMap<String, String> values;

    private final HttpMediaType responseType;

    private final int status;

    private final List<String> allowedMethods;

    private TikaRoute(TikaRouteMethod method, MultiValueMap<String, String> values, HttpMediaType responseType) {
        this.method = method;
        this.values = values;
        this.responseType = responseType;
        this.status = 200;
        this.allowedMethods = Collections.emptyList();
    }

    private TikaRoute(int status, List<String> allowedMethods) {
        this.method = null;
        this.values = null;
        this.responseType = null;
        this.status = status;
        this.allowedMethods = allowedMethods;
    }

    /**
     * The routing result for a request that a method answers.
     *
     * @param method the method that answers the request
     * @param values the values that the path templates read from the path
     * @param responseType the media type that the response carries
     * @return the routing result
     */
    static TikaRoute found(TikaRouteMethod method, MultiValueMap<String, String> values,
            HttpMediaType responseType) {
        return new TikaRoute(method, values, responseType);
    }

    /**
     * The routing result for a request that no resource answers.
     *
     * @return the routing result
     */
    static TikaRoute notFound() {
        return new TikaRoute(404, Collections.emptyList());
    }

    /**
     * The routing result for a request whose content no method consumes.
     *
     * @return the routing result
     */
    static TikaRoute unsupportedMediaType() {
        return new TikaRoute(415, Collections.emptyList());
    }

    /**
     * The routing result for a request that no response answers, or whose
     * accepted media types the server cannot read.
     *
     * @return the routing result
     */
    static TikaRoute notAcceptable() {
        return new TikaRoute(406, Collections.emptyList());
    }

    /**
     * The routing result for an error that names the HTTP methods that the
     * server answers with.
     *
     * @param status the status code of the error
     * @param allowedMethods the HTTP methods, one entry for every {@code Allow} header
     * @return the routing result
     */
    static TikaRoute error(int status, List<String> allowedMethods) {
        return new TikaRoute(status, allowedMethods);
    }

    /**
     * Whether a method answers the request.
     *
     * @return {@code true} if the routing found a method
     */
    public boolean isFound() {
        return method != null;
    }

    /**
     * The method that answers the request.
     *
     * @return the method, {@code null} if the routing found none
     */
    public TikaRouteMethod getMethod() {
        return method;
    }

    /**
     * The values that the path templates read from the request path, keyed by
     * the names of their variables.
     *
     * @return the path values, {@code null} if the routing found no method
     */
    public MultiValueMap<String, String> getValues() {
        return values;
    }

    /**
     * The media type that the response carries, as the request and the method
     * agreed on it. It keeps the parameters of the accepted media type, so
     * that the response asks for the same.
     *
     * @return the response media type, {@code null} if the routing found no method
     */
    public HttpMediaType getResponseType() {
        return responseType;
    }

    /**
     * The status code of the error that the request is answered with.
     *
     * @return the status code, 200 if a method answers the request
     */
    public int getStatus() {
        return status;
    }

    /**
     * The HTTP methods that the server answers with, one entry for every
     * {@code Allow} header of the error response.
     *
     * @return the HTTP methods, empty if the response names none
     */
    public List<String> getAllowedMethods() {
        return allowedMethods;
    }
}
