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

import java.util.Enumeration;
import java.util.List;
import java.util.Map;

import jakarta.servlet.http.HttpServletRequest;

import org.springframework.http.HttpHeaders;
import org.springframework.util.MultiValueMap;

/**
 * The headers of a request as the server reads them. This is the one place
 * that turns the headers of the servlet request into the map that the
 * resources see: the names keep the case that the request sent them in but are
 * looked up whatever their case is, and the names of the wire format are the
 * ones that the server knows them by. The media types of an {@code Accept}
 * header that the request sent more than once are read as one list, and a
 * request without an {@code Accept} header accepts any media type.
 */
public final class TikaRequestHeaders {

    private TikaRequestHeaders() {
    }

    /**
     * Reads the headers of a request.
     *
     * @param request the request to read the headers of
     * @return the headers of the request, never {@code null}
     */
    public static HttpHeaders read(HttpServletRequest request) {
        HttpHeaders headers = new HttpHeaders();
        Enumeration<String> names = request.getHeaderNames();
        while (names.hasMoreElements()) {
            String name = names.nextElement();
            String key = serverName(name);
            Enumeration<String> values = request.getHeaders(name);
            while (values.hasMoreElements()) {
                String value = values.nextElement();
                if (HttpHeaders.ACCEPT.equals(key) && headers.containsKey(HttpHeaders.ACCEPT)) {
                    List<String> accepted = headers.get(HttpHeaders.ACCEPT);
                    accepted.set(0, accepted.get(0) + ", " + value);
                }
                headers.add(key, value);
            }
        }
        return headers;
    }

    /**
     * The name that the server knows a request header by: the usual one for
     * the names of the wire format, whatever their case, and the name that
     * the request sent for every other name.
     *
     * @param name the name of the header as the request sent it
     * @return the name that the server knows the header by
     */
    private static String serverName(String name) {
        String serverName = SERVER_NAMES.get(name);
        return serverName == null ? name : serverName;
    }

    private static final Map<String, String> SERVER_NAMES = Map.ofEntries(Map.entry("Accept-Encoding",
            "accept-encoding"), Map.entry("Content-Encoding", "content-encoding"), Map.entry("Content-ID",
            "content-id"), Map.entry("Content-Transfer-Encoding", "content-transfer-encoding"),
            Map.entry("Content-Type", "content-type"), Map.entry("Transfer-Encoding", "transfer-encoding"),
            Map.entry("Connection", "connection"), Map.entry("authorization", "Authorization"),
            Map.entry("soapaction", "SOAPAction"), Map.entry("accept", "Accept"), Map.entry("content-length",
            "Content-Length"));

    /**
     * The media type of the body of a request as the request declared it. A
     * request without a content type is read as any media type.
     *
     * @param headers the headers of the request
     * @return the media type of the body, never {@code null}
     */
    public static String contentType(MultiValueMap<String, String> headers) {
        String contentType = headers.getFirst(HttpHeaders.CONTENT_TYPE);
        return contentType == null ? "*/*" : contentType;
    }

    /**
     * The media types that a request accepts as the request declared them. A
     * request without an {@code Accept} header accepts any media type.
     *
     * @param headers the headers of the request
     * @return the accepted media types, never {@code null}
     */
    public static String accept(MultiValueMap<String, String> headers) {
        String accept = headers.getFirst(HttpHeaders.ACCEPT);
        return accept == null ? "*/*" : accept;
    }
}
