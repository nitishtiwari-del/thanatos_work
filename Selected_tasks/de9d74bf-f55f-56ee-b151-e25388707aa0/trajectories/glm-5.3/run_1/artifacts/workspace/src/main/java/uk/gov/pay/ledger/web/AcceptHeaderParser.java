package uk.gov.pay.ledger.web;

import java.text.ParseException;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Parses Accept headers the way the original service's JAX-RS runtime does (Jersey's
 * HttpHeaderReader): each value is a comma separated list of media types, the parsed lists of all
 * values are concatenated, an empty result or an absent header means "any media type", and the
 * list is sorted by client quality descending then by specificity, both stable.
 */
public class AcceptHeaderParser {

    private static final MediaTypeValue WILDCARD = MediaTypeValue.of("*", "*");

    private AcceptHeaderParser() {
    }

    static List<MediaTypeValue> parse(List<String> headerValues) throws ParseException {
        List<MediaTypeValue> acceptable = new ArrayList<>();
        if (headerValues != null) {
            for (String headerValue : headerValues) {
                HeaderReader reader = new HeaderReader(headerValue);
                HeaderReader.Element element = reader.new Element();
                while (reader.hasNext()) {
                    acceptable.add(readAcceptableMediaType(element));
                    element.reset();
                    if (!reader.hasNext()) {
                        break;
                    }
                    reader.nextEvent(true);
                }
            }
        }
        if (acceptable.isEmpty()) {
            acceptable.add(WILDCARD);
        }
        acceptable.sort(AcceptHeaderParser::compareAcceptable);
        return acceptable;
    }

    /**
     * AcceptableMediaType.COMPARATOR: client quality descending, then the specificity of the
     * type, where a wildcard type is least specific and a wildcard subtype more specific than
     * none; both comparisons are stable in the sort.
     */
    private static int compareAcceptable(MediaTypeValue left, MediaTypeValue right) {
        int quality = Integer.compare(right.getQuality(), left.getQuality());
        if (quality != 0) {
            return quality;
        }
        return rank(left) - rank(right);
    }

    private static int rank(MediaTypeValue mediaType) {
        if (mediaType.isWildcardType()) {
            return 1;
        }
        if (mediaType.isWildcardSubtype()) {
            return 2;
        }
        return 3;
    }

    /**
     * AcceptableMediaType.valueOf: a type, optionally followed by a separator and a subtype
     * (no subtype means any), optionally followed by parameters; the q parameter is validated.
     */
    private static MediaTypeValue readAcceptableMediaType(HeaderReader.Element element) throws ParseException {
        element.hasNext();
        String type = element.nextToken();
        String subtype = "*";
        if (element.hasNextSeparator('/', false)) {
            element.next(false);
            subtype = element.nextToken();
        }
        Map<String, String> parameters = null;
        int quality = MediaTypeValue.DEFAULT_QUALITY;
        if (element.hasNext()) {
            parameters = element.readParameters();
            String qualityValue = parameters == null ? null : parameters.get("q");
            if (qualityValue != null) {
                quality = readQualityFactor(qualityValue);
            }
        }
        return new MediaTypeValue(type, subtype, parameters == null ? Map.of() : parameters, quality,
                MediaTypeValue.DEFAULT_QUALITY);
    }

    /**
     * Jersey HttpHeaderReader.readQualityFactor: between one and five characters, a decimal
     * numeral of one digit, optionally followed by a decimal point and up to three digits; a
     * leading decimal point reads as a whole part of zero, a value greater than one is an error,
     * and a numeral left after the decimal point of a whole one is returned as the point's
     * character (the original service's runtime does the same).
     */
    static int readQualityFactor(String value) throws ParseException {
        if (value == null || value.isEmpty()) {
            throw new ParseException("Quality value cannot be null or an empty String", 0);
        }
        int index = 0;
        int length = value.length();
        if (length > 5) {
            throw new ParseException("Quality value is greater than the maximum length, 5", 0);
        }
        char first = value.charAt(index++);
        char character = first;
        if (character == '0' || character == '1') {
            if (index == length) {
                return (character - '0') * 1000;
            }
            character = value.charAt(index++);
            if (character != '.') {
                throw new ParseException(
                        "Error parsing Quality value: a decimal place is expected rather than '" + character + "'",
                        index);
            }
            if (index == length) {
                return (character - '0') * 1000;
            }
        } else if (character == '.') {
            if (index == length) {
                throw new ParseException(
                        "Error parsing Quality value: a decimal numeral is expected after the decimal point", index);
            }
        } else {
            throw new ParseException(
                    "Error parsing Quality value: a decimal numeral '0' or '1' is expected rather than '" + character + "'",
                    index);
        }
        int quality = 0;
        int weight = 100;
        while (index < length) {
            character = value.charAt(index++);
            if (character < '0' || character > '9') {
                throw new ParseException(
                        "Error parsing Quality value: a decimal numeral is expected rather than '" + character + "'",
                        index);
            }
            quality += (character - '0') * weight;
            weight /= 10;
        }
        if (first == '1' && quality > 0) {
            throw new ParseException("The Quality value, " + value + ", is greater than 1", index);
        }
        return first == '1' ? 1000 : quality;
    }
}
