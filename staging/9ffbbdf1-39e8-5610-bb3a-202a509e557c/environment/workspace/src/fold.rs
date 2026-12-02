// Fold a migration record forward through the whole edition chain.
//
// The fold applies one link at a time, in CHAIN order, carrying the prior link's
// output into the next link. The terminal state after edition 2024 is the graded
// value; no single link's intermediate state is reported. Each per-link edition
// rule is encoded explicitly because the single terminal toolchain that actually
// runs this binary cannot reproduce an earlier edition's default for free.

use crate::json::Object;
use crate::links;

// The terminal per-record state a checker grades.
pub struct Terminal {
    pub owned: u64,     // elements absorbed by value across the whole chain
    pub render: String, // fallback-site rendering at the terminal edition
}

// The accumulated state across the whole invocation.
pub struct State {
    pub order: Vec<String>,
    pub keys: Vec<String>,
    pub terminals: Vec<Terminal>,
    pub drops: u64,  // disjoint-capture drop counter, whole-chain accumulation
    pub fold: u64,   // saturating/wrapping weight fold, whole-chain accumulation
    pub total: f64,  // float weight accumulation, rendered shortest round-trip
}

// Render an f64 through Rust's shortest round-trip, matching to_string: a whole
// value renders with no fractional part ("4"), a half renders "2.5". A port that
// reached for a fixed-precision formatter would render "4.0" or "2.50".
pub fn render_f64(v: f64) -> String {
    v.to_string()
}

// Model array IntoIterator: from edition 2021 each element is yielded by value
// and absorbed (owned += len); at the 2018 link the elements come back as shared
// references and the owned consumer cannot take them, so none is absorbed.
fn absorb_owned(elems: usize, link: usize) -> u64 {
    if links::active_at(links::INTO_ITER_OWNED_FROM, link) {
        elems as u64
    } else {
        0
    }
}

// Model disjoint closure capture: a 2018 link captures the whole struct and
// drops every field (drops += arity); a 2021-or-later link captures only the one
// used field and drops one.
fn capture_drops(arity: u64, link: usize) -> u64 {
    if links::active_at(links::DISJOINT_CAPTURE_FROM, link) {
        1
    } else {
        arity
    }
}

// Model the never-type fallback: edition 2024 resolves the diverging site to the
// never type and takes the diverging branch ("never"); earlier editions fall
// back to unit ("()").
fn fallback_render(link: usize) -> String {
    if links::active_at(links::NEVER_FALLBACK_FROM, link) {
        "never".to_string()
    } else {
        "()".to_string()
    }
}

// Model the fold policy: from the 1.75 link an overflowing accumulated fold
// saturates at u64::MAX; at the 1.36 and 1.56 links it wraps modulo 2^64.
fn fold_weight(running: u64, weight: u64, link: usize) -> u64 {
    if links::active_at(links::SATURATING_FOLD_FROM, link) {
        running.saturating_add(weight)
    } else {
        running.wrapping_add(weight)
    }
}

// A record is live at a link iff its element is absorbable by that link's
// IntoIterator rule, which is the 2021-onward owned-value behaviour. The terminal
// owned count, drop counter and fold therefore all depend on how far the chain
// advanced, never on one hop.
pub fn fold(records: &[(String, Object)]) -> State {
    let mut state = State {
        order: Vec::new(),
        keys: Vec::new(),
        terminals: Vec::new(),
        drops: 0,
        fold: 0,
        total: 0.0,
    };
    for (key, body) in records {
        let elems = match body.get_num("elems") {
            Some(n) => n as usize,
            None => 1,
        };
        let arity = match body.get_num("arity") {
            Some(n) => n as u64,
            None => 1,
        };
        let weight_f = body.get_num("weight").unwrap_or(0.0);
        let weight = weight_f as u64;
        let mut owned: u64 = 0;
        for link in 0..links::CHAIN.len() {
            owned += absorb_owned(elems, link);
            state.drops = state.drops.wrapping_add(capture_drops(arity, link));
            state.fold = fold_weight(state.fold, weight, link);
        }
        // The float total accumulates the raw weight once per record and is
        // rendered through the shortest round-trip, so a half weight keeps its
        // fractional part where an integer fold would truncate it.
        state.total += weight_f;
        let render = fallback_render(links::TERMINAL);
        if !state.keys.contains(key) {
            state.order.push(key.clone());
        }
        state.keys.push(key.clone());
        state.terminals.push(Terminal { owned, render });
    }
    state
}
