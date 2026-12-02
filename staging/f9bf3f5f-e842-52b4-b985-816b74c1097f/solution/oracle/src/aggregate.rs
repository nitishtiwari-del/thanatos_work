//! Aggregation primitives for gsonkit, ported from the Java source.

pub const STRIDE: i64 = 10;
pub const LANES: i64 = 6;

/// One decoded directive record.
pub struct Record {
    pub key: String,
    pub weight: i64,
    pub score: f64,
    pub has_note: bool,
    pub ts: String,
}

/// Per-key aggregate.
pub struct Body {
    pub count: usize,
    pub bucket: i64,
    pub mean: f64,
    pub lanes: Vec<i64>,
    pub note_null: bool,
}

/// Plan keeps first-seen key order, which a bare HashMap cannot.
pub struct Plan {
    pub order: Vec<String>,
    pub body: std::collections::HashMap<String, Body>,
}

/// lane_for folds the remainder back into [0, LANES), matching Math.floorMod.
/// Rust's `%` keeps the dividend's sign; floorMod takes the divisor's.
pub fn lane_for(weight: i64) -> i64 {
    let r = weight % LANES;
    if r < 0 {
        r + LANES
    } else {
        r
    }
}

/// bucket_for floors toward negative infinity, matching Math.floorDiv.
/// Rust's `/` truncates toward zero, so -1 / 10 is 0; floorDiv gives -1.
pub fn bucket_for(weight: i64) -> i64 {
    let q = weight / STRIDE;
    let r = weight % STRIDE;
    if r != 0 && ((r < 0) != (STRIDE < 0)) {
        q - 1
    } else {
        q
    }
}

/// round_half_to_even reproduces BigDecimal.setScale(1, HALF_EVEN).
///
/// Scaling by ten first is WRONG and the difference is observable:
/// 0.35 is really 0.34999..., but 0.35*10 rounds to exactly 3.5 in f64, so a
/// scaled round reports 0.4 where HALF_EVEN reports 0.3. Formatting to the
/// requested precision and parsing back rounds the true binary value
/// ties-to-even, which is the rule Java's HALF_EVEN applies.
pub fn round_half_to_even(v: f64, places: usize) -> f64 {
    format!("{:.*}", places, v).parse::<f64>().unwrap_or(v)
}

/// Arithmetic mean, reported to one decimal place, half-to-even.
pub fn mean(values: &[f64]) -> f64 {
    if values.is_empty() {
        return 0.0;
    }
    let total: f64 = values.iter().sum();
    round_half_to_even(total / values.len() as f64, 1)
}

/// summarise groups records by key, preserving first-seen order.
pub fn summarise(records: &[Record]) -> Plan {
    let mut order: Vec<String> = Vec::new();
    let mut grouped: std::collections::HashMap<String, Vec<usize>> =
        std::collections::HashMap::new();
    for (i, record) in records.iter().enumerate() {
        if !grouped.contains_key(&record.key) {
            order.push(record.key.clone());
        }
        grouped.entry(record.key.clone()).or_default().push(i);
    }

    let mut body: std::collections::HashMap<String, Body> = std::collections::HashMap::new();
    for key in &order {
        let idxs = &grouped[key];
        let scores: Vec<f64> = idxs.iter().map(|&i| records[i].score).collect();
        let mut lanes: Vec<i64> = Vec::new();
        let mut note_null = false;
        for &i in idxs {
            let lane = lane_for(records[i].weight);
            if !lanes.contains(&lane) {
                lanes.push(lane);
            }
            if !records[i].has_note {
                note_null = true;
            }
        }
        lanes.sort();
        body.insert(
            key.clone(),
            Body {
                count: idxs.len(),
                bucket: bucket_for(records[idxs[0]].weight),
                mean: mean(&scores),
                lanes,
                note_null,
            },
        );
    }
    Plan { order, body }
}

/// Row of the rank listing.
pub struct RankRow {
    pub key: String,
    pub bucket: i64,
}

/// rank sorts by descending bucket with a STABLE sort, so equal buckets keep
/// first-seen order exactly as Java's TimSort does.
pub fn rank(plan: &Plan, limit: i64) -> Vec<RankRow> {
    let mut rows: Vec<RankRow> = plan
        .order
        .iter()
        .map(|key| RankRow {
            key: key.clone(),
            bucket: plan.body[key].bucket,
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
