//! The `rank_bm25()` SQL function from the `sqlite-fts4` package, used to
//! order FTS4 search results.

use rusqlite::functions::FunctionFlags;
use rusqlite::Connection;

/// Decode the output of `matchinfo(table, 'pcnalx')` and score the row.
pub fn rank_bm25(raw: &[u8]) -> Option<f64> {
    if raw.is_empty() {
        return None;
    }
    let ints: Vec<u32> = raw
        .chunks_exact(4)
        .map(|c| u32::from_ne_bytes([c[0], c[1], c[2], c[3]]))
        .collect();
    if ints.len() < 3 {
        return None;
    }
    let phrase_count = ints[0] as usize;
    let column_count = ints[1] as usize;
    let total_row_count = ints[2] as f64;

    let a_start = 3;
    let l_start = a_start + column_count;
    let x_start = l_start + column_count;
    if ints.len() < x_start + 3 * phrase_count * column_count {
        return None;
    }

    // How much should multiple matches in the same document increase the score?
    let k = 1.2f64;
    // How much should document length affect the score?
    let b = 0.75f64;
    let mut score = 0.0f64;

    for phrase_index in 0..phrase_count {
        for column_index in 0..column_count {
            let average_num_tokens = ints[a_start + column_index] as f64;
            let num_tokens = ints[l_start + column_index] as f64;
            let d = if average_num_tokens == 0.0 {
                0.0
            } else {
                1.0 - b + (b * (num_tokens / average_num_tokens))
            };
            let base = x_start + 3 * (phrase_index * column_count + column_index);
            let term_frequency = ints[base] as f64;
            let docs_with_hits = ints[base + 2] as f64;
            let idf = f64::max(
                ((total_row_count - docs_with_hits + 0.5) / (docs_with_hits + 0.5)).ln(),
                0.0,
            );
            let denom = term_frequency + (k * d);
            let rhs = if denom == 0.0 {
                0.0
            } else {
                (term_frequency * (k + 1.0)) / denom
            };
            score += idf * rhs;
        }
    }
    Some(-score)
}

pub fn register(conn: &Connection) -> rusqlite::Result<()> {
    conn.create_scalar_function(
        "rank_bm25",
        1,
        FunctionFlags::SQLITE_DETERMINISTIC,
        |ctx| {
            let raw = ctx.get_raw(0);
            let value = match raw {
                rusqlite::types::ValueRef::Blob(b) => rank_bm25(b),
                rusqlite::types::ValueRef::Null => None,
                _ => None,
            };
            Ok(value)
        },
    )
}
