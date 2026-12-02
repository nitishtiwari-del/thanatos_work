// Aggregation primitives for dotplan, ported from the Python source.

pub const STRIDE: i64 = 10;
pub const LANES: i64 = 6;

// One decoded directive record.
pub struct Record {
    pub target: String,
    pub weight: i64,
    pub score: f64,
    pub ts: String,
}

// Per-target aggregate.
pub struct Body {
    pub count: usize,
    pub bucket: i64,
    pub mean: f64,
    pub lanes: Vec<i64>,
}

// Plan keeps first-seen target order, which a bare HashMap cannot.
pub struct Plan {
    pub order: Vec<String>,
    pub body: std::collections::HashMap<String, Body>,
}

// bucket_for floors toward negative infinity.
// Rust's `/` truncates toward zero; Python's `//` floors, so -1 // 10 is -1.
pub fn bucket_for(weight: i64) -> i64 {
    let q = weight / STRIDE;
    let r = weight % STRIDE;
    if r != 0 && ((r < 0) != (STRIDE < 0)) {
        q - 1
    } else {
        q
    }
}

// lane_for folds the remainder back into [0, LANES).
// Rust's `%` keeps the dividend's sign; Python's takes the divisor's.
pub fn lane_for(weight: i64) -> i64 {
    let r = weight % LANES;
    if r < 0 {
        r + LANES
    } else {
        r
    }
}

// round_half_to_even reproduces CPython round(x, 1).
//
// Scaling by ten first is WRONG and the difference is observable:
// 0.35 is really 0.34999..., but 0.35*10 rounds to exactly 3.5 in f64, so a
// scaled round reports 0.4 where CPython reports 0.3. Formatting to the
// requested precision and parsing back rounds the true binary value
// ties-to-even, which is the rule CPython's round() applies.
pub fn round_half_to_even(v: f64, places: usize) -> f64 {
    format!("{:.*}", places, v).parse::<f64>().unwrap_or(v)
}

// mean is the arithmetic mean, reported to one decimal place.
pub fn mean(values: &[f64]) -> f64 {
    if values.is_empty() {
        return 0.0;
    }
    let total: f64 = values.iter().sum();
    round_half_to_even(total / values.len() as f64, 1)
}

// plan groups directives by target, preserving first-seen order.
pub fn plan(records: &[Record]) -> Plan {
    let mut order: Vec<String> = Vec::new();
    let mut grouped: std::collections::HashMap<String, Vec<usize>> =
        std::collections::HashMap::new();
    for (i, record) in records.iter().enumerate() {
        if !grouped.contains_key(&record.target) {
            order.push(record.target.clone());
        }
        grouped.entry(record.target.clone()).or_default().push(i);
    }

    let mut body: std::collections::HashMap<String, Body> = std::collections::HashMap::new();
    for target in &order {
        let idxs = &grouped[target];
        let weights: Vec<i64> = idxs.iter().map(|&i| records[i].weight).collect();
        let scores: Vec<f64> = idxs.iter().map(|&i| records[i].score).collect();
        let mut lanes: Vec<i64> = Vec::new();
        for &weight in &weights {
            let lane = lane_for(weight);
            if !lanes.contains(&lane) {
                lanes.push(lane);
            }
        }
        lanes.sort();
        body.insert(
            target.clone(),
            Body {
                count: idxs.len(),
                bucket: bucket_for(weights[0]),
                mean: mean(&scores),
                lanes,
            },
        );
    }
    Plan { order, body }
}

// RankRow is one row of the rank listing.
pub struct RankRow {
    pub target: String,
    pub bucket: i64,
}

// rank sorts by descending bucket with a STABLE sort, so equal buckets keep
// first-seen order exactly as Python's sorted() does.
pub fn rank(plan: &Plan, limit: i64) -> Vec<RankRow> {
    let mut rows: Vec<RankRow> = plan
        .order
        .iter()
        .map(|target| RankRow {
            target: target.clone(),
            bucket: plan.body[target].bucket,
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
