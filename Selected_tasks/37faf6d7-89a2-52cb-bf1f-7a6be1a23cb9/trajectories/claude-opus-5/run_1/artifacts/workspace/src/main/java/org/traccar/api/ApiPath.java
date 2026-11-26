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

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Path template of a route. A segment is either a literal or a parameter written as {@code {name}}, optionally
 * followed by a regular expression as {@code {name:regexp}}.
 */
public final class ApiPath implements Comparable<ApiPath> {

    private static final Pattern PARAMETER = Pattern.compile("\\{\\s*(\\w+)\\s*(?::\\s*([^}]+))?}");

    private final String template;
    private final Pattern pattern;
    private final List<String> parameters = new ArrayList<>();
    private final int literals;
    private final int expressions;

    public ApiPath(String template) {
        this.template = template;
        StringBuilder regex = new StringBuilder();
        Matcher matcher = PARAMETER.matcher(template);
        int literalCount = 0;
        int expressionCount = 0;
        int position = 0;
        while (matcher.find()) {
            String literal = template.substring(position, matcher.start());
            literalCount += literal.length();
            regex.append(Pattern.quote(literal));
            parameters.add(matcher.group(1));
            if (matcher.group(2) != null) {
                expressionCount += 1;
                regex.append('(').append(matcher.group(2)).append(')');
            } else {
                regex.append("([^/]+)");
            }
            position = matcher.end();
        }
        String tail = template.substring(position);
        literalCount += tail.length();
        regex.append(Pattern.quote(tail));
        this.pattern = Pattern.compile(regex.toString());
        this.literals = literalCount;
        this.expressions = expressionCount;
    }

    public String getTemplate() {
        return template;
    }

    public Map<String, String> match(String path) {
        Matcher matcher = pattern.matcher(path);
        if (!matcher.matches()) {
            return null;
        }
        Map<String, String> values = new LinkedHashMap<>();
        for (int i = 0; i < parameters.size(); i++) {
            values.put(parameters.get(i), matcher.group(i + 1));
        }
        return values;
    }

    /**
     * Orders templates from the most to the least specific, the way the original runtime selected a resource method.
     */
    @Override
    public int compareTo(ApiPath other) {
        if (literals != other.literals) {
            return Integer.compare(other.literals, literals);
        }
        if (parameters.size() != other.parameters.size()) {
            return Integer.compare(other.parameters.size(), parameters.size());
        }
        if (expressions != other.expressions) {
            return Integer.compare(other.expressions, expressions);
        }
        return template.compareTo(other.template);
    }

}
