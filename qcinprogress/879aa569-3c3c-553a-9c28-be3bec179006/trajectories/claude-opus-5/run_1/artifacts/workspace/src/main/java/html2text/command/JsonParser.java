// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.command;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A parser for JSON which reports the errors the command's protocol expects.
 *
 * <p>The messages and the line and column of an error are the ones the reference implementation
 * produces, which counts positions in bytes and reports the position just after the byte which
 * was read, or just after the byte which was looked at without reading it.
 */
final class JsonParser {

    /** A failure to parse JSON, with the message of the error. */
    static final class JsonException extends Exception {
        private static final long serialVersionUID = 1L;

        JsonException(String message) {
            super(message);
        }
    }

    /** The maximum nesting depth of arrays and objects. */
    private static final int RECURSION_LIMIT = 128;

    private final byte[] input;
    private int index;
    private int depth;

    private JsonParser(byte[] input) {
        this.input = input;
    }

    /**
     * Parses one JSON value, which must be the whole input.
     *
     * @param text the JSON text
     * @return the parsed value
     * @throws JsonException if the text is not one JSON value
     */
    static Json parse(String text) throws JsonException {
        JsonParser parser = new JsonParser(text.getBytes(StandardCharsets.UTF_8));
        Json value = parser.parseValue();
        parser.end();
        return value;
    }

    // ------------------------------------------------------------- the errors

    private JsonException error(String code) {
        return new JsonException(code + " at " + position(index));
    }

    private JsonException peekError(String code) {
        return new JsonException(code + " at " + position(Math.min(input.length, index + 1)));
    }

    private String position(int at) {
        int line = 1;
        int lineStart = 0;
        for (int i = 0; i < at; i++) {
            if (input[i] == '\n') {
                line++;
                lineStart = i + 1;
            }
        }
        return "line " + line + " column " + (at - lineStart);
    }

    // ------------------------------------------------------------- the parser

    private int peek() {
        return index < input.length ? input[index] & 0xFF : -1;
    }

    private int next() {
        int result = peek();
        if (result >= 0) {
            index++;
        }
        return result;
    }

    private int parseWhitespace() {
        while (index < input.length) {
            int c = input[index] & 0xFF;
            if (c == ' ' || c == '\n' || c == '\t' || c == '\r') {
                index++;
                continue;
            }
            return c;
        }
        return -1;
    }

    private void end() throws JsonException {
        if (parseWhitespace() >= 0) {
            throw peekError("trailing characters");
        }
    }

    private Json parseValue() throws JsonException {
        int peek = parseWhitespace();
        if (peek < 0) {
            throw peekError("EOF while parsing a value");
        }
        switch (peek) {
            case 'n':
                index++;
                parseIdent("ull");
                return Json.Null.INSTANCE;
            case 't':
                index++;
                parseIdent("rue");
                return new Json.Bool(true);
            case 'f':
                index++;
                parseIdent("alse");
                return new Json.Bool(false);
            case '-':
                index++;
                return parseInteger(false);
            case '"':
                index++;
                return new Json.Str(parseString());
            case '[':
                index++;
                return parseArray();
            case '{':
                index++;
                return parseObject();
            default:
                if (peek >= '0' && peek <= '9') {
                    return parseInteger(true);
                }
                throw peekError("expected value");
        }
    }

    private void parseIdent(String rest) throws JsonException {
        for (int i = 0; i < rest.length(); i++) {
            int c = next();
            if (c < 0) {
                throw error("EOF while parsing a value");
            }
            if (c != rest.charAt(i)) {
                throw error("expected ident");
            }
        }
    }

    private Json parseArray() throws JsonException {
        enter();
        List<Json> items = new ArrayList<>();
        boolean first = true;
        while (true) {
            int peek = parseWhitespace();
            if (peek < 0) {
                throw peekError("EOF while parsing a list");
            }
            if (peek == ']') {
                index++;
                leave();
                return new Json.Arr(items);
            }
            if (peek == ',' && !first) {
                index++;
                peek = parseWhitespace();
                if (peek < 0) {
                    throw peekError("EOF while parsing a value");
                }
                if (peek == ']') {
                    throw peekError("trailing comma");
                }
            } else if (!first) {
                throw peekError("expected `,` or `]`");
            }
            first = false;
            items.add(parseValue());
        }
    }

    private Json parseObject() throws JsonException {
        enter();
        Map<String, Json> members = new LinkedHashMap<>();
        boolean first = true;
        while (true) {
            int peek = parseWhitespace();
            if (peek < 0) {
                throw peekError("EOF while parsing an object");
            }
            if (peek == '}') {
                index++;
                leave();
                return new Json.Obj(members);
            }
            if (peek == ',' && !first) {
                index++;
                peek = parseWhitespace();
                if (peek < 0) {
                    throw peekError("EOF while parsing a value");
                }
            } else if (!first) {
                throw peekError("expected `,` or `}`");
            }
            first = false;
            if (peek == '}') {
                throw peekError("trailing comma");
            }
            if (peek != '"') {
                throw peekError("key must be a string");
            }
            index++;
            String key = parseString();
            int colon = parseWhitespace();
            if (colon < 0) {
                throw peekError("EOF while parsing an object");
            }
            if (colon != ':') {
                throw peekError("expected `:`");
            }
            index++;
            members.put(key, parseValue());
        }
    }

    private void enter() throws JsonException {
        depth++;
        if (depth > RECURSION_LIMIT) {
            throw error("recursion limit exceeded");
        }
    }

    private void leave() {
        depth--;
    }

    /** Parses the rest of a string after the opening quote. */
    private String parseString() throws JsonException {
        StringBuilder result = new StringBuilder();
        while (true) {
            int c = peek();
            if (c < 0) {
                index = input.length;
                throw error("EOF while parsing a string");
            }
            if (c == '"') {
                index++;
                return result.toString();
            }
            if (c == '\\') {
                index++;
                parseEscape(result);
                continue;
            }
            if (c < 0x20) {
                index++;
                throw error("control character (\\u0000-\\u001F) found while parsing a string");
            }
            // Any other byte is part of the UTF-8 encoding of a character.
            int start = index;
            while (index < input.length) {
                int b = input[index] & 0xFF;
                if (b == '"' || b == '\\' || b < 0x20) {
                    break;
                }
                index++;
            }
            result.append(new String(input, start, index - start, StandardCharsets.UTF_8));
        }
    }

    private void parseEscape(StringBuilder result) throws JsonException {
        int c = next();
        if (c < 0) {
            index = input.length;
            throw error("EOF while parsing a string");
        }
        switch (c) {
            case '"' -> result.append('"');
            case '\\' -> result.append('\\');
            case '/' -> result.append('/');
            case 'b' -> result.append('\b');
            case 'f' -> result.append('\f');
            case 'n' -> result.append('\n');
            case 'r' -> result.append('\r');
            case 't' -> result.append('\t');
            case 'u' -> parseUnicodeEscape(result);
            default -> throw error("invalid escape");
        }
    }

    private void parseUnicodeEscape(StringBuilder result) throws JsonException {
        int value = decodeHexEscape();
        if (value >= 0xDC00 && value <= 0xDFFF) {
            throw error("lone leading surrogate in hex escape");
        }
        if (value < 0xD800 || value > 0xDBFF) {
            result.append((char) value);
            return;
        }
        // A leading surrogate must be followed by another escape with a trailing surrogate.
        if (peek() != '\\') {
            throw peekError("unexpected end of hex escape");
        }
        index++;
        if (peek() != 'u') {
            throw peekError("unexpected end of hex escape");
        }
        index++;
        int second = decodeHexEscape();
        if (second < 0xDC00 || second > 0xDFFF) {
            throw error("lone leading surrogate in hex escape");
        }
        result.append((char) value);
        result.append((char) second);
    }

    private int decodeHexEscape() throws JsonException {
        if (index + 4 > input.length) {
            index = input.length;
            throw error("EOF while parsing a string");
        }
        int value = 0;
        boolean valid = true;
        for (int i = 0; i < 4; i++) {
            int digit = hexValue(input[index + i] & 0xFF);
            if (digit < 0) {
                valid = false;
            } else {
                value = value * 16 + digit;
            }
        }
        index += 4;
        if (!valid) {
            throw error("invalid escape");
        }
        return value;
    }

    private static int hexValue(int c) {
        if (c >= '0' && c <= '9') {
            return c - '0';
        }
        if (c >= 'a' && c <= 'f') {
            return c - 'a' + 10;
        }
        if (c >= 'A' && c <= 'F') {
            return c - 'A' + 10;
        }
        return -1;
    }

    /** Parses a number after any leading minus sign. */
    private Json parseInteger(boolean positive) throws JsonException {
        int start = positive ? index : index - 1;
        int c = next();
        if (c < 0) {
            throw error("EOF while parsing a value");
        }
        if (c == '0') {
            int peek = peek();
            if (peek >= '0' && peek <= '9') {
                throw peekError("invalid number");
            }
            return parseNumber(positive, 0, false, start);
        }
        if (c < '1' || c > '9') {
            throw error("invalid number");
        }
        long significand = c - '0';
        boolean overflow = false;
        while (true) {
            int peek = peek();
            if (peek < '0' || peek > '9') {
                return parseNumber(positive, significand, overflow, start);
            }
            index++;
            if (!overflow) {
                long digit = peek - '0';
                if (Long.compareUnsigned(significand, Long.divideUnsigned(-1L, 10)) > 0) {
                    overflow = true;
                } else {
                    long scaled = significand * 10;
                    if (Long.compareUnsigned(scaled, scaled + digit) > 0) {
                        overflow = true;
                    } else {
                        significand = scaled + digit;
                    }
                }
            }
        }
    }

    private Json parseNumber(boolean positive, long significand, boolean overflow, int start)
            throws JsonException {
        int peek = peek();
        if (peek == '.') {
            return parseDecimal(start);
        }
        if (peek == 'e' || peek == 'E') {
            return parseExponent(start);
        }
        if (overflow) {
            return makeFloat(start);
        }
        if (positive) {
            return new Json.Int(significand, false);
        }
        long negated = -significand;
        if (negated > 0) {
            // The value does not fit in a signed integer.
            return new Json.Float(-(double) significand);
        }
        return new Json.Int(negated, negated < 0);
    }

    private Json parseDecimal(int start) throws JsonException {
        index++;
        boolean atLeastOneDigit = false;
        while (true) {
            int peek = peek();
            if (peek < '0' || peek > '9') {
                break;
            }
            index++;
            atLeastOneDigit = true;
        }
        if (!atLeastOneDigit) {
            if (peek() >= 0) {
                throw peekError("invalid number");
            }
            throw error("EOF while parsing a value");
        }
        int peek = peek();
        if (peek == 'e' || peek == 'E') {
            return parseExponent(start);
        }
        return makeFloat(start);
    }

    private Json parseExponent(int start) throws JsonException {
        index++;
        int peek = peek();
        if (peek == '+' || peek == '-') {
            index++;
        }
        int c = next();
        if (c < '0' || c > '9') {
            throw error("invalid number");
        }
        while (true) {
            int digit = peek();
            if (digit < '0' || digit > '9') {
                break;
            }
            index++;
        }
        return makeFloat(start);
    }

    private Json makeFloat(int start) throws JsonException {
        String text = new String(input, start, index - start, StandardCharsets.UTF_8);
        double value = Double.parseDouble(text);
        if (!Double.isFinite(value)) {
            throw error("number out of range");
        }
        return new Json.Float(value);
    }
}
