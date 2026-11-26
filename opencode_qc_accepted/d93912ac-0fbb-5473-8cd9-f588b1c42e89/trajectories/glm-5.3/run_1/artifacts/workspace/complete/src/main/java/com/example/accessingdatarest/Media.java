package com.example.accessingdatarest;

import java.nio.charset.Charset;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;

/**
 * Media type handling mirroring the original service: parsing that keeps the case of
 * parameter names, case-insensitive parameter lookups, quality values and the specificity
 * rules used for content negotiation.
 */
final class Media {

    /** Thrown for header values the original service refuses to parse. */
    static final class InvalidHeaderException extends RuntimeException {
        InvalidHeaderException(String message) {
            super(message);
        }
    }

    /**
     * Parameter names keep their original case; lookups on them are case-insensitive, but
     * removing the quality value only recognises the exact spelling "q" once the parameters
     * have been copied, exactly like the original service's parameter maps.
     */
    static final class Parameters {
        private final LinkedHashMap<String, String> values = new LinkedHashMap<>();

        void put(String rawName, String value) {
            String existing = findKey(rawName);
            if (existing != null) {
                values.remove(existing);
            }
            values.put(rawName, value);
        }

        private String findKey(String name) {
            String lower = name.toLowerCase(Locale.ROOT);
            for (String key : values.keySet()) {
                if (key.toLowerCase(Locale.ROOT).equals(lower)) {
                    return key;
                }
            }
            return null;
        }

        String get(String name) {
            String key = findKey(name);
            return key == null ? null : values.get(key);
        }

        boolean containsKey(String name) {
            return findKey(name) != null;
        }

        int size() {
            return values.size();
        }

        Set<Map.Entry<String, String>> entries() {
            return values.entrySet();
        }

        LinkedHashMap<String, String> plainCopy() {
            return new LinkedHashMap<>(values);
        }
    }

    /** A parsed media type; type and subtype are normalized to lower case. */
    static final class Type {
        final String type;
        final String subtype;
        final Parameters parameters;
        final Charset resolvedCharset;
        final boolean invalidCharset;

        Type(String type, String subtype, Parameters parameters, Charset resolvedCharset,
                boolean invalidCharset) {
            this.type = type;
            this.subtype = subtype;
            this.parameters = parameters;
            this.resolvedCharset = resolvedCharset;
            this.invalidCharset = invalidCharset;
        }

        boolean invalidCharset() {
            return invalidCharset;
        }

        String type() {
            return type;
        }

        String subtype() {
            return subtype;
        }

        /** The value of a named parameter, or null when it is absent. */
        String parameter(String name) {
            for (java.util.Map.Entry<String, String> entry : parameters.values.entrySet()) {
                if (entry.getKey().equals(name)) {
                    return entry.getValue();
                }
            }
            return null;
        }

        boolean isWildcardType() {
            return "*".equals(type);
        }

        boolean isWildcardSubtype() {
            return "*".equals(subtype) || subtype.startsWith("*+");
        }

        boolean isConcrete() {
            return !isWildcardType() && !isWildcardSubtype();
        }

        String charsetName() {
            return resolvedCharset == null ? null : resolvedCharset.name();
        }

        double quality() {
            String q = parameters.get("q");
            if (q == null) {
                return 1.0D;
            }
            try {
                double value = Double.parseDouble(q);
                return value < 0 ? 0 : (value > 1 ? 1 : value);
            } catch (NumberFormatException ex) {
                throw new InvalidHeaderException("Invalid quality value \"" + q + "\"");
            }
        }

        Type withQuality(Type other) {
            String q = other.parameters.get("q");
            if (q == null) {
                return this;
            }
            Parameters copy = new Parameters();
            for (Map.Entry<String, String> e : parameters.entries()) {
                copy.put(e.getKey(), e.getValue());
            }
            copy.put("q", q);
            return new Type(type, subtype, copy, resolvedCharset, invalidCharset);
        }

        /** Removes the quality value; only the exact spelling "q" is removed after the copy. */
        Type withoutQuality() {
            if (!parameters.containsKey("q")) {
                return this;
            }
            LinkedHashMap<String, String> copy = parameters.plainCopy();
            copy.remove("q");
            Parameters adjusted = new Parameters();
            for (Map.Entry<String, String> e : copy.entrySet()) {
                adjusted.put(e.getKey(), e.getValue());
            }
            return new Type(type, subtype, adjusted, resolvedCharset, invalidCharset);
        }

        boolean isCompatibleWith(Type other) {
            if (isWildcardType() || other.isWildcardType()) {
                return true;
            }
            if (!type.equals(other.type)) {
                return false;
            }
            if (subtype.equals(other.subtype)) {
                return true;
            }
            if (isWildcardSubtype() || other.isWildcardSubtype()) {
                String thisSuffix = subtypeSuffix();
                String otherSuffix = other.subtypeSuffix();
                if ("*".equals(subtype) || "*".equals(other.subtype)) {
                    return true;
                }
                if (isWildcardSubtype() && thisSuffix != null) {
                    return thisSuffix.equals(other.subtype) || thisSuffix.equals(otherSuffix);
                }
                if (other.isWildcardSubtype() && otherSuffix != null) {
                    return subtype.equals(otherSuffix) || otherSuffix.equals(thisSuffix);
                }
            }
            return false;
        }

        /** The part after the last plus of the subtype, or null when there is none. */
        String subtypeSuffix() {
            int index = subtype.lastIndexOf('+');
            return index < 0 ? null : subtype.substring(index + 1);
        }

        /** Mirrors the original service's MediaType.isMoreSpecific: quality wins first. */
        boolean isMoreSpecific(Type other) {
            if (quality() > other.quality()) {
                return true;
            }
            if (quality() < other.quality()) {
                return false;
            }
            if (isWildcardType()) {
                return false;
            }
            if (other.isWildcardType()) {
                return !isWildcardSubtype();
            }
            if (isWildcardSubtype() != other.isWildcardSubtype()) {
                return !isWildcardSubtype();
            }
            return type.equals(other.type) && subtype.equals(other.subtype)
                    && parameters.size() > other.parameters.size();
        }

        boolean isLessSpecific(Type other) {
            return other.isMoreSpecific(this);
        }

        @Override
        public String toString() {
            StringBuilder sb = new StringBuilder(type).append('/').append(subtype);
            for (Map.Entry<String, String> e : parameters.entries()) {
                sb.append(';').append(e.getKey()).append('=').append(e.getValue());
            }
            return sb.toString();
        }

        @Override
        public boolean equals(Object o) {
            if (this == o) {
                return true;
            }
            if (!(o instanceof Type other)) {
                return false;
            }
            return type.equalsIgnoreCase(other.type) && subtype.equalsIgnoreCase(other.subtype)
                    && parameters.size() == other.parameters.size()
                    && parameters.entries().stream().allMatch(e -> e.getValue() != null
                            && e.getValue().equalsIgnoreCase(other.parameters.get(e.getKey())));
        }

        @Override
        public int hashCode() {
            return type.toLowerCase(Locale.ROOT).hashCode() * 31 + subtype.toLowerCase(Locale.ROOT).hashCode();
        }
    }

    static final Type ALL = new Type("*", "*", new Parameters(), null, false);
    static final Type HAL_JSON = parse("application/hal+json");
    static final Type VND_HAL_JSON = parse("application/vnd.hal+json");
    static final Type JSON = parse("application/json");
    static final Type HAL_FORMS_JSON = parse("application/prs.hal-forms+json");
    static final Type COMPACT_JSON = parse("application/x-spring-data-compact+json");
    static final Type URI_LIST = parse("text/uri-list");
    static final Type ALPS_JSON = parse("application/alps+json");
    static final List<Type> REPOSITORY_PRODUCIBLE = List.of(HAL_JSON, VND_HAL_JSON, JSON, HAL_FORMS_JSON);

    /** The types the original service's profile controller can produce. */
    static final List<Type> PROFILE_PRODUCIBLE = List.of(
            parse("application/hal+json"),
            parse("application/vnd.hal+json"),
            parse("application/json"),
            parse("application/schema+json"),
            parse("application/json-patch+json"),
            parse("application/merge-patch+json"),
            parse("application/x-spring-data-verbose+json"),
            parse("application/x-spring-data-compact+json"),
            parse("application/prs.hal-forms+json"),
            parse("application/*+json"));

    /**
     * The types the original service's document converters can write an error document as:
     * the JSON converter's own type first, then the types the original service's data
     * support adds, then every JSON suffix type.
     */
    static final List<Type> ERROR_PRODUCIBLE = List.of(
            JSON,
            parse("application/hal+json"),
            parse("application/vnd.hal+json"),
            parse("application/schema+json"),
            parse("application/json-patch+json"),
            parse("application/merge-patch+json"),
            parse("application/x-spring-data-verbose+json"),
            parse("application/x-spring-data-compact+json"),
            parse("application/prs.hal-forms+json"),
            parse("application/*+json"));

    /** The types the ALPS document is written as. */
    static final List<Type> ALPS_STRING_PRODUCIBLE = List.of(ALPS_JSON, ALL);

    private Media() {
    }

    static Type parse(String value) {
        int semicolon = value.indexOf(';');
        String typeSubtype = (semicolon == -1 ? value : value.substring(0, semicolon)).trim();
        int slash = typeSubtype.indexOf('/');
        if (slash == -1) {
            throw new InvalidHeaderException("does not contain '/'");
        }
        String type = normalizedToken(typeSubtype.substring(0, slash).trim());
        String subtype = normalizedToken(typeSubtype.substring(slash + 1).trim());
        if ("*".equals(type) && !"*".equals(subtype)) {
            throw new InvalidHeaderException("wildcard type is legal only in '*/*'");
        }
        Parameters parameters = new Parameters();
        Charset charset = null;
        boolean invalidCharset = false;
        String rest = semicolon == -1 ? "" : value.substring(semicolon + 1);
        for (String part : rest.split(";")) {
            String trimmed = part.trim();
            if (trimmed.isEmpty()) {
                continue;
            }
            int eq = trimmed.indexOf('=');
            if (eq == -1) {
                // a parameter without a value is silently dropped
                checkToken(trimmed);
                continue;
            }
            String name = trimmed.substring(0, eq).trim();
            checkToken(name);
            String rawValue = trimmed.substring(eq + 1).trim();
            String value0 = unquote(rawValue);
            if (value0.isEmpty()) {
                throw new InvalidHeaderException("'value' must not be empty");
            }
            parameters.put(name, value0);
            if ("charset".equals(name)) {
                // a charset the platform does not know stays a parameter: the original
                // service fails the request for it only where the header is parsed
                try {
                    charset = Charset.forName(value0);
                } catch (IllegalArgumentException ex) {
                    charset = null;
                    invalidCharset = true;
                }
            }
        }
        if (parameters.containsKey("q")) {
            try {
                Double.parseDouble(parameters.get("q"));
            } catch (NumberFormatException ex) {
                throw new InvalidHeaderException("Invalid quality value");
            }
        }
        return new Type(type, subtype, parameters, charset, invalidCharset);
    }

    private static String normalizedToken(String raw) {
        if (raw.isEmpty()) {
            throw new InvalidHeaderException("must not be empty");
        }
        checkToken(raw);
        return raw.toLowerCase(Locale.ROOT);
    }

    private static String unquote(String value) {
        if (value.length() >= 2 && value.startsWith("\"") && value.endsWith("\"")) {
            return value.substring(1, value.length() - 1);
        }
        return value;
    }

    private static void checkToken(String raw) {
        if (raw.isEmpty()) {
            throw new InvalidHeaderException("must not be empty");
        }
        if (!isValidToken(raw)) {
            throw new InvalidHeaderException("Invalid token character in \"" + raw + "\"");
        }
    }

    private static boolean isValidToken(String token) {
        for (int i = 0; i < token.length(); i++) {
            char c = token.charAt(i);
            if (!Character.isLetterOrDigit(c) && "!#$%&'*+-.^_`|~".indexOf(c) < 0) {
                return false;
            }
        }
        return true;
    }

    /** Parses a comma separated header value; a null header yields an empty list. */
    static List<Type> parseTypes(String header) {
        List<Type> result = new ArrayList<>();
        if (header == null) {
            return result;
        }
        for (String part : splitByComma(header)) {
            String value = part.trim();
            if (value.isEmpty()) {
                continue;
            }
            Type type = parse(value);
            // an acceptable type naming an unknown charset fails the request outright
            if (type.invalidCharset()) {
                throw new InvalidHeaderException("Invalid charset name " + type.parameter("charset"));
            }
            result.add(type);
        }
        return result;
    }

    private static List<String> splitByComma(String header) {
        List<String> parts = new ArrayList<>();
        StringBuilder current = new StringBuilder();
        boolean quoted = false;
        char quote = 0;
        for (int i = 0; i < header.length(); i++) {
            char c = header.charAt(i);
            if (quoted) {
                current.append(c);
                if (c == quote) {
                    quoted = false;
                }
            } else if (c == '"' || c == '\'') {
                quoted = true;
                quote = c;
                current.append(c);
            } else if (c == ',') {
                parts.add(current.toString());
                current.setLength(0);
            } else {
                current.append(c);
            }
        }
        parts.add(current.toString());
        return parts;
    }
}
