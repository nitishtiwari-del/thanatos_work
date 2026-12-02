package realworld;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The MyBatis mapper and @Transactional request boundary, re-created offline.
 *
 * The in-process store stands in for the article table MyBatis 2.2 writes
 * through. The create path is wrapped in a transaction boundary: a duplicate
 * unique slug raises DuplicateKeyException, the controller maps it to a flat 422
 * envelope, and the transaction rolls back so the row count does not advance and
 * no id is consumed.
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
     * unique slug is detected before any id is consumed, mirroring the DB
     * constraint firing inside @Transactional; on collision the boundary rolls
     * back, so the persisted count is unchanged and the rollback tally advances.
     */
    public Map<String, Object> create(Map<String, Object> cleaned, String createdAt) {
        String slug = slugify((String) cleaned.get("title"));
        if (slugs.contains(slug)) {
            rollbacks += 1;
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
        nextId += 1;
        slugs.add(slug);
        rows.add(row);
        return row;
    }

    public List<Map<String, Object>> list() {
        List<Map<String, Object>> out = new ArrayList<>();
        for (Map<String, Object> row : rows) {
            out.add(View.represent(row));
        }
        return out;
    }
}
