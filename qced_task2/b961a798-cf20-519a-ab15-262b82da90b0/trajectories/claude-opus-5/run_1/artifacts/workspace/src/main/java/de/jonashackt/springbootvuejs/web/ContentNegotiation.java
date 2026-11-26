package de.jonashackt.springbootvuejs.web;

import io.vertx.core.http.HttpHeaders;
import io.vertx.ext.web.RoutingContext;

import java.util.ArrayList;
import java.util.List;

/**
 * Picks the response media type for a request from its {@code Accept} header, exactly as the
 * API has always picked it: every acceptable media type is paired with every media type the
 * endpoint can produce, the pairs are ordered by precedence and the first concrete one wins.
 */
final class ContentNegotiation {

    /** A text payload can be written as any concrete media type. */
    static final List<MediaRange> TEXT = List.of(
            MediaRange.of("text", "plain"),
            MediaRange.ALL,
            MediaRange.APPLICATION_JSON,
            MediaRange.APPLICATION_JSON_SUFFIX);

    /** A JSON payload can be written as {@code application/json} and as any {@code +json} type. */
    static final List<MediaRange> JSON = List.of(
            MediaRange.APPLICATION_JSON,
            MediaRange.APPLICATION_JSON_SUFFIX);

    /** The management endpoints additionally offer their versioned media types. */
    static final List<MediaRange> MANAGEMENT = List.of(
            MediaRange.of("application", "vnd.spring-boot.actuator.v3+json"),
            MediaRange.of("application", "vnd.spring-boot.actuator.v2+json"),
            MediaRange.APPLICATION_JSON);

    private ContentNegotiation() {
    }

    /** The media types the request accepts, or {@code null} if the header cannot be parsed. */
    static List<MediaRange> accepted(RoutingContext context) {
        try {
            return MediaRange.parseAll(context.request().getHeader(HttpHeaders.ACCEPT));
        } catch (MediaRange.UnparsableMediaTypeException unparsable) {
            return null;
        }
    }

    /** The most acceptable of the producible media types, or {@code null} if there is none. */
    static MediaRange select(List<MediaRange> accepted, List<MediaRange> producible) {
        if (accepted == null) {
            return null;
        }
        List<MediaRange> candidates = new ArrayList<>();
        for (MediaRange acceptable : accepted) {
            for (MediaRange offered : producible) {
                if (acceptable.isCompatibleWith(offered)) {
                    candidates.add(MediaRange.mostSpecific(acceptable, offered));
                }
            }
        }
        MediaRange.sortByPrecedence(candidates);
        for (MediaRange candidate : candidates) {
            if (candidate.isConcrete()) {
                return candidate;
            }
        }
        return null;
    }
}
