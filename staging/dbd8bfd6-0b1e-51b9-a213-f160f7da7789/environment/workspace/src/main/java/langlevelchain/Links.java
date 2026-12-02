package langlevelchain;

/**
 * The language-level-chain link table, re-created faithfully and offline.
 *
 * The chain is 8 -> 11 -> 17 -> 21. Each link carries the Java language-level
 * defaults that are observable at that release and that differ from an adjacent
 * link. The link order is load-bearing: a record is folded forward through the
 * links in THIS order, with the prior link's output as the next link's input,
 * so an effect introduced at one link compounds into every later link.
 */
public final class Links {
    private Links() {
    }

    // The pinned chain, in order. The terminal link is the one a checker grades.
    public static final String[] CHAIN = {"8", "11", "17", "21"};

    // The link at which each language-level default lands. A default is ACTIVE
    // at a link if the link is at or past the landing link in CHAIN order.
    public static final String STRIP_FROM = "11";       // String.strip() lands in Java 11
    public static final String REPEAT_FROM = "11";       // String.repeat(int) lands in Java 11
    public static final String UNICODE_REIWA_FROM = "17";  // U+32FF defined from JDK 13, present at 17
    public static final String SATURATE_FROM = "21";     // overflow-to-sentinel armed at the terminal link

    // The code point recognised as defined only once the bundled Unicode data
    // advances across the chain.
    public static final int REIWA = 0x32FF;

    // The signed 32-bit ceiling the terminal link saturates the fold against.
    public static final long INT_CEILING = 2147483647L;

    public static int index(String link) {
        for (int i = 0; i < CHAIN.length; i++) {
            if (CHAIN[i].equals(link)) {
                return i;
            }
        }
        return -1;
    }

    /** True when a default that lands at {@code landing} is active at {@code link}. */
    public static boolean activeAt(String landing, String link) {
        return index(link) >= index(landing);
    }
}
