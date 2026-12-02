//! Version requirements and the match rule, following Cargo's interpretation.
//!
//! Only the operators the tool exercises are implemented: exact (=), greater
//! (>), greater-or-equal (>=), less (<), less-or-equal (<=) and the bare caret
//! default. The prerelease-admission rule is the subtle, non-obvious part: a
//! version carrying a prerelease matches only when some comparator shares its
//! exact major.minor.patch and itself carries a nonempty prerelease.

use crate::identifier::compare_pre;
use crate::version::{ParseError, Version};
use core::cmp::Ordering;

#[derive(Clone, Copy, PartialEq)]
pub enum Op {
    Exact,
    Greater,
    GreaterEq,
    Less,
    LessEq,
    Caret,
}

#[derive(Clone)]
pub struct Comparator {
    pub op: Op,
    pub major: u64,
    pub minor: u64,
    pub patch: u64,
    pub pre: String,
}

fn fail(reason: &str) -> ParseError {
    ParseError { reason: reason.to_string() }
}

fn parse_u64(text: &str) -> Result<u64, ParseError> {
    if text.is_empty() || !text.bytes().all(|b| b.is_ascii_digit()) {
        return Err(fail("unexpected character in version requirement"));
    }
    if text.len() > 1 && text.starts_with('0') {
        return Err(fail("invalid leading zero in version requirement"));
    }
    text.parse::<u64>().map_err(|_| fail("value in version requirement exceeds u64::MAX"))
}

pub struct VersionReq {
    pub comparators: Vec<Comparator>,
}

impl VersionReq {
    pub fn parse(text: &str) -> Result<VersionReq, ParseError> {
        let trimmed = text.trim();
        if trimmed.is_empty() {
            return Err(fail("empty version requirement"));
        }
        let mut comparators = Vec::new();
        for piece in trimmed.split(',') {
            comparators.push(parse_comparator(piece.trim())?);
        }
        Ok(VersionReq { comparators })
    }

    /// Cargo's match rule: every comparator must match, and a prereleased
    /// version is admitted only when at least one comparator shares its exact
    /// major.minor.patch and carries a nonempty prerelease.
    pub fn matches(&self, version: &Version) -> bool {
        for cmp in &self.comparators {
            if !matches_impl(cmp, version) {
                return false;
            }
        }
        if version.pre.is_empty() {
            return true;
        }
        for cmp in &self.comparators {
            if pre_is_compatible(cmp, version) {
                return true;
            }
        }
        false
    }
}

fn parse_comparator(text: &str) -> Result<Comparator, ParseError> {
    let (op, rest) = if let Some(r) = text.strip_prefix(">=") {
        (Op::GreaterEq, r)
    } else if let Some(r) = text.strip_prefix("<=") {
        (Op::LessEq, r)
    } else if let Some(r) = text.strip_prefix('>') {
        (Op::Greater, r)
    } else if let Some(r) = text.strip_prefix('<') {
        (Op::Less, r)
    } else if let Some(r) = text.strip_prefix('=') {
        (Op::Exact, r)
    } else if let Some(r) = text.strip_prefix('^') {
        (Op::Caret, r)
    } else {
        (Op::Caret, text)
    };
    let rest = rest.trim();
    let version = Version::parse(rest)?;
    if !version.build.is_empty() {
        // Build metadata is syntactically permitted on a comparator but is
        // completely ignored; the comparator keeps only the prerelease.
    }
    Ok(Comparator {
        op,
        major: version.major,
        minor: version.minor,
        patch: version.patch,
        pre: version.pre,
    })
}

fn cmp_core(cmp: &Comparator, ver: &Version) -> Ordering {
    ver.major
        .cmp(&cmp.major)
        .then(ver.minor.cmp(&cmp.minor))
        .then(ver.patch.cmp(&cmp.patch))
        .then_with(|| compare_pre(&ver.pre, &cmp.pre))
}

fn matches_impl(cmp: &Comparator, ver: &Version) -> bool {
    match cmp.op {
        Op::Exact => cmp_core(cmp, ver) == Ordering::Equal,
        Op::Greater => cmp_core(cmp, ver) == Ordering::Greater,
        Op::GreaterEq => cmp_core(cmp, ver) != Ordering::Less,
        Op::Less => cmp_core(cmp, ver) == Ordering::Less,
        Op::LessEq => cmp_core(cmp, ver) != Ordering::Greater,
        Op::Caret => matches_caret(cmp, ver),
    }
}

fn matches_caret(cmp: &Comparator, ver: &Version) -> bool {
    if ver.major != cmp.major {
        return false;
    }
    if cmp.major > 0 {
        return cmp_core(cmp, ver) != Ordering::Less;
    }
    if ver.minor != cmp.minor {
        return false;
    }
    if cmp.minor > 0 {
        return cmp_core(cmp, ver) != Ordering::Less;
    }
    if ver.patch != cmp.patch {
        return false;
    }
    cmp_core(cmp, ver) != Ordering::Less
}

fn pre_is_compatible(cmp: &Comparator, ver: &Version) -> bool {
    cmp.major == ver.major
        && cmp.minor == ver.minor
        && cmp.patch == ver.patch
        && !cmp.pre.is_empty()
}
