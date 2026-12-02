package realworld;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A minimal JSON reader and writer over the standard library alone, identical in
 * behaviour to the source reader so parse failures and the emitted wire shape
 * match the source byte for byte. The writer renders maps in insertion order,
 * which is how the view model's keys reach the wire, and emits integers without
 * a trailing decimal.
 */
public final class Json {
    private final int[] cps;
    private int pos;

    private Json(String src) {
        this.cps = src.codePoints().toArray();
        this.pos = 0;
    }

    public static final class MalformedException extends RuntimeException {
        public MalformedException(String reason) {
            super(reason);
        }
    }

    public static Object parse(String text) {
        Json reader = new Json(text);
        reader.skipWs();
        Object value = reader.readValue();
        reader.skipWs();
        if (reader.pos != reader.cps.length) {
            throw new MalformedException("trailing content");
        }
        return value;
    }

    private Object readValue() {
        skipWs();
        if (pos >= cps.length) {
            throw new MalformedException("unexpected end");
        }
        int c = cps[pos];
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
        LinkedHashMap<String, Object> out = new LinkedHashMap<>();
        pos++;
        skipWs();
        if (pos < cps.length && cps[pos] == '}') {
            pos++;
            return out;
        }
        while (true) {
            skipWs();
            if (pos >= cps.length || cps[pos] != '"') {
                throw new MalformedException("expected key");
            }
            String key = readString();
            skipWs();
            if (pos >= cps.length || cps[pos] != ':') {
                throw new MalformedException("expected colon");
            }
            pos++;
            out.put(key, readValue());
            skipWs();
            if (pos >= cps.length) {
                throw new MalformedException("unterminated object");
            }
            int c = cps[pos];
            if (c == ',') {
                pos++;
                continue;
            }
            if (c == '}') {
                pos++;
                return out;
            }
            throw new MalformedException("expected comma or end");
        }
    }

    private List<Object> readArray() {
        List<Object> out = new ArrayList<>();
        pos++;
        skipWs();
        if (pos < cps.length && cps[pos] == ']') {
            pos++;
            return out;
        }
        while (true) {
            out.add(readValue());
            skipWs();
            if (pos >= cps.length) {
                throw new MalformedException("unterminated array");
            }
            int c = cps[pos];
            if (c == ',') {
                pos++;
                continue;
            }
            if (c == ']') {
                pos++;
                return out;
            }
            throw new MalformedException("expected comma or end");
        }
    }

    private String readString() {
        StringBuilder sb = new StringBuilder();
        pos++;
        while (pos < cps.length) {
            int c = cps[pos];
            if (c == '"') {
                pos++;
                return sb.toString();
            }
            if (c == '\\') {
                pos++;
                if (pos >= cps.length) {
                    throw new MalformedException("unterminated escape");
                }
                int e = cps[pos];
                switch (e) {
                    case '"': sb.append('"'); break;
                    case '\\': sb.append('\\'); break;
                    case '/': sb.append('/'); break;
                    case 'n': sb.append('\n'); break;
                    case 't': sb.append('\t'); break;
                    default: sb.appendCodePoint(e); break;
                }
                pos++;
                continue;
            }
            sb.appendCodePoint(c);
            pos++;
        }
        throw new MalformedException("unterminated string");
    }

    private Object readBool() {
        if (startsWith("true")) {
            pos += 4;
            return Boolean.TRUE;
        }
        if (startsWith("false")) {
            pos += 5;
            return Boolean.FALSE;
        }
        throw new MalformedException("invalid literal");
    }

    private Object readNull() {
        if (startsWith("null")) {
            pos += 4;
            return null;
        }
        throw new MalformedException("invalid literal");
    }

    private Object readNumber() {
        int start = pos;
        boolean isFloat = false;
        while (pos < cps.length) {
            int c = cps[pos];
            if (c >= '0' && c <= '9' || c == '-' || c == '+') {
                pos++;
            } else if (c == '.' || c == 'e' || c == 'E') {
                isFloat = true;
                pos++;
            } else {
                break;
            }
        }
        if (pos == start) {
            throw new MalformedException("not valid json");
        }
        StringBuilder token = new StringBuilder();
        for (int i = start; i < pos; i++) {
            token.appendCodePoint(cps[i]);
        }
        try {
            if (isFloat) {
                return Double.parseDouble(token.toString());
            }
            return Long.parseLong(token.toString());
        } catch (NumberFormatException ex) {
            throw new MalformedException("not valid json");
        }
    }

    private boolean startsWith(String literal) {
        int[] lit = literal.codePoints().toArray();
        if (pos + lit.length > cps.length) {
            return false;
        }
        for (int i = 0; i < lit.length; i++) {
            if (cps[pos + i] != lit[i]) {
                return false;
            }
        }
        return true;
    }

    private void skipWs() {
        while (pos < cps.length && Character.isWhitespace(cps[pos])) {
            pos++;
        }
    }

    @SuppressWarnings("unchecked")
    public static String write(Object value) {
        StringBuilder sb = new StringBuilder();
        writeValue(sb, value);
        return sb.toString();
    }

    @SuppressWarnings("unchecked")
    private static void writeValue(StringBuilder sb, Object value) {
        if (value == null) {
            sb.append("null");
        } else if (value instanceof Map) {
            sb.append('{');
            boolean first = true;
            for (Map.Entry<String, Object> entry : ((Map<String, Object>) value).entrySet()) {
                if (!first) {
                    sb.append(',');
                }
                first = false;
                sb.append(quote(entry.getKey())).append(':');
                writeValue(sb, entry.getValue());
            }
            sb.append('}');
        } else if (value instanceof List) {
            sb.append('[');
            boolean first = true;
            for (Object item : (List<Object>) value) {
                if (!first) {
                    sb.append(',');
                }
                first = false;
                writeValue(sb, item);
            }
            sb.append(']');
        } else if (value instanceof String) {
            sb.append(quote((String) value));
        } else if (value instanceof Boolean) {
            sb.append(value.toString());
        } else if (value instanceof Double) {
            sb.append(value.toString());
        } else {
            sb.append(value.toString());
        }
    }

    public static String quote(String s) {
        StringBuilder sb = new StringBuilder();
        sb.append('"');
        int i = 0;
        while (i < s.length()) {
            int c = s.codePointAt(i);
            if (c == '"' || c == '\\') {
                sb.append('\\').appendCodePoint(c);
            } else if (c == '\n') {
                sb.append("\\n");
            } else if (c == '\t') {
                sb.append("\\t");
            } else {
                sb.appendCodePoint(c);
            }
            i += Character.charCount(c);
        }
        sb.append('"');
        return sb.toString();
    }
}
