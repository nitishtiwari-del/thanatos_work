package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/**
 * Content negotiation as performed by the original service: the producible media types of
 * each endpoint, the accept header of the request, and the "Accept" header a 406 response
 * reports.
 */
final class Negotiation {

    /** The response media type could be determined. */
    record Selected(Media.Type type) {
    }

    /** No acceptable media type; the original service reports the producible ones. */
    record NotAcceptable(List<Media.Type> producible) {
    }

    /** Acceptable, but no concrete media type resulted: the original service fails to write. */
    record NotWritable(List<Media.Type> producible) {
    }

    /**
     * Acceptable and concrete, but of a kind the original service has no renderer for:
     * it reports the two types it can render the document as.
     */
    record NotRenderable(List<Media.Type> producible) {
    }

    private Negotiation() {
    }

    /**
     * Selects the response media type: every acceptable type is paired with every producible
     * one, the most specific match of each pair is collected, and the first concrete entry
     * after sorting by specificity wins. An empty acceptable list behaves like the wildcard
     * type.
     */
    static Object select(List<Media.Type> acceptable, List<Media.Type> producible) {
        return select(acceptable, producible, type -> true);
    }

    /**
     * Selects the response media type the way the original service does: the types a
     * renderer can actually write are preferred, and a list of acceptable types that
     * names only types without a renderer is reported as such.
     */
    static Object select(List<Media.Type> acceptable, List<Media.Type> producible,
            java.util.function.Predicate<Media.Type> renderable) {
        List<Media.Type> acceptableTypes = acceptable.isEmpty() ? List.of(Media.ALL) : acceptable;
        List<Media.Type> toUse = new ArrayList<>();
        for (Media.Type accept : acceptableTypes) {
            for (Media.Type produce : producible) {
                if (accept.isCompatibleWith(produce)) {
                    Media.Type producedWithQuality = produce.withQuality(accept);
                    toUse.add(accept.isLessSpecific(producedWithQuality) ? producedWithQuality : accept);
                }
            }
        }
        if (toUse.isEmpty()) {
            return new NotAcceptable(producible);
        }
        sortBySpecificity(toUse);
        boolean renderableFound = false;
        for (Media.Type candidate : toUse) {
            if (!candidate.isConcrete()) {
                continue;
            }
            if (renderable.test(candidate)) {
                return new Selected(candidate.withoutQuality());
            }
            renderableFound = true;
        }
        if (renderableFound) {
            return new NotRenderable(producible);
        }
        return new NotWritable(producible);
    }

    /** Selects the response media type of a document the original service can always render. */
    static Object selectAny(List<Media.Type> acceptable, List<Media.Type> producible) {
        List<Media.Type> acceptableTypes = acceptable.isEmpty() ? List.of(Media.ALL) : acceptable;
        List<Media.Type> toUse = new ArrayList<>();
        for (Media.Type accept : acceptableTypes) {
            for (Media.Type produce : producible) {
                if (accept.isCompatibleWith(produce)) {
                    Media.Type producedWithQuality = produce.withQuality(accept);
                    toUse.add(accept.isLessSpecific(producedWithQuality) ? producedWithQuality : accept);
                }
            }
        }
        if (toUse.isEmpty()) {
            return new NotAcceptable(producible);
        }
        sortBySpecificity(toUse);
        for (Media.Type candidate : toUse) {
            if (candidate.isConcrete()) {
                return new Selected(candidate.withoutQuality());
            }
        }
        return new NotWritable(producible);
    }

    /** The same stable ordering the original service's sort applies. */
    static void sortBySpecificity(List<Media.Type> types) {
        for (int i = 0; i < types.size(); i++) {
            for (int j = 1; j < types.size() - i; j++) {
                if (types.get(j).isMoreSpecific(types.get(j - 1))) {
                    Media.Type previous = types.get(j - 1);
                    types.set(j - 1, types.get(j));
                    types.set(j, previous);
                }
            }
        }
    }

    /**
     * The accept list the original service uses to route a request to a repository handler:
     * the parsed types without the wildcard type, plus the default media type when the
     * header does not already name it.
     */
    static List<Media.Type> effectiveAccept(List<Media.Type> parsed, Media.Type defaultType) {
        List<Media.Type> effective = new ArrayList<>();
        boolean containsDefault = false;
        for (Media.Type type : parsed) {
            if (type.withoutQuality().equals(defaultType)) {
                containsDefault = true;
            }
            if (!type.withoutQuality().equals(Media.ALL)) {
                effective.add(type);
            }
        }
        if (!containsDefault) {
            effective.add(defaultType);
        }
        return effective;
    }

    /** True when the accept list can be served a JSON representation of an error. */
    static boolean jsonCompatible(List<Media.Type> acceptable) {
        for (Media.Type accept : acceptable) {
            if (producesJson(accept)) {
                return true;
            }
        }
        return false;
    }

    private static boolean producesJson(Media.Type accept) {
        return (accept.type.equals("application") && (accept.subtype.equals("json")
                || accept.subtype.endsWith("+json")))
                || (accept.isWildcardType() && accept.isWildcardSubtype());
    }

    static boolean htmlCompatible(List<Media.Type> acceptable) {
        for (Media.Type accept : acceptable) {
            if (accept.type.equals("text") && (accept.subtype.equals("html")
                    || accept.subtype.equals("xhtml") || accept.subtype.endsWith("+xml"))) {
                return true;
            }
            if (accept.type.equals("application")
                    && (accept.subtype.equals("xhtml+xml") || accept.subtype.equals("html"))) {
                return true;
            }
            if (accept.type.equals("text") && accept.isWildcardSubtype()) {
                return true;
            }
        }
        return false;
    }

    /**
     * The "Accept" header a 406 response reports: the producible types of the endpoint.
     */
    static String notAcceptableHeader(List<Media.Type> producible) {
        Set<String> names = new LinkedHashSet<>();
        for (Media.Type type : producible) {
            names.add(type.toString());
        }
        return String.join(", ", names);
    }
}
