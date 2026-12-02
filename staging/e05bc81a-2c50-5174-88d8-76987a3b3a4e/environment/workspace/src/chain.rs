// The pinned Rust toolchain-and-edition chain, re-created faithfully and offline.
//
// clap v3.2.25 declares a Rust 1.56.1 / edition 2021 floor and is carried across
// 1.56.1/2021 -> 1.65/2021 -> 1.75/2021 -> 1.85/2024. Each link flips a different
// toolchain or edition default. The flips, the link they land at, and the order
// the links compose in are the observable contract: a reader cannot infer from
// the statement that the array IntoIterator owned-value default flips only at the
// edition boundary (the 1.75->1.85 link) rather than at the floor.

// The ordered chain. The links MUST compose in this order: the terminal state is
// a function of the composition, not of any single link. Each entry is the
// toolchain version; the edition flips to 2024 only at the final link.
pub const CHAIN: &[&str] = &["1.56.1", "1.65", "1.75", "1.85"];

// The link at which `array.into_iter()` stops resolving through the edition-2021
// by-reference compatibility shim and starts yielding OWNED values. This is the
// edition 2024 boundary, which in the pinned chain lands at the 1.85 link.
pub const OWNED_ITER_FROM: &str = "1.85";

// The link at which the debug-overflow panic payload stops being the plain
// `attempt to add with overflow` string and starts carrying the operand values.
// In the pinned chain this lands at the 1.65 link.
pub const VALUED_OVERFLOW_FROM: &str = "1.65";

pub struct ChainState {
    // Terminal flag: does `array.into_iter()` yield owned values after the full
    // composition. True only once the edition-2024 link has applied.
    pub owned_iter: bool,
    // Terminal flag: does the overflow panic payload carry operand values.
    pub valued_overflow: bool,
    pub deprecations: Vec<String>,
    pub ledger: Vec<String>,
}

// Fold the full chain left to right and return the composed terminal state plus
// the per-link ledger. A terminal flag is whatever the last link that touched it
// set; composing the links out of order would leave a flag wrong. The optional
// `request_ref_fold` plan flag asks for the edition-2021 by-reference fold
// explicitly, which is DEPRECATED (not removed) once owned iteration is the
// default.
pub fn apply_chain(request_ref_fold: bool) -> ChainState {
    let mut ledger: Vec<String> = Vec::new();
    let mut owned_iter = false;
    let mut valued_overflow = false;
    let mut deprecations: Vec<String> = Vec::new();

    for link in CHAIN.iter() {
        if ge(link, OWNED_ITER_FROM) {
            owned_iter = true;
        }
        if ge(link, VALUED_OVERFLOW_FROM) {
            valued_overflow = true;
        }
        // Requesting the by-reference fold explicitly is DEPRECATED, not removed,
        // once owned iteration is the default: it warns but is still honoured.
        if request_ref_fold && ge(link, OWNED_ITER_FROM) {
            deprecations.push(format!("ref-fold@{}", link));
        }
        let iter_tag = if owned_iter { 'o' } else { 'r' };
        let ovf_tag = if valued_overflow { 'v' } else { 'p' };
        ledger.push(format!("{}:{}{}", link, iter_tag, ovf_tag));
    }

    ChainState { owned_iter, valued_overflow, deprecations, ledger }
}

// Compare two dotted version strings numerically, component by component, so
// "1.75" < "1.85" and "1.56.1" < "1.65" order correctly rather than
// lexicographically (a lexicographic compare would put "1.75" after "1.85"
// only by luck and would mis-order "1.100").
fn ge(a: &str, b: &str) -> bool {
    let pa: Vec<u64> = a.split('.').map(|c| c.parse::<u64>().unwrap_or(0)).collect();
    let pb: Vec<u64> = b.split('.').map(|c| c.parse::<u64>().unwrap_or(0)).collect();
    let n = pa.len().max(pb.len());
    for i in 0..n {
        let x = pa.get(i).copied().unwrap_or(0);
        let y = pb.get(i).copied().unwrap_or(0);
        if x != y {
            return x > y;
        }
    }
    true
}
