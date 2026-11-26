package de.jonashackt.springbootvuejs.web;

import java.nio.charset.Charset;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * One media type of an {@code Accept} header or one media type an endpoint can produce.
 *
 * <p>Parsing, compatibility and precedence follow the rules the API has always applied: an
 * unparsable media type makes the whole {@code Accept} header unusable, quality values only
 * order the alternatives and never exclude them, and a wildcard is less specific than a
 * concrete type.
 */
final class MediaRange {

    static final MediaRange ALL = of("*", "*");
    static final MediaRange TEXT_HTML = of("text", "html");
    static final MediaRange APPLICATION_JSON = of("application", "json");
    static final MediaRange APPLICATION_JSON_SUFFIX = of("application", "*+json");

    /** Charsets Jackson can write JSON with - any other charset makes a JSON type unusable. */
    private static final List<String> JSON_CHARSETS =
            List.of("UTF-8", "UTF-16BE", "UTF-16LE", "UTF-32BE", "UTF-32LE");

    private final String type;
    private final String subtype;
    private final double quality;
    private final Map<String, String> parameters;

    private MediaRange(String type, String subtype, double quality, Map<String, String> parameters) {
        this.type = type;
        this.subtype = subtype;
        this.quality = quality;
        this.parameters = parameters;
    }

    static MediaRange of(String type, String subtype) {
        return new MediaRange(type, subtype, 1.0, Map.of());
    }

    static MediaRange parse(String value) {
        String text = value.trim();
        if (text.isEmpty()) {
            throw new UnparsableMediaTypeException(value);
        }
        if (text.equals("*")) {
            text = "*/*";
        }
        List<String> parts = splitUnquoted(text, ';');
        String fullType = parts.get(0).trim();
        int slash = fullType.indexOf('/');
        if (slash == -1 || slash == 0 || slash == fullType.length() - 1) {
            throw new UnparsableMediaTypeException(value);
        }
        String type = fullType.substring(0, slash).trim().toLowerCase(Locale.ROOT);
        String subtype = fullType.substring(slash + 1).trim().toLowerCase(Locale.ROOT);
        if (!isToken(type) || !isToken(subtype)) {
            throw new UnparsableMediaTypeException(value);
        }
        if (type.equals("*") && !subtype.equals("*")) {
            throw new UnparsableMediaTypeException(value);
        }
        double quality = 1.0;
        Map<String, String> parameters = new LinkedHashMap<>();
        for (String part : parts.subList(1, parts.size())) {
            String parameter = part.trim();
            if (parameter.isEmpty()) {
                continue;
            }
            int equals = parameter.indexOf('=');
            if (equals == -1) {
                throw new UnparsableMediaTypeException(value);
            }
            String name = parameter.substring(0, equals).trim();
            String parameterValue = parameter.substring(equals + 1).trim();
            if (name.equalsIgnoreCase("q")) {
                quality = parseQuality(value, parameterValue);
            } else {
                if (name.equalsIgnoreCase("charset")) {
                    validateCharset(value, unquote(parameterValue));
                }
                parameters.put(name, parameterValue);
            }
        }
        return new MediaRange(type, subtype, quality, parameters);
    }

    /** The number of media types an {@code Accept} header may name. */
    private static final int MAX_RANGES = 50;

    /** Parses an {@code Accept} header into its media types, most acceptable one first. */
    static List<MediaRange> parseAll(String header) {
        List<MediaRange> ranges = new ArrayList<>();
        if (header != null) {
            for (String token : splitUnquoted(header, ',')) {
                if (!token.trim().isEmpty()) {
                    if (ranges.size() == MAX_RANGES) {
                        throw new UnparsableMediaTypeException("More than " + MAX_RANGES
                                + " media types in '" + header + "'");
                    }
                    ranges.add(parse(token));
                }
            }
        }
        if (ranges.isEmpty()) {
            ranges.add(ALL);
        }
        sortByPrecedence(ranges);
        return ranges;
    }

    /**
     * Orders media types the way the API has always ordered them: wildcards last, then by
     * quality, then by the number of parameters. Types that cannot be compared keep their
     * relative order.
     */
    static void sortByPrecedence(List<MediaRange> ranges) {
        ranges.sort((left, right) -> {
            int bySpecificity = compareSpecificity(left, right);
            return bySpecificity != 0 ? bySpecificity : Double.compare(right.quality, left.quality);
        });
    }

    /**
     * The media types ordered by quality, the most acceptable one first, keeping the order of
     * media types of equal quality.
     */
    static List<MediaRange> byQuality(List<MediaRange> ranges) {
        List<MediaRange> ordered = new ArrayList<>(ranges);
        ordered.sort((left, right) -> Double.compare(right.quality, left.quality));
        return ordered;
    }

    private static int compareSpecificity(MediaRange left, MediaRange right) {
        if (left.isWildcardType() != right.isWildcardType()) {
            return left.isWildcardType() ? 1 : -1;
        }
        if (!left.type.equals(right.type)) {
            return 0;
        }
        if (left.isWildcardSubtype() != right.isWildcardSubtype()) {
            return left.isWildcardSubtype() ? 1 : -1;
        }
        if (!left.subtype.equals(right.subtype)) {
            return 0;
        }
        int byQuality = Double.compare(right.quality, left.quality);
        return byQuality != 0 ? byQuality : Integer.compare(right.parameters.size(), left.parameters.size());
    }

    boolean isWildcardType() {
        return type.equals("*");
    }

    boolean isWildcardSubtype() {
        return subtype.equals("*") || subtype.startsWith("*+");
    }

    boolean isConcrete() {
        return !isWildcardType() && !isWildcardSubtype();
    }

    private String subtypeSuffix() {
        int plus = subtype.lastIndexOf('+');
        return (plus != -1 && plus < subtype.length() - 1) ? subtype.substring(plus + 1) : null;
    }

    boolean isCompatibleWith(MediaRange other) {
        if (isWildcardType() || other.isWildcardType()) {
            return true;
        }
        if (!type.equals(other.type)) {
            return false;
        }
        if (subtype.equals(other.subtype)) {
            return true;
        }
        if (!isWildcardSubtype() && !other.isWildcardSubtype()) {
            return false;
        }
        if (subtype.equals("*") || other.subtype.equals("*")) {
            return true;
        }
        String suffix = subtypeSuffix();
        String otherSuffix = other.subtypeSuffix();
        if (isWildcardSubtype() && suffix != null) {
            return suffix.equals(otherSuffix) || suffix.equals(other.subtype);
        }
        return otherSuffix != null && otherSuffix.equals(suffix);
    }

    boolean equalsTypeAndSubtype(MediaRange other) {
        return type.equals(other.type) && subtype.equals(other.subtype);
    }

    /** Whether this media type is a range that covers the given concrete type. */
    boolean includes(MediaRange other) {
        if (isWildcardType()) {
            return true;
        }
        if (!type.equals(other.type)) {
            return false;
        }
        if (subtype.equals(other.subtype)) {
            return true;
        }
        if (!isWildcardSubtype()) {
            return false;
        }
        if (subtype.equals("*")) {
            return true;
        }
        String suffix = subtypeSuffix();
        return suffix != null && (suffix.equals(other.subtypeSuffix()) || suffix.equals(other.subtype));
    }

    /** The more specific of an accepted and a producible media type, as the API has always chosen it. */
    static MediaRange mostSpecific(MediaRange accepted, MediaRange producible) {
        MediaRange candidate = producible.withQuality(accepted.quality);
        return compareSpecificity(accepted, candidate) <= 0 ? accepted : candidate;
    }

    private MediaRange withQuality(double newQuality) {
        return new MediaRange(type, subtype, newQuality, parameters);
    }

    MediaRange withCharsetIfAbsent(String charset) {
        if (parameterIgnoreCase("charset") != null) {
            return this;
        }
        Map<String, String> withCharset = new LinkedHashMap<>(parameters);
        withCharset.put("charset", charset);
        return new MediaRange(type, subtype, quality, withCharset);
    }

    boolean isJson() {
        return isCompatibleWith(APPLICATION_JSON) || isCompatibleWith(APPLICATION_JSON_SUFFIX);
    }

    /** Whether JSON can be written with this media type's charset. */
    boolean hasWritableJsonCharset() {
        Charset charset = charset();
        return charset == null || JSON_CHARSETS.contains(charset.name());
    }

    Charset charset() {
        String charset = parameterIgnoreCase("charset");
        return charset == null ? null : Charset.forName(unquote(charset));
    }

    Charset charsetOrDefault(Charset fallback) {
        Charset charset = charset();
        return charset == null ? fallback : charset;
    }

    private String parameterIgnoreCase(String name) {
        for (Map.Entry<String, String> parameter : parameters.entrySet()) {
            if (parameter.getKey().equalsIgnoreCase(name)) {
                return parameter.getValue();
            }
        }
        return null;
    }

    /** The {@code Content-Type} header value, without the quality value. */
    String headerValue() {
        StringBuilder value = new StringBuilder(type).append('/').append(subtype);
        parameters.forEach((name, parameter) -> value.append(';').append(name).append('=')
                .append(name.equalsIgnoreCase("charset") ? unquote(parameter) : parameter));
        return value.toString();
    }

    @Override
    public String toString() {
        return headerValue();
    }

    private static double parseQuality(String mediaType, String value) {
        try {
            double quality = Double.parseDouble(unquote(value));
            if (quality < 0.0 || quality > 1.0) {
                throw new UnparsableMediaTypeException(mediaType);
            }
            return quality;
        } catch (NumberFormatException cause) {
            throw new UnparsableMediaTypeException(mediaType);
        }
    }

    private static void validateCharset(String mediaType, String charset) {
        try {
            Charset.forName(charset);
        } catch (RuntimeException cause) {
            throw new UnparsableMediaTypeException(mediaType);
        }
    }

    private static String unquote(String value) {
        return value.length() > 1 && value.startsWith("\"") && value.endsWith("\"")
                ? value.substring(1, value.length() - 1)
                : value;
    }

    private static boolean isToken(String value) {
        if (value.isEmpty()) {
            return false;
        }
        for (int i = 0; i < value.length(); i++) {
            char character = value.charAt(i);
            if (character <= ' ' || character >= 127 || "()<>@,;:\\\"/[]?={}".indexOf(character) != -1) {
                return false;
            }
        }
        return true;
    }

    private static List<String> splitUnquoted(String value, char separator) {
        List<String> parts = new ArrayList<>();
        boolean quoted = false;
        int start = 0;
        for (int i = 0; i < value.length(); i++) {
            char character = value.charAt(i);
            if (character == '"') {
                quoted = !quoted;
            } else if (character == separator && !quoted) {
                parts.add(value.substring(start, i));
                start = i + 1;
            }
        }
        parts.add(value.substring(start));
        return parts;
    }

    /** Signals an {@code Accept} header value that cannot be parsed. */
    static final class UnparsableMediaTypeException extends RuntimeException {
        UnparsableMediaTypeException(String mediaType) {
            super("Invalid media type \"" + mediaType + "\"");
        }
    }
}
