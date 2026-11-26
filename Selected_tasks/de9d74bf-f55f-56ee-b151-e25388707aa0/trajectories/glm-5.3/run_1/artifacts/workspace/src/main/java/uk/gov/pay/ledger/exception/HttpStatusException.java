package uk.gov.pay.ledger.exception;

import java.util.Map;

/**
 * An exception translated into an HTTP response with its status and message, the way the original
 * service's runtime answers jakarta.ws.rs.WebApplicationException: with a message the response
 * carries the message, without one it carries the reason phrase of the status.
 */
public class HttpStatusException extends RuntimeException {

    private static final Map<Integer, String> REASON_PHRASES = Map.of(
            200, "OK",
            202, "Accepted",
            404, "Not Found",
            405, "Method Not Allowed",
            406, "Not Acceptable",
            415, "Unsupported Media Type",
            422, "Unprocessable Entity",
            500, "Internal Server Error",
            504, "Gateway Timeout");

    private final int status;

    public HttpStatusException() {
        this(500);
    }

    public HttpStatusException(int status) {
        super(reasonPhrase(status));
        this.status = status;
    }

    public HttpStatusException(String message, int status) {
        super(message);
        this.status = status;
    }

    public int getStatus() {
        return status;
    }

    private static String reasonPhrase(int status) {
        return "HTTP " + status + " " + REASON_PHRASES.getOrDefault(status, "");
    }
}
