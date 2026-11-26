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

import java.util.List;

/**
 * The request as the routing sees it: the HTTP method it asks with, the path it
 * asks on and the media types of its body and of the response it accepts. The
 * accepted media types are parsed and ordered by the routing, so that the
 * comparisons of the routing all see the same list.
 */
public final class TikaRouteRequest {

    private final String httpMethod;

    private final String path;

    private final String contentType;

    private final String accept;

    private final boolean get;

    private HttpMediaType parsedContentType;

    private List<HttpMediaType> acceptTypes;

    /**
     * Creates the routing view of a request.
     *
     * @param httpMethod the HTTP method of the request
     * @param path the request path, with its leading slash
     * @param contentType the media type of the request body, {@code null} for none
     * @param accept the accepted media types, {@code null} for any
     */
    public TikaRouteRequest(String httpMethod, String path, String contentType, String accept) {
        this.httpMethod = httpMethod;
        this.path = path;
        this.contentType = contentType == null ? "*/*" : contentType;
        this.accept = accept == null ? "*/*" : accept;
        this.get = "GET".equals(httpMethod);
    }

    /**
     * The HTTP method of the request, such as {@code PUT}.
     *
     * @return the HTTP method, never {@code null}
     */
    public String getHttpMethod() {
        return httpMethod;
    }

    /**
     * The request path, with its leading slash.
     *
     * @return the path, never {@code null}
     */
    public String getPath() {
        return path;
    }

    /**
     * The media type of the request body as the request declared it. A request
     * without a content type is read as any media type.
     *
     * @return the media type of the body, never {@code null}
     */
    public String getContentType() {
        return contentType;
    }

    /**
     * The media types that the request accepts as the request declared them.
     * A request without an Accept header accepts any media type.
     *
     * @return the accepted media types, never {@code null}
     */
    public String getAccept() {
        return accept;
    }

    /**
     * The parsed media type of the request body. A request without a content
     * type is read as any media type.
     *
     * @return the media type of the body, {@code null} until the routing parsed it
     */
    public HttpMediaType getParsedContentType() {
        return parsedContentType;
    }

    /**
     * Whether the request asks with GET. A GET request skips the content type
     * check, for it carries no body to match.
     *
     * @return {@code true} if the request asks with GET
     */
    public boolean isGet() {
        return get;
    }

    /**
     * The request that a preflight asks about: the same path and the same
     * accepted media types, but the HTTP method that it asks for and any
     * content and media type as what answers it.
     *
     * @param httpMethod the HTTP method that the preflight asks for
     * @return the request that the preflight asks about
     */
    TikaRouteRequest forPreflight(String httpMethod) {
        TikaRouteRequest preflight = new TikaRouteRequest(httpMethod, path, "*/*", accept);
        preflight.setAcceptTypes(List.of(HttpMediaType.ALL));
        return preflight;
    }

    /**
     * The media types that the request accepts, ordered by how much it accepts
     * them.
     *
     * @return the accepted media types, never {@code null}
     */
    public List<HttpMediaType> getAcceptTypes() {
        return acceptTypes;
    }

    void setParsedContentType(HttpMediaType contentType) {
        this.parsedContentType = contentType;
    }

    void setAcceptTypes(List<HttpMediaType> acceptTypes) {
        this.acceptTypes = acceptTypes;
    }
}
