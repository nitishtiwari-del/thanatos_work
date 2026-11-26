package de.jonashackt.springbootvuejs.web;

import io.vertx.core.http.HttpHeaders;
import io.vertx.core.http.HttpServerRequest;

import java.util.Locale;

/** What the {@code Content-Type} of a request says about its body. */
final class RequestBodies {

    private static final String MULTIPART_FORM_DATA = "multipart/form-data";
    private static final String BOUNDARY = "boundary=";

    private RequestBodies() {
    }

    /**
     * Whether the request announces a multipart body that cannot be read, because it names no
     * boundary. Such a request is answered with {@code 500}, whatever its path and method are.
     */
    static boolean announcesUnreadableMultipart(HttpServerRequest request) {
        String contentType = request.getHeader(HttpHeaders.CONTENT_TYPE);
        if (contentType == null) {
            return false;
        }
        String[] parts = contentType.toLowerCase(Locale.ROOT).split(";");
        if (!parts[0].trim().equals(MULTIPART_FORM_DATA)) {
            return false;
        }
        for (int i = 1; i < parts.length; i++) {
            String parameter = parts[i].trim();
            if (parameter.startsWith(BOUNDARY) && parameter.length() > BOUNDARY.length()) {
                return false;
            }
        }
        return true;
    }
}
