package de.jonashackt.springbootvuejs.web;

import io.vertx.ext.web.RoutingContext;

import java.nio.ByteBuffer;
import java.nio.CharBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.charset.CharsetDecoder;
import java.nio.charset.CodingErrorAction;
import java.nio.charset.StandardCharsets;

/**
 * The two shapes of a request path: the raw path as it was sent, which error responses report,
 * and the decoded and normalized path, which endpoints are matched against.
 */
final class RequestPaths {

    private static final String DECODED_PATH = RequestPaths.class.getName() + ".decodedPath";

    private RequestPaths() {
    }

    static void storeDecodedPath(RoutingContext context, String decodedPath) {
        context.put(DECODED_PATH, decodedPath);
    }

    /** The decoded and normalized path of the request. */
    static String decodedPath(RoutingContext context) {
        return context.get(DECODED_PATH);
    }

    /** The path as it was sent, percent escapes and all. */
    static String rawPath(RoutingContext context) {
        return context.request().path();
    }

    /**
     * Percent-decodes a path as UTF-8.
     *
     * @throws IllegalArgumentException if an escape is incomplete or the bytes are not UTF-8
     */
    static String decode(String path) {
        if (path.indexOf('%') == -1) {
            return path;
        }
        ByteBuffer bytes = ByteBuffer.allocate(path.length());
        for (int i = 0; i < path.length(); i++) {
            char character = path.charAt(i);
            if (character == '%') {
                if (i + 2 >= path.length()) {
                    throw new IllegalArgumentException("Incomplete escape sequence in " + path);
                }
                int high = Character.digit(path.charAt(i + 1), 16);
                int low = Character.digit(path.charAt(i + 2), 16);
                if (high == -1 || low == -1) {
                    throw new IllegalArgumentException("Invalid escape sequence in " + path);
                }
                bytes.put((byte) ((high << 4) + low));
                i += 2;
            } else {
                bytes.put(String.valueOf(character).getBytes(StandardCharsets.UTF_8));
            }
        }
        bytes.flip();
        CharsetDecoder decoder = StandardCharsets.UTF_8.newDecoder()
                .onMalformedInput(CodingErrorAction.REPORT)
                .onUnmappableCharacter(CodingErrorAction.REPORT);
        try {
            CharBuffer decoded = decoder.decode(bytes);
            return decoded.toString();
        } catch (CharacterCodingException malformed) {
            throw new IllegalArgumentException("Path is not UTF-8 encoded: " + path, malformed);
        }
    }

    /**
     * Resolves {@code .} and {@code ..} segments.
     *
     * @throws IllegalArgumentException if the path climbs above the root
     */
    static String normalize(String path) {
        if (!path.contains(".")) {
            return path;
        }
        StringBuilder normalized = new StringBuilder();
        int depth = 0;
        boolean trailingSlash = path.endsWith("/") || path.endsWith("/.") || path.endsWith("/..");
        for (String segment : path.split("/", -1)) {
            if (segment.isEmpty() || segment.equals(".")) {
                continue;
            }
            if (segment.equals("..")) {
                if (depth == 0) {
                    throw new IllegalArgumentException("Path climbs above the root: " + path);
                }
                depth--;
                normalized.setLength(normalized.lastIndexOf("/"));
            } else {
                depth++;
                normalized.append('/').append(segment);
            }
        }
        if (trailingSlash || normalized.isEmpty()) {
            normalized.append('/');
        }
        return normalized.toString();
    }
}
