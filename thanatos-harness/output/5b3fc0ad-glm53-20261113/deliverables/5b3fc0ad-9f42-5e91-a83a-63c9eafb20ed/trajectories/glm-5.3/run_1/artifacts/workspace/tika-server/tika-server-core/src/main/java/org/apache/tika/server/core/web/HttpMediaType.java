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

import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.StringTokenizer;
import java.util.TreeMap;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * One media type of an HTTP header, such as {@code text/plain; charset=UTF-8}
 * or the wildcard {@code *&#47;*}, together with the rules of the wire format:
 * how a header value is parsed and how a media type is rendered back into a
 * header value. The main type, the subtype and the parameter names are case
 * insensitive, parameter values keep their quotes.
 * <p>
 * Unlike {@link org.springframework.http.MediaType} this type keeps every
 * parameter it parses, so that a response can carry the parameters that the
 * client asked for, and its parsing accepts the values that clients send in
 * the wild: a bare {@code text} is read as {@code text/plain}, a bare
 * {@code xml} as {@code application/xml} and anything else without a subtype
 * as {@code *&#47;*}.
 */
public final class HttpMediaType {

    private static final Map<String, String> NO_PARAMETERS = Collections.emptyMap();

    /** The {@code *&#47;*} media type. */
    public static final HttpMediaType ALL = new HttpMediaType("*", "*", null);

    private static final String TEXT = "text";

    private static final String PLAIN = "plain";

    private static final String XML = "xml";

    private static final String APPLICATION = "application";

    private static final Pattern COMPLEX_PARAMETERS =
            Pattern.compile("(([\\w-]+=\"[^\"]*\")|([\\w-]+=[\\w-/\\+]+))");

    private final String type;

    private final String subtype;

    private final Map<String, String> parameters;

    /**
     * Creates a media type from its parts. A missing main type or subtype is
     * read as a wildcard.
     *
     * @param type the main type
     * @param subtype the subtype
     * @param parameters the parameters, {@code null} for none
     */
    public HttpMediaType(String type, String subtype, Map<String, String> parameters) {
        this.type = type == null ? "*" : type;
        this.subtype = subtype == null ? "*" : subtype;
        Map<String, String> map = new TreeMap<>(String.CASE_INSENSITIVE_ORDER);
        if (parameters != null) {
            for (Map.Entry<String, String> parameter : parameters.entrySet()) {
                map.put(parameter.getKey().toLowerCase(), parameter.getValue());
            }
        }
        this.parameters = map.isEmpty() ? NO_PARAMETERS : Collections.unmodifiableMap(map);
    }

    /**
     * Parses one media type header value.
     *
     * @param value the header value, {@code null} for {@code *&#47;*}
     * @return the parsed media type
     * @throws IllegalArgumentException if the value holds no media type
     */
    public static HttpMediaType parse(String value) {
        if (value == null) {
            return ALL;
        }
        int slash = value.indexOf('/');
        if (slash < 0) {
            return withoutSubtype(value.trim());
        }
        if (slash == 0) {
            throw new IllegalArgumentException(value + " is not a valid media type");
        }
        int parametersStart = value.indexOf(';', slash + 1);
        int subtypeEnd = parametersStart < 0 ? value.length() : parametersStart;
        String type = value.substring(0, slash).trim();
        String subtype = value.substring(slash + 1, subtypeEnd).trim();
        if (!isValid(type) || !isValid(subtype)) {
            throw new IllegalArgumentException(value + " is not a valid media type");
        }
        Map<String, String> parameters = null;
        if (parametersStart >= 0) {
            parameters = new LinkedHashMap<>();
            String valueParameters = value.substring(parametersStart + 1);
            if (valueParameters.contains("\"")) {
                Matcher matcher = COMPLEX_PARAMETERS.matcher(valueParameters);
                while (matcher.find()) {
                    addParameter(parameters, matcher.group().trim());
                }
            } else {
                StringTokenizer tokens = new StringTokenizer(valueParameters, ";");
                while (tokens.hasMoreTokens()) {
                    addParameter(parameters, tokens.nextToken());
                }
            }
        }
        return new HttpMediaType(type.toLowerCase(), subtype.toLowerCase(), parameters);
    }

    /**
     * Parses a media type that names no subtype. A lone {@code *}, a lone
     * {@code text} and a lone {@code xml} keep the meaning that clients give
     * them, anything else is read as the wildcard.
     *
     * @param value the trimmed header value
     * @return the media type that the value names
     */
    private static HttpMediaType withoutSubtype(String value) {
        if (value.startsWith("*")) {
            String rest = value.length() == 1 ? "" : value.substring(1).trim();
            if (rest.isEmpty()) {
                return ALL;
            }
            if (rest.startsWith(";")) {
                Map<String, String> parameters = new LinkedHashMap<>();
                StringTokenizer tokens = new StringTokenizer(value.substring(1).trim(), ";");
                while (tokens.hasMoreTokens()) {
                    addParameter(parameters, tokens.nextToken());
                }
                return new HttpMediaType("*", "*", parameters);
            }
        }
        if (TEXT.equals(value)) {
            return new HttpMediaType(TEXT, PLAIN, null);
        }
        if (XML.equals(value)) {
            return new HttpMediaType(APPLICATION, XML, null);
        }
        return ALL;
    }

    private static void addParameter(Map<String, String> parameters, String parameter) {
        int equals = parameter.indexOf('=');
        if (equals < 0) {
            throw new IllegalArgumentException("Wrong media type parameter, separator is missing");
        }
        parameters.put(parameter.substring(0, equals).trim().toLowerCase(),
                parameter.substring(equals + 1).trim());
    }

    private static boolean isValid(String type) {
        if (type.isEmpty()) {
            return false;
        }
        for (int i = 0; i < type.length(); i++) {
            char character = type.charAt(i);
            if (character == '(' || character == ')' || character == ',' || character == '/'
                    || (character >= ':' && character <= '@')
                    || character == '[' || character == '\\' || character == ']') {
                return false;
            }
        }
        return true;
    }

    /**
     * The main type, such as {@code text} or {@code *}.
     *
     * @return the main type
     */
    public String getType() {
        return type;
    }

    /**
     * The subtype, such as {@code plain} or {@code *}.
     *
     * @return the subtype
     */
    public String getSubtype() {
        return subtype;
    }

    /**
     * The parameters of the media type, such as {@code charset} or {@code q},
     * sorted by parameter name.
     *
     * @return the parameters, empty if the media type has none
     */
    public Map<String, String> getParameters() {
        return parameters;
    }

    /**
     * Reads one parameter.
     *
     * @param name the parameter name
     * @return the parameter value, {@code null} if the media type has none
     */
    public String getParameter(String name) {
        return parameters.get(name);
    }

    /**
     * Whether the main type is the wildcard {@code *}.
     *
     * @return {@code true} if the main type is a wildcard
     */
    public boolean isWildcardType() {
        return "*".equals(type);
    }

    /**
     * Whether the subtype holds a wildcard, such as {@code *}, {@code vnd.*+json}
     * or {@code vnd.api+*}.
     *
     * @return {@code true} if the subtype holds a wildcard
     */
    public boolean isWildcardSubtype() {
        return subtype.indexOf('*') >= 0;
    }

    /**
     * Whether the subtype is the bare wildcard {@code *}.
     *
     * @return {@code true} if the subtype is the bare wildcard
     */
    public boolean isWildcardSubtypeOnly() {
        return "*".equals(subtype);
    }

    /**
     * Checks whether this media type and the other one describe the same kind
     * of content: a wildcard main type matches any type and a wildcard subtype
     * matches any subtype of a matching main type. Composite subtypes such as
     * {@code vnd.*+json} do not match.
     *
     * @param other the other media type
     * @return {@code true} if the two media types are compatible
     */
    public boolean isCompatible(HttpMediaType other) {
        if (other == null) {
            return false;
        }
        if (type.equalsIgnoreCase(other.type) || isWildcardType() || other.isWildcardType()) {
            return subtype.equalsIgnoreCase(other.subtype) || isWildcardSubtypeOnly()
                    || other.isWildcardSubtypeOnly();
        }
        return false;
    }

    @Override
    public boolean equals(Object object) {
        if (this == object) {
            return true;
        }
        if (!(object instanceof HttpMediaType)) {
            return false;
        }
        HttpMediaType other = (HttpMediaType) object;
        return type.equalsIgnoreCase(other.type) && subtype.equalsIgnoreCase(other.subtype)
                && parameters.equals(other.parameters);
    }

    @Override
    public int hashCode() {
        return (type.toLowerCase() + "/" + subtype.toLowerCase() + "/" + parameters).hashCode();
    }

    @Override
    public String toString() {
        return toString(null);
    }

    /**
     * Renders the media type for a header value, leaving out the parameters
     * that the request carries only for its own negotiation, such as the
     * quality {@code q}.
     *
     * @param ignoreParameters the names of the parameters to leave out
     * @return the rendered media type
     */
    public String toString(String... ignoreParameters) {
        StringBuilder builder = new StringBuilder();
        builder.append(type).append('/').append(subtype);
        for (Map.Entry<String, String> parameter : parameters.entrySet()) {
            boolean ignore = false;
            if (ignoreParameters != null) {
                for (String ignored : ignoreParameters) {
                    if (parameter.getKey().equalsIgnoreCase(ignored)) {
                        ignore = true;
                        break;
                    }
                }
            }
            if (!ignore) {
                builder.append(';').append(parameter.getKey()).append('=').append(parameter.getValue());
            }
        }
        return builder.toString();
    }
}
