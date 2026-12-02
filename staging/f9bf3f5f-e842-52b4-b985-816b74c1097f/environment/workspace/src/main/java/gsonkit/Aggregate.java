package gsonkit;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Aggregation primitives for gsonkit.
 *
 * The bucketing and rendering helpers are deliberately explicit: they are the
 * observable contract of the serializer's summary surface, not an
 * implementation detail.
 */
public final class Aggregate {
    public static final long STRIDE = 10L;
    public static final long LANES = 6L;

    private Aggregate() {
    }

    /** One decoded directive record. */
    public static final class Record {
        public final String key;
        public final long weight;
        public final double score;
        public final boolean hasNote;
        public final String ts;

        public Record(String key, long weight, double score, boolean hasNote, String ts) {
            this.key = key;
            this.weight = weight;
            this.score = score;
            this.hasNote = hasNote;
            this.ts = ts;
        }
    }

    /** Per-key aggregate. */
    public static final class Body {
        public int count;
        public long bucket;
        public double mean;
        public List<Long> lanes;
        public boolean noteNull;
    }

    /**
     * Fold the lane back into [0, LANES).
     *
     * Math.floorMod takes the divisor's sign, so a negative weight still lands
     * in [0, LANES). A bare % in Java keeps the dividend's sign.
     */
    public static long laneFor(long weight) {
        return Math.floorMod(weight, LANES);
    }

    /**
     * Floored bucket index. Math.floorDiv rounds toward negative infinity, so
     * -1 / 10 is -1, where a bare Java / truncates toward zero and gives 0.
     */
    public static long bucketFor(long weight) {
        return Math.floorDiv(weight, STRIDE);
    }

    /** Arithmetic mean, reported to one decimal place, half-to-even. */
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

    /** Plan keeps first-seen key order, which a bare map order cannot promise. */
    public static final class Plan {
        public final List<String> order = new ArrayList<>();
        public final Map<String, Body> body = new LinkedHashMap<>();
    }

    /** Group records by key, preserving first-seen key order. */
    public static Plan summarise(List<Record> records) {
        Plan plan = new Plan();
        Map<String, List<Record>> grouped = new LinkedHashMap<>();
        for (Record record : records) {
            if (!grouped.containsKey(record.key)) {
                plan.order.add(record.key);
            }
            grouped.computeIfAbsent(record.key, k -> new ArrayList<>()).add(record);
        }

        for (String key : plan.order) {
            List<Record> rows = grouped.get(key);
            List<Double> scores = new ArrayList<>();
            List<Long> lanes = new ArrayList<>();
            boolean noteNull = false;
            for (Record row : rows) {
                scores.add(row.score);
                long lane = laneFor(row.weight);
                if (!lanes.contains(lane)) {
                    lanes.add(lane);
                }
                if (!row.hasNote) {
                    noteNull = true;
                }
            }
            lanes.sort(null);
            Body b = new Body();
            b.count = rows.size();
            b.bucket = bucketFor(rows.get(0).weight);
            b.mean = mean(scores);
            b.lanes = lanes;
            b.noteNull = noteNull;
            plan.body.put(key, b);
        }
        return plan;
    }

    /** Row of the rank listing. */
    public static final class RankRow {
        public final String key;
        public final long bucket;

        public RankRow(String key, long bucket) {
            this.key = key;
            this.bucket = bucket;
        }
    }

    /**
     * Keys by descending bucket. List.sort is TimSort and stable, so keys with
     * equal buckets keep first-seen order.
     */
    public static List<RankRow> rank(Plan plan, int limit) {
        List<RankRow> rows = new ArrayList<>();
        for (String key : plan.order) {
            rows.add(new RankRow(key, plan.body.get(key).bucket));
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
