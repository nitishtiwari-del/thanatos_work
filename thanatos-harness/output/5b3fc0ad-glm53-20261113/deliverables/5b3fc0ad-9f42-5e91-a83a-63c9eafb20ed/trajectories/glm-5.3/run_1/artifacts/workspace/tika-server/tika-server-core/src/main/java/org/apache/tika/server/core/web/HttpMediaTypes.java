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

import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Content negotiation: how the media types of an {@code Accept} or
 * {@code Content-Type} header are read, ordered and matched against the media
 * types that a resource method declares that it consumes and produces. This is
 * the single place that answers the questions of the routing, such as whether
 * a method may answer a request and which media type the response carries.
 * <p>
 * The rules of the wire format rather than the ones of the specification:
 * media types are ordered by their quality, the types that a request names
 * exactly come before the wildcards, and a match keeps the parameters that the
 * client sent, so that they show up in the response again.
 */
public final class HttpMediaTypes {

    /** The parameter that carries the client's preference, {@code q}. */
    public static final String QUALITY_PARAMETER = "q";

    /** The parameter that carries a media type's own preference, {@code qs}. */
    public static final String SERVER_QUALITY_PARAMETER = "qs";

    private static final String DISTANCE_PARAMETER = "d";

    private static final String CHARSET_PARAMETER = "charset";

    private HttpMediaTypes() {
    }

    /**
     * Parses a comma separated list of media types, as an {@code Accept} header
     * holds it. An empty list element is ignored, a list that ends in an empty
     * element holds one media type less.
     *
     * @param value the header value, may be {@code null}
     * @return the media types in the order of the header, never {@code null}
     * @throws IllegalArgumentException if an element holds no media type
     */
    public static List<HttpMediaType> parse(String value) {
        if (value == null) {
            return new ArrayList<>(Collections.singleton(HttpMediaType.ALL));
        }
        List<HttpMediaType> types = new ArrayList<>();
        int from = 0;
        for (int comma = value.indexOf(','); comma > from; comma = value.indexOf(',', from)) {
            types.add(HttpMediaType.parse(value.substring(from, comma).trim()));
            from = comma + 1;
        }
        String last = value.substring(from).trim();
        if (!last.isEmpty()) {
            types.add(HttpMediaType.parse(last));
        }
        return types;
    }

    /**
     * Parses the media types that a resource method declares. An empty
     * declaration accepts any media type.
     *
     * @param declared the declared media types, may be {@code null}
     * @return the parsed media types
     * @throws IllegalArgumentException if a declaration holds no media type
     */
    public static List<HttpMediaType> parseDeclared(String[] declared) {
        if (declared == null || declared.length == 0) {
            return new ArrayList<>(Collections.singleton(HttpMediaType.ALL));
        }
        List<HttpMediaType> types = new ArrayList<>();
        for (String value : declared) {
            types.add(HttpMediaType.parse(value));
        }
        return types;
    }

    /**
     * Orders the media types of a request by how well they name the content:
     * the types that name a main type come before the wildcards, and within
     * one group the higher quality comes first. The order of equally valued
     * types is kept.
     *
     * @param types the media types of the request
     * @return the ordered media types
     */
    public static List<HttpMediaType> sortByQuality(List<HttpMediaType> types) {
        if (types.size() > 1) {
            List<HttpMediaType> sorted = new ArrayList<>(types);
            sorted.sort((first, second) -> compareMediaTypes(first, second, QUALITY_PARAMETER));
            return sorted;
        }
        return types;
    }

    /**
     * Compares two media types by how specifically they name a type: a named
     * main type comes before a wildcard main type and a named subtype before
     * a wildcard subtype. Two equally specific types are ordered by the given
     * parameter, the higher value first.
     *
     * @param first the first media type
     * @param second the second media type
     * @param parameter the parameter that holds the preference, {@code null} to
     *                   compare only how specific the types are
     * @return a negative number if the first type is the better match
     */
    public static int compareMediaTypes(HttpMediaType first, HttpMediaType second, String parameter) {
        if (first.isWildcardType() && !second.isWildcardType()) {
            return 1;
        }
        if (!first.isWildcardType() && second.isWildcardType()) {
            return -1;
        }
        if (first.isWildcardSubtype() && !second.isWildcardSubtype()) {
            return 1;
        }
        if (!first.isWildcardSubtype() && second.isWildcardSubtype()) {
            return -1;
        }
        if (parameter == null) {
            return 0;
        }
        return compareParameter(first, second, parameter);
    }

    /**
     * Compares two media types by the quality that the request gave them and,
     * still equal, by how far they are from what the request asked for.
     *
     * @param first the first media type
     * @param second the second media type
     * @param withDistance whether the types note how far a match reached
     * @return a negative number if the first type is the better match
     */
    public static int compareQualityAndDistance(HttpMediaType first, HttpMediaType second,
            boolean withDistance) {
        int result = compareParameter(first, second, QUALITY_PARAMETER);
        if (result == 0) {
            result = compareParameter(first, second, SERVER_QUALITY_PARAMETER);
        }
        if (result == 0 && withDistance) {
            result = Integer.valueOf(first.getParameter(DISTANCE_PARAMETER))
                    .compareTo(Integer.valueOf(second.getParameter(DISTANCE_PARAMETER)));
        }
        return result;
    }

    /**
     * Compares the values of one parameter of two media types, the higher
     * value counting as the better match. A missing or unparsable value counts
     * as one.
     *
     * @param first the first media type
     * @param second the second media type
     * @param parameter the parameter to compare
     * @return a negative number if the first type is the better match
     */
    public static int compareParameter(HttpMediaType first, HttpMediaType second, String parameter) {
        return Float.compare(quality(first, parameter), quality(second, parameter)) * -1;
    }

    /**
     * Reads the value that a media type holds in one parameter. A missing or
     * unparsable value counts as one.
     *
     * @param type the media type
     * @param parameter the parameter that holds the value
     * @return the value
     */
    public static float quality(HttpMediaType type, String parameter) {
        String value = type.getParameter(parameter);
        if (value == null) {
            return 1.0f;
        }
        String number = value.startsWith(".") ? "0" + value : value;
        try {
            return Float.parseFloat(number);
        } catch (NumberFormatException e) {
            return 1.0f;
        }
    }

    /**
     * Collects the media types that two lists have in common. The types of the
     * first list lead: a wildcard of the first list adopts the type of the
     * second, the parameters of the second are kept and completed with the
     * parameters of the first. A media type shows up once, where it matched
     * first.
     *
     * @param leading the leading media types, of the request
     * @param other the other media types, of a resource method
     * @param withParameters whether the parameters of the leading types complete the match
     * @param withDistance whether a match notes how far it reached
     * @return the media types that both lists share
     */
    public static List<HttpMediaType> intersect(List<HttpMediaType> leading, List<HttpMediaType> other,
            boolean withParameters, boolean withDistance) {
        Set<HttpMediaType> matches = new LinkedHashSet<>();
        for (HttpMediaType lead : leading) {
            for (HttpMediaType type : other) {
                if (areCompatible(lead, type)) {
                    matches.add(intersect(lead, type, withParameters, withDistance));
                }
            }
        }
        return new ArrayList<>(matches);
    }

    /**
     * Whether any media type of the first list matches the one given type,
     * as a resource method asks when it decides whether it may answer.
     *
     * @param leading the media types of a resource method
     * @param other the media type of the request
     * @return {@code true} if one of the leading types matches
     */
    public static boolean intersectAny(List<HttpMediaType> leading, HttpMediaType other) {
        for (HttpMediaType lead : leading) {
            if (areCompatible(lead, other)) {
                return true;
            }
        }
        return false;
    }

    /**
     * Whether two media types may describe one content: they are compatible
     * and the parameters that both carry agree. The {@code charset} parameter
     * agrees whatever its case is.
     *
     * @param leading the media type of the request
     * @param other the media type of the resource method
     * @return {@code true} if the two media types match
     */
    private static boolean areCompatible(HttpMediaType leading, HttpMediaType other) {
        if (!leading.isCompatible(other)) {
            return false;
        }
        for (Map.Entry<String, String> parameter : other.getParameters().entrySet()) {
            String value = leading.getParameter(parameter.getKey());
            if (value == null || parameter.getValue() == null) {
                continue;
            }
            boolean differs = !unquote(value).equals(unquote(parameter.getValue()));
            if (differs && !("charset".equals(parameter.getKey())
                    && value.equalsIgnoreCase(parameter.getValue()))) {
                return false;
            }
        }
        return true;
    }

    private static HttpMediaType intersect(HttpMediaType leading, HttpMediaType other,
            boolean withParameters, boolean withDistance) {
        String type = leading.isWildcardType() ? other.getType() : leading.getType();
        String subtype = leading.isWildcardSubtype() ? other.getSubtype() : leading.getSubtype();
        Map<String, String> parameters = new LinkedHashMap<>(other.getParameters());
        if (withParameters) {
            for (Map.Entry<String, String> parameter : leading.getParameters().entrySet()) {
                if (!parameters.containsKey(parameter.getKey())) {
                    parameters.put(parameter.getKey(), parameter.getValue());
                }
            }
        }
        if (withDistance) {
            int distance = (leading.isWildcardType() ? 1 : 0) + (leading.isWildcardSubtype() ? 1 : 0);
            parameters.put(DISTANCE_PARAMETER, Integer.toString(distance));
        }
        return new HttpMediaType(type, subtype, parameters);
    }

    /**
     * The media types that a resource method may produce for a request, the
     * best match first. This orders methods that the request could answer both:
     * a method that names what the request accepts exactly comes before one
     * that reaches it over a wildcard, and the request's quality decides ties.
     *
     * @param produces the media types that the method produces
     * @param accept the media types that the request accepts, ordered by quality
     * @param withDistance whether a match notes how far it reached
     * @return the ordered matches, empty if the method cannot answer
     */
    public static List<HttpMediaType> produceMatches(List<HttpMediaType> produces,
            List<HttpMediaType> accept, boolean withDistance) {
        return intersectOrdered(produces, accept, withDistance);
    }

    /**
     * The media types that a resource method may answer a request with, the
     * media type of the response first: the request names what it accepts and
     * the method says which of them it produces. The request carries its
     * parameters over into the match, so that a type that the request named
     * with parameters answers with them again.
     *
     * @param accept the media types that the request accepts, ordered by quality
     * @param produces the media types that the method produces
     * @return the ordered matches, empty if the method cannot answer
     */
    public static List<HttpMediaType> responseMatches(List<HttpMediaType> accept,
            List<HttpMediaType> produces) {
        return intersectOrdered(accept, produces, false);
    }

    /**
     * The media types that the media types of a request and the ones that a
     * resource method produces share, in the order of the request. A request
     * that names a media type carries its parameters over into the match.
     *
     * @param accept the media types of the request
     * @param produces the media types that the method produces
     * @return the shared media types, empty if they share none
     */
    public static List<HttpMediaType> acceptMatches(List<HttpMediaType> accept,
            List<HttpMediaType> produces) {
        return intersect(accept, produces, true, false);
    }

    private static List<HttpMediaType> intersectOrdered(List<HttpMediaType> leading,
            List<HttpMediaType> other, boolean withDistance) {
        List<HttpMediaType> matches = intersect(leading, other, true, withDistance);
        if (matches.size() > 1) {
            matches.sort((first, second) -> {
                int result = compareMediaTypes(first, second, null);
                return result != 0 ? result : compareQualityAndDistance(first, second, withDistance);
            });
        }
        return matches;
    }

    /**
     * Orders two produce lists by how well they answer the request, comparing
     * their matches for the request one by one. The list with the fewer
     * matches comes first.
     *
     * @param produces the produce list of one resource method
     * @param otherProduces the produce list of the other resource method
     * @param accept the media types that the request accepts, ordered by quality
     * @return a negative number if the first list answers the request better
     */
    public static int compareProduceLists(List<HttpMediaType> produces, List<HttpMediaType> otherProduces,
            List<HttpMediaType> accept) {
        List<HttpMediaType> matches = produceMatches(produces, accept, true);
        List<HttpMediaType> otherMatches = produceMatches(otherProduces, accept, true);
        int shared = Math.min(matches.size(), otherMatches.size());
        for (int i = 0; i < shared; i++) {
            int result = compareMediaTypes(matches.get(i), otherMatches.get(i), null);
            if (result == 0) {
                result = compareQualityAndDistance(matches.get(i), otherMatches.get(i), true);
            }
            if (result != 0) {
                return result;
            }
        }
        return Integer.compare(matches.size(), otherMatches.size());
    }

    /**
     * Orders two consume lists by how specifically they name the content of the
     * request. A list of one consumes any content at all.
     *
     * @param consumes the consume list of one resource method
     * @param otherConsumes the consume list of the other resource method
     * @param contentType the media type of the request body
     * @return a negative number if the first list matches the content better
     */
    public static int compareConsumeLists(List<HttpMediaType> consumes, List<HttpMediaType> otherConsumes,
            HttpMediaType contentType) {
        return compareMediaTypesLists(compatibleTypes(consumes, contentType),
                compatibleTypes(otherConsumes, contentType), null);
    }

    /**
     * Orders two lists of media types by how specifically they name a type and,
     * still equal, by the given parameter.
     *
     * @param first the first list
     * @param second the second list
     * @param parameter the parameter to compare, {@code null} for none
     * @return a negative number if the first list comes first
     */
    private static int compareMediaTypesLists(List<HttpMediaType> first, List<HttpMediaType> second,
            String parameter) {
        int shared = Math.min(first.size(), second.size());
        for (int i = 0; i < shared; i++) {
            int result = compareMediaTypes(first.get(i), second.get(i), parameter);
            if (result != 0) {
                return result;
            }
        }
        return Integer.compare(first.size(), second.size());
    }

    /**
     * The media types of a list that the given one matches. A list of one
     * media type is taken as it is, so that a wildcard consumes any content.
     *
     * @param types the media types to filter
     * @param other the media type to match
     * @return the matching media types
     */
    private static List<HttpMediaType> compatibleTypes(List<HttpMediaType> types, HttpMediaType other) {
        if (types.size() == 1) {
            return types;
        }
        List<HttpMediaType> compatible = new ArrayList<>();
        for (HttpMediaType type : types) {
            if (type.isCompatible(other)) {
                compatible.add(type);
            }
        }
        return compatible;
    }

    /**
     * Renders a media type for the {@code Content-Type} header of a response,
     * leaving out the parameters that the request carried for its own
     * negotiation.
     *
     * @param type the media type of the response
     * @return the rendered media type
     */
    public static String toString(HttpMediaType type) {
        return type.toString(QUALITY_PARAMETER, SERVER_QUALITY_PARAMETER);
    }

    /**
     * Removes the double quotes that a parameter value may carry.
     *
     * @param value the parameter value
     * @return the value without surrounding double quotes
     */
    private static String unquote(String value) {
        if (value != null && value.length() > 1 && value.startsWith("\"") && value.endsWith("\"")) {
            return value.substring(1, value.length() - 1);
        }
        return value;
    }
}
