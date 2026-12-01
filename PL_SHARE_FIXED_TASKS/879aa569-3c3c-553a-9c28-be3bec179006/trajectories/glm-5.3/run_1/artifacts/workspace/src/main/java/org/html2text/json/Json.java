// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
//
// A JSON value, with parsing and serialisation matching the serde_json
// behaviour of the reference command: an ordered object (member order is
// insertion order), integers kept as u64/i64 and everything else as double,
// and the compact serialisation of serde_json::to_string.

package org.html2text.json;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * One JSON value, as serde_json's {@code Value} type. Objects preserve member
 * insertion order (serde_json's {@code preserve_order} feature); duplicate
 * members replace the earlier value but keep the earlier position.
 *
 * <p>Numbers are stored as serde_json stores them: an unsigned integer
 * ({@code Number::PosInt}, raw 64-bit pattern), a signed integer
 * ({@code Number::NegInt}) or a double. Parsing and error reporting follow
 * serde_json exactly, including byte-based error positions.
 */
public final class Json {
    /** The kind of a value. */
    public enum Kind {
        /** {@code null} */
        NULL,
        /** {@code true}/{@code false} */
        BOOL,
        /** An unsigned or signed integer. */
        INT,
        /** A floating point number. */
        FLOAT,
        /** A string. */
        STRING,
        /** An array. */
        ARRAY,
        /** An object. */
        OBJECT
    }

    /** Kind of this value. */
    public final Kind kind;

    // Payloads; exactly one is used, according to kind.
    private final boolean bool;
    private final boolean negative; // INT: true for a negative integer
    private final long integer;     // INT: u64 bits (positive) or i64 (negative)
    private final double real;
    private final String string;
    private final List<Json> array;
    private final List<String> names;
    private final List<Json> values;

    private Json(Kind kind, boolean bool, boolean negative, long integer, double real,
            String string, List<Json> array, List<String> names, List<Json> values) {
        this.kind = kind;
        this.bool = bool;
        this.negative = negative;
        this.integer = integer;
        this.real = real;
        this.string = string;
        this.array = array;
        this.names = names;
        this.values = values;
    }

    /** The JSON value {@code null}. */
    public static Json nullValue() {
        return new Json(Kind.NULL, false, false, 0, 0, null, null, null, null);
    }

    /** A boolean value. */
    public static Json of(boolean b) {
        return new Json(Kind.BOOL, b, false, 0, 0, null, null, null, null);
    }

    /** An unsigned integer value ({@code Number::PosInt}); {@code u} is the raw u64. */
    public static Json of(long u) {
        return new Json(Kind.INT, false, false, u, 0, null, null, null, null);
    }

    /** An integer value from a signed i64, as serde_json reads it. */
    public static Json ofSigned(long i) {
        if (i < 0) {
            return new Json(Kind.INT, false, true, -i, 0, null, null, null, null);
        }
        return new Json(Kind.INT, false, false, i, 0, null, null, null, null);
    }

    /** A floating point value ({@code Number::Float}). */
    public static Json of(double d) {
        return new Json(Kind.FLOAT, false, false, 0, d, null, null, null, null);
    }

    /** A string value. */
    public static Json of(String s) {
        return new Json(Kind.STRING, false, false, 0, 0, s, null, null, null);
    }

    /** An array value wrapping the given list (which is used as is). */
    public static Json newArray(List<Json> items) {
        return new Json(Kind.ARRAY, false, false, 0, 0, null, items, null, null);
    }

    /** An object value from parallel name and value lists (insertion order). */
    public static Json newObject(List<String> names, List<Json> values) {
        return new Json(Kind.OBJECT, false, false, 0, 0, null, null, names, values);
    }

    // --- Accessors -------------------------------------------------------

    /** Return true if this is {@code null}. */
    public boolean isNull() {
        return kind == Kind.NULL;
    }

    /** Return this value as a string, or null if it is not a string. */
    public String asString() {
        return kind == Kind.STRING ? string : null;
    }

    /** Return this value as a boolean, or null if it is not a boolean. */
    public Boolean asBool() {
        return kind == Kind.BOOL ? bool : null;
    }

    /** Return this value as a non-negative integer, or null if it is not one. */
    public Long asU64() {
        // serde_json's Value::as_u64: Some only for a positive integer.
        return kind == Kind.INT && !negative ? Long.valueOf(integer) : null;
    }

    /** Return the elements of this array, or null if this is not an array. */
    public List<Json> asArray() {
        return kind == Kind.ARRAY ? array : null;
    }

    /** Return the member names in insertion order, or null if not an object. */
    public List<String> memberNames() {
        return kind == Kind.OBJECT ? names : null;
    }

    /** Look up a member of this object; null if absent or not an object. */
    public Json get(String name) {
        if (kind != Kind.OBJECT) {
            return null;
        }
        for (int i = 0; i < names.size(); i++) {
            if (names.get(i).equals(name)) {
                return values.get(i);
            }
        }
        return null;
    }

    /** Set a member, keeping the position of an existing member (like IndexMap). */
    public void set(String name, Json value) {
        if (kind != Kind.OBJECT) {
            throw new IllegalStateException("set on non-object");
        }
        for (int i = 0; i < names.size(); i++) {
            if (names.get(i).equals(name)) {
                values.set(i, value);
                return;
            }
        }
        names.add(name);
        values.add(value);
    }

    /** Append to an array value. */
    public void push(Json value) {
        if (kind != Kind.ARRAY) {
            throw new IllegalStateException("push on non-array");
        }
        array.add(value);
    }

    // --- Display ---------------------------------------------------------

    /** The compact serialisation, as serde_json's {@code Value} Display/Debug. */
    public String display() {
        StringBuilder sb = new StringBuilder();
        writeValue(this, sb);
        return sb.toString();
    }

    @Override
    public String toString() {
        return display();
    }

    @Override
    public boolean equals(Object other) {
        if (this == other) {
            return true;
        }
        if (!(other instanceof Json)) {
            return false;
        }
        Json o = (Json) other;
        if (kind != o.kind) {
            return false;
        }
        switch (kind) {
            case NULL:
                return true;
            case BOOL:
                return bool == o.bool;
            case INT:
                return negative == o.negative && integer == o.integer;
            case FLOAT:
                return Double.doubleToLongBits(real) == Double.doubleToLongBits(o.real);
            case STRING:
                return string.equals(o.string);
            case ARRAY:
                return array.equals(o.array);
            case OBJECT:
                return names.equals(o.names) && values.equals(o.values);
            default:
                return false;
        }
    }

    @Override
    public int hashCode() {
        switch (kind) {
            case NULL:
                return 0;
            case BOOL:
                return Boolean.hashCode(bool);
            case INT:
                return 31 * Boolean.hashCode(negative) + Long.hashCode(integer);
            case FLOAT:
                return Double.hashCode(real);
            case STRING:
                return string.hashCode();
            case ARRAY:
                return array.hashCode();
            case OBJECT:
                return 31 * names.hashCode() + values.hashCode();
            default:
                return 0;
        }
    }

    // --- Serialisation ---------------------------------------------------

    /** Serialise a value compactly, escaping strings as serde_json does. */
    static void writeValue(Json v, StringBuilder sb) {
        switch (v.kind) {
            case NULL:
                sb.append("null");
                break;
            case BOOL:
                sb.append(v.bool ? "true" : "false");
                break;
            case INT:
                if (v.negative) {
                    sb.append('-');
                }
                sb.append(v.integer);
                break;
            case FLOAT:
                writeFloat(v.real, sb);
                break;
            case STRING:
                writeString(v.string, sb);
                break;
            case ARRAY:
                sb.append('[');
                for (int i = 0; i < v.array.size(); i++) {
                    if (i > 0) {
                        sb.append(',');
                    }
                    writeValue(v.array.get(i), sb);
                }
                sb.append(']');
                break;
            case OBJECT:
                sb.append('{');
                for (int i = 0; i < v.names.size(); i++) {
                    if (i > 0) {
                        sb.append(',');
                    }
                    writeString(v.names.get(i), sb);
                    sb.append(':');
                    writeValue(v.values.get(i), sb);
                }
                sb.append('}');
                break;
            default:
                throw new IllegalStateException();
        }
    }

    /** Serialise an f64 the way serde_json (ryu) does. */
    private static void writeFloat(double d, StringBuilder sb) {
        if (Double.isNaN(d) || Double.isInfinite(d)) {
            sb.append("null");
            return;
        }
        // serde_json uses ryu's shortest round-trip form; Java's
        // Double.toString is also shortest round-trip, but uses E for
        // exponents and writes e.g. "10.0" where ryu writes "10.0" too.
        sb.append(Double.toString(d).replace('E', 'e'));
    }

    /** Serialise a string with serde_json's escaping. */
    static void writeString(String s, StringBuilder sb) {
        sb.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"':
                    sb.append("\\\"");
                    break;
                case '\\':
                    sb.append("\\\\");
                    break;
                case '\b':
                    sb.append("\\b");
                    break;
                case '\f':
                    sb.append("\\f");
                    break;
                case '\n':
                    sb.append("\\n");
                    break;
                case '\r':
                    sb.append("\\r");
                    break;
                case '\t':
                    sb.append("\\t");
                    break;
                default:
                    if (c < 0x20) {
                        sb.append(String.format("\\u%04x", (int) c));
                    } else {
                        sb.append(c);
                    }
            }
        }
        sb.append('"');
    }

    // --- Parsing ---------------------------------------------------------

    /**
     * Parse a JSON document from a string, reporting errors with serde_json's
     * messages and byte positions. Trailing non-whitespace is an error.
     */
    public static Json parse(String input) {
        Parser p = new Parser(input.getBytes(StandardCharsets.UTF_8));
        Json value = p.parseValue(0);
        p.skipWhitespace();
        if (p.peek() >= 0) {
            throw p.peekError("trailing characters");
        }
        return value;
    }

    /** A parse error, with serde_json's message (ending "at line L column C"). */
    public static final class ParseError extends RuntimeException {
        /** The serde_json error message, without the position suffix. */
        public final String code;

        ParseError(String code, int line, int column) {
            super(code + " at line " + line + " column " + column);
            this.code = code;
        }
    }

    /** The position (line, column) of a byte index, as serde_json computes it. */
    private static int[] positionOf(byte[] slice, int index) {
        int line = 1;
        int startOfLine = 0;
        int limit = Math.min(index, slice.length);
        for (int i = 0; i < limit; i++) {
            if (slice[i] == '\n') {
                line++;
                startOfLine = i + 1;
            }
        }
        return new int[] { line, index - startOfLine };
    }

    /**
     * A JSON parser mirroring serde_json's {@code from_str} for values,
     * including its error codes and byte-based positions.
     */
    private static final class Parser {
        private final byte[] s;
        private int index; // byte index of the next byte to read

        Parser(byte[] s) {
            this.s = s;
        }

        // Error helpers. serde_json's "column" is the byte index after the
        // last consumed byte (the 1-based position of the byte which caused
        // the error); for errors at a peeked byte, the position of that byte.
        // A peeked position is capped at the input length.

        private ParseError error(String code) {
            int[] pos = positionOf(s, index);
            return new ParseError(code, pos[0], pos[1]);
        }

        private ParseError peekError(String code) {
            int[] pos = positionOf(s, Math.min(s.length, index + 1));
            return new ParseError(code, pos[0], pos[1]);
        }

        /** The byte at the index, or -1 at the end of input. */
        private int peek() {
            return index < s.length ? (s[index] & 0xff) : -1;
        }

        private void skipWhitespace() {
            while (index < s.length) {
                byte b = s[index];
                if (b == ' ' || b == '\n' || b == '\t' || b == '\r') {
                    index++;
                } else {
                    break;
                }
            }
        }

        Json parseValue(int depth) {
            skipWhitespace();
            int c = peek();
            // serde_json decrements its remaining depth (128) before parsing a
            // nested container, and reports the error at the bracket position;
            // a document nested 128 deep therefore fails.
            if ((c == '[' || c == '{') && depth >= 127) {
                throw peekError("recursion limit exceeded");
            }
            switch (c) {
                case '{':
                    index++;
                    return parseObject(depth + 1);
                case '[':
                    index++;
                    return parseArray(depth + 1);
                case '"':
                    return parseStringValue();
                case 'n':
                    return parseIdent("null") ? Json.nullValue() : null;
                case 't':
                    return parseIdent("true") ? Json.of(true) : null;
                case 'f':
                    return parseIdent("false") ? Json.of(false) : null;
                case '-':
                case '0':
                case '1':
                case '2':
                case '3':
                case '4':
                case '5':
                case '6':
                case '7':
                case '8':
                case '9':
                    return parseNumber();
                default:
                    if (c < 0) {
                        throw peekError("EOF while parsing a value");
                    }
                    throw peekError("expected value");
            }
        }

        /** Parse a literal, having peeked and matched its first character. */
        private boolean parseIdent(String ident) {
            index++; // the first character was peeked and matched
            for (int i = 1; i < ident.length(); i++) {
                if (index >= s.length) {
                    throw error("EOF while parsing a value");
                }
                int b = s[index++] & 0xff;
                if (b != ident.charAt(i)) {
                    throw error("expected ident");
                }
            }
            return true;
        }

        private Json parseObject(int depth) {
            List<String> names = new ArrayList<>();
            List<Json> values = new ArrayList<>();
            boolean first = true;
            while (true) {
                skipWhitespace();
                int c = peek();
                if (c < 0) {
                    throw peekError("EOF while parsing an object");
                }
                if (c == '}') {
                    index++;
                    return Json.newObject(names, values);
                }
                if (!first) {
                    if (c != ',') {
                        throw peekError("expected `,` or `}`");
                    }
                    index++;
                    skipWhitespace();
                    c = peek();
                }
                if (c == '}') {
                    throw peekError("trailing comma");
                }
                if (c < 0) {
                    throw peekError("EOF while parsing a value");
                }
                if (c != '"') {
                    throw peekError("key must be a string");
                }
                String name = parseStringValue().asString();
                skipWhitespace();
                c = peek();
                if (c < 0) {
                    throw peekError("EOF while parsing an object");
                }
                if (c != ':') {
                    throw peekError("expected `:`");
                }
                index++;
                Json value = parseValue(depth);
                boolean replaced = false;
                for (int i = 0; i < names.size(); i++) {
                    if (names.get(i).equals(name)) {
                        values.set(i, value);
                        replaced = true;
                        break;
                    }
                }
                if (!replaced) {
                    names.add(name);
                    values.add(value);
                }
                first = false;
            }
        }

        private Json parseArray(int depth) {
            List<Json> items = new ArrayList<>();
            boolean first = true;
            while (true) {
                skipWhitespace();
                int c = peek();
                if (first) {
                    if (c < 0) {
                        throw peekError("EOF while parsing a list");
                    }
                    if (c == ']') {
                        index++;
                        return Json.newArray(items);
                    }
                } else {
                    if (c < 0) {
                        throw peekError("EOF while parsing a list");
                    }
                    if (c == ']') {
                        index++;
                        return Json.newArray(items);
                    }
                    if (c != ',') {
                        throw peekError("expected `,` or `]`");
                    }
                    index++;
                    skipWhitespace();
                    c = peek();
                }
                if (c < 0) {
                    throw peekError("EOF while parsing a value");
                }
                items.add(parseValue(depth));
                first = false;
            }
        }

        private Json parseStringValue() {
            index++; // opening quote
            StringBuilder sb = new StringBuilder();
            while (true) {
                if (index >= s.length) {
                    throw error("EOF while parsing a string");
                }
                int b = s[index++] & 0xff;
                if (b == '"') {
                    return Json.of(sb.toString());
                }
                if (b == '\\') {
                    parseEscape(sb);
                    continue;
                }
                if (b < 0x20) {
                    throw error("control character (\\u0000-\\u001F) found while parsing a string");
                }
                appendUtf8(sb, b);
            }
        }

        /** Append one UTF-8 byte, decoding multi-byte sequences as they come. */
        private void appendUtf8(StringBuilder sb, int b) {
            if (b < 0x80) {
                sb.append((char) b);
                return;
            }
            if (b < 0xc0) {
                throw error("invalid unicode code point");
            }
            int needed;
            int cp;
            if (b < 0xe0) {
                needed = 1;
                cp = b & 0x1f;
            } else if (b < 0xf0) {
                needed = 2;
                cp = b & 0x0f;
            } else {
                needed = 3;
                cp = b & 0x07;
            }
            while (needed-- > 0) {
                if (index >= s.length) {
                    throw error("EOF while parsing a string");
                }
                int cont = s[index++] & 0xff;
                cp = (cp << 6) | (cont & 0x3f);
            }
            sb.appendCodePoint(cp);
        }

        private void parseEscape(StringBuilder sb) {
            if (index >= s.length) {
                throw error("EOF while parsing a string");
            }
            int b = s[index++] & 0xff;
            switch (b) {
                case '"':
                    sb.append('"');
                    return;
                case '\\':
                    sb.append('\\');
                    return;
                case '/':
                    sb.append('/');
                    return;
                case 'b':
                    sb.append('\b');
                    return;
                case 'f':
                    sb.append('\f');
                    return;
                case 'n':
                    sb.append('\n');
                    return;
                case 'r':
                    sb.append('\r');
                    return;
                case 't':
                    sb.append('\t');
                    return;
                case 'u':
                    int n = decodeHexEscape();
                    if (n >= 0xDC00 && n <= 0xDFFF) {
                        // A lone trailing surrogate.
                        throw error("lone leading surrogate in hex escape");
                    }
                    if (n >= 0xD800 && n <= 0xDBFF) {
                        // A leading surrogate must be followed by a trailing one.
                        if (index >= s.length) {
                            throw error("EOF while parsing a string");
                        }
                        if (peek() != '\\') {
                            throw peekError("unexpected end of hex escape");
                        }
                        index++;
                        if (index >= s.length) {
                            throw error("EOF while parsing a string");
                        }
                        if (peek() != 'u') {
                            throw peekError("unexpected end of hex escape");
                        }
                        index++;
                        int n2 = decodeHexEscape();
                        if (n2 < 0xDC00 || n2 > 0xDFFF) {
                            throw error("lone leading surrogate in hex escape");
                        }
                        sb.append((char) n);
                        sb.append((char) n2);
                    } else {
                        sb.append((char) n);
                    }
                    return;
                default:
                    throw error("invalid escape");
            }
        }

        /** Read four hex digits, as serde_json's chunked decode_hex_escape. */
        private int decodeHexEscape() {
            if (index + 4 > s.length) {
                // Reading the 4-byte chunk runs out of input.
                index = s.length;
                throw error("EOF while parsing a string");
            }
            int n = 0;
            boolean valid = true;
            for (int i = 0; i < 4; i++) {
                int c = s[index++] & 0xff;
                int d = Character.digit((char) c, 16);
                if (d < 0) {
                    valid = false;
                }
                n = (n << 4) | (d < 0 ? 0 : d);
            }
            if (!valid) {
                throw error("invalid escape");
            }
            return n;
        }

        private Json parseNumber() {
            boolean negative = false;
            if (peek() == '-') {
                negative = true;
                index++;
            }
            if (index >= s.length) {
                throw error("EOF while parsing a value");
            }
            int b = s[index++] & 0xff;
            if (b < '0' || b > '9') {
                throw error("invalid number");
            }
            long significand = 0;
            boolean overflow = false;
            int start = index - 1;
            if (b == '0') {
                if (peek() >= '0' && peek() <= '9') {
                    throw peekError("invalid number");
                }
            } else {
                significand = b - '0';
                while (peek() >= '0' && peek() <= '9') {
                    int digit = s[index++] - '0';
                    // serde_json's overflow! macro: a * 10 + b overflows
                    // u64::MAX when a >= u64::MAX / 10 and (a > u64::MAX / 10
                    // || b > u64::MAX % 10).
                    if (Long.compareUnsigned(significand, 0x1999999999999999L) >= 0
                            && (Long.compareUnsigned(significand, 0x1999999999999999L) > 0
                                    || digit > 5)) {
                        overflow = true;
                        while (peek() >= '0' && peek() <= '9') {
                            index++;
                        }
                        break;
                    }
                    significand = significand * 10 + digit;
                }
            }
            boolean isFloat = false;
            if (peek() == '.') {
                isFloat = true;
                index++;
                if (peek() < '0' || peek() > '9') {
                    throw peekError("invalid number");
                }
                while (peek() >= '0' && peek() <= '9') {
                    index++;
                }
            }
            if (peek() == 'e' || peek() == 'E') {
                isFloat = true;
                index++;
                if (peek() == '+' || peek() == '-') {
                    index++;
                }
                if (peek() < '0' || peek() > '9') {
                    throw peekError("invalid number");
                }
                while (peek() >= '0' && peek() <= '9') {
                    index++;
                }
            }
            if (isFloat || overflow) {
                String text = new String(s, start, index - start, StandardCharsets.US_ASCII);
                double d;
                try {
                    d = Double.parseDouble(text);
                } catch (NumberFormatException e) {
                    d = negative ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
                }
                if (Double.isInfinite(d)) {
                    throw error("number out of range");
                }
                return Json.of(negative ? -d : d);
            }
            if (negative) {
                // serde_json negates the significand as an i64; a value which
                // wraps to non-negative (including -0) becomes an f64.
                if (significand == 0 || Long.compareUnsigned(
                        significand, 0x8000000000000000L) >= 0) {
                    return Json.of(-(double) significand);
                }
                return Json.ofSigned(-significand);
            }
            // A positive integer which did not overflow is a u64, however
            // large, stored as its raw bits.
            return Json.of(significand);
        }
    }
}
