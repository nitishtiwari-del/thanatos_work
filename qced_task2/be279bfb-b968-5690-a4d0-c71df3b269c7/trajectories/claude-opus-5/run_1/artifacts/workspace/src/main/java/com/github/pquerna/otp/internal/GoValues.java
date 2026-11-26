/*
 *  Copyright 2014 Paul Querna
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package com.github.pquerna.otp.internal;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * The query parameters of a URL, as Go's {@code url.Values} holds them.
 *
 * <p>Keys and values are byte strings, as described by {@link GoStrings}, because escaping and
 * sorting both work on the bytes of the query.
 */
public final class GoValues {

    private final Map<String, List<String>> values = new LinkedHashMap<>();

    /** Creates an empty set of query parameters. */
    public GoValues() {
    }

    /**
     * Decodes a raw query string, as Go's {@code url.URL.Query} does.
     *
     * <p>Pairs Go reports an error for, those holding a semicolon and those whose escapes are
     * invalid, are left out; the pairs around them are kept.
     *
     * @param rawQuery the query of a URL, without the leading {@code ?}, as a byte string
     * @return the parameters of that query
     */
    public static GoValues parseQuery(String rawQuery) {
        GoValues parsed = new GoValues();
        String query = rawQuery;
        while (!query.isEmpty()) {
            String pair;
            int amp = query.indexOf('&');
            if (amp < 0) {
                pair = query;
                query = "";
            } else {
                pair = query.substring(0, amp);
                query = query.substring(amp + 1);
            }
            if (pair.indexOf(';') >= 0 || pair.isEmpty()) {
                continue;
            }
            int eq = pair.indexOf('=');
            String rawKey = eq < 0 ? pair : pair.substring(0, eq);
            String rawValue = eq < 0 ? "" : pair.substring(eq + 1);
            String key;
            String value;
            try {
                key = GoEscape.unescape(rawKey, GoEscape.Mode.QUERY_COMPONENT);
                value = GoEscape.unescape(rawValue, GoEscape.Mode.QUERY_COMPONENT);
            } catch (GoUrlError invalidEscape) {
                continue;
            }
            parsed.add(key, value);
        }
        return parsed;
    }

    /**
     * Sets a parameter to a single value, as Go's {@code url.Values.Set} does.
     *
     * @param key the parameter name, as a byte string
     * @param value the parameter value, as a byte string
     */
    public void set(String key, String value) {
        List<String> single = new ArrayList<>(1);
        single.add(value);
        values.put(key, single);
    }

    /**
     * Returns the first value of a parameter, as Go's {@code url.Values.Get} does.
     *
     * @param key the parameter name, as a byte string
     * @return the first value, as a byte string, or the empty string when the parameter is absent
     */
    public String get(String key) {
        List<String> found = values.get(key);
        return found == null || found.isEmpty() ? "" : found.get(0);
    }

    /**
     * Encodes the parameters as Go's {@code internal.EncodeQuery} does: the keys in sorted order,
     * every key and value escaped the way {@code url.PathEscape} escapes them, so that a space
     * becomes {@code %20} instead of the {@code +} of a plain query encoding.
     *
     * @return the raw query, as a byte string
     */
    public String encodeQuery() {
        StringBuilder out = new StringBuilder();
        for (Map.Entry<String, List<String>> entry : new TreeMap<>(values).entrySet()) {
            String keyEscaped = GoEscape.escape(entry.getKey(), GoEscape.Mode.PATH_SEGMENT);
            for (String value : entry.getValue()) {
                if (out.length() > 0) {
                    out.append('&');
                }
                out.append(keyEscaped);
                out.append('=');
                out.append(GoEscape.escape(value, GoEscape.Mode.PATH_SEGMENT));
            }
        }
        return out.toString();
    }

    private void add(String key, String value) {
        values.computeIfAbsent(key, unused -> new ArrayList<>(1)).add(value);
    }
}
