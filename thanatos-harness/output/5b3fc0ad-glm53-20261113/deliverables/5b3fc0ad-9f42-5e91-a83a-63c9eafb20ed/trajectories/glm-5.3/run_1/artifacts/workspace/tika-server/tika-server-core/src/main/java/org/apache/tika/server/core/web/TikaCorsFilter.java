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

import java.util.ArrayList;
import java.util.List;

import org.springframework.http.HttpHeaders;

/**
 * The cross-origin part of the server, read before a request is routed and
 * written into every answer. A deployment that names a cross-origin address
 * lets that address read the answers of the server, and a deployment that
 * names none lets every address read them; a deployment without a cross-origin
 * address takes no part in cross-origin requests at all.
 * <p>
 * A request that asks for its options and for a method is answered right away
 * with the method that it asks for, the headers that it asks for and the origin
 * that may read the answer, when the resource at the requested path answers
 * the method. A request of another kind carries the origin that its answer
 * names. The request that the cross-origin rules do not allow is answered with
 * the failure status that the filter is configured with, without any header.
 * <p>
 * This is the port of the {@code CrossOriginResourceSharingFilter} that the
 * server was built on, with the addresses that it was configured with.
 */
public final class TikaCorsFilter {

    private static final String ORIGIN = "Origin";

    private static final String REQUEST_METHOD = "Access-Control-Request-Method";

    private static final String REQUEST_HEADERS = "Access-Control-Request-Headers";

    private static final String ALLOW_ORIGIN = "Access-Control-Allow-Origin";

    private static final String ALLOW_CREDENTIALS = "Access-Control-Allow-Credentials";

    private static final String ALLOW_METHODS = "Access-Control-Allow-Methods";

    private static final String ALLOW_HEADERS = "Access-Control-Allow-Headers";

    /**
     * The status that a request that the cross-origin rules do not allow is
     * answered with.
     */
    private static final int FAILURE_STATUS = 200;

    private final List<String> allowOrigins;

    private final TikaRouteRegistry registry;

    /**
     * The cross-origin requests of a server whose resources answer on the
     * paths of the registry.
     *
     * @param allowOrigins the addresses that may read the answers of the
     *                      server, empty for all of them
     * @param registry      the routing of the server
     */
    public TikaCorsFilter(List<String> allowOrigins, TikaRouteRegistry registry) {
        this.allowOrigins = allowOrigins;
        this.registry = registry;
    }

    /**
     * The cross-origin part of a request, read before the request is routed.
     *
     * @param request the request that is about to be routed
     * @param headers the headers of the request
     * @return what the cross-origin rules say about the request, never
     *         {@code null}
     */
    public TikaCors filter(TikaRouteRequest request, HttpHeaders headers) {
        if ("OPTIONS".equals(request.getHttpMethod())) {
            return preflight(request, headers);
        }
        return new TikaCors(null, allowOrigin(headers), null, null);
    }

    /**
     * The preflight of a cross-origin request: the method that it asks for,
     * the headers that it asks for and the origin that may read the answer,
     * when the resource at the requested path answers the method that the
     * request asks for.
     *
     * @param request the request that asks for its options
     * @param headers the headers of the request
     * @return what the cross-origin rules say about the preflight, never
     *         {@code null}
     */
    private TikaCors preflight(TikaRouteRequest request, HttpHeaders headers) {
        List<String> origins = values(headers, ORIGIN, true);
        if (origins == null || origins.size() != 1) {
            return new TikaCors(null, null, null, null);
        }
        List<String> methods = values(headers, REQUEST_METHOD, false);
        if (methods == null || methods.size() != 1) {
            return TikaCors.failure();
        }
        if (registry.findMethod(request, methods.get(0)) == null) {
            return new TikaCors(null, null, null, null);
        }
        if (!allowed(origins)) {
            return TikaCors.failure();
        }
        List<String> requestedHeaders = values(headers, REQUEST_HEADERS, false);
        return new TikaCors(null, allowOrigins.isEmpty() ? "*" : join(origins, false), methods.get(0),
                requestedHeaders == null ? "" : join(requestedHeaders, false));
    }

    /**
     * The origin that the answer of a request that is not a preflight names,
     * when the request carries one that the server allows.
     *
     * @param headers the headers of the request
     * @return the origin that the answer names, {@code null} for none
     */
    private String allowOrigin(HttpHeaders headers) {
        List<String> origins = values(headers, ORIGIN, true);
        if (origins == null || origins.isEmpty() || !allowed(origins)) {
            return null;
        }
        return allowOrigins.isEmpty() ? "*" : join(origins, true);
    }

    private boolean allowed(List<String> origins) {
        return allowOrigins.isEmpty() || allowOrigins.containsAll(origins);
    }

    /**
     * The cross-origin headers of the answer of a request that the
     * cross-origin rules took part in.
     *
     * @param cors     what the cross-origin rules said about the request
     * @param response the answer to add the headers to
     */
    public static void filterResponse(TikaCors cors, TikaResponse response) {
        if (cors == null) {
            return;
        }
        if (cors.aborted != null) {
            response.header(ALLOW_ORIGIN, cors.allowOrigin);
            response.header(ALLOW_CREDENTIALS, "false");
            response.header(ALLOW_METHODS, cors.allowMethods);
            response.header(ALLOW_HEADERS, cors.allowHeaders);
            return;
        }
        if (cors.allowOrigin != null) {
            response.header(ALLOW_ORIGIN, cors.allowOrigin);
            response.header(ALLOW_CREDENTIALS, "false");
        }
    }

    /**
     * What the cross-origin rules say about a request: the answer that
     * replaces the request, or what the answer of the request names.
     */
    public static final class TikaCors {

        private final TikaResponse aborted;

        private final String allowOrigin;

        private final String allowMethods;

        private final String allowHeaders;

        private TikaCors(TikaResponse aborted, String allowOrigin, String allowMethods, String allowHeaders) {
            this.aborted = aborted;
            this.allowOrigin = allowOrigin;
            this.allowMethods = allowMethods;
            this.allowHeaders = allowHeaders;
        }

        private static TikaCors failure() {
            return new TikaCors(TikaResponse.status(FAILURE_STATUS), null, null, null);
        }

        /**
         * The answer that the request is answered with instead of being
         * routed.
         *
         * @return the answer, {@code null} when the request is routed as any
         *         other
         */
        public TikaResponse getAborted() {
            return aborted;
        }

        /**
         * The cross-origin headers of the answer of the request, named by what
         * the request asked for.
         *
         * @param response the answer to add the headers to
         */
        public void addTo(TikaResponse response) {
            filterResponse(this, response);
        }
    }

    /**
     * The values of a header as the request sent them, split at the separator
     * of the grammar of the header and trimmed of the blanks around them.
     *
     * @param headers the headers of the request
     * @param name    the name of the header
     * @param spaced  whether the values are separated by blanks rather than
     *                by commas
     * @return the values, {@code null} when the request sent none
     */
    private static List<String> values(HttpHeaders headers, String name, boolean spaced) {
        List<String> sent = headers.get(name);
        if (sent == null) {
            return null;
        }
        List<String> values = new ArrayList<>();
        String separator = spaced ? " " : ",";
        for (String value : sent) {
            for (String item : value.split(separator)) {
                values.add(item.trim());
            }
        }
        return values;
    }

    /**
     * The values of a header as one value, separated by commas.
     *
     * @param values the values of the header
     * @param dense  whether the values are separated by commas without blanks
     * @return the values as one
     */
    private static String join(List<String> values, boolean dense) {
        StringBuilder joined = new StringBuilder();
        for (int i = 0; i < values.size(); i++) {
            joined.append(values.get(i));
            if (i != values.size() - 1) {
                joined.append(dense ? ',' : ", ");
            }
        }
        return joined.toString();
    }
}
