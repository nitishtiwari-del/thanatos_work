package langlevelchain;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The language-level-chain fold, re-expressed for the terminal Java 21 runtime.
 *
 * The source split its behaviour across Links.java and Replay.java; this port
 * folds both into one class, because the migrated tree no longer carries the
 * source marker layout. The chain table and every per-link language-level rule
 * are encoded explicitly: the terminal release cannot be trusted to reproduce
 * an earlier link's default, so each rule is gated on the link's position in
 * the chain.
 */
public final class Chain {
    private Chain() {
    }

    public static final String[] CHAIN = {"8", "11", "17", "21"};

    public static final String STRIP_FROM = "11";
    public static final String REPEAT_FROM = "11";
    public static final String UNICODE_REIWA_FROM = "17";
    public static final String SATURATE_FROM = "21";

    public static final int REIWA = 0x32FF;
    public static final long INT_CEILING = 2147483647L;

    public static int index(String link) {
        for (int i = 0; i < CHAIN.length; i++) {
            if (CHAIN[i].equals(link)) {
                return i;
            }
        }
        return -1;
    }

    public static boolean activeAt(String landing, String link) {
        return index(link) >= index(landing);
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

    // The terminal release's strip() is Unicode-aware at every link; the source
    // strips a U+2000 only from the 11 link, so gate the strip and use trim() at
    // the 8 floor, where U+2000 survives.
    private static String trimKey(String raw, String link) {
        if (activeAt(STRIP_FROM, link)) {
            return raw.strip();
        }
        return raw.trim();
    }

    // repeat() exists on the terminal release everywhere; emit the unit string
    // once at the 8 floor and repeat only from the 11 link.
    private static String expandBanner(int count, String link) {
        if (count <= 0) {
            return "";
        }
        if (activeAt(REPEAT_FROM, link)) {
            return "*".repeat(count);
        }
        return "*";
    }

    // The terminal Unicode table classifies U+32FF as defined everywhere; gate
    // it on the 17 landing link and treat it as undefined before.
    private static int definedCount(String value, String link) {
        int defined = 0;
        int i = 0;
        while (i < value.length()) {
            int cp = value.codePointAt(i);
            i += Character.charCount(cp);
            if (cp == REIWA) {
                if (activeAt(UNICODE_REIWA_FROM, link)) {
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

    // The terminal release can saturate everywhere; wrap in a long at the first
    // three links and arm the overflow-to-sentinel branch only at the 21 link.
    private static long foldWeight(long running, long weight, String link) {
        long next = running + weight;
        if (activeAt(SATURATE_FROM, link)) {
            if (next > INT_CEILING) {
                return -1L;
            }
        }
        return next;
    }

    // Stamp each override with the first link that absorbed it, keeping
    // first-absorbed order via LinkedHashMap rather than a hash-ordered map.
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
        String terminalLink = CHAIN[CHAIN.length - 1];
        for (Record record : records) {
            for (String link : CHAIN) {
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
