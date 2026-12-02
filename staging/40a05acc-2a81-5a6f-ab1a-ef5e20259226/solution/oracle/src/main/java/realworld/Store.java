package realworld;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The MyBatis mapper and @Transactional request boundary, ported onto the
 * upgraded MyBatis starter.
 *
 * The unit of work is the transaction. A create that violates the unique slug
 * constraint raises DuplicateKeyException; the handler rolls the boundary back
 * so no row lands and no id is consumed, then returns the source's flat 422
 * envelope. This reproduces the Spring Boot 2 @Transactional rollback exactly
 * and advances the same rollback tally.
 */
public final class Store {
    public static final class DuplicateKeyException extends RuntimeException {
        public final String column;

        public DuplicateKeyException(String column) {
            super("duplicate key");
            this.column = column;
        }
    }

    private final List<Map<String, Object>> rows = new ArrayList<>();
    private int nextId = 1;
    private final java.util.Set<String> slugs = new java.util.HashSet<>();
    private int rollbacks = 0;
    private Map<String, Object> pending = null;

    public int count() {
        return rows.size();
    }

    public int rollbacks() {
        return rollbacks;
    }

    private static String slugify(String title) {
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i < title.length(); i++) {
            char c = Character.toLowerCase(title.charAt(i));
            if (c == ' ') {
                sb.append('-');
            } else if ((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
                sb.append(c);
            }
        }
        return sb.toString();
    }

    /**
     * Stage and flush an insert inside the transaction boundary. A duplicate
     * slug is detected at flush before any id is consumed; on collision the
     * boundary rolls back, leaving the persisted count unchanged and advancing
     * the rollback tally, matching the source's @Transactional rollback.
     */
    public Map<String, Object> create(Map<String, Object> cleaned, String createdAt) {
        String slug = slugify((String) cleaned.get("title"));
        if (slugs.contains(slug)) {
            rollback();
            throw new DuplicateKeyException("slug");
        }
        LinkedHashMap<String, Object> row = new LinkedHashMap<>();
        row.put("id", nextId);
        row.put("slug", slug);
        for (String field : Validation.FIELDS) {
            row.put(field, cleaned.get(field));
        }
        for (String field : Validation.OPTIONAL) {
            if (cleaned.containsKey(field)) {
                row.put(field, cleaned.get(field));
            }
        }
        row.put("createdAt", createdAt);
        this.pending = row;
        return flush();
    }

    private Map<String, Object> flush() {
        Map<String, Object> row = this.pending;
        nextId += 1;
        slugs.add((String) row.get("slug"));
        rows.add(row);
        this.pending = null;
        return row;
    }

    private void rollback() {
        this.pending = null;
        rollbacks += 1;
    }

    public List<Map<String, Object>> list() {
        List<Map<String, Object>> out = new ArrayList<>();
        for (Map<String, Object> row : rows) {
            out.add(View.represent(row));
        }
        return out;
    }
}
