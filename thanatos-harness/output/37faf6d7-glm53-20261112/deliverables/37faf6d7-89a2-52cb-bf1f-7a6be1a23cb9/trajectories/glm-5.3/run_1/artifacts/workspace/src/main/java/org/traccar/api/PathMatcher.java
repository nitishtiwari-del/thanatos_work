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

import java.util.LinkedHashMap;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Matches request paths against the path patterns of the routing table. Supports literal
 * segments and the "{name}" and "{name:regex}" parameter forms used by the original API.
 */
public final class PathMatcher {

    public record Result(boolean matches, Map<String, String> parameters) {
        public static final Result NO_MATCH = new Result(false, Map.of());
    }

    private static final Pattern PARAMETER = Pattern.compile("\\{([^:}]+)(?::([^}]*))?\\}");

    private PathMatcher() {
    }

    public static Result match(String pattern, String path) {
        String patternPath = pattern.startsWith("/") ? pattern.substring(1) : pattern;
        String requestPath = path.startsWith("/") ? path.substring(1) : path;
        String[] expected = patternPath.isEmpty() ? new String[0] : patternPath.split("/");
        String[] actual = requestPath.isEmpty() ? new String[0] : requestPath.split("/");
        if (expected.length != actual.length) {
            return Result.NO_MATCH;
        }
        Map<String, String> parameters = new LinkedHashMap<>();
        for (int i = 0; i < expected.length; i++) {
            if (expected[i].startsWith("{") && expected[i].endsWith("}")) {
                Matcher matcher = PARAMETER.matcher(expected[i]);
                if (!matcher.matches()) {
                    return Result.NO_MATCH;
                }
                String value = actual[i];
                if (value.isEmpty()) {
                    return Result.NO_MATCH;
                }
                String custom = matcher.group(2);
                if (custom != null && !Pattern.compile(custom).matcher(value).matches()) {
                    return Result.NO_MATCH;
                }
                parameters.put(matcher.group(1), value);
            } else if (!expected[i].equals(actual[i])) {
                return Result.NO_MATCH;
            }
        }
        return new Result(true, parameters);
    }

    public static boolean matches(String pattern, String path) {
        return match(pattern, path).matches();
    }

    /**
     * Number of characters of the pattern that the request path must repeat, used to prefer
     * the pattern the original server matched when several patterns answer the same path.
     */
    public static int literalLength(String pattern) {
        int count = 0;
        for (String segment : pattern.split("/")) {
            if (!(segment.startsWith("{") && segment.endsWith("}"))) {
                count += segment.length();
            }
        }
        return count;
    }

    /**
     * Number of parameters the pattern captures. Patterns that capture less answer for a
     * wider range of paths, so the original server matched them last.
     */
    public static int parameterCount(String pattern) {
        int count = 0;
        for (String segment : pattern.split("/")) {
            if (segment.startsWith("{") && segment.endsWith("}")) {
                count++;
            }
        }
        return count;
    }

}
