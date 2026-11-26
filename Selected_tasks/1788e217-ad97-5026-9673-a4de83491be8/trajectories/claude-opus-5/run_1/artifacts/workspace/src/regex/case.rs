//! `Canonicalize`: how a regular expression without the `u` flag folds case.

use std::collections::HashMap;
use std::sync::OnceLock;

/// The canonical form of a code unit: its upper case mapping, when that mapping
/// is a single code unit and does not leave the Latin 1 range.
pub fn canonicalize(unit: u16) -> u16 {
    if unit < 0x80 {
        return if (0x61..=0x7a).contains(&unit) {
            unit - 0x20
        } else {
            unit
        };
    }
    let ch = match char::from_u32(unit as u32) {
        Some(ch) => ch,
        None => return unit,
    };
    let mut upper = ch.to_uppercase();
    let first = match upper.next() {
        Some(first) => first,
        None => return unit,
    };
    if upper.next().is_some() {
        return unit;
    }
    let mut buffer = [0u16; 2];
    let encoded = first.encode_utf16(&mut buffer);
    if encoded.len() != 1 || encoded[0] < 0x80 {
        return unit;
    }
    encoded[0]
}

/// Calls `test` with every code unit that canonicalizes like `unit`, starting
/// with `unit` itself, until one of them answers true.
pub fn any_equivalent(unit: u16, mut test: impl FnMut(u16) -> bool) -> bool {
    if test(unit) {
        return true;
    }
    if let Some(units) = table().get(&canonicalize(unit)) {
        for &other in units {
            if other != unit && test(other) {
                return true;
            }
        }
    }
    false
}

/// Code units grouped by their canonical form, for the groups with more than one
/// member.
fn table() -> &'static HashMap<u16, Vec<u16>> {
    static TABLE: OnceLock<HashMap<u16, Vec<u16>>> = OnceLock::new();
    TABLE.get_or_init(|| {
        let mut table: HashMap<u16, Vec<u16>> = HashMap::new();
        for unit in 0..=u16::MAX {
            table.entry(canonicalize(unit)).or_default().push(unit);
        }
        table.retain(|_, units| units.len() > 1);
        table
    })
}

#[cfg(test)]
mod tests {
    use super::{any_equivalent, canonicalize};

    #[test]
    fn folds_like_the_runtime() {
        assert_eq!(canonicalize(b'a' as u16), b'A' as u16);
        assert_eq!(canonicalize(b'A' as u16), b'A' as u16);
        assert_eq!(canonicalize(b'1' as u16), b'1' as u16);
        // The long s and the Kelvin sign keep their identity without the `u` flag.
        assert_eq!(canonicalize(0x017f), 0x017f);
        assert_eq!(canonicalize(0x212a), 0x212a);
        // Sharp s has a two code unit upper case mapping.
        assert_eq!(canonicalize(0x00df), 0x00df);
        assert_eq!(canonicalize(0x00e0), 0x00c0);
        assert_eq!(canonicalize(0xd800), 0xd800);
        // Final sigma, sigma and capital sigma share a canonical form.
        assert!(any_equivalent(0x03c2, |unit| unit == 0x03c3));
        assert!(!any_equivalent(b'k' as u16, |unit| unit == 0x212a));
    }
}
