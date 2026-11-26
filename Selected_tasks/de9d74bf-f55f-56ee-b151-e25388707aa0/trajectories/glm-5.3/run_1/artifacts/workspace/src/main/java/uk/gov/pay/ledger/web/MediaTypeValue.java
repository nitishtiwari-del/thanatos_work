package uk.gov.pay.ledger.web;

import java.util.LinkedHashMap;
import java.util.Locale;
import java.util.Map;
import java.util.TreeMap;
import java.util.Objects;

/**
 * A media type as it appears in a Produces/Consumes annotation or in an Accept header, carrying
 * the parameters of its source and the client quality (q) or quality source (qs) values.
 */
public class MediaTypeValue {

    public static final int DEFAULT_QUALITY = 1000;

    private final String type;
    private final String subtype;
    private final Map<String, String> parameters;
    private final int quality;
    private final int qualitySource;

    public MediaTypeValue(String type, String subtype, Map<String, String> parameters, int quality, int qualitySource) {
        this.type = type;
        this.subtype = subtype;
        this.parameters = parameters;
        this.quality = quality;
        this.qualitySource = qualitySource;
    }

    public static MediaTypeValue of(String type, String subtype) {
        return new MediaTypeValue(type, subtype, Map.of(), DEFAULT_QUALITY, DEFAULT_QUALITY);
    }

    public String getType() {
        return type;
    }

    public String getSubtype() {
        return subtype;
    }

    public Map<String, String> getParameters() {
        return parameters;
    }

    public int getQuality() {
        return quality;
    }

    public int getQualitySource() {
        return qualitySource;
    }

    public boolean isWildcardType() {
        return "*".equals(type);
    }

    public boolean isWildcardSubtype() {
        return "*".equals(subtype);
    }

    public boolean isCompatible(MediaTypeValue other) {
        if (other == null) {
            return false;
        }
        if (isWildcardType() || other.isWildcardType()) {
            return true;
        }
        if (!type.equalsIgnoreCase(other.type)) {
            return false;
        }
        if (isWildcardSubtype() || other.isWildcardSubtype()) {
            return true;
        }
        return subtype.equalsIgnoreCase(other.subtype);
    }

    /**
     * Jersey MediaTypes.mostSpecific: the more concrete of two types, preferring the second argument
     * for wildcards or extra parameters.
     */
    public static MediaTypeValue mostSpecific(MediaTypeValue first, MediaTypeValue second) {
        if (first.isWildcardType() && !second.isWildcardType()) {
            return second;
        }
        if (first.isWildcardSubtype() && !second.isWildcardSubtype()) {
            return second;
        }
        if (second.parameters.size() > first.parameters.size()) {
            return second;
        }
        return first;
    }

    /**
     * The rank used by Jersey's MediaTypes.PARTIAL_ORDER_COMPARATOR: less specific types rank higher.
     */
    public int specificityRank() {
        return (isWildcardType() ? 2 : 0) | (isWildcardSubtype() ? 1 : 0);
    }

    /**
     * The media type without its quality parameters, as used when computing the response type.
     */
    public MediaTypeValue stripQualityParams() {
        if (parameters.isEmpty() || !(parameters.containsKey("q") || parameters.containsKey("qs"))) {
            return this;
        }
        Map<String, String> stripped = new LinkedHashMap<>();
        for (Map.Entry<String, String> entry : parameters.entrySet()) {
            if (!entry.getKey().equals("q") && !entry.getKey().equals("qs")) {
                stripped.put(entry.getKey(), entry.getValue());
            }
        }
        return new MediaTypeValue(type, subtype, stripped, quality, qualitySource);
    }

    /**
     * Renders the media type as a Content-Type header value the way the original service's
     * JAX-RS runtime does: the parameters in case-insensitive alphabetical order with lower
     * cased names, quoting values that are not tokens. The servlet container normalises the
     * character set of a JSON content type, so the value is rendered as parsed.
     */
    public String toContentType() {
        StringBuilder value = new StringBuilder(type).append('/').append(subtype);
        Map<String, String> ordered = new TreeMap<>(String.CASE_INSENSITIVE_ORDER);
        ordered.putAll(parameters);
        for (Map.Entry<String, String> entry : ordered.entrySet()) {
            value.append(';').append(entry.getKey()).append('=');
            appendQuotedIfNonToken(value, entry.getValue());
        }
        return value.toString();
    }

    private static void appendQuotedIfNonToken(StringBuilder value, String parameterValue) {
        if (isToken(parameterValue)) {
            value.append(parameterValue);
        } else {
            value.append('"').append(parameterValue.replace("\"", "\\\"")).append('"');
        }
    }

    private static boolean isToken(String value) {
        if (value.isEmpty()) {
            return false;
        }
        for (int i = 0; i < value.length(); i++) {
            if (!isTokenCharacter(value.charAt(i))) {
                return false;
            }
        }
        return true;
    }

    private static boolean isTokenCharacter(char character) {
        return Character.isLetterOrDigit(character) && character < 128
                || character == '!' || character == '#' || character == '$' || character == '%'
                || character == '&' || character == '\'' || character == '*' || character == '+'
                || character == '-' || character == '.' || character == '^' || character == '_'
                || character == '`' || character == '|' || character == '~';
    }

    @Override
    public boolean equals(Object o) {
        if (this == o) return true;
        if (o == null || getClass() != o.getClass()) return false;
        MediaTypeValue that = (MediaTypeValue) o;
        return type.equalsIgnoreCase(that.type)
                && subtype.equalsIgnoreCase(that.subtype)
                && parameters.equals(that.parameters);
    }

    @Override
    public int hashCode() {
        return Objects.hash(type.toLowerCase(Locale.ROOT), subtype.toLowerCase(Locale.ROOT), parameters);
    }

    @Override
    public String toString() {
        return toContentType();
    }
}
