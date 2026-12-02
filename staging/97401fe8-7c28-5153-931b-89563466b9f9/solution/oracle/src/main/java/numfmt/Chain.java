package numfmt;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/**
 * The language-level-chain fold, re-expressed for the terminal Java 17 link.
 *
 * The source split its behaviour across Links.java and Replay.java; this port
 * folds both into one module, because the migrated tree no longer carries the
 * source marker layout. The chain table and every per-link version rule are
 * encoded explicitly: the terminal toolchain cannot be trusted to reproduce an
 * earlier link's default, so each rule is gated on the link's position in the
 * chain.
 */
public final class Chain {
    private Chain() {
    }

    public static final String[] CHAIN = {"6", "8", "11", "17"};

    static final String FLOORED_MATH_FROM = "8";
    static final String PRODUCT_FOLD_FROM = "8";
    static final String IMMUTABLE_FACTORY_FROM = "11";
    static final String BLANK_REJECT_FROM = "11";
    static final String AWARE_RENDER_FROM = "17";

    static final int LANES = 7;
    static final int STRIDE = 5;

    public static int indexOf(String link) {
        for (int i = 0; i < CHAIN.length; i++) {
            if (CHAIN[i].equals(link)) {
                return i;
            }
        }
        return -1;
    }

    static boolean activeAt(String landing, String link) {
        return indexOf(link) >= indexOf(landing);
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
        public final List<String> order = new ArrayList<>();
        public final Map<String, Cell> terminal = new LinkedHashMap<>();
        public final Map<String, String> overrides = new TreeMap<>();
        public long fold = 1L;
    }

    // floorMod/floorDiv are live on the terminal toolchain, so gate them on the
    // Java 8 landing link and use the truncating fallback on the Java 6 floor.
    static int laneFor(long weight, String link) {
        if (activeAt(FLOORED_MATH_FROM, link)) {
            long lane = Math.floorMod(weight, (long) LANES);
            long shift = Math.floorDiv(weight, (long) STRIDE);
            return (int) Math.floorMod(lane + shift, (long) LANES);
        }
        long lane = weight % LANES;
        long shift = weight / STRIDE;
        return (int) ((lane + shift) % LANES);
    }

    // A multiplying reduce is live on the terminal toolchain, so gate the product
    // on the Java 8 landing link and sum on the Java 6 floor.
    static long foldWeight(long running, long weight, String link) {
        if (activeAt(PRODUCT_FOLD_FROM, link)) {
            return running * weight;
        }
        return running + weight;
    }

    // Map.of is live on the terminal toolchain at every link, so gate the merge on
    // the Java 11 landing link and stamp each override with the earliest link that
    // could absorb it. A port that stamped 6 would diverge from the source.
    static void mergeOverrides(Map<String, String> accumulated, Map<String, Long> over, String link) {
        if (over == null || over.isEmpty()) {
            return;
        }
        if (!activeAt(IMMUTABLE_FACTORY_FROM, link)) {
            return;
        }
        for (String name : over.keySet()) {
            if (!accumulated.containsKey(name)) {
                accumulated.put(name, link);
            }
        }
    }

    // String.isBlank is live on the terminal toolchain, so gate the blank
    // rejection on the Java 11 landing link and parse a blank field to 0 before it.
    static long parseValue(String digits, String link) {
        if (activeAt(BLANK_REJECT_FROM, link) && isBlank(digits)) {
            return -1L;
        }
        String text = stripScale(digits);
        try {
            return Long.parseLong(text.trim());
        } catch (NumberFormatException e) {
            return -1L;
        }
    }

    static boolean isBlank(String raw) {
        for (int i = 0; i < raw.length(); i++) {
            if (!Character.isWhitespace(raw.charAt(i))) {
                return false;
            }
        }
        return true;
    }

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

    // A scale-marked record is readable only from the Java 17 link; gate the
    // readability on the terminal link so the record survives exactly as the
    // source keeps it.
    static boolean readableAt(String digits, String link) {
        if (hasScaleMarker(digits)) {
            return activeAt(AWARE_RENDER_FROM, link);
        }
        return true;
    }

    public static State replay(List<Record> records) {
        State state = new State();
        String terminalLink = CHAIN[CHAIN.length - 1];
        for (Record record : records) {
            for (String link : CHAIN) {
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
