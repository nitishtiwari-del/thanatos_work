// The edition-chain fold, re-expressed for the terminal 2024 / 1.85 toolchain.
//
// The source split its behaviour across links.rs and fold.rs; this port folds
// both into one module, because the migrated tree no longer carries the source
// marker layout. The chain table and every per-link edition and toolchain rule
// are encoded explicitly: the terminal toolchain cannot be trusted to reproduce
// an earlier link's default, so each rule is gated on the link's position in the
// chain.

use crate::json::Object;

pub struct Link {
    pub toolchain: &'static str,
    pub edition: &'static str,
}

pub const CHAIN: &[Link] = &[
    Link { toolchain: "1.36", edition: "2018" },
    Link { toolchain: "1.56", edition: "2021" },
    Link { toolchain: "1.75", edition: "2021" },
    Link { toolchain: "1.85", edition: "2024" },
];

pub const INTO_ITER_OWNED_FROM: usize = 1;
pub const DISJOINT_CAPTURE_FROM: usize = 1;
pub const NEVER_FALLBACK_FROM: usize = 3;
pub const SATURATING_FOLD_FROM: usize = 2;
pub const TERMINAL: usize = 3;

pub fn active_at(landing: usize, link: usize) -> bool {
    link >= landing
}

pub fn index_of(toolchain: &str) -> Option<usize> {
    CHAIN.iter().position(|l| l.toolchain == toolchain)
}

pub struct Terminal {
    pub owned: u64,
    pub render: String,
}

pub struct State {
    pub order: Vec<String>,
    pub keys: Vec<String>,
    pub terminals: Vec<Terminal>,
    pub drops: u64,
    pub fold: u64,
    pub total: f64,
}

// Render an f64 through Rust's shortest round-trip, matching the source: a whole
// value renders "4" and a half renders "2.5", never a fixed-precision form.
pub fn render_f64(v: f64) -> String {
    v.to_string()
}

fn absorb_owned(elems: usize, link: usize) -> u64 {
    // The terminal edition yields owned values at every link; gate the absorption
    // behind the 2021 link so the 2018 link absorbs nothing, matching the source.
    if active_at(INTO_ITER_OWNED_FROM, link) {
        elems as u64
    } else {
        0
    }
}

fn capture_drops(arity: u64, link: usize) -> u64 {
    // Gate the whole-struct drop on the 2018 link; drop one from the 2021 link.
    if active_at(DISJOINT_CAPTURE_FROM, link) {
        1
    } else {
        arity
    }
}

fn fallback_render(link: usize) -> String {
    // Gate the diverging "never" render on the edition 2024 terminal link.
    if active_at(NEVER_FALLBACK_FROM, link) {
        "never".to_string()
    } else {
        "()".to_string()
    }
}

fn fold_weight(running: u64, weight: u64, link: usize) -> u64 {
    // saturating_add exists on 1.85, so gate saturation on the 1.75 link and wrap
    // before it, matching the source toolchain policy change.
    if active_at(SATURATING_FOLD_FROM, link) {
        running.saturating_add(weight)
    } else {
        running.wrapping_add(weight)
    }
}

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
        for link in 0..CHAIN.len() {
            owned += absorb_owned(elems, link);
            state.drops = state.drops.wrapping_add(capture_drops(arity, link));
            state.fold = fold_weight(state.fold, weight, link);
        }
        state.total += weight_f;
        let render = fallback_render(TERMINAL);
        if !state.keys.contains(key) {
            state.order.push(key.clone());
        }
        state.keys.push(key.clone());
        state.terminals.push(Terminal { owned, render });
    }
    state
}
