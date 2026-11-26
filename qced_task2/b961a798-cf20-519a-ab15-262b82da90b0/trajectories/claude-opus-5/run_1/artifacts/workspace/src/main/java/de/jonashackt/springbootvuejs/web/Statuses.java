package de.jonashackt.springbootvuejs.web;

import java.util.Map;

/** The reason phrases the API reports in its error responses. */
final class Statuses {

    private static final Map<Integer, String> REASONS = Map.of(
            400, "Bad Request",
            401, "Unauthorized",
            403, "Forbidden",
            404, "Not Found",
            405, "Method Not Allowed",
            406, "Not Acceptable",
            500, "Internal Server Error");

    private Statuses() {
    }

    static String reason(int status) {
        return REASONS.getOrDefault(status, "Error");
    }
}
