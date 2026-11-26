package org.html2text.util;

import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A JSON value, parsed and serialised as the serde_json crate does it.
 *
 * <p>The parser gives the errors serde_json gives, with the same messages and
 * the same line and column (counted in bytes since the start of the line), and
 * the serialiser writes the compact form serde_json writes.
 */
public final class Json {
    private Json() {
    }

    /** A JSON value: null, a boolean, a number, a string, an array or an object. */
    public static final class Value {
        /** The kind of the value. */
        public enum Kind {
            /** The null value. */
            NULL,
            /** True or false. */
            BOOL,
            /** A number. */
            NUMBER,
            /** A string. */
            STRING,
            /** An array. */
            ARRAY,
            /** An object. */
            OBJECT
        }

        private final Kind kind;
        private final Object data;

        private Value(Kind kind, Object data) {
            this.kind = kind;
            this.data = data;
        }

        /** The null value. */
        public static Value nullValue() {
            return new Value(Kind.NULL, null);
        }

        /** A boolean value. */
        public static Value of(boolean b) {
            return new Value(Kind.BOOL, b);
        }

        /** A string value. */
        public static Value of(String s) {
            return new Value(Kind.STRING, s);
        }

        /** An array value. */
        public static Value of(List<Value> items) {
            return new Value(Kind.ARRAY, items);
        }

        /** An object value; the members keep the order they are given in. */
        public static Value of(Map<String, Value> members) {
            return new Value(Kind.OBJECT, members);
        }

        /** A number value. */
        static Value number(Number n) {
            return new Value(Kind.NUMBER, n);
        }

        /** The kind of this value. */
        public Kind kind() {
            return kind;
        }

        /** This value as a boolean, or null if it is not one. */
        public Boolean asBool() {
            return kind == Kind.BOOL ? (Boolean) data : null;
        }

        /** This value as a string, or null if it is not one. */
        public String asString() {
            return kind == Kind.STRING ? (String) data : null;
        }

        /** This value as a list, or null if it is not one. */
        @SuppressWarnings("unchecked")
        public List<Value> asArray() {
            return kind == Kind.ARRAY ? (List<Value>) data : null;
        }

        /** This value as an object, or null if it is not one. */
        @SuppressWarnings("unchecked")
        public Map<String, Value> asObject() {
            return kind == Kind.OBJECT ? (Map<String, Value>) data : null;
        }

        /** The member of this object with the given name, or null. */
        public Value get(String name) {
            Map<String, Value> members = asObject();
            return members == null ? null : members.get(name);
        }

        /**
         * This value as a non-negative integer, as serde_json's
         * {@code Value::as_u64}: only a number written without a fraction or
         * exponent and within the range of an unsigned 64-bit integer.
         */
        public Long asU64() {
            if (kind != Kind.NUMBER) {
                return null;
            }
            Number n = (Number) data;
            return n.asU64();
        }

        /** This value as a number, or null if it is not one. */
        public Number asNumber() {
            return kind == Kind.NUMBER ? (Number) data : null;
        }

        @Override
        public String toString() {
            return write(this);
        }
    }

    /** A JSON number: a positive integer, a negative integer or a double. */
    public interface Number {
        /** The value as an unsigned integer, or null if it is not one. */
        Long asU64();

        /** The value in the form serde_json writes it. */
        String serdeString();
    }

    /** A non-negative integer which fits in an unsigned 64 bit value. */
    record PosInt(long value) implements Number {
        @Override
        public Long asU64() {
            return value;
        }

        @Override
        public String serdeString() {
            return Long.toUnsignedString(value);
        }
    }

    /** A negative integer. */
    record NegInt(long value) implements Number {
        @Override
        public Long asU64() {
            return null;
        }

        @Override
        public String serdeString() {
            return Long.toString(value);
        }
    }

    /** A number with a fraction or exponent. */
    record Float(double value) implements Number {
        @Override
        public Long asU64() {
            return null;
        }

        @Override
        public String serdeString() {
            return formatDouble(value);
        }
    }

    /** An error raised while parsing JSON, with serde_json's message. */
    public static final class JsonException extends Exception {
        private final int line;
        private final int column;

        JsonException(String message, int line, int column) {
            super(message);
            this.line = line;
            this.column = column;
        }

        /** The error message as serde_json formats it. */
        public String serdeMessage() {
            return super.getMessage() + " at line " + line + " column " + column;
        }
    }

    /**
     * Parse a JSON document; the whole string must be one value.
     */
    public static Value parse(String text) throws JsonException {
        Parser p = new Parser(text);
        Value v = p.parseValue();
        p.endOfValue();
        return v;
    }

    private static final class Parser {
        private final String text;
        private int index;
        /** How many arrays and objects deep the parser may go. */
        private int depth;

        Parser(String text) {
            this.text = text;
        }

        private JsonException error(String message) {
            return new JsonException(message, line(), columnAt(index));
        }

        /**
         * The error at a character the parser has looked at but not
         * consumed, as serde_json reports it: the column counts it too.
         */
        private JsonException peekError(String message) {
            int at = Math.min(text.length(), index + 1);
            return new JsonException(message, line(), columnAt(at));
        }

        /** The line the parser is on, counting from one. */
        private int line() {
            int line = 1;
            for (int i = 0; i < index; i++) {
                if (text.charAt(i) == '\n') {
                    line++;
                }
            }
            return line;
        }

        /** The column of the given position, counting the bytes of the line. */
        private int columnAt(int at) {
            int startOfLine = 0;
            for (int i = 0; i < at; i++) {
                if (text.charAt(i) == '\n') {
                    startOfLine = i + 1;
                }
            }
            return at - startOfLine;
        }

        private boolean atEnd() {
            return index >= text.length();
        }

        private int peek() {
            return atEnd() ? 0 : text.charAt(index);
        }

        private void skipWhitespace() {
            while (!atEnd()) {
                char c = text.charAt(index);
                if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
                    index++;
                } else {
                    break;
                }
            }
        }

        private Value parseValue() throws JsonException {
            skipWhitespace();
            if (atEnd()) {
                throw peekError("EOF while parsing a value");
            }
            char c = text.charAt(index);
            switch (c) {
                case 'n':
                    parseIdent("null");
                    return Value.nullValue();
                case 't':
                    parseIdent("true");
                    return Value.of(true);
                case 'f':
                    parseIdent("false");
                    return Value.of(false);
                case '"':
                    return Value.of(parseString());
                case '[':
                    return parseArray();
                case '{':
                    return parseObject();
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
                    throw peekError("expected value");
            }
        }

        private void parseIdent(String ident) throws JsonException {
            for (int i = 0; i < ident.length(); i++) {
                if (atEnd()) {
                    throw error("EOF while parsing a value");
                }
                char c = text.charAt(index++);
                if (c != ident.charAt(i)) {
                    throw error("expected ident");
                }
            }
        }

        private Value parseArray() throws JsonException {
            if (++depth > 128) {
                throw error("recursion limit exceeded");
            }
            List<Value> items = new ArrayList<>();
            index++; // '['
            skipWhitespace();
            if (peek() == ']') {
                index++;
                depth--;
                return Value.of(items);
            }
            while (true) {
                if (atEnd()) {
                    throw peekError("EOF while parsing a list");
                }
                items.add(parseValue());
                skipWhitespace();
                if (atEnd()) {
                    throw peekError("EOF while parsing a list");
                }
                char c = text.charAt(index);
                if (c != ',' && c != ']') {
                    throw peekError("expected `,` or `]`");
                }
                index++;
                if (c == ']') {
                    break;
                }
                skipWhitespace();
                if (atEnd()) {
                    throw peekError("EOF while parsing a value");
                }
                if (text.charAt(index) == ']') {
                    throw peekError("trailing comma");
                }
            }
            depth--;
            return Value.of(items);
        }

        private Value parseObject() throws JsonException {
            if (++depth > 128) {
                throw error("recursion limit exceeded");
            }
            Map<String, Value> members = new LinkedHashMap<>();
            index++; // '{'
            skipWhitespace();
            if (peek() == '}') {
                index++;
                depth--;
                return Value.of(members);
            }
            while (true) {
                if (atEnd()) {
                    throw peekError("EOF while parsing an object");
                }
                if (text.charAt(index) != '"') {
                    throw peekError("key must be a string");
                }
                String key = parseString();
                skipWhitespace();
                if (atEnd()) {
                    throw peekError("EOF while parsing an object");
                }
                if (text.charAt(index) != ':') {
                    throw peekError("expected `:`");
                }
                index++;
                members.put(key, parseValue());
                skipWhitespace();
                if (atEnd()) {
                    throw peekError("EOF while parsing an object");
                }
                char c = text.charAt(index);
                if (c != ',' && c != '}') {
                    throw peekError("expected `,` or `}`");
                }
                index++;
                if (c == '}') {
                    break;
                }
                skipWhitespace();
                if (atEnd()) {
                    throw peekError("EOF while parsing a value");
                }
                if (text.charAt(index) == '}') {
                    throw peekError("trailing comma");
                }
            }
            depth--;
            return Value.of(members);
        }

        private String parseString() throws JsonException {
            index++; // opening quote
            StringBuilder sb = new StringBuilder();
            while (true) {
                if (atEnd()) {
                    throw error("EOF while parsing a string");
                }
                char c = text.charAt(index);
                if (c == '"') {
                    index++;
                    return sb.toString();
                }
                if (c == '\\') {
                    index++;
                    if (atEnd()) {
                        throw error("EOF while parsing a string");
                    }
                    char esc = text.charAt(index++);
                    switch (esc) {
                        case '"' -> sb.append('"');
                        case '\\' -> sb.append('\\');
                        case '/' -> sb.append('/');
                        case 'b' -> sb.append('\b');
                        case 'f' -> sb.append('\f');
                        case 'n' -> sb.append('\n');
                        case 'r' -> sb.append('\r');
                        case 't' -> sb.append('\t');
                        case 'u' -> {
                            int cp = hex4();
                            if (cp >= 0xD800 && cp <= 0xDBFF) {
                                // A leading surrogate must be followed by a
                                // trailing surrogate escape.
                                if (atEnd()) {
                                    throw error("EOF while parsing a string");
                                }
                                if (text.charAt(index++) != '\\') {
                                    throw error("unexpected end of hex escape");
                                }
                                if (atEnd()) {
                                    throw error("EOF while parsing a string");
                                }
                                if (text.charAt(index++) != 'u') {
                                    throw error("unexpected end of hex escape");
                                }
                                int low = hex4();
                                if (low < 0xDC00 || low > 0xDFFF) {
                                    throw error("lone leading surrogate in hex escape");
                                }
                                sb.appendCodePoint(((cp - 0xD800) << 10) + (low - 0xDC00)
                                        + 0x10000);
                            } else if (cp >= 0xDC00 && cp <= 0xDFFF) {
                                throw error("lone leading surrogate in hex escape");
                            } else {
                                sb.append((char) cp);
                            }
                        }
                        default -> throw error("invalid escape");
                    }
                    continue;
                }
                if (c < 0x20) {
                    throw error("control character (\\u0000-\\u001F) "
                            + "found while parsing a string");
                }
                sb.append(c);
                index++;
            }
        }

        private int hex4() throws JsonException {
            if (index + 4 > text.length()) {
                // The original moves to the end of the input before reporting
                // the end of the string.
                index = text.length();
                throw error("EOF while parsing a string");
            }
            int v = 0;
            int digits = 0;
            for (int i = 0; i < 4; i++) {
                int c = text.charAt(index++);
                int digit = Character.digit(c, 16);
                if (digit < 0) {
                    digits = -1;
                } else if (digits >= 0) {
                    digits = digit;
                    v = v * 16 + digit;
                }
            }
            if (digits < 0) {
                throw error("invalid escape");
            }
            return v;
        }

        private Value parseNumber() throws JsonException {
            int start = index;
            boolean negative = false;
            if (peek() == '-') {
                negative = true;
                index++;
            }
            // Integer part
            if (atEnd()) {
                throw peekError("EOF while parsing a value");
            }
            char c = text.charAt(index);
            if (c == '0') {
                index++;
                if (!atEnd()) {
                    char next = text.charAt(index);
                    if (next >= '0' && next <= '9') {
                        // There can be only one leading '0'.
                        throw peekError("invalid number");
                    }
                }
            } else if (c >= '1' && c <= '9') {
                while (!atEnd() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
                    index++;
                }
            } else {
                throw peekError("invalid number");
            }
            boolean isFloat = false;
            double fraction = 0;
            if (!atEnd() && text.charAt(index) == '.') {
                isFloat = true;
                index++;
                if (atEnd()) {
                    throw peekError("EOF while parsing a value");
                }
                if (text.charAt(index) < '0' || text.charAt(index) > '9') {
                    throw peekError("invalid number");
                }
                while (!atEnd() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
                    index++;
                }
            }
            if (!atEnd() && (text.charAt(index) == 'e' || text.charAt(index) == 'E')) {
                isFloat = true;
                index++;
                if (!atEnd() && (text.charAt(index) == '+' || text.charAt(index) == '-')) {
                    index++;
                }
                if (atEnd()) {
                    throw peekError("EOF while parsing a value");
                }
                if (text.charAt(index) < '0' || text.charAt(index) > '9') {
                    // The bad character is consumed before the error.
                    index++;
                    throw error("invalid number");
                }
                while (!atEnd() && text.charAt(index) >= '0' && text.charAt(index) <= '9') {
                    index++;
                }
            }
            String literal = text.substring(start, index);
            if (!isFloat) {
                try {
                    if (negative) {
                        return Value.number(new NegInt(Long.parseLong(literal)));
                    }
                    if (literal.length() <= 18) {
                        return Value.number(new PosInt(Long.parseLong(literal)));
                    }
                    // A long integer may not fit in a signed long, but the
                    // unsigned interpretation is still an integer.
                    java.math.BigInteger big = new java.math.BigInteger(literal);
                    if (big.bitLength() <= 64) {
                        return Value.number(new PosInt(big.longValue()));
                    }
                } catch (NumberFormatException e) {
                    // Fall through to the float path.
                }
            }
            double d = Double.parseDouble(literal);
            if (Double.isInfinite(d)) {
                throw error("number out of range");
            }
            return Value.number(new Float(d));
        }

        private void endOfValue() throws JsonException {
            skipWhitespace();
            if (!atEnd()) {
                throw peekError("trailing characters");
            }
        }
    }

    /**
     * Write a value in the compact form serde_json writes.
     */
    public static String write(Value v) {
        StringBuilder sb = new StringBuilder();
        writeTo(sb, v);
        return sb.toString();
    }

    private static void writeTo(StringBuilder sb, Value v) {
        switch (v.kind()) {
            case NULL -> sb.append("null");
            case BOOL -> sb.append(v.asBool() ? "true" : "false");
            case STRING -> writeString(sb, v.asString());
            case NUMBER -> sb.append(v.asNumber().serdeString());
            case ARRAY -> {
                sb.append('[');
                List<Value> items = v.asArray();
                for (int i = 0; i < items.size(); i++) {
                    if (i > 0) {
                        sb.append(',');
                    }
                    writeTo(sb, items.get(i));
                }
                sb.append(']');
            }
            case OBJECT -> {
                sb.append('{');
                Map<String, Value> members = v.asObject();
                boolean first = true;
                for (Map.Entry<String, Value> e : members.entrySet()) {
                    if (!first) {
                        sb.append(',');
                    }
                    first = false;
                    writeString(sb, e.getKey());
                    sb.append(':');
                    writeTo(sb, e.getValue());
                }
                sb.append('}');
            }
        }
    }

    /**
     * Format a double as serde_json does, with the Ryū "pretty" form.
     */
    public static String formatDouble(double value) {
        // Double.toString gives the shortest digits which round-trip.
        String s = Double.toString(value);
        boolean negative = s.charAt(0) == '-';
        if (negative) {
            s = s.substring(1);
        }
        int dot = s.indexOf('.');
        int expPos = s.indexOf('E');
        String mantissa = expPos < 0 ? s : s.substring(0, expPos);
        int e = expPos < 0 ? 0 : Integer.parseInt(s.substring(expPos + 1));
        String digits = mantissa.replace(".", "");
        // kk is where the decimal point sits, counted from the first digit of
        // the whole digit string.
        int kk = (dot < 0 ? mantissa.length() : dot) + e;
        // Strip leading zeros, moving the decimal point along.
        int lead = 0;
        while (lead < digits.length() - 1 && digits.charAt(lead) == '0') {
            lead++;
            kk--;
        }
        digits = digits.substring(lead);
        int end = digits.length();
        while (end > 1 && digits.charAt(end - 1) == '0') {
            end--;
        }
        digits = digits.substring(0, end);
        int n = digits.length();
        StringBuilder sb = new StringBuilder();
        if (negative) {
            sb.append('-');
        }
        if (kk <= 0 && kk > -5) {
            sb.append("0.");
            for (int i = 0; i < -kk; i++) {
                sb.append('0');
            }
            sb.append(digits);
        } else if (kk > 0 && kk <= 16) {
            if (kk >= n) {
                sb.append(digits);
                for (int i = 0; i < kk - n; i++) {
                    sb.append('0');
                }
                sb.append(".0");
            } else {
                sb.append(digits, 0, kk).append('.').append(digits.substring(kk));
            }
        } else {
            sb.append(digits.charAt(0));
            if (n > 1) {
                sb.append('.').append(digits, 1, n);
            }
            int e2 = kk - 1;
            if (e2 < 0) {
                sb.append('e').append(e2);
            } else {
                sb.append("e+").append(e2);
            }
        }
        return sb.toString();
    }

    private static void writeString(StringBuilder sb, String s) {
        sb.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"' -> sb.append("\\\"");
                case '\\' -> sb.append("\\\\");
                case '\b' -> sb.append("\\b");
                case '\f' -> sb.append("\\f");
                case '\n' -> sb.append("\\n");
                case '\r' -> sb.append("\\r");
                case '\t' -> sb.append("\\t");
                default -> {
                    if (c < 0x20) {
                        sb.append(String.format("\\u%04x", (int) c));
                    } else {
                        sb.append(c);
                    }
                }
            }
        }
        sb.append('"');
    }

    /** An object being built, in order. */
    public static final class ObjectBuilder {
        private final Map<String, Value> members = new LinkedHashMap<>();

        /** Add a member. */
        public ObjectBuilder put(String name, Value value) {
            members.put(name, value);
            return this;
        }

        /** Add a string member. */
        public ObjectBuilder put(String name, String value) {
            members.put(name, Value.of(value));
            return this;
        }

        /** Add an integer member. */
        public ObjectBuilder put(String name, long value) {
            members.put(name, Value.number(new PosInt(value)));
            return this;
        }

        /** The built object. */
        public Value build() {
            return Value.of(members);
        }
    }
}
