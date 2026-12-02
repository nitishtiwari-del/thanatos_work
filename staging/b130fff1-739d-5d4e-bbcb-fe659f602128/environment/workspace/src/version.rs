//! The Version value, its parser, and the precedence comparison.
//!
//! Major, minor and patch are u64, so the whole unsigned 64-bit range round
//! trips through a parse and a render. Build metadata is parsed and preserved
//! for display but is IGNORED by precedence: two versions differing only in
//! build metadata compare equal.

use core::cmp::Ordering;

use crate::identifier::compare_pre;

#[derive(Clone)]
pub struct Version {
    pub major: u64,
    pub minor: u64,
    pub patch: u64,
    pub pre: String,
    pub build: String,
}

/// A parse failure carrying a human-facing reason.
pub struct ParseError {
    pub reason: String,
}

fn fail(reason: &str) -> ParseError {
    ParseError { reason: reason.to_string() }
}

/// Parse a u64 numeric component, rejecting a leading zero and empty input.
fn parse_numeric(text: &str, field: &str) -> Result<u64, ParseError> {
    if text.is_empty() {
        return Err(fail(&format!("empty {} version number", field)));
    }
    if !text.bytes().all(|b| b.is_ascii_digit()) {
        return Err(fail(&format!("unexpected character in {} version number", field)));
    }
    if text.len() > 1 && text.starts_with('0') {
        return Err(fail(&format!("invalid leading zero in {} version number", field)));
    }
    text.parse::<u64>()
        .map_err(|_| fail(&format!("value of {} version number exceeds u64::MAX", field)))
}

/// Validate a dot-separated prerelease string: nonempty segments drawn from
/// [0-9A-Za-z-], and a numeric segment carries no leading zero.
fn validate_pre(text: &str) -> Result<(), ParseError> {
    for segment in text.split('.') {
        if segment.is_empty() {
            return Err(fail("empty identifier segment in pre-release identifier"));
        }
        if !segment.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'-') {
            return Err(fail("unexpected character in pre-release identifier"));
        }
        let numeric = segment.bytes().all(|b| b.is_ascii_digit());
        if numeric && segment.len() > 1 && segment.starts_with('0') {
            return Err(fail("invalid leading zero in pre-release identifier"));
        }
    }
    Ok(())
}

/// Validate a dot-separated build-metadata string: nonempty segments drawn from
/// [0-9A-Za-z-]. Leading zeros ARE allowed in build metadata, unlike anywhere
/// else in the grammar.
fn validate_build(text: &str) -> Result<(), ParseError> {
    for segment in text.split('.') {
        if segment.is_empty() {
            return Err(fail("empty identifier segment in build metadata"));
        }
        if !segment.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'-') {
            return Err(fail("unexpected character in build metadata"));
        }
    }
    Ok(())
}

impl Version {
    pub fn parse(text: &str) -> Result<Version, ParseError> {
        if text.is_empty() {
            return Err(fail("empty string, expected a semver version"));
        }
        // Split build metadata (after the first '+') then prerelease (after the
        // first '-' in what remains), then the three dotted numbers.
        let (rest, build) = match text.split_once('+') {
            Some((head, tail)) => (head, tail.to_string()),
            None => (text, String::new()),
        };
        if text.contains('+') && build.is_empty() {
            return Err(fail("empty identifier segment in build metadata"));
        }
        let (core, pre) = match rest.split_once('-') {
            Some((head, tail)) => (head, tail.to_string()),
            None => (rest, String::new()),
        };
        if rest.contains('-') && pre.is_empty() {
            return Err(fail("empty identifier segment in pre-release identifier"));
        }
        let mut numbers = core.split('.');
        let major_text = numbers.next().unwrap_or("");
        let minor_text = numbers.next().ok_or_else(|| fail("unexpected end of input while parsing minor version number"))?;
        let patch_text = numbers.next().ok_or_else(|| fail("unexpected end of input while parsing patch version number"))?;
        if numbers.next().is_some() {
            return Err(fail("unexpected character after patch version number"));
        }
        let major = parse_numeric(major_text, "major")?;
        let minor = parse_numeric(minor_text, "minor")?;
        let patch = parse_numeric(patch_text, "patch")?;
        if !pre.is_empty() {
            validate_pre(&pre)?;
        }
        if !build.is_empty() {
            validate_build(&build)?;
        }
        Ok(Version { major, minor, patch, pre, build })
    }

    /// Render the canonical string: the three numbers, the prerelease after a
    /// '-' when present, and the build metadata after a '+' when present.
    pub fn render(&self) -> String {
        let mut out = format!("{}.{}.{}", self.major, self.minor, self.patch);
        if !self.pre.is_empty() {
            out.push('-');
            out.push_str(&self.pre);
        }
        if !self.build.is_empty() {
            out.push('+');
            out.push_str(&self.build);
        }
        out
    }

    /// SemVer precedence: compare the numbers, then the prerelease. Build
    /// metadata plays no part, so two versions differing only in build metadata
    /// are Equal.
    pub fn cmp_precedence(&self, other: &Version) -> Ordering {
        self.major
            .cmp(&other.major)
            .then(self.minor.cmp(&other.minor))
            .then(self.patch.cmp(&other.patch))
            .then_with(|| compare_pre(&self.pre, &other.pre))
    }
}
