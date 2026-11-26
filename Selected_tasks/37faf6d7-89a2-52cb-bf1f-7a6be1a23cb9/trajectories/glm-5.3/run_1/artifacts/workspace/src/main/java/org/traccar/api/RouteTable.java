/*
 * Copyright 2026 Anton Tananaev (anton@traccar.org)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.traccar.api;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * Registration and matching of API routes. Mirrors the content negotiation of the original
 * server: routes that share a method and a path are ordered, the client's acceptable media
 * types are ordered by quality and specificity, and the first acceptable media type that one
 * of the candidates can serve wins the selection.
 */
public class RouteTable {

    /**
     * Result of matching a request against the table: the selected route, the media type the
     * response must be written with and the path parameters of the matched pattern.
     */
    public record Match(Route route, String mediaType, Map<String, String> pathParameters) {
    }

    private final List<Route> routes = new ArrayList<>();

    public void add(Route route) {
        routes.add(route);
    }

    public List<Route> routes() {
        return routes;
    }

    /**
     * Returns the routes whose pattern answers the path, keeping only the patterns the
     * original server matched: the patterns with the most literal characters, then the ones
     * that capture the fewest parameters, then the ones registered first.
     */
    public List<Route> matchingRoutes(String path) {
        Route best = null;
        for (Route route : routes) {
            if (route.matchesPath(path) && (best == null || moreSpecific(route, best))) {
                best = route;
            }
        }
        if (best == null) {
            return List.of();
        }
        List<Route> specific = new ArrayList<>();
        for (Route route : routes) {
            if (route.matchesPath(path) && route.pattern().equals(best.pattern())) {
                specific.add(route);
            }
        }
        return specific;
    }

    private static boolean moreSpecific(Route route, Route best) {
        int literals = PathMatcher.literalLength(route.pattern());
        int bestLiterals = PathMatcher.literalLength(best.pattern());
        if (literals != bestLiterals) {
            return literals > bestLiterals;
        }
        return PathMatcher.parameterCount(route.pattern()) < PathMatcher.parameterCount(best.pattern());
    }

    /**
     * Returns the methods the path supports, in registration order, without duplicates.
     */
    public Set<String> allowedMethods(String path) {
        Set<String> methods = new LinkedHashSet<>();
        for (Route route : matchingRoutes(path)) {
            methods.add(route.method());
        }
        return methods;
    }

    /**
     * Returns the routes registered for a method and a path, in registration order.
     */
    public List<Route> methodRoutes(String path, String method) {
        List<Route> result = new ArrayList<>();
        for (Route route : matchingRoutes(path)) {
            if (route.method().equals(method)) {
                result.add(route);
            }
        }
        return result;
    }

    /**
     * Sorts the candidates the way the original ordered the resource methods: by the least
     * specific consumed media type, then by the least specific produced media type. Stable,
     * so routes that share media types keep their registration order.
     */
    private List<Route> sortCandidates(List<Route> candidates) {
        List<Route> sorted = new ArrayList<>(candidates);
        sorted.sort(Comparator.comparingInt((Route route) -> leastSpecificRank(consumes(route)))
                .thenComparingInt(route -> leastSpecificRank(produces(route))));
        return sorted;
    }

    private static List<String> consumes(Route route) {
        return route.consumes().isEmpty() ? List.of("*/*") : route.consumes();
    }

    private static List<String> produces(Route route) {
        return route.produces().isEmpty() ? List.of("*/*") : route.produces();
    }

    private static int leastSpecificRank(List<String> mediaTypes) {
        return new MediaType(mediaTypes.get(mediaTypes.size() - 1)).rank();
    }

    /**
     * Selects the route for a request together with the media type the response should use.
     * Returns null when the path supports the method for none of the routes.
     */
    public Match match(String method, String path, String acceptHeader, String contentType) {
        List<Route> candidates = new ArrayList<>();
        for (Route route : matchingRoutes(path)) {
            if (route.method().equals(method)) {
                candidates.add(route);
            }
        }
        if (candidates.isEmpty()) {
            return null;
        }
        List<Route> consumable = new ArrayList<>();
        for (Route route : sortCandidates(candidates)) {
            if (isConsumable(route, contentType)) {
                consumable.add(route);
            }
        }
        if (consumable.isEmpty()) {
            throw new ApiException(415);
        }
        List<MediaType> acceptable = MediaType.parseAccept(acceptHeader);
        if (acceptable.isEmpty()) {
            acceptable.add(new MediaType("*/*"));
        } else {
            acceptable.sort(MediaType.qualityComparator().thenComparingInt(MediaType::rank));
        }
        for (MediaType mediaType : acceptable) {
            Selection selection = select(mediaType, consumable, path);
            if (selection != null) {
                return new Match(selection.route, selection.mediaType, selection.parameters);
            }
        }
        throw new ApiException(406);
    }

    private record Selection(
            Route route, String mediaType, Map<String, String> parameters, int rank, int distance) {
    }

    private Selection select(MediaType mediaType, List<Route> candidates, String path) {
        Selection best = null;
        for (Route route : candidates) {
            for (String producible : produces(route)) {
                MediaType produce = new MediaType(producible);
                if (!mediaType.isCompatible(produce)) {
                    continue;
                }
                int rank = MediaType.combine(mediaType, produce).rank();
                int distance = wildcardDistance(mediaType, produce);
                if (best == null || rank < best.rank()
                        || rank == best.rank() && distance < best.distance()) {
                    PathMatcher.Result result = route.matchPath(path);
                    best = new Selection(
                            route, producible, new LinkedHashMap<>(result.parameters()), rank, distance);
                }
            }
        }
        return best;
    }

    private static int wildcardDistance(MediaType acceptable, MediaType producible) {
        return (acceptable.isWildcardType() ^ producible.isWildcardType() ? 1 : 0)
                + (acceptable.isWildcardSubtype() ^ producible.isWildcardSubtype() ? 1 : 0);
    }

    private static boolean isConsumable(Route route, String contentType) {
        if (contentType == null || contentType.isBlank()) {
            return true;
        }
        MediaType content = new MediaType(contentType);
        for (String consumed : route.consumes()) {
            if (content.isCompatible(new MediaType(consumed))) {
                return true;
            }
        }
        return route.consumes().isEmpty();
    }

}
