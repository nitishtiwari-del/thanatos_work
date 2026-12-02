package numfmt;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * Fold a migration record forward through the whole Java language-level chain.
 *
 * The replayer applies one link at a time, in CHAIN order, carrying the prior
 * link's output into the next link. The terminal state after the Java 17 link is
 * the graded value; no single link's intermediate state is reported. A record is
 * re-processed at every link and SURVIVES into the terminal key set iff it is
 * readable at the TERMINAL link, so a scale-marked record that only the Java 17
 * link can read still lands. Side effects accumulate only at the links where the
 * record is live: its weight joins the fold once per live link and its override
 * merges once per live link, so the terminal fold and the terminal override map
 * depend on the WHOLE chain, not on any single hop.
 */
public final class Replay {
    private Replay() {
    }

    public static final class Record {
        public final String key;
        public final String digits;
        public final long weight;
        public final Map<String, Long> over;

        public Record(String key, String digits, long weight, Map<String, Long> over) {
            this.key = key;
            this.digits = digits;
            this.weight = weight;
            this.over = over;
        }
    }

    public static final class Cell {
        public final long value;
        public final int lane;

        public Cell(long value, int lane) {
            this.value = value;
            this.lane = lane;
        }
    }

    public static final class State {
        public final List<String> order = new ArrayList<String>();
        public final Map<String, Cell> terminal = new LinkedHashMap<String, Cell>();
        public final Map<String, String> overrides = new TreeMap<String, String>();
        public long fold = 1L;
    }

    /**
     * Floored lane for a weight. Math.floorMod/floorDiv land in Java 8, so before
     * the Java 8 link the fallback uses the bare truncating % and /, which take
     * the dividend's sign and yield a negative lane for a negative weight.
     */
    static int laneFor(long weight, String link) {
        if (Links.activeAt(Links.FLOORED_MATH_FROM, link)) {
            long lane = Math.floorMod(weight, (long) Links.LANES);
            long shift = Math.floorDiv(weight, (long) Links.STRIDE);
            return (int) Math.floorMod(lane + shift, (long) Links.LANES);
        }
        long lane = weight % Links.LANES;
        long shift = weight / Links.STRIDE;
        return (int) ((lane + shift) % Links.LANES);
    }

    /**
     * Fold a weight into the running accumulator. The multiplying reduce lands as
     * the Java 8 streams idiom, so from the Java 8 link the fold is a product; on
     * the Java 6 floor the fallback sums instead.
     */
    static long foldWeight(long running, long weight, String link) {
        if (Links.activeAt(Links.PRODUCT_FOLD_FROM, link)) {
            return running * weight;
        }
        return running + weight;
    }

    /**
     * Merge a record's overrides into the accumulated map, stamped with the link.
     *
     * The immutable collection factories (Map.of) land in Java 9 and are present
     * from the Java 11 link, so a record's overrides cannot be absorbed at the
     * Java 6 or Java 8 links at all; the earliest link that can absorb them is 11.
     * Each override value is replaced by the link at which it was first absorbed,
     * so the terminal map records 11 for an override on a record live from the
     * floor, never 6. A port that merges at every link would stamp 6, which is the
     * observable divergence.
     */
    static void mergeOverrides(Map<String, String> accumulated, Map<String, Long> over, String link) {
        if (over == null || over.isEmpty()) {
            return;
        }
        if (!Links.activeAt(Links.IMMUTABLE_FACTORY_FROM, link)) {
            return;
        }
        for (String name : over.keySet()) {
            if (!accumulated.containsKey(name)) {
                accumulated.put(name, link);
            }
        }
    }

    /**
     * Parse a digits field under the link's blank-rejection rule.
     *
     * String.isBlank lands in Java 11. A whitespace-only field parses to 0 at the
     * Java 6 and Java 8 links, which have no isBlank; from the Java 11 link a blank
     * field is rejected and the value collapses to the sentinel -1.
     */
    static long parseValue(String digits, String link) {
        if (Links.activeAt(Links.BLANK_REJECT_FROM, link)) {
            if (isBlank(digits)) {
                return -1L;
            }
        }
        String text = stripScale(digits);
        try {
            return Long.parseLong(text.trim());
        } catch (NumberFormatException e) {
            return -1L;
        }
    }

    /** True when ``raw`` is empty or only whitespace, the Java 11 isBlank rule. */
    static boolean isBlank(String raw) {
        for (int i = 0; i < raw.length(); i++) {
            if (!Character.isWhitespace(raw.charAt(i))) {
                return false;
            }
        }
        return true;
    }

    /** A digits field carrying a trailing ``#N`` scale marker. */
    static boolean hasScaleMarker(String digits) {
        int hash = digits.indexOf('#');
        return hash >= 0 && hash < digits.length() - 1;
    }

    static String stripScale(String digits) {
        int hash = digits.indexOf('#');
        if (hash < 0) {
            return digits;
        }
        return digits.substring(0, hash);
    }

    static int scaleOf(String digits) {
        int hash = digits.indexOf('#');
        if (hash < 0 || hash >= digits.length() - 1) {
            return 0;
        }
        try {
            return Integer.parseInt(digits.substring(hash + 1).trim());
        } catch (NumberFormatException e) {
            return 0;
        }
    }

    /**
     * Whether a record is readable at a link. A scale-marked record is only
     * readable from the Java 17 link; earlier links treat it as unparseable.
     */
    static boolean readableAt(String digits, String link) {
        if (hasScaleMarker(digits)) {
            return Links.activeAt(Links.AWARE_RENDER_FROM, link);
        }
        return true;
    }

    public static State replay(List<Record> records) {
        State state = new State();
        String terminalLink = Links.CHAIN[Links.CHAIN.length - 1];
        for (Record record : records) {
            for (String link : Links.CHAIN) {
                if (!readableAt(record.digits, link)) {
                    continue;
                }
                mergeOverrides(state.overrides, record.over, link);
                state.fold = foldWeight(state.fold, record.weight, link);
            }
            if (!readableAt(record.digits, terminalLink)) {
                continue;
            }
            long value = parseValue(record.digits, terminalLink);
            int lane = laneFor(record.weight, terminalLink);
            if (!state.terminal.containsKey(record.key)) {
                state.order.add(record.key);
            }
            state.terminal.put(record.key, new Cell(value, lane));
        }
        return state;
    }
}
