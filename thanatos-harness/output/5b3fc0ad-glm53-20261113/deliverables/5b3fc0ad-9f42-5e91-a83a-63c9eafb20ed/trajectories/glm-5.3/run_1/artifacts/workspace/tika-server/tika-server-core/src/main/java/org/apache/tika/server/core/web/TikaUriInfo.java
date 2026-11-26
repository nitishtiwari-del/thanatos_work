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

import java.io.Serializable;
import java.nio.charset.StandardCharsets;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import org.springframework.util.LinkedMultiValueMap;
import org.springframework.util.MultiValueMap;
import org.springframework.web.util.UriUtils;

/**
 * The address that a request asks on, as the resource that answers it reads
 * it: the name of the document that it parses, for the logs and the metadata,
 * and the parameters that the address carries.
 */
public final class TikaUriInfo implements Serializable {

    private static final long serialVersionUID = 4051676034078603846L;

    private final String path;

    private final transient String query;

    private transient MultiValueMap<String, String> queryParameters;

    /**
     * The address of a request, made of the path that it asks on and the
     * query that the address carries. Both are as the request sent them, not
     * decoded: the resources that need them decoded say so when they ask.
     *
     * @param path  the path that the request asks on
     * @param query the query of the address, {@code null} when it has none
     */
    public TikaUriInfo(String path, String query) {
        this.path = path;
        this.query = query;
    }

    /**
     * The path that the request asks on, as the request sent it.
     *
     * @return the path, never {@code null}
     */
    public String getPath() {
        return path;
    }

    /**
     * The parameters that the query of the address carries, decoded. A
     * parameter that the query names more than once carries all of its
     * values.
     *
     * @return the parameters of the query, empty when the address has none,
     *         never {@code null}
     */
    public MultiValueMap<String, String> getQueryParameters() {
        if (queryParameters == null) {
            queryParameters = new LinkedMultiValueMap<>();
            for (String pair : query == null || query.isEmpty() ? new String[0] : query.split("&")) {
                int equals = pair.indexOf('=');
                String name = equals < 0 ? pair : pair.substring(0, equals);
                String value = equals < 0 ? "" : pair.substring(equals + 1);
                queryParameters.add(decode(name), decode(value));
            }
        }
        return queryParameters;
    }

    private static String decode(String value) {
        return UriUtils.decode(value, StandardCharsets.UTF_8);
    }

    /**
     * The map of the query parameters, as one map with the values of a
     * parameter joined. Kept for the resources that read the parameters as a
     * plain map.
     *
     * @return the parameters of the query, empty when the address has none,
     *         never {@code null}
     */
    public Map<String, String> getQueryParametersMap() {
        Map<String, String> parameters = new LinkedHashMap<>();
        for (Map.Entry<String, List<String>> entry : getQueryParameters().entrySet()) {
            parameters.put(entry.getKey(), String.join(",", entry.getValue()));
        }
        return parameters;
    }
}
