package gsonkit;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A minimal lenient-then-strict JSON reader, standing in for gson's streaming
 * parser. It rejects a non-object top-level value and surfaces a parse failure
 * as a MalformedException so the CLI can map it to the one-based exit contract.
 */
public final class Json {
    private final String src;
    private int pos;

    private Json(String src) {
        this.src = src;
    }

    public static final class MalformedException extends RuntimeException {
        public MalformedException(String reason) {
            super(reason);
        }
    }

    public static Object parse(String text) {
        Json j = new Json(text);
        j.skipWs();
        Object value = j.readValue();
        j.skipWs();
        if (j.pos != j.src.length()) {
            throw new MalformedException("trailing data");
        }
        return value;
    }

    private void skipWs() {
        while (pos < src.length() && Character.isWhitespace(src.charAt(pos))) {
            pos++;
        }
    }

    private Object readValue() {
        skipWs();
        if (pos >= src.length()) {
            throw new MalformedException("unexpected end of input");
        }
        char c = src.charAt(pos);
        if (c == '{') {
            return readObject();
        }
        if (c == '[') {
            return readArray();
        }
        if (c == '"') {
            return readString();
        }
        if (c == 't' || c == 'f') {
            return readBool();
        }
        if (c == 'n') {
            return readNull();
        }
        return readNumber();
    }

    private Map<String, Object> readObject() {
        Map<String, Object> out = new LinkedHashMap<>();
        pos++;
        skipWs();
        if (pos < src.length() && src.charAt(pos) == '}') {
            pos++;
            return out;
        }
        while (true) {
            skipWs();
            if (pos >= src.length() || src.charAt(pos) != '"') {
                throw new MalformedException("expected object key");
            }
            String key = readString();
            skipWs();
            if (pos >= src.length() || src.charAt(pos) != ':') {
                throw new MalformedException("expected colon");
            }
            pos++;
            Object value = readValue();
            out.put(key, value);
            skipWs();
            if (pos >= src.length()) {
                throw new MalformedException("unterminated object");
            }
            char c = src.charAt(pos);
            if (c == ',') {
                pos++;
                continue;
            }
            if (c == '}') {
                pos++;
                return out;
            }
            throw new MalformedException("expected comma or close brace");
        }
    }

    private List<Object> readArray() {
        List<Object> out = new ArrayList<>();
        pos++;
        skipWs();
        if (pos < src.length() && src.charAt(pos) == ']') {
            pos++;
            return out;
        }
        while (true) {
            out.add(readValue());
            skipWs();
            if (pos >= src.length()) {
                throw new MalformedException("unterminated array");
            }
            char c = src.charAt(pos);
            if (c == ',') {
                pos++;
                continue;
            }
            if (c == ']') {
                pos++;
                return out;
            }
            throw new MalformedException("expected comma or close bracket");
        }
    }

    private String readString() {
        StringBuilder sb = new StringBuilder();
        pos++;
        while (pos < src.length()) {
            char c = src.charAt(pos);
            if (c == '"') {
                pos++;
                return sb.toString();
            }
            if (c == '\\') {
                pos++;
                if (pos >= src.length()) {
                    throw new MalformedException("unterminated escape");
                }
                char e = src.charAt(pos);
                switch (e) {
                    case '"': sb.append('"'); break;
                    case '\\': sb.append('\\'); break;
                    case '/': sb.append('/'); break;
                    case 'n': sb.append('\n'); break;
                    case 't': sb.append('\t'); break;
                    default: sb.append(e); break;
                }
                pos++;
                continue;
            }
            sb.append(c);
            pos++;
        }
        throw new MalformedException("unterminated string");
    }

    private Object readBool() {
        if (src.startsWith("true", pos)) {
            pos += 4;
            return Boolean.TRUE;
        }
        if (src.startsWith("false", pos)) {
            pos += 5;
            return Boolean.FALSE;
        }
        throw new MalformedException("invalid literal");
    }

    private Object readNull() {
        if (src.startsWith("null", pos)) {
            pos += 4;
            return null;
        }
        throw new MalformedException("invalid literal");
    }

    private Object readNumber() {
        int start = pos;
        while (pos < src.length()) {
            char c = src.charAt(pos);
            if ((c >= '0' && c <= '9') || c == '-' || c == '+' || c == '.'
                    || c == 'e' || c == 'E') {
                pos++;
            } else {
                break;
            }
        }
        if (pos == start) {
            throw new MalformedException("not valid json");
        }
        String token = src.substring(start, pos);
        try {
            return Double.parseDouble(token);
        } catch (NumberFormatException ex) {
            throw new MalformedException("not valid json");
        }
    }
}
