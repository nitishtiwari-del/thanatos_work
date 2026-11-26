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
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * The headers of a response, as the server writes them. This is the one place
 * that holds them: the negotiation and the resources add to them, the entity
 * writers may replace one, and the response writes them all to the answer. A
 * header is looked up whatever its case is and the values that the response
 * added to it follow each other.
 */
public final class TikaResponseHeaders {

    private final Map<String, List<Object>> headers = new LinkedHashMap<>();

    /**
     * The values of a header, whatever its case is.
     *
     * @param name the name of the header
     * @return the values, empty if the response carries none
     */
    public List<Object> get(String name) {
        List<Object> values = headers.get(key(name));
        return values == null ? new ArrayList<>() : values;
    }

    /**
     * The first value of a header, whatever its case is.
     *
     * @param name the name of the header
     * @return the first value, {@code null} if the response carries none
     */
    public Object getFirst(String name) {
        List<Object> values = headers.get(key(name));
        return values == null || values.isEmpty() ? null : values.get(0);
    }

    /**
     * Sets the only value of a header, replacing the values that it carried.
     *
     * @param name  the name of the header
     * @param value the value of the header
     */
    public void putSingle(String name, Object value) {
        List<Object> values = new ArrayList<>();
        values.add(value);
        headers.put(key(name), values);
    }

    /**
     * Adds a value to a header, following the values that it carries.
     *
     * @param name  the name of the header
     * @param value the value to add
     */
    public void add(String name, Object value) {
        headers.computeIfAbsent(key(name), k -> new ArrayList<>()).add(value);
    }

    /**
     * Adds the headers of a response to these, the values of each one
     * replacing the ones that it carried.
     *
     * @param other the headers of a response
     */
    public void putAll(Map<String, List<Object>> other) {
        for (Map.Entry<String, List<Object>> entry : other.entrySet()) {
            headers.put(key(entry.getKey()), new ArrayList<>(entry.getValue()));
        }
    }

    /**
     * Removes a header, whatever its case is.
     *
     * @param name the name of the header
     */
    public void remove(String name) {
        headers.remove(key(name));
    }

    /**
     * Whether the response carries a header, whatever its case is.
     *
     * @param name the name of the header
     * @return {@code true} if the response carries the header
     */
    public boolean containsKey(String name) {
        return headers.containsKey(key(name));
    }

    /**
     * The headers that the response carries, one list of values per name, in
     * the order in which the response added them.
     *
     * @return the headers, never {@code null}
     */
    public Map<String, List<Object>> asMap() {
        return headers;
    }

    /**
     * The names of the headers that the response carries, in the order in
     * which the response added them and in the case that it named them with.
     *
     * @return the names, never {@code null}
     */
    public Set<String> names() {
        return headers.keySet();
    }

    private String key(String name) {
        for (String known : headers.keySet()) {
            if (known.equalsIgnoreCase(name)) {
                return known;
            }
        }
        return name;
    }
}
