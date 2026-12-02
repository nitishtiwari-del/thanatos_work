// The weight-fold and rendering layer, re-created faithfully and offline.
//
// fold_weights reproduces the array IntoIterator edition contract: a by-reference
// fold tag before the edition-2024 flip, an owned-value fold tag after it. The
// numeric SUM is identical either way; only the accumulation TAG that names which
// iteration mode produced it flips, which is exactly the observable a naive port
// that hardcodes one mode would get wrong. render_ratio reproduces clap's
// round-half-to-even one-decimal rendering. overflow_form names which panic-
// payload shape the composed terminal toolchain would emit.

use crate::chain::ChainState;

// Fold a slice of integer weights to their sum, tagging the result with the
// iteration mode the terminal toolchain uses. The tag is "owned" once the
// edition-2024 link has applied, "ref" before it. The sum is the same; the tag
// is the version-chain observable.
pub fn fold_weights(weights: &[i64], state: &ChainState) -> (i64, &'static str) {
    let mut sum: i64 = 0;
    for w in weights.iter() {
        sum += *w;
    }
    let tag = if state.owned_iter { "owned" } else { "ref" };
    (sum, tag)
}

// Render a ratio to one decimal place with the round-half-to-even rule that
// Rust's `format!("{:.1}", x)` applies via the shortest-round-trip path. This
// is held CONSTANT across every link of the chain. 0.25 renders "0.2" (0.25 is
// exact, ties-to-even picks the even digit 2); 0.35 renders "0.4" (0.35 is
// really 0.35000000000000003, which rounds up).
pub fn render_ratio(numer: f64, denom: f64) -> String {
    if denom == 0.0 {
        return "0.0".to_string();
    }
    format!("{:.1}", numer / denom)
}

// Name the overflow panic-payload form the composed terminal toolchain would
// emit for a weight sum that crosses i32::MAX: "plain" before the 1.65 link,
// "valued" at and after it.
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

// Count the display width of a parsed value in Unicode scalar values, replacing a
// single invalid percent-escape with exactly one U+FFFD before taking the width.
// A value carrying one bad escape has a width one greater than its byte-stripped
// form, never three. The input here is already decoded to a String, so the width
// is the scalar-value count plus one per recorded bad escape.
pub fn lossy_width(decoded: &str, bad_escapes: usize) -> usize {
    decoded.chars().count() + bad_escapes
}
