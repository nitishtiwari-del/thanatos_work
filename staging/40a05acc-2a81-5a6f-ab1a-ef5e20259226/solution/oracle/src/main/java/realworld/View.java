package realworld;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * The Jackson view model, ported to pin the Spring Boot 2 wire defaults the
 * upgraded Jackson would otherwise change.
 *
 * NON_NULL semantics: an absent optional column is OMITTED, never rendered as
 * null. The createdAt instant is pinned to UTC with a trailing Z and a fixed
 * millisecond width; Spring Boot 3's Jackson would render a +00:00 offset and a
 * variable fractional width, so the port formats the instant itself.
 */
public final class View {
    private View() {
    }

    /**
     * Render a stored row as the source serializer does: id and slug first, the
     * declared fields in order, an absent optional field OMITTED rather than
     * nulled, then the createdAt instant.
     */
    public static Map<String, Object> represent(Map<String, Object> row) {
        LinkedHashMap<String, Object> out = new LinkedHashMap<>();
        out.put("id", row.get("id"));
        out.put("slug", row.get("slug"));
        for (String field : Validation.FIELDS) {
            out.put(field, row.get(field));
        }
        for (String field : Validation.OPTIONAL) {
            if (row.containsKey(field)) {
                out.put(field, row.get(field));
            }
        }
        out.put("createdAt", row.get("createdAt"));
        return out;
    }

    /**
     * Normalise an epoch-millisecond instant to the Spring Boot 2 Jackson wire
     * form: UTC, trailing Z, fixed millisecond precision. The port pins this
     * rather than letting Boot 3's Jackson render +00:00 with a variable width.
     */
    public static String instant(long epochMillis) {
        java.time.Instant at = java.time.Instant.ofEpochMilli(epochMillis);
        java.time.format.DateTimeFormatter fmt = java.time.format.DateTimeFormatter
            .ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'")
            .withZone(java.time.ZoneOffset.UTC);
        return fmt.format(at);
    }
}
