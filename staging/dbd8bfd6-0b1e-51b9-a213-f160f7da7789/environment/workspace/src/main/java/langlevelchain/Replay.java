package langlevelchain;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Fold a migration record forward through the whole language-level chain.
 *
 * The replayer applies one link at a time, in CHAIN order, carrying the prior
 * link's output into the next link. The terminal state after link 21 is the
 * graded value; no single link's intermediate state is reported.
 */
public final class Replay {
    private Replay() {
    }

    public static final class Record {
        public final String key;
        public final String value;
        public final int banner;
        public final long weight;
        public final Map<String, Object> over;

        public Record(String key, String value, int banner, long weight, Map<String, Object> over) {
            this.key = key;
            this.value = value;
            this.banner = banner;
            this.weight = weight;
            this.over = over;
        }
    }

    public static final class Terminal {
        public final List<String> order;
        public final Map<String, Map<String, Object>> terminal;
        public final Map<String, String> overrides;
        public final long fold;

        public Terminal(List<String> order, Map<String, Map<String, Object>> terminal,
                        Map<String, String> overrides, long fold) {
            this.order = order;
            this.terminal = terminal;
            this.overrides = overrides;
            this.fold = fold;
        }
    }

    /**
     * Trim a key under the link's whitespace rule.
     *
     * From the 11 link the Unicode-aware String.strip() removes a U+2000 EN QUAD;
     * on the 8 floor only String.trim() runs, which removes only code points at
     * or below U+0020 and leaves U+2000 in place, so the trimmed key differs.
     */
    private static String trimKey(String raw, String link) {
        if (Links.activeAt(Links.STRIP_FROM, link)) {
            return raw.strip();
        }
        return raw.trim();
    }

    /**
     * Expand a banner field under the link's repeat rule.
     *
     * From the 11 link String.repeat(n) expands the unit string n times; on the
     * 8 floor there is no String.repeat and the fallback emits it once.
     */
    private static String expandBanner(int count, String link) {
        if (count <= 0) {
            return "";
        }
        if (Links.activeAt(Links.REPEAT_FROM, link)) {
            return "*".repeat(count);
        }
        return "*";
    }

    /**
     * Count the code points in a value that the link's Unicode data classifies
     * as defined.
     *
     * U+32FF is undefined on the JDK 8 and JDK 11 Unicode tables and defined
     * from the 17 link, so the same value yields a larger defined tally only
     * once the chain reaches 17.
     */
    private static int definedCount(String value, String link) {
        int defined = 0;
        int i = 0;
        while (i < value.length()) {
            int cp = value.codePointAt(i);
            i += Character.charCount(cp);
            if (cp == Links.REIWA) {
                if (Links.activeAt(Links.UNICODE_REIWA_FROM, link)) {
                    defined++;
                }
                continue;
            }
            if (Character.isDefined(cp) && !Character.isWhitespace(cp)) {
                defined++;
            }
        }
        return defined;
    }

    /**
     * Fold a weight into the running accumulator under the link's saturation
     * rule.
     *
     * The first three links accumulate in a long and wrap nothing; the terminal
     * 21 link saturates to the sentinel -1 once the running value would exceed
     * the signed 32-bit ceiling.
     */
    private static long foldWeight(long running, long weight, String link) {
        long next = running + weight;
        if (Links.activeAt(Links.SATURATE_FROM, link)) {
            if (next > Links.INT_CEILING) {
                return -1L;
            }
        }
        return next;
    }

    /**
     * Merge a record's overrides into the accumulated map, stamped with the
     * earliest link that absorbed them.
     *
     * Overrides are absorbed at every live link, but the stamp is the FIRST link
     * at which the record was live, so a record live from the floor stamps 8 and
     * a record that only survives from a later link stamps that later link. The
     * map keeps first-absorbed order via LinkedHashMap.
     */
    private static void mergeOverrides(Map<String, String> accumulated, Map<String, Object> over, String link) {
        if (over == null || over.isEmpty()) {
            return;
        }
        for (String name : over.keySet()) {
            if (!accumulated.containsKey(name)) {
                accumulated.put(name, link);
            }
        }
    }

    public static Terminal replay(List<Record> records) {
        List<String> order = new ArrayList<>();
        Map<String, Map<String, Object>> terminal = new LinkedHashMap<>();
        Map<String, String> overrides = new LinkedHashMap<>();
        long fold = 0L;
        String terminalLink = Links.CHAIN[Links.CHAIN.length - 1];
        for (Record record : records) {
            for (String link : Links.CHAIN) {
                // A record is live at every link; its side effects accumulate
                // once per live link, so the terminal fold and override map
                // depend on the whole chain, not on any single hop.
                mergeOverrides(overrides, record.over, link);
                fold = foldWeight(fold, record.weight, link);
            }
            String key = trimKey(record.key, terminalLink);
            String banner = expandBanner(record.banner, terminalLink);
            int defined = definedCount(record.value, terminalLink);
            Map<String, Object> body = new LinkedHashMap<>();
            body.put("defined", defined);
            body.put("banner", banner);
            if (!terminal.containsKey(key)) {
                order.add(key);
            }
            terminal.put(key, body);
        }
        return new Terminal(order, terminal, overrides, fold);
    }
}
