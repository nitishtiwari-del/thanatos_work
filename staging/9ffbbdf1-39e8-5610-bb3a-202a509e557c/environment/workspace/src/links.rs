// The edition-chain link table, re-created faithfully and offline.
//
// The chain is 2018 -> 2021 -> 2021 -> 2024, carried on toolchains
// 1.36 -> 1.56 -> 1.75 -> 1.85. Each link carries the Rust edition and toolchain
// defaults that are observable at that link and that differ from an adjacent
// link. The link order is load-bearing: a record is folded forward through the
// links in THIS order, with the prior link's output as the next link's input, so
// an effect introduced at one link compounds into every later link.

// One link of the chain: its toolchain tag and its edition.
pub struct Link {
    pub toolchain: &'static str,
    pub edition: &'static str,
}

// The pinned chain, in order. The terminal link is the one a checker grades.
pub const CHAIN: &[Link] = &[
    Link { toolchain: "1.36", edition: "2018" },
    Link { toolchain: "1.56", edition: "2021" },
    Link { toolchain: "1.75", edition: "2021" },
    Link { toolchain: "1.85", edition: "2024" },
];

// The landing link index of each version default. A default is ACTIVE at a link
// if the link's index is at or past the landing index.
//
// Array IntoIterator yields owned values from edition 2021 (the 2018 -> 2021
// link, index 1). Disjoint closure capture also lands at edition 2021 (index 1).
// The never-type fallback inverts at edition 2024 (the terminal link, index 3).
// The saturating fold policy lands at the 1.75 toolchain link (index 2).
pub const INTO_ITER_OWNED_FROM: usize = 1;
pub const DISJOINT_CAPTURE_FROM: usize = 1;
pub const NEVER_FALLBACK_FROM: usize = 3;
pub const SATURATING_FOLD_FROM: usize = 2;

// The terminal link index, which is the one a checker grades.
pub const TERMINAL: usize = 3;

pub fn active_at(landing: usize, link: usize) -> bool {
    link >= landing
}

// Resolve a chain toolchain tag to its link index, for --apply order checking.
pub fn index_of(toolchain: &str) -> Option<usize> {
    CHAIN.iter().position(|l| l.toolchain == toolchain)
}
