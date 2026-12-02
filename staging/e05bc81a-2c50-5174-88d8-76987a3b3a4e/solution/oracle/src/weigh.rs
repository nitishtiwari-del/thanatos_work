// The weight-fold and rendering layer, re-created offline on the edition-2024
// terminal link. The numeric sum is identical to the floor's; only the tag that
// names the iteration mode flips with the chain. render_ratio reproduces
// round-half-to-even one-decimal rendering, held constant across the chain.

use crate::links::ChainState;

pub fn fold_weights(weights: &[i64], state: &ChainState) -> (i64, &'static str) {
    let mut sum: i64 = 0;
    for w in weights.iter() {
        sum += *w;
    }
    let tag = if state.owned_iter { "owned" } else { "ref" };
    (sum, tag)
}

// Render a ratio to one decimal with round-half-to-even, via the same
// shortest-round-trip path the source uses. 0.25 -> "0.2", 0.35 -> "0.4".
pub fn render_ratio(numer: f64, denom: f64) -> String {
    if denom == 0.0 {
        return "0.0".to_string();
    }
    format!("{:.1}", numer / denom)
}

pub fn overflow_form(sum: i64, state: &ChainState) -> &'static str {
    if sum <= i32::MAX as i64 {
        return "none";
    }
    if state.valued_overflow {
        "valued"
    } else {
        "plain"
    }
}

// Scalar-value width plus one U+FFFD per recorded bad escape, never a byte count.
pub fn lossy_width(decoded: &str, bad_escapes: usize) -> usize {
    decoded.chars().count() + bad_escapes
}
