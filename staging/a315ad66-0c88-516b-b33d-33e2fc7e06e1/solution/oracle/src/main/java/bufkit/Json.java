package bufkit;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A minimal JSON reader standing in for the buffer-decode front end. It rejects
 * a non-object top-level value and surfaces a parse failure as a
 * MalformedException so the CLI can map it to the one-based exit contract.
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
        Json j = new Json(text);
        j.skipWs();
        Object value = j.readValue();
        j.skipWs();
        if (j.pos != j.cps.length) {
            throw new MalformedException("trailing data");
        }
        return value;
    }

    private void skipWs() {
        while (pos < cps.length && Character.isWhitespace(cps[pos])) {
            pos++;
        }
    }

    private Object readValue() {
        skipWs();
        if (pos >= cps.length) {
            throw new MalformedException("unexpected end of input");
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
        Map<String, Object> out = new LinkedHashMap<>();
        pos++;
        skipWs();
        if (pos < cps.length && cps[pos] == '}') {
            pos++;
            return out;
        }
        while (true) {
            skipWs();
            if (pos >= cps.length || cps[pos] != '"') {
                throw new MalformedException("expected object key");
            }
            String key = readString();
            skipWs();
            if (pos >= cps.length || cps[pos] != ':') {
                throw new MalformedException("expected colon");
            }
            pos++;
            Object value = readValue();
            out.put(key, value);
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
            throw new MalformedException("expected comma or close brace");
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
            throw new MalformedException("expected comma or close bracket");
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
        while (pos < cps.length) {
            int c = cps[pos];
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
        StringBuilder token = new StringBuilder();
        for (int i = start; i < pos; i++) {
            token.appendCodePoint(cps[i]);
        }
        try {
            return Double.parseDouble(token.toString());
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
}
