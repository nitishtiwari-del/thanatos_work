// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Character tables for the regular expression dialect of the JavaScript
//! runtime without the `u` and `v` flags: class escapes, line terminators and
//! the `Canonicalize` operation used by the `i` flag.

use std::sync::OnceLock;

/// ECMAScript `LineTerminator`.
pub fn is_line_terminator(c: u16) -> bool {
    matches!(c, 0x000A | 0x000D | 0x2028 | 0x2029)
}

/// `.` without the `s` flag.
pub fn is_dot(c: u16) -> bool {
    !is_line_terminator(c)
}

/// `\s` in non-unicode mode: `WhiteSpace` and `LineTerminator`.
pub fn is_space(c: u16) -> bool {
    matches!(
        c,
        0x0009
            | 0x000A
            | 0x000B
            | 0x000C
            | 0x000D
            | 0x0020
            | 0x00A0
            | 0x1680
            | 0x2028
            | 0x2029
            | 0x202F
            | 0x205F
            | 0x3000
            | 0xFEFF
    ) || (0x2000..=0x200A).contains(&c)
}

/// `\d` in non-unicode mode.
pub fn is_digit(c: u16) -> bool {
    matches!(c, 0x30..=0x39)
}

/// `\w` in non-unicode mode.
pub fn is_word(c: u16) -> bool {
    is_digit(c) || (0x41..=0x5A).contains(&c) || (0x61..=0x7A).contains(&c) || c == 0x5F
}

/// ECMAScript `Canonicalize` in non-unicode mode: the single-code-unit
/// uppercase mapping, unless that mapping is an ASCII code unit while the
/// input is not.
pub fn canonicalize(c: u16) -> u16 {
    let ch = match char::from_u32(c as u32) {
        Some(ch) => ch,
        None => return c,
    };
    let mut it = ch.to_uppercase();
    let upper = it.next();
    if upper.is_none() || it.next().is_some() {
        return c;
    }
    let u = upper.unwrap() as u32;
    if u > 0xFFFF {
        return c;
    }
    let u = u as u16;
    if u < 128 && c >= 128 {
        c
    } else {
        u
    }
}

/// The canonicalize table for every BMP code unit.
pub fn canonicalize_table() -> &'static [u16; 0x10000] {
    static TABLE: OnceLock<Box<[u16; 0x10000]>> = OnceLock::new();
    TABLE.get_or_init(|| {
        let mut t = Box::new([0u16; 0x10000]);
        for (i, slot) in t.iter_mut().enumerate() {
            *slot = canonicalize(i as u16);
        }
        t
    })
}

/// Whether two code units are canonically equal with the `i` flag.
pub fn canon_eq(a: u16, b: u16) -> bool {
    let t = canonicalize_table();
    t[a as usize] == t[b as usize]
}

/// All code units of a sorted range list, expanded with canonical equivalents
/// when `ignore_case` is set. Returns a sorted list of disjoint ranges.
pub fn expand_ranges(ranges: &[(u16, u16)], ignore_case: bool) -> Vec<(u16, u16)> {
    if !ignore_case {
        let mut r = ranges.to_vec();
        r.sort_unstable();
        r.dedup();
        return coalesce(r);
    }
    let mut set = vec![false; 0x10000];
    let table = canonicalize_table();
    for (lo, hi) in ranges {
        for c in *lo..=*hi {
            set[table[c as usize] as usize] = true;
        }
    }
    // Also include every code unit whose canonicalised value is in the set:
    // `c` matches when `canonicalize(c)` is a member.
    let mut member = set.clone();
    for c in 0u16..=0xFFFF {
        if set[table[c as usize] as usize] {
            member[c as usize] = true;
        }
    }
    compact_set(&member)
}

/// Merges overlapping and touching ranges, so a binary search over the list
/// is exact.
fn coalesce(mut ranges: Vec<(u16, u16)>) -> Vec<(u16, u16)> {
    if ranges.is_empty() {
        return ranges;
    }
    ranges.sort_unstable();
    let mut out: Vec<(u16, u16)> = Vec::with_capacity(ranges.len());
    let (mut lo, mut hi) = ranges[0];
    for (a, b) in ranges.into_iter().skip(1) {
        if a <= hi.saturating_add(1) {
            hi = hi.max(b);
        } else {
            out.push((lo, hi));
            lo = a;
            hi = b;
        }
    }
    out.push((lo, hi));
    out
}

/// Turns a membership bitmap into a sorted, coalesced range list.
pub fn compact_set(set: &[bool]) -> Vec<(u16, u16)> {
    let mut out = Vec::new();
    let mut i = 0usize;
    while i < set.len() {
        if !set[i] {
            i += 1;
            continue;
        }
        let start = i;
        while i < set.len() && set[i] {
            i += 1;
        }
        out.push((start as u16, (i - 1) as u16));
    }
    out
}

/// The complement of a range list over the whole BMP.
pub fn complement_ranges(ranges: &[(u16, u16)]) -> Vec<(u16, u16)> {
    let mut sorted = ranges.to_vec();
    sorted.sort_unstable();
    let mut out = Vec::new();
    let mut next = 0u16;
    for (lo, hi) in sorted {
        if lo > next {
            out.push((next, lo - 1));
        }
        if hi == 0xFFFF {
            // The range reaches the end of the space the complement is over;
            // every range that follows it is inside it.
            return out;
        }
        next = hi + 1;
    }
    out.push((next, 0xFFFF));
    out
}

/// Whether `c` is in a sorted range list.
pub fn ranges_contain(ranges: &[(u16, u16)], c: u16) -> bool {
    let mut lo = 0usize;
    let mut hi = ranges.len();
    while lo < hi {
        let mid = (lo + hi) / 2;
        let (a, b) = ranges[mid];
        if c < a {
            hi = mid;
        } else if c > b {
            lo = mid + 1;
        } else {
            return true;
        }
    }
    false
}

/// `ID_Start` approximation for capture group names.
pub fn is_id_start(c: u16) -> bool {
    match char::from_u32(c as u32) {
        Some(ch) => {
            if ch.is_ascii_alphabetic() || ch == '$' || ch == '_' {
                return true;
            }
            ch.is_alphabetic() || ch == '\\'
        }
        None => false,
    }
}

/// `ID_Continue` approximation for capture group names.
pub fn is_id_continue(c: u16) -> bool {
    if is_id_start(c) {
        return true;
    }
    matches!(c, 0x200C | 0x200D)
        || char::from_u32(c as u32).map(|ch| ch.is_alphanumeric()) == Some(true)
}

#[cfg(test)]
mod tests {
    use super::complement_ranges;

    #[test]
    fn complements_stop_where_the_last_range_ends() {
        // A range that reaches the end of the space leaves no complement
        // after it: `[^￿]` must not match the unit the class contains.
        assert_eq!(
            complement_ranges(&[(0x30, 0x39)]),
            vec![(0x00, 0x2F), (0x3A, 0xFFFF)]
        );
        assert_eq!(complement_ranges(&[(0xFFFF, 0xFFFF)]), vec![(0x00, 0xFFFE)]);
        assert_eq!(complement_ranges(&[(0xFFFE, 0xFFFF)]), vec![(0x00, 0xFFFD)]);
        assert_eq!(complement_ranges(&[(0x30, 0xFFFF)]), vec![(0x00, 0x2F)]);
        assert!(complement_ranges(&[(0x00, 0xFFFF)]).is_empty());
    }

    #[test]
    fn complements_merge_overlapping_ranges() {
        assert_eq!(
            complement_ranges(&[(0x10, 0x20), (0x15, 0x30), (0x40, 0x50)]),
            vec![(0x00, 0x0F), (0x31, 0x3F), (0x51, 0xFFFF)]
        );
    }
}
