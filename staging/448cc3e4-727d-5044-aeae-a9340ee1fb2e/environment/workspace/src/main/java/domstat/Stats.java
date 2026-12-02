package domstat;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Aggregation primitives for domstat.
 *
 * The width, palette and rounding helpers are the observable contract of the
 * DOM summary surface, not an implementation detail.
 */
public final class Stats {
    public static final int PALETTE_SIZE = 7;
    public static final int PALETTE_OFFSET = 11;

    private Stats() {
    }

    /**
     * Palette slot for a node. The numerator goes negative for small seeds.
     * floorMod folds the result into [0, PALETTE_SIZE); a bare % keeps the
     * dividend's sign and would return a negative slot.
     */
    public static int colourFor(int orderSeed) {
        return Math.floorMod(orderSeed - PALETTE_OFFSET, PALETTE_SIZE);
    }

    /**
     * Text width as jsoup counts it: UTF-16 code units via String.length().
     * An astral code point counts as two, a BMP char as one.
     */
    public static int width(String text) {
        return text.length();
    }

    /** Mean of the integer widths, reported to one decimal place. */
    public static double meanWidth(List<Integer> widths) {
        if (widths.isEmpty()) {
            return 0.0;
        }
        long total = 0;
        for (int w : widths) {
            total += w;
        }
        double mean = (double) total / widths.size();
        return Math.round(mean * 10.0) / 10.0;
    }

    /** One per-tag aggregate body. */
    public static final class Body {
        public final int count;
        public final int totalWidth;
        public final double meanWidth;
        public final List<Integer> colours;

        public Body(int count, int totalWidth, double meanWidth, List<Integer> colours) {
            this.count = count;
            this.totalWidth = totalWidth;
            this.meanWidth = meanWidth;
            this.colours = colours;
        }
    }

    /** Group records by tag, preserving first-seen tag order. */
    public static LinkedHashMap<String, Body> summarise(List<Record> records) {
        LinkedHashMap<String, List<Record>> grouped = new LinkedHashMap<>();
        for (Record record : records) {
            grouped.computeIfAbsent(record.tag, k -> new ArrayList<>()).add(record);
        }
        LinkedHashMap<String, Body> out = new LinkedHashMap<>();
        for (Map.Entry<String, List<Record>> entry : grouped.entrySet()) {
            List<Record> rows = entry.getValue();
            List<Integer> widths = new ArrayList<>();
            List<Integer> colours = new ArrayList<>();
            int total = 0;
            for (Record row : rows) {
                int w = width(row.text);
                widths.add(w);
                total += w;
                int colour = colourFor(row.orderSeed);
                if (!colours.contains(colour)) {
                    colours.add(colour);
                }
            }
            colours.sort(Integer::compareTo);
            out.put(entry.getKey(), new Body(rows.size(), total, meanWidth(widths), colours));
        }
        return out;
    }

    /** One row of the tail listing. */
    public static final class TailRow {
        public final String tag;
        public final int count;

        public TailRow(String tag, int count) {
            this.tag = tag;
            this.count = count;
        }
    }

    /**
     * Tags by descending count. List.sort is a stable merge sort, so equal
     * counts keep first-seen order.
     */
    public static List<TailRow> tail(LinkedHashMap<String, Body> summary, int limit) {
        List<TailRow> rows = new ArrayList<>();
        for (Map.Entry<String, Body> entry : summary.entrySet()) {
            rows.add(new TailRow(entry.getKey(), entry.getValue().count));
        }
        rows.sort((a, b) -> Integer.compare(b.count, a.count));
        if (limit < 0) {
            limit = 0;
        }
        if (limit > rows.size()) {
            limit = rows.size();
        }
        return new ArrayList<>(rows.subList(0, limit));
    }
}
