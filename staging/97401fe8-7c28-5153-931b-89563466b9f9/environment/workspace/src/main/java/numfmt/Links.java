package numfmt;

/**
 * The Java language-level chain link table, re-created faithfully and offline.
 *
 * The chain is 6 -> 8 -> 11 -> 17. Each link carries the Java version defaults
 * and standard-library landing versions that are observable at that language
 * level and that differ from an adjacent link. The link order is load-bearing: a
 * record is folded forward through the links in THIS order, with the prior
 * link's output as the next link's input, so an effect introduced at one link
 * compounds into every later link.
 */
public final class Links {
    private Links() {
    }

    /** The pinned chain, in order. The terminal link is the one a checker grades. */
    public static final String[] CHAIN = {"6", "8", "11", "17"};

    /** The link at which each version default lands, as an index into CHAIN. */
    public static final String FLOORED_MATH_FROM = "8";   // Math.floorMod/floorDiv land in Java 8
    public static final String PRODUCT_FOLD_FROM = "8";    // multiplying stream reduce idiom from Java 8
    public static final String IMMUTABLE_FACTORY_FROM = "11"; // Map.of lands in Java 9, present from the 11 link
    public static final String BLANK_REJECT_FROM = "11";   // String.isBlank/strip land in Java 11
    public static final String AWARE_RENDER_FROM = "17";   // terminal-link strip-normalised rendering

    /** Lane and stride constants for the floored-bucket asymmetry. */
    public static final int LANES = 7;
    public static final int STRIDE = 5;

    public static int indexOf(String link) {
        for (int i = 0; i < CHAIN.length; i++) {
            if (CHAIN[i].equals(link)) {
                return i;
            }
        }
        return -1;
    }

    /** True when a default that lands at ``landing`` is active at ``link``. */
    public static boolean activeAt(String landing, String link) {
        return indexOf(link) >= indexOf(landing);
    }
}
