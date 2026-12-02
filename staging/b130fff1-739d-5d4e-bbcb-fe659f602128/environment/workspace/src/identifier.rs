//! Dot-separated prerelease and build-metadata identifiers and their SemVer
//! total order. The numeric-versus-alphanumeric rule here is the observable
//! contract of every comparison the tool emits, not an implementation detail.

use core::cmp::Ordering;

/// One dot-separated prerelease or build-metadata segment.
///
/// A segment made only of ASCII digits is numeric; anything containing a letter
/// or a hyphen is alphanumeric. The distinction drives the SemVer ordering: a
/// numeric segment is always less than an alphanumeric one, numeric segments
/// compare by value, alphanumeric segments compare by ASCII bytes.
#[derive(Clone, PartialEq, Eq)]
pub enum Segment {
    Numeric(u64),
    Alpha(String),
}

impl Segment {
    pub fn parse(text: &str) -> Segment {
        if !text.is_empty() && text.bytes().all(|b| b.is_ascii_digit()) {
            // Numeric identifiers must not carry a leading zero; the parser
            // rejects that before a Segment is ever built, so a bare parse of
            // the digits is total here.
            Segment::Numeric(text.parse::<u64>().expect("digits fit u64"))
        } else {
            Segment::Alpha(text.to_string())
        }
    }
}

impl Ord for Segment {
    fn cmp(&self, other: &Segment) -> Ordering {
        match (self, other) {
            (Segment::Numeric(a), Segment::Numeric(b)) => a.cmp(b),
            (Segment::Alpha(a), Segment::Alpha(b)) => a.as_bytes().cmp(b.as_bytes()),
            // Any numeric identifier is always less than any non-numeric one.
            (Segment::Numeric(_), Segment::Alpha(_)) => Ordering::Less,
            (Segment::Alpha(_), Segment::Numeric(_)) => Ordering::Greater,
        }
    }
}

impl PartialOrd for Segment {
    fn partial_cmp(&self, other: &Segment) -> Option<Ordering> {
        Some(self.cmp(other))
    }
}

/// Compare two prerelease strings under the SemVer rule.
///
/// An empty prerelease is the ordinary release and is GREATER than any nonempty
/// prerelease. Otherwise the dot-separated segments compare left to right, and
/// a prefix is less than the longer string it prefixes.
pub fn compare_pre(a: &str, b: &str) -> Ordering {
    match (a.is_empty(), b.is_empty()) {
        (true, true) => Ordering::Equal,
        (true, false) => Ordering::Greater,
        (false, true) => Ordering::Less,
        (false, false) => compare_segments(a, b),
    }
}

fn compare_segments(a: &str, b: &str) -> Ordering {
    let mut left = a.split('.');
    let mut right = b.split('.');
    loop {
        match (left.next(), right.next()) {
            (Some(x), Some(y)) => {
                let ordering = Segment::parse(x).cmp(&Segment::parse(y));
                if ordering != Ordering::Equal {
                    return ordering;
                }
            }
            // A shorter prerelease is less than a longer one that extends it.
            (None, Some(_)) => return Ordering::Less,
            (Some(_), None) => return Ordering::Greater,
            (None, None) => return Ordering::Equal,
        }
    }
}
