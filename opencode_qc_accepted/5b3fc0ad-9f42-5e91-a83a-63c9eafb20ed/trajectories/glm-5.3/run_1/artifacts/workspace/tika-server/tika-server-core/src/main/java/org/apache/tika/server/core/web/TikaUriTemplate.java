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

import java.io.ByteArrayOutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import org.springframework.util.MultiValueMap;

/**
 * The path template of a resource or of one of its methods, such as
 * {@code /tika} or {@code /meta/{field}}, and the rules of the wire format:
 * how a template turns into the regular expression that matches the paths of
 * the requests and how a matching path is read into its variables.
 * <p>
 * The template is the one of the routing rather than the one of the
 * annotations: a leading slash is added where it is missing, a variable
 * without a pattern matches one path segment lazily, a variable with a pattern
 * keeps its pattern, and the template ends in an optional group so that a path
 * can carry more than the template names. When a path does not match but holds
 * matrix parameters, they are left out of the segments that the template
 * names literally and the path is matched again.
 */
public final class TikaUriTemplate {

    /** The name that the unmatched rest of the path is stored under. */
    public static final String FINAL_MATCH_GROUP = "FINAL_MATCH_GROUP";

    private static final String DEFAULT_VARIABLE_PATTERN = "([^/]+?)";

    private static final String REST_PATTERN = "(/.*)?";

    private static final Pattern VARIABLE_PATTERN = Pattern.compile("(\\w[-\\w\\.]*[ ]*)(\\:(.+))?");

    private static final String RESERVED_CHARACTERS = ".*+$()";

    private final String template;

    private final Pattern pattern;

    private final List<String> variables = new ArrayList<>();

    private final List<String> customVariables = new ArrayList<>();

    private final String literals;

    private TikaUriTemplate(String template) {
        this.template = template;
        StringBuilder literalCharacters = new StringBuilder();
        StringBuilder regex = new StringBuilder();
        for (String chunk : tokenize(template)) {
            String variablePattern = variableOf(chunk);
            if (variablePattern == null) {
                String escaped = escape(chunk);
                literalCharacters.append(escaped);
                regex.append(escaped);
                continue;
            }
            Matcher variable = VARIABLE_PATTERN.matcher(variablePattern);
            if (variable.matches() && !variable.group(1).trim().isEmpty()) {
                String name = variable.group(1).trim();
                String customPattern = variable.group(3) == null ? null : variable.group(3).trim();
                variables.add(name);
                if (customPattern != null) {
                    customVariables.add(name);
                    if (isGroup(customPattern)) {
                        regex.append(customPattern);
                    } else {
                        regex.append('(').append(customPattern).append(')');
                    }
                } else {
                    regex.append(DEFAULT_VARIABLE_PATTERN);
                }
            } else {
                String escaped = escape(chunk);
                literalCharacters.append(escaped);
                regex.append(escaped);
            }
        }
        int end = regex.length() - 1;
        if (end >= 0 && regex.charAt(end) == '/') {
            regex.deleteCharAt(end);
        }
        regex.append(REST_PATTERN);
        this.literals = literalCharacters.toString();
        this.pattern = Pattern.compile(regex.toString());
    }

    /**
     * Reads a template from the path value of a resource or of a method. A
     * value without a leading slash gets one, an empty value is the root path.
     *
     * @param value the path value, may be {@code null}
     * @return the template
     */
    public static TikaUriTemplate parse(String value) {
        if (value == null || value.isEmpty()) {
            return new TikaUriTemplate("/");
        }
        return new TikaUriTemplate(value.startsWith("/") ? value : "/" + value);
    }

    /**
     * The part of a chunk of a template that names a variable, without the
     * braces that hold it, or {@code null} when the chunk names none: the
     * braces may nest, and only the outer ones name the variable.
     *
     * @param chunk the chunk of the template
     * @return the name and the pattern of the variable, {@code null} when the
     *         chunk names none
     */
    private static String variableOf(String chunk) {
        if (!chunk.startsWith("{") || !chunk.endsWith("}") || chunk.length() < 3) {
            return null;
        }
        return chunk.substring(1, chunk.length() - 1);
    }

    private static boolean isGroup(String pattern) {
        return pattern.startsWith("(") && pattern.endsWith(")") && !pattern.startsWith("(?");
    }

    private static String escape(String literal) {
        StringBuilder escaped = new StringBuilder(literal.length() + 8);
        for (int i = 0; i < literal.length(); i++) {
            char character = literal.charAt(i);
            if (RESERVED_CHARACTERS.indexOf(character) >= 0) {
                escaped.append('\\');
            }
            escaped.append(character);
        }
        return escaped.toString();
    }

    private static List<String> tokenize(String template) {
        List<String> chunks = new ArrayList<>();
        boolean outside = true;
        int open = 0;
        int from = 0;
        int index;
        for (index = 0; index < template.length(); index++) {
            char character = template.charAt(index);
            if (character == '{') {
                if (outside) {
                    if (from < index) {
                        chunks.add(template.substring(from, index));
                    }
                    from = index;
                    outside = false;
                } else {
                    open++;
                }
            } else if (character == '}' && !outside) {
                if (open > 0) {
                    open--;
                } else {
                    if (from < index) {
                        chunks.add(template.substring(from, index + 1));
                    }
                    from = index + 1;
                    outside = true;
                }
            }
        }
        if (from < index) {
            chunks.add(template.substring(from, index));
        }
        return chunks;
    }

    /**
     * Matches a path against the template and reads the variables and the
     * unmatched rest of the path into the given values. A path with matrix
     * parameters that does not match is matched again without the matrix
     * parameters of the segments that the template names literally.
     *
     * @param path the request path, may be {@code null}
     * @param values the values to read the variables into
     * @return {@code true} if the path matches the template
     */
    public boolean match(String path, MultiValueMap<String, String> values) {
        if (path == null) {
            return false;
        }
        Matcher matcher = pattern.matcher(path);
        if (!matcher.matches() || (template.equals("/") && path.startsWith("/;"))) {
            if (!path.contains(";")) {
                return false;
            }
            path = withoutMatrixParameters(path);
            if (path.isEmpty()) {
                path = "/";
            }
            matcher = pattern.matcher(path);
            if (!matcher.matches()) {
                return false;
            }
        }
        int groupCount = matcher.groupCount();
        int group = 1;
        for (String variable : variables) {
            String value = null;
            boolean add = false;
            while (true) {
                if (group > groupCount) {
                    break;
                }
                value = matcher.group(group++);
                if (value != null && !value.isEmpty()) {
                    add = true;
                    break;
                }
                if (value != null && group >= groupCount) {
                    add = true;
                    break;
                }
                if (variables.size() + 1 >= groupCount) {
                    add = true;
                    break;
                }
            }
            if (add) {
                values.add(variable, value);
            }
        }
        String rest = group > groupCount ? "/" : matcher.group(groupCount);
        if (rest == null || rest.startsWith("/;")) {
            rest = "/";
        }
        values.set(FINAL_MATCH_GROUP, rest);
        return true;
    }

    /**
     * Reads the path again with the matrix parameters of the segments that the
     * template names literally left out, and with the path decoded.
     *
     * @param path the request path
     * @return the path to match again
     */
    private String withoutMatrixParameters(String path) {
        List<String> templateSegments = segments(template);
        List<String> pathSegments = segments(path);
        StringBuilder stripped = new StringBuilder();
        for (int i = 0; i < pathSegments.size(); i++) {
            String segment;
            if (i < templateSegments.size()
                    && before(templateSegments.get(i), ';').indexOf('{') == -1) {
                segment = before(pathSegments.get(i), ';');
            } else {
                segment = pathSegments.get(i);
            }
            if (!segment.isEmpty()) {
                stripped.append('/');
            }
            stripped.append(segment);
        }
        String without = stripped.toString();
        return without.isEmpty() ? "/" : without;
    }

    private static String before(String value, char stop) {
        int index = value.indexOf(stop);
        return index < 0 ? value : value.substring(0, index);
    }

    /**
     * Splits a path or a template into its segments, ignoring the slashes that
     * the braces of a variable pattern hold, and decodes the segments.
     *
     * @param value the path or template
     * @return the decoded segments, each with the matrix parameters it carries
     */
    private static List<String> segments(String value) {
        List<String> segments = new ArrayList<>();
        int braces = 0;
        int from = 0;
        for (int index = 0; index < value.length(); index++) {
            char character = value.charAt(index);
            if (character == '/') {
                if (braces != 0) {
                    continue;
                }
                if (from != index) {
                    segments.add(pathDecode(value.substring(from, index)));
                }
                from = index + 1;
            } else if (character == '{') {
                braces++;
            } else if (character == '}') {
                braces--;
            }
        }
        if (braces != 0) {
            for (String segment : value.substring(from).split("/")) {
                if (!segment.isEmpty()) {
                    segments.add(pathDecode(segment));
                }
            }
            if (!value.isEmpty() && value.charAt(value.length() - 1) == '/') {
                segments.add("");
            }
        } else if (from == value.length() && from > 0 && value.charAt(from - 1) == '/') {
            segments.add("");
        } else if (!value.isEmpty()) {
            segments.add(pathDecode(value.substring(from)));
        }
        return segments;
    }

    /**
     * Decodes the percent encoded characters of a path, a {@code +} staying
     * what it is.
     *
     * @param value the path or path segment
     * @return the decoded value
     */
    public static String pathDecode(String value) {
        boolean encoded = false;
        for (int i = 0; i < value.length(); i++) {
            if (value.charAt(i) == '%' && i + 2 < value.length()) {
                encoded = true;
                i += 2;
            }
        }
        if (!encoded) {
            return value;
        }
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(value.length());
        for (int i = 0; i < value.length(); i++) {
            char character = value.charAt(i);
            if (character == '%') {
                if (i + 2 >= value.length()) {
                    throw new IllegalArgumentException("Incomplete trailing percent (%) pattern");
                }
                bytes.write(hex(value.charAt(i + 1)) << 4 | hex(value.charAt(i + 2)));
                i += 2;
            } else if (character < 0x80) {
                bytes.write(character);
            } else {
                byte[] encodedBytes = value.substring(i, i + 1).getBytes(StandardCharsets.UTF_8);
                bytes.write(encodedBytes, 0, encodedBytes.length);
            }
        }
        return new String(bytes.toByteArray(), StandardCharsets.UTF_8);
    }

    private static int hex(char character) {
        if (character >= '0' && character <= '9') {
            return character - '0';
        }
        if (character >= 'a' && character <= 'f') {
            return character - 'a' + 10;
        }
        if (character >= 'A' && character <= 'F') {
            return character - 'A' + 10;
        }
        throw new IllegalArgumentException("Invalid URL encoding: " + character);
    }

    /**
     * The template as it was declared.
     *
     * @return the template value
     */
    public String getTemplate() {
        return template;
    }

    /**
     * The regular expression that the template matches the request paths
     * with.
     *
     * @return the regular expression
     */
    public String getPattern() {
        return pattern.pattern();
    }

    /**
     * Orders two templates by how specifically they name paths: the one with
     * more literal characters comes first, still equal the one with more
     * variables and then the one with more variables that carry a pattern of
     * their own.
     *
     * @param first the first template
     * @param second the second template
     * @return a negative number if the first template comes first
     */
    public static int compareTemplates(TikaUriTemplate first, TikaUriTemplate second) {
        int result = compareCounts(first.literals.length(), second.literals.length());
        if (result == 0) {
            result = compareCounts(first.variables.size(), second.variables.size());
        }
        if (result == 0) {
            result = compareCounts(first.customVariables.size(), second.customVariables.size());
        }
        if (result == 0) {
            result = first.getPattern().compareTo(second.getPattern());
        }
        return result;
    }

    private static int compareCounts(int first, int second) {
        return first < second ? 1 : first > second ? -1 : 0;
    }

    @Override
    public String toString() {
        return template;
    }
}
