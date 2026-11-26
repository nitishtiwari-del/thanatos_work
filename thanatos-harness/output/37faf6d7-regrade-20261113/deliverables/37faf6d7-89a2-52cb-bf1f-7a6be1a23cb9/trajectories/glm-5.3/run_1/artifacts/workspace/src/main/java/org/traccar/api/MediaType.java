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
import java.util.Collections;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Media type representation compatible with the subset of the media type syntax used by the
 * original API. Supports wildcards, quality factors and the suffix matching rules that the
 * original content negotiation relied on.
 */
public final class MediaType {

    public static final MediaType ALL = new MediaType("*", "*", Map.of(), 1000);

    public static final String APPLICATION_JSON = "application/json";
    public static final String APPLICATION_FORM_URLENCODED = "application/x-www-form-urlencoded";
    public static final String EXCEL = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";
    public static final String TEXT_PLAIN = "text/plain";
    public static final String OCTET_STREAM = "application/octet-stream";

    private final String type;
    private final String subtype;
    private final Map<String, String> parameters;
    private final int quality;

    private MediaType(String type, String subtype, Map<String, String> parameters, int quality) {
        this.type = type;
        this.subtype = subtype;
        this.parameters = parameters;
        this.quality = quality;
    }

    public MediaType(String value) {
        String content = value;
        Map<String, String> params = Map.of();
        int quality = 1000;
        int semicolon = value.indexOf(';');
        if (semicolon >= 0) {
            content = value.substring(0, semicolon);
            params = parseParameters(value.substring(semicolon + 1));
            String q = params.get("q");
            if (q != null) {
                try {
                    quality = (int) (Double.parseDouble(q.trim()) * 1000);
                } catch (NumberFormatException e) {
                    quality = 1000;
                }
            }
        }
        int slash = content.indexOf('/');
        if (slash >= 0) {
            type = content.substring(0, slash).trim().toLowerCase(Locale.ROOT);
            subtype = content.substring(slash + 1).trim().toLowerCase(Locale.ROOT);
        } else {
            type = content.trim().toLowerCase(Locale.ROOT);
            subtype = "*";
        }
        parameters = params;
        this.quality = quality;
    }

    private static Map<String, String> parseParameters(String value) {
        Map<String, String> parameters = new LinkedHashMap<>();
        for (String part : value.split(";")) {
            int equals = part.indexOf('=');
            if (equals > 0) {
                String key = part.substring(0, equals).trim();
                String val = part.substring(equals + 1).trim();
                if (val.startsWith("\"") && val.endsWith("\"") && val.length() > 1) {
                    val = val.substring(1, val.length() - 1);
                }
                parameters.put(key, val);
            }
        }
        return Collections.unmodifiableMap(parameters);
    }

    public String type() {
        return type;
    }

    public String subtype() {
        return subtype;
    }

    public int quality() {
        return quality;
    }

    public boolean isWildcardType() {
        return "*".equals(type);
    }

    public boolean isWildcardSubtype() {
        return "*".equals(subtype);
    }

    public boolean isCompatible(MediaType other) {
        if (other == null) {
            return false;
        }
        if (isWildcardType() || other.isWildcardType()) {
            return true;
        }
        if (!type.equals(other.type)) {
            return false;
        }
        if (subtype.equals(other.subtype) || isWildcardSubtype() || other.isWildcardSubtype()) {
            return true;
        }
        if (subtype.endsWith("+xml") && other.subtype.endsWith("+xml")) {
            return true;
        }
        if (subtype.endsWith("+json") && other.subtype.endsWith("+json")) {
            return true;
        }
        return subtype.endsWith("+atom") && other.subtype.endsWith("+atom");
    }

    /**
     * Returns the most specific media type of the pair, mirroring the original behavior:
     * a specific acceptable type wins over the producible wildcard, wildcard acceptable
     * types delegate to the producible type.
     */
    public static MediaType combine(MediaType acceptable, MediaType producible) {
        if (!acceptable.isCompatible(producible)) {
            return null;
        }
        if (acceptable.isWildcardType()) {
            return producible;
        } else if (acceptable.isWildcardSubtype()) {
            if (producible.isWildcardType()) {
                return new MediaType("*", "*", acceptable.parameters, acceptable.quality);
            }
            return new MediaType(producible.type, acceptable.subtype, acceptable.parameters, acceptable.quality);
        } else if (producible.isWildcardType()) {
            return acceptable;
        } else {
            return new MediaType(acceptable.type, acceptable.subtype, acceptable.parameters, acceptable.quality);
        }
    }

    @Override
    public String toString() {
        return type + "/" + subtype;
    }

    public static List<MediaType> parseAccept(String header) {
        List<MediaType> result = new ArrayList<>();
        if (header == null || header.isBlank()) {
            return result;
        }
        for (String entry : header.split(",")) {
            String candidate = entry.trim();
            if (!candidate.isEmpty()) {
                result.add(parse(candidate));
            }
        }
        return result;
    }

    /**
     * Parses a single media type the way the original server read acceptable media types, rejecting
     * entries it could not read.
     */
    private static MediaType parse(String value) {
        String content = value;
        Map<String, String> params = Map.of();
        int semicolon = value.indexOf(';');
        if (semicolon >= 0) {
            content = value.substring(0, semicolon);
            params = parseParameters(value.substring(semicolon + 1));
        }
        content = content.trim();
        String type;
        String subtype;
        int slash = content.indexOf('/');
        if (slash >= 0) {
            type = content.substring(0, slash).trim();
            subtype = content.substring(slash + 1).trim();
        } else {
            type = content;
            subtype = "*";
        }
        if (type.isEmpty() || subtype.isEmpty()) {
            throw new ApiException(400);
        }
        int quality = 1000;
        String q = params.get("q");
        if (q != null) {
            try {
                quality = (int) (Double.parseDouble(q.trim()) * 1000);
            } catch (NumberFormatException e) {
                throw new ApiException(400);
            }
        }
        return new MediaType(type.toLowerCase(Locale.ROOT), subtype.toLowerCase(Locale.ROOT), params, quality);
    }

    public static Comparator<MediaType> qualityComparator() {
        return (first, second) -> Integer.compare(second.quality(), first.quality());
    }

    /**
     * Specificity rank used for ordering media types: a concrete type is the most specific,
     * a subtype wildcard such as text/&#42; is less specific and a type wildcard the least.
     */
    public int rank() {
        if (isWildcardType()) {
            return 2;
        }
        return isWildcardSubtype() ? 1 : 0;
    }

}
