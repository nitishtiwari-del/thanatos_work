package com.example.accessingdatarest;

import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

import io.vertx.ext.web.RoutingContext;

/**
 * The request parameters the original service reads: paging, sorting and search values,
 * together with the link addresses the responses refer to.
 */
final class Requests {

    /** The paging and sorting a collection request asks for. */
    record Pageable(int number, int size, List<PersonRepository.Ordering> orders, List<String> sorts) {
    }

    static final int MAX_SIZE = 1000;
    static final int DEFAULT_SIZE = 20;

    private static final List<String> SORTABLE = List.of("firstName", "lastName");

    private Requests() {
    }

    /**
     * True when the request carries a non-blank "Accept" header: the original service
     * returns a body on create, update and delete only then.
     */
    static boolean hasAccept(RoutingContext ctx) {
        String header = ctx.request().getHeader("Accept");
        return header != null && !header.isBlank();
    }

    /** The page request of a collection request, with the original service's defaults. */
    static Pageable pageable(RoutingContext ctx) {
        int page = integer(ctx, "page", 0);
        int size = integer(ctx, "size", DEFAULT_SIZE);
        if (size <= 0 || size > MAX_SIZE) {
            size = size > MAX_SIZE ? MAX_SIZE : DEFAULT_SIZE;
        }
        List<PersonRepository.Ordering> orders = new ArrayList<>();
        List<String> sorts = new ArrayList<>();
        for (Map.Entry<String, List<String>> entry : parameters(ctx).entrySet()) {
            if (!entry.getKey().equals("sort")) {
                continue;
            }
            for (String value : entry.getValue()) {
                PersonRepository.Ordering ordering = ordering(value);
                if (ordering != null) {
                    orders.add(ordering);
                    sorts.add(ordering.property() + "," + ordering.direction());
                }
            }
        }
        return new Pageable(Math.max(page, 0), size, orders, sorts);
    }

    /**
     * One requested ordering: the property name, a direction and the modifiers the original
     * service ignores; unknown entries are dropped.
     */
    private static PersonRepository.Ordering ordering(String value) {
        String property = null;
        String direction = "asc";
        for (String part : value.split(",")) {
            if (part.isBlank()) {
                continue;
            }
            if (property == null) {
                if (!SORTABLE.contains(part)) {
                    return null;
                }
                property = part;
                continue;
            }
            switch (part.toLowerCase()) {
                case "asc" -> direction = "asc";
                case "desc" -> direction = "desc";
                case "ignorecase", "nullsfirst", "nullslast" -> {
                    // ignored by the original service
                }
                default -> {
                    // a direction the original service does not know sorts upwards
                    direction = "asc";
                }
            }
        }
        if (property == null) {
            return null;
        }
        return new PersonRepository.Ordering(property, direction);
    }

    /** The value of a search parameter, or null when the request does not carry it. */
    static String searchParam(RoutingContext ctx, String name) {
        List<String> values = parameters(ctx).get(name);
        if (values == null || values.isEmpty()) {
            return null;
        }
        // a parameter the request repeats binds to no value at all
        return values.size() > 1 ? null : values.get(0);
    }

    /**
     * The query parameters of the request, decoded like the original server does and in the
     * order they appear in.
     */
    static Map<String, List<String>> parameters(RoutingContext ctx) {
        Map<String, List<String>> result = new LinkedHashMap<>();
        String query = queryOf(ctx);
        if (query == null || query.isEmpty()) {
            return result;
        }
        for (String part : query.split("&")) {
            if (part.isEmpty()) {
                continue;
            }
            int equals = part.indexOf('=');
            String name;
            String value;
            if (equals == -1) {
                name = part;
                value = "";
            } else {
                name = part.substring(0, equals);
                value = part.substring(equals + 1);
            }
            result.computeIfAbsent(decode(name), key -> new ArrayList<>()).add(decode(value));
        }
        return result;
    }

    private static String decode(String value) {
        try {
            return URLDecoder.decode(value.replace("+", "%2B"), StandardCharsets.UTF_8);
        } catch (IllegalArgumentException ex) {
            return value;
        }
    }

    private static int integer(RoutingContext ctx, String name, int fallback) {
        List<String> values = parameters(ctx).get(name);
        if (values == null || values.isEmpty()) {
            return fallback;
        }
        try {
            // the original service reads the first value a repeated parameter carries
            return Integer.parseInt(values.get(0));
        } catch (NumberFormatException ex) {
            return fallback;
        }
    }

    static String queryOf(RoutingContext ctx) {
        String uri = ctx.request().uri();
        int query = uri.indexOf('?');
        return query == -1 ? null : uri.substring(query + 1);
    }

    /**
     * The self link of a collection request: the query parameters the request carries that
     * the original service does not manage itself, followed by the page, the size and the
     * sort it did manage.
     */
    /**
     * The request's address without the extension a request may carry: the original
     * service routes on it and reports the address the same way.
     */
    static String pathWithoutExtension(RoutingContext ctx) {
        String uri = Service.pathOf(ctx);
        int dot = uri.lastIndexOf('.');
        if (dot == -1 || dot == uri.length() - 1 || uri.indexOf('/', dot) != -1) {
            return uri;
        }
        return uri.substring(0, dot);
    }

    static String selfLink(RoutingContext ctx, Pageable pageable) {
        return pageLink(ctx, pageable, pageable.number());
    }

    /**
     * A collection link for a page: the request's own parameters, in the order the
     * original service writes them, with the page number replaced.
     */
    static String pageLink(RoutingContext ctx, Pageable pageable, int number) {
        // the original service reports the request's own address, without any extension
        StringBuilder sb = new StringBuilder(Web.baseUri(ctx)).append(pathWithoutExtension(ctx));
        List<String> parts = new ArrayList<>();
        // the request's own parameters are kept as written, apart from the paging ones
        for (String part : rawParts(queryOf(ctx))) {
            String name = parameterName(part);
            if (name.equals("page") || name.equals("size") || name.equals("sort")) {
                continue;
            }
            parts.add(part);
        }
        parts.add("page=" + number);
        parts.add("size=" + pageable.size());
        // the orderings the page carries are written one parameter per run of a
        // direction, with the properties of the run joined together
        List<PersonRepository.Ordering> orders = pageable.orders();
        for (int i = 0; i < orders.size();) {
            StringBuilder group = new StringBuilder(orders.get(i).property());
            String direction = orders.get(i).direction();
            i++;
            while (i < orders.size() && orders.get(i).direction().equals(direction)) {
                group.append(",").append(orders.get(i).property());
                i++;
            }
            parts.add("sort=" + group + "," + direction);
        }
        return sb.append("?").append(String.join("&", parts)).toString();
    }

    /**
     * The self link of a search request: the request's query string with the parts that
     * carry no name dropped, kept as written.
     */
    static String selfHref(RoutingContext ctx) {
        String query = queryOf(ctx);
        String kept = keepParts(query);
        return Web.baseUri(ctx) + Service.pathOf(ctx) + (kept.isEmpty() ? "" : "?" + kept);
    }

    /** The parts of a query string, as the request wrote them. */
    private static List<String> rawParts(String query) {
        if (query == null || query.isEmpty()) {
            return List.of();
        }
        List<String> parts = new ArrayList<>();
        for (String part : query.split("&")) {
            if (!part.isEmpty()) {
                parts.add(part);
            }
        }
        return parts;
    }

    /** The name of one query parameter, as it appears in the request. */
    private static String parameterName(String part) {
        int equals = part.indexOf('=');
        String raw = equals == -1 ? part : part.substring(0, equals);
        try {
            return URLDecoder.decode(raw.replace("+", "%2B"), StandardCharsets.UTF_8);
        } catch (IllegalArgumentException ex) {
            return raw;
        }
    }

    private static String keepParts(String query) {
        if (query == null || query.isEmpty()) {
            return "";
        }
        List<String> kept = new ArrayList<>();
        for (String part : query.split("&")) {
            if (part.isEmpty() || part.startsWith("=")) {
                continue;
            }
            kept.add(part);
        }
        return String.join("&", kept);
    }
}
