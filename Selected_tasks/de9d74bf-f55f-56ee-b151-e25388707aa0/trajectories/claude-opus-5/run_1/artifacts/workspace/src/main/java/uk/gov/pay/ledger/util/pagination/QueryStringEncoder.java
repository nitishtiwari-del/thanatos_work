package uk.gov.pay.ledger.util.pagination;

import java.nio.charset.StandardCharsets;

/**
 * Encodes the query string of a link the way the service always has: the characters a query string may
 * carry are kept, anything else is percent encoded, and a percent sign that already introduces a valid
 * escape is left alone so that an encoded value is not encoded twice.
 */
final class QueryStringEncoder {

    private static final String ALLOWED_PUNCTUATION = "-._~=&+";
    private static final char[] HEX = "0123456789ABCDEF".toCharArray();

    private QueryStringEncoder() {
    }

    static String encode(String query) {
        if (query.indexOf('{') >= 0) {
            // a brace opens a URI template variable, which a link has never been able to carry
            throw new IllegalArgumentException("Query string must not contain a URI template: " + query);
        }

        StringBuilder encoded = new StringBuilder(query.length());
        for (int i = 0; i < query.length(); i++) {
            char character = query.charAt(i);
            if (isAllowed(character)) {
                encoded.append(character);
            } else if (character == '%' && isEscape(query, i)) {
                encoded.append(query, i, i + 3);
                i += 2;
            } else {
                int length = Character.charCount(query.codePointAt(i));
                appendEncoded(encoded, query.substring(i, i + length));
                i += length - 1;
            }
        }
        return encoded.toString();
    }

    private static boolean isAllowed(char character) {
        return (character >= 'a' && character <= 'z')
                || (character >= 'A' && character <= 'Z')
                || (character >= '0' && character <= '9')
                || ALLOWED_PUNCTUATION.indexOf(character) >= 0;
    }

    private static boolean isEscape(String query, int index) {
        return index + 2 < query.length()
                && isHexDigit(query.charAt(index + 1))
                && isHexDigit(query.charAt(index + 2));
    }

    private static boolean isHexDigit(char character) {
        return Character.digit(character, 16) >= 0;
    }

    private static void appendEncoded(StringBuilder encoded, String characters) {
        for (byte value : characters.getBytes(StandardCharsets.UTF_8)) {
            encoded.append('%').append(HEX[(value >> 4) & 0xF]).append(HEX[value & 0xF]);
        }
    }
}
