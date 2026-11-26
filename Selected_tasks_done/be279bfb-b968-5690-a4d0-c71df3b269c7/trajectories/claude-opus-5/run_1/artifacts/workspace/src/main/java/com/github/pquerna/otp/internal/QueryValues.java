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
 *
 */

package com.github.pquerna.otp.internal;

import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** The values of a query being built, Go's {@code url.Values}. */
public final class QueryValues {

    private final Map<String, List<String>> values = new HashMap<>();

    /**
     * Sets the only value of a key, as {@code Values.Set} does.
     *
     * @param key the key to set, as a byte string
     * @param value the value of the key, as a byte string
     */
    public void set(String key, String value) {
        List<String> single = new ArrayList<>();
        single.add(value);
        values.put(key, single);
    }

    /**
     * Encodes the values as a query.
     *
     * <p>This is a copy of {@code url.Values.Encode}, except it uses %20 instead of + to encode
     * spaces. This is necessary to correctly render spaces in some authenticator apps, like Google
     * Authenticator.</p>
     *
     * @return the query, as a byte string
     */
    public String encode() {
        StringBuilder out = new StringBuilder();
        List<String> keys = new ArrayList<>(values.keySet());
        Collections.sort(keys);
        for (String key : keys) {
            // changed from url.QueryEscape
            String keyEscaped = GoUrl.pathEscape(key);
            for (String value : values.get(key)) {
                if (out.length() > 0) {
                    out.append('&');
                }
                out.append(keyEscaped).append('=').append(GoUrl.pathEscape(value));
            }
        }
        return out.toString();
    }
}
