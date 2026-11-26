package uk.gov.pay.ledger.web;

import java.util.List;

/**
 * The media type selection of the original service's JAX-RS runtime: for each acceptable media
 * type in order of client preference, the compatible produced types are compared by combined
 * specificity, client quality, quality source and wildcard distance, and the first best
 * candidate wins.
 */
public final class MediaTypeSelection {

    private final Route route;
    private final MediaTypeValue responseType;

    private MediaTypeSelection(Route route, MediaTypeValue responseType) {
        this.route = route;
        this.responseType = responseType;
    }

    Route route() {
        return route;
    }

    MediaTypeValue responseType() {
        return responseType;
    }

    /**
     * Selects the method to invoke and the media type of its response; null when no produced type
     * of any candidate is compatible with the acceptable list (a 406).
     */
    static MediaTypeSelection select(List<Route> routes, List<MediaTypeValue> acceptable) {
        Candidate selected = null;
        for (MediaTypeValue acceptableType : acceptable) {
            for (Route route : routes) {
                for (MediaTypeValue produced : route.produces()) {
                    if (!acceptableType.isCompatible(produced)) {
                        continue;
                    }
                    Candidate candidate = new Candidate(route, acceptableType, produced);
                    if (selected == null || candidate.compareTo(selected) < 0) {
                        selected = candidate;
                    }
                }
            }
        }
        return selected == null ? null : new MediaTypeSelection(selected.route, selected.combinedType);
    }

    private static final class Candidate implements Comparable<Candidate> {
        private final Route route;
        private final MediaTypeValue combinedType;
        private final int clientQuality;
        private final int qualitySource;
        private final int wildcardDistance;

        private Candidate(Route route, MediaTypeValue acceptableType, MediaTypeValue produced) {
            this.route = route;
            this.combinedType = MediaTypeValue.mostSpecific(
                    acceptableType.stripQualityParams(), produced.stripQualityParams());
            this.clientQuality = acceptableType.getQuality();
            this.qualitySource = produced.getQualitySource();
            this.wildcardDistance = distance(acceptableType, produced);
        }

        /**
         * Jersey CombinedMediaType.COMPARATOR: the combined type's specificity first (fewer
         * wildcard components first), then client quality descending, then quality source
         * descending, then the wildcard distance between the acceptable and produced types.
         */
        @Override
        public int compareTo(Candidate other) {
            int combinedComparison = combinedType.specificityRank() - other.combinedType.specificityRank();
            if (combinedComparison != 0) {
                return combinedComparison;
            }
            int qualityComparison = Integer.compare(other.clientQuality, clientQuality);
            if (qualityComparison != 0) {
                return qualityComparison;
            }
            int qualitySourceComparison = Integer.compare(other.qualitySource, qualitySource);
            if (qualitySourceComparison != 0) {
                return qualitySourceComparison;
            }
            return wildcardDistance - other.wildcardDistance;
        }

        private static int distance(MediaTypeValue acceptable, MediaTypeValue produced) {
            return (acceptable.isWildcardType() ^ produced.isWildcardType() ? 1 : 0)
                    + (acceptable.isWildcardSubtype() ^ produced.isWildcardSubtype() ? 1 : 0);
        }
    }
}
