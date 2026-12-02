package realworld;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Bean-validation layer re-created faithfully and offline.
 *
 * The field declaration order here is the observable contract of the error
 * envelope: Spring Boot 2.6 with javax validation keys the errors object in
 * THIS order, never in request-body order.
 */
public final class Validation {
    // Declaration order is load-bearing: the error envelope follows THIS order.
    public static final String[] FIELDS = {"title", "body", "taglist"};
    public static final String[] OPTIONAL = {"description"};

    private Validation() {
    }

    public static final class ValidationError extends RuntimeException {
        public final Map<String, List<String>> errors;

        public ValidationError(Map<String, List<String>> errors) {
            super("validation failed");
            this.errors = errors;
        }
    }

    private static List<String> checkTitle(Object value) {
        List<String> msgs = new ArrayList<>();
        if (!(value instanceof String) || ((String) value).isEmpty()) {
            msgs.add("can't be blank");
        } else if (((String) value).length() > 50) {
            msgs.add("is too long (maximum is 50 characters)");
        }
        return msgs;
    }

    private static List<String> checkBody(Object value) {
        List<String> msgs = new ArrayList<>();
        if (!(value instanceof String) || ((String) value).isEmpty()) {
            msgs.add("can't be blank");
        }
        return msgs;
    }

    private static List<String> checkTaglist(Object value) {
        List<String> msgs = new ArrayList<>();
        if (!(value instanceof List)) {
            msgs.add("must be a list");
        } else {
            for (Object item : (List<?>) value) {
                if (!(item instanceof String)) {
                    msgs.add("each tag must be a string");
                    break;
                }
            }
        }
        return msgs;
    }

    private static List<String> check(String field, Object value) {
        switch (field) {
            case "title":
                return checkTitle(value);
            case "body":
                return checkBody(value);
            case "taglist":
                return checkTaglist(value);
            default:
                return new ArrayList<>();
        }
    }

    /**
     * Validate a create body the Spring Boot 2.6 way: errors assembled in field
     * DECLARATION order, a missing required field reported as blank, a present
     * field run through its bound constraints. A jakarta ConstraintViolation
     * iteration would key them in engine order instead.
     */
    public static Map<String, Object> validateCreate(Map<String, Object> body) {
        LinkedHashMap<String, List<String>> errors = new LinkedHashMap<>();
        for (String field : FIELDS) {
            if (!body.containsKey(field)) {
                List<String> blank = new ArrayList<>();
                blank.add("can't be blank");
                errors.put(field, blank);
                continue;
            }
            List<String> msgs = check(field, body.get(field));
            if (!msgs.isEmpty()) {
                errors.put(field, msgs);
            }
        }
        if (!errors.isEmpty()) {
            Map<String, List<String>> out = new LinkedHashMap<>(errors);
            throw new ValidationError(out);
        }

        LinkedHashMap<String, Object> cleaned = new LinkedHashMap<>();
        for (String field : FIELDS) {
            cleaned.put(field, body.get(field));
        }
        // An optional field that is absent is OMITTED downstream, never nulled.
        for (String field : OPTIONAL) {
            if (body.containsKey(field) && body.get(field) instanceof String) {
                cleaned.put(field, body.get(field));
            }
        }
        return cleaned;
    }
}
