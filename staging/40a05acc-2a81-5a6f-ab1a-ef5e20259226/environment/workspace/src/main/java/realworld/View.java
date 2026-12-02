package realworld;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * The Jackson view model, re-created with this app's Spring Boot 2 defaults.
 *
 * @JsonInclude(NON_NULL) semantics: an absent optional column is OMITTED, never
 * rendered as null. The createdAt instant is normalised to UTC with a trailing
 * Z and a fixed millisecond width, which is the Spring Boot 2 Jackson default
 * this app relies on and which Spring Boot 3's Jackson upgrade changes.
 */
public final class View {
    private View() {
    }

    /**
     * Render a stored row the way the serializer does: id and slug first, the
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
     * form: UTC, trailing Z, fixed millisecond precision. Boot 3 would render a
     * +00:00 offset and a variable fractional width.
     */
    public static String instant(long epochMillis) {
        java.time.Instant at = java.time.Instant.ofEpochMilli(epochMillis);
        java.time.format.DateTimeFormatter fmt = java.time.format.DateTimeFormatter
            .ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'")
            .withZone(java.time.ZoneOffset.UTC);
        return fmt.format(at);
    }
}
