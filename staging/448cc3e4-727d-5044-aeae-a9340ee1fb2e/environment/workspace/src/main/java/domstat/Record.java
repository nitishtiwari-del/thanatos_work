package domstat;

/** One decoded DOM node line: a tag, its text, and an ordering seed. */
public final class Record {
    public final String tag;
    public final String text;
    public final int orderSeed;

    public Record(String tag, String text, int orderSeed) {
        this.tag = tag;
        this.text = text;
        this.orderSeed = orderSeed;
    }
}
