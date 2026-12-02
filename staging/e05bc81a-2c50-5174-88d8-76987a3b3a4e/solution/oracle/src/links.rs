// The pinned Rust toolchain-and-edition chain, re-created offline on the
// edition-2024 terminal link. The links MUST compose in the fixed order
// 1.56.1 -> 1.65 -> 1.75 -> 1.85: the terminal state is a function of the
// composition, not of any single link. The link at which each default flips is
// pinned to the source contract, not inferred from the terminal link alone.

pub const CHAIN: &[&str] = &["1.56.1", "1.65", "1.75", "1.85"];

// `array.into_iter()` yields owned values from the edition-2024 boundary, which
// in the pinned chain lands at the 1.85 link.
pub const OWNED_ITER_FROM: &str = "1.85";

// The debug-overflow panic payload carries operand values from the 1.65 link.
pub const VALUED_OVERFLOW_FROM: &str = "1.65";

pub struct ChainState {
    pub owned_iter: bool,
    pub valued_overflow: bool,
    pub deprecations: Vec<String>,
    pub ledger: Vec<String>,
}

// Fold the full chain left to right and return the composed terminal state plus
// the per-link ledger. A terminal flag is whatever the last link that touched it
// set; composing the links out of order would leave a flag wrong.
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
        if request_ref_fold && ge(link, OWNED_ITER_FROM) {
            deprecations.push(format!("ref-fold@{}", link));
        }
        let iter_tag = if owned_iter { 'o' } else { 'r' };
        let ovf_tag = if valued_overflow { 'v' } else { 'p' };
        ledger.push(format!("{}:{}{}", link, iter_tag, ovf_tag));
    }

    ChainState { owned_iter, valued_overflow, deprecations, ledger }
}

// Compare two dotted version strings numerically, component by component.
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
