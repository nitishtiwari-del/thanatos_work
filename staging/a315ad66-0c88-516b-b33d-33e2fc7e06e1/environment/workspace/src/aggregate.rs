//! Aggregation primitives for bufkit.
//!
//! The bucketing, width and rendering helpers are deliberately explicit: they
//! are the observable contract of the buffer summary surface, not an
//! implementation detail.

pub const STRIDE: i64 = 10;
pub const LANES: i64 = 6;

/// One decoded buffer-segment record.
pub struct Record {
    pub label: String,
    pub offset: i64,
    pub content: String,
    pub ts: String,
}

/// Per-label aggregate.
pub struct Body {
    pub count: usize,
    pub bucket: i64,
    pub mean: f64,
    pub lanes: Vec<i64>,
}

/// Plan keeps first-seen label order, which a bare HashMap cannot promise.
pub struct Plan {
    pub order: Vec<String>,
    pub body: std::collections::HashMap<String, Body>,
}

/// bucket_for truncates toward zero, matching Rust's integer `/`.
/// -1 / 10 is 0 here; Math.floorDiv in Java would give -1 instead.
pub fn bucket_for(offset: i64) -> i64 {
    offset / STRIDE
}

/// lane_for keeps the dividend's sign, matching Rust's `%`.
/// -1 % 6 is -1 here; Math.floorMod in Java would fold it to 5 instead.
pub fn lane_for(offset: i64) -> i64 {
    offset % LANES
}

/// width counts Unicode scalar values, matching `chars().count()`.
/// An astral char counts as 1 here; Java's String.length() counts 2.
pub fn width(content: &str) -> i64 {
    content.chars().count() as i64
}

/// round_half_to_even reproduces `format!("{:.1}", v)`.
///
/// Scaling by ten first is WRONG and the difference is observable:
/// 0.35 is really 0.34999..., but 0.35*10 rounds to exactly 3.5 in f64, so a
/// scaled round reports 0.4 where the formatter reports 0.3. Formatting to the
/// requested precision rounds the true binary value ties-to-even.
pub fn round_half_to_even(v: f64, places: usize) -> f64 {
    format!("{:.*}", places, v).parse::<f64>().unwrap_or(v)
}

/// Arithmetic mean of the widths, reported to one decimal place, half-to-even.
pub fn mean(values: &[f64]) -> f64 {
    if values.is_empty() {
        return 0.0;
    }
    let total: f64 = values.iter().sum();
    round_half_to_even(total / values.len() as f64, 1)
}

/// summarise groups records by label, preserving first-seen order.
pub fn summarise(records: &[Record]) -> Plan {
    let mut order: Vec<String> = Vec::new();
    let mut grouped: std::collections::HashMap<String, Vec<usize>> =
        std::collections::HashMap::new();
    for (i, record) in records.iter().enumerate() {
        if !grouped.contains_key(&record.label) {
            order.push(record.label.clone());
        }
        grouped.entry(record.label.clone()).or_default().push(i);
    }

    let mut body: std::collections::HashMap<String, Body> = std::collections::HashMap::new();
    for label in &order {
        let idxs = &grouped[label];
        let widths: Vec<f64> = idxs.iter().map(|&i| width(&records[i].content) as f64).collect();
        let mut lanes: Vec<i64> = Vec::new();
        for &i in idxs {
            let lane = lane_for(records[i].offset);
            if !lanes.contains(&lane) {
                lanes.push(lane);
            }
        }
        lanes.sort();
        body.insert(
            label.clone(),
            Body {
                count: idxs.len(),
                bucket: bucket_for(records[idxs[0]].offset),
                mean: mean(&widths),
                lanes,
            },
        );
    }
    Plan { order, body }
}

/// Row of the rank listing.
pub struct RankRow {
    pub label: String,
    pub bucket: i64,
}

/// rank sorts by descending bucket with a STABLE sort, so equal buckets keep
/// first-seen order exactly as the source consumer observes them.
pub fn rank(plan: &Plan, limit: i64) -> Vec<RankRow> {
    let mut rows: Vec<RankRow> = plan
        .order
        .iter()
        .map(|label| RankRow {
            label: label.clone(),
            bucket: plan.body[label].bucket,
        })
        .collect();
    rows.sort_by(|a, b| b.bucket.cmp(&a.bucket));
    let mut limit = limit;
    if limit < 0 {
        limit = 0;
    }
    let limit = (limit as usize).min(rows.len());
    rows.truncate(limit);
    rows
}
