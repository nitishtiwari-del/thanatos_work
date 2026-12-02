package bufkit;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Aggregation primitives for bufkit, ported from the Rust source.
 *
 * The bucketing, width and rendering helpers are deliberately explicit: they
 * are the observable contract of the buffer summary surface, not an
 * implementation detail.
 */
public final class Aggregate {
    public static final long STRIDE = 10L;
    public static final long LANES = 6L;

    private Aggregate() {
    }

    /** One decoded buffer-segment record. */
    public static final class Record {
        public final String label;
        public final long offset;
        public final String content;
        public final String ts;

        public Record(String label, long offset, String content, String ts) {
            this.label = label;
            this.offset = offset;
            this.content = content;
            this.ts = ts;
        }
    }

    /** Per-label aggregate. */
    public static final class Body {
        public int count;
        public long bucket;
        public double mean;
        public List<Long> lanes;
    }

    /**
     * Truncating bucket division. The source uses Rust's integer /, which
     * truncates toward zero, so -1 / 10 is 0. Math.floorDiv would give -1, so
     * the port keeps the bare Java /, which also truncates toward zero.
     */
    public static long bucketFor(long offset) {
        return offset / STRIDE;
    }

    /**
     * Dividend-signed lane. The source uses Rust's %, which keeps the
     * dividend's sign, so -1 % 6 is -1. Math.floorMod would give 5, so the port
     * keeps the bare Java %, which also keeps the dividend's sign.
     */
    public static long laneFor(long offset) {
        return offset % LANES;
    }

    /**
     * Content width in Unicode scalar values. The source uses chars().count(),
     * so an astral char counts as 1. String.length() counts UTF-16 units and
     * reports 2, so the port counts code points instead.
     */
    public static long width(String content) {
        return content.codePointCount(0, content.length());
    }

    /** Arithmetic mean of the widths, reported to one decimal place, half-to-even. */
    public static double mean(List<Double> values) {
        if (values.isEmpty()) {
            return 0.0;
        }
        double total = 0.0;
        for (double v : values) {
            total += v;
        }
        java.math.BigDecimal bd = new java.math.BigDecimal(total / values.size());
        bd = bd.setScale(1, java.math.RoundingMode.HALF_EVEN);
        return bd.doubleValue();
    }

    /** Plan keeps first-seen label order, which a bare map order cannot promise. */
    public static final class Plan {
        public final List<String> order = new ArrayList<>();
        public final Map<String, Body> body = new LinkedHashMap<>();
    }

    /** Group records by label, preserving first-seen label order. */
    public static Plan summarise(List<Record> records) {
        Plan plan = new Plan();
        Map<String, List<Record>> grouped = new LinkedHashMap<>();
        for (Record record : records) {
            if (!grouped.containsKey(record.label)) {
                plan.order.add(record.label);
            }
            grouped.computeIfAbsent(record.label, k -> new ArrayList<>()).add(record);
        }

        for (String label : plan.order) {
            List<Record> rows = grouped.get(label);
            List<Double> widths = new ArrayList<>();
            List<Long> lanes = new ArrayList<>();
            for (Record row : rows) {
                widths.add((double) width(row.content));
                long lane = laneFor(row.offset);
                if (!lanes.contains(lane)) {
                    lanes.add(lane);
                }
            }
            lanes.sort(null);
            Body b = new Body();
            b.count = rows.size();
            b.bucket = bucketFor(rows.get(0).offset);
            b.mean = mean(widths);
            b.lanes = lanes;
            plan.body.put(label, b);
        }
        return plan;
    }

    /** Row of the rank listing. */
    public static final class RankRow {
        public final String label;
        public final long bucket;

        public RankRow(String label, long bucket) {
            this.label = label;
            this.bucket = bucket;
        }
    }

    /**
     * Labels by descending bucket. List.sort is TimSort and stable, so labels
     * with equal buckets keep first-seen order, matching the source's stable
     * sort_by.
     */
    public static List<RankRow> rank(Plan plan, int limit) {
        List<RankRow> rows = new ArrayList<>();
        for (String label : plan.order) {
            rows.add(new RankRow(label, plan.body.get(label).bucket));
        }
        rows.sort((a, b) -> Long.compare(b.bucket, a.bucket));
        int capped = limit;
        if (capped < 0) {
            capped = 0;
        }
        if (capped > rows.size()) {
            capped = rows.size();
        }
        return rows.subList(0, capped);
    }
}
