//! Internal helpers shared by the case-conversion crates.
//!
//! The crates in this workspace are ports of ECMAScript packages and keep the
//! observable behaviour of their originals. This private crate collects the
//! pieces of the ECMAScript runtime they all depend on: the `locale` option and
//! the locale-aware case conversions, plus the string helpers whose JavaScript
//! semantics differ from their Rust counterparts.

use std::fmt;
use std::str::FromStr;

use icu_casemap::CaseMapper;
use icu_locale_core::{langid, LanguageIdentifier, ParseError};

/// The `locale` option of the case-conversion functions.
///
/// The original packages accept a language tag, a list of language tags, or
/// `false` to opt out of locale-aware conversion; the default is the host
/// locale. Malformed tags are reported by [`Locale::parse`] and otherwise fall
/// back to the default conversion.
#[derive(Debug, Clone, PartialEq, Eq, Hash, Default)]
pub enum Locale {
    /// Use the host locale. This is the default, mirroring `undefined`.
    #[default]
    Default,
    /// Ignore the locale and use the default case conversion, mirroring `false`.
    Ignored,
    /// A single BCP-47 language tag, e.g. `tr`.
    Tag(String),
    /// A list of BCP-47 language tags. The first supported tag is used.
    Tags(Vec<String>),
}

impl Locale {
    /// Creates a locale from a language tag without validating it.
    ///
    /// A malformed tag falls back to the default conversion when used.
    pub fn new(locale: impl Into<String>) -> Self {
        Self::Tag(locale.into())
    }

    /// Parses a BCP-47 language tag, returning an error for malformed tags.
    pub fn parse(locale: &str) -> Result<Self, InvalidLocaleError> {
        LanguageIdentifier::try_from_str(locale)
            .map_err(|error| InvalidLocaleError::new(locale, error))?;
        Ok(Self::Tag(locale.to_owned()))
    }

    /// Parses a BCP-47 language tag, returning an error for malformed tags.
    pub fn try_new(locale: impl Into<String>) -> Result<Self, InvalidLocaleError> {
        let locale = locale.into();
        Self::parse(&locale)
    }

    /// Creates a locale that ignores the locale when converting case.
    pub fn ignored() -> Self {
        Self::Ignored
    }

    /// Creates a locale from a list of BCP-47 language tags.
    pub fn from_tags<I, T>(locales: I) -> Self
    where
        I: IntoIterator<Item = T>,
        T: Into<String>,
    {
        Self::Tags(locales.into_iter().map(Into::into).collect())
    }
}

impl From<&str> for Locale {
    fn from(locale: &str) -> Self {
        Self::Tag(locale.to_owned())
    }
}

impl From<String> for Locale {
    fn from(locale: String) -> Self {
        Self::Tag(locale)
    }
}

impl From<Vec<String>> for Locale {
    fn from(locales: Vec<String>) -> Self {
        Self::Tags(locales)
    }
}

impl FromStr for Locale {
    type Err = InvalidLocaleError;

    fn from_str(locale: &str) -> Result<Self, Self::Err> {
        Self::parse(locale)
    }
}

/// The error returned when a locale tag cannot be parsed.
#[derive(Debug, Clone, PartialEq)]
pub struct InvalidLocaleError {
    tag: String,
    source: ParseError,
}

impl InvalidLocaleError {
    fn new(tag: &str, source: ParseError) -> Self {
        Self {
            tag: tag.to_owned(),
            source,
        }
    }
}

impl fmt::Display for InvalidLocaleError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "invalid locale tag: {}", self.tag)
    }
}

impl std::error::Error for InvalidLocaleError {
    fn source(&self) -> Option<&(dyn std::error::Error + 'static)> {
        Some(&self.source)
    }
}

/// Returns the lower case mapping of a string using the given locale.
///
/// This mirrors `String.prototype.toLocaleLowerCase`.
pub fn to_locale_lower_case(input: &str, locale: &Locale) -> String {
    match language_identifier(locale) {
        Some(langid) => CaseMapper::new()
            .lowercase_to_string(input, &langid)
            .into_owned(),
        None => input.to_lowercase(),
    }
}

/// Returns the upper case mapping of a string using the given locale.
///
/// This mirrors `String.prototype.toLocaleUpperCase`.
pub fn to_locale_upper_case(input: &str, locale: &Locale) -> String {
    match language_identifier(locale) {
        Some(langid) => CaseMapper::new()
            .uppercase_to_string(input, &langid)
            .into_owned(),
        None => input.to_uppercase(),
    }
}

/// Returns the lower case mapping of a single character using the given locale.
///
/// Characters whose mapping expands into several characters, such as `İ`, fall
/// back to the simple mapping so that the character count is preserved.
pub fn char_to_locale_lower(char: char, locale: &Locale) -> char {
    let mut buffer = [0; 4];
    let mapped = to_locale_lower_case(char.encode_utf8(&mut buffer), locale);
    single_char(&mapped).unwrap_or_else(|| CaseMapper::new().simple_lowercase(char))
}

/// Returns the upper case mapping of a single character using the given locale.
///
/// Characters whose mapping expands into several characters, such as `ß`, fall
/// back to the simple mapping so that the character count is preserved.
pub fn char_to_locale_upper(char: char, locale: &Locale) -> char {
    let mut buffer = [0; 4];
    let mapped = to_locale_upper_case(char.encode_utf8(&mut buffer), locale);
    single_char(&mapped).unwrap_or_else(|| CaseMapper::new().simple_uppercase(char))
}

/// Trims the whitespace removed by `String.prototype.trim`.
///
/// In addition to the Unicode `White_Space` characters this includes the byte
/// order mark, which Rust's [`str::trim`] keeps.
pub fn trim(input: &str) -> &str {
    input.trim_matches(is_trim_whitespace)
}

/// Returns whether `String.prototype.trim` removes the character.
fn is_trim_whitespace(char: char) -> bool {
    char.is_whitespace() || char == '\u{feff}'
}

/// Returns the language identifier used for case conversion.
///
/// `None` means the locale is ignored and the default conversion applies.
/// Malformed tags fall back to the default locale, since the original packages
/// resolve the locale only when they convert a string.
fn language_identifier(locale: &Locale) -> Option<LanguageIdentifier> {
    match locale {
        Locale::Ignored => None,
        Locale::Default => Some(root()),
        Locale::Tag(tag) => Some(tag_identifier(tag).unwrap_or_else(root)),
        Locale::Tags(tags) => {
            Some(tags.iter().find_map(|tag| tag_identifier(tag)).unwrap_or_else(root))
        }
    }
}

/// Returns the root language identifier, used for the default locale.
fn root() -> LanguageIdentifier {
    langid!("und")
}

/// Parses a language tag, returning `None` for malformed tags.
fn tag_identifier(tag: &str) -> Option<LanguageIdentifier> {
    LanguageIdentifier::try_from_str(tag).ok()
}

/// Returns the only character of `mapped` if it holds exactly one.
fn single_char(mapped: &str) -> Option<char> {
    let mut chars = mapped.chars();
    match (chars.next(), chars.next()) {
        (Some(char), None) => Some(char),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn upper_case_honours_the_locale() {
        assert_eq!(to_locale_upper_case("istanbul", &Locale::default()), "ISTANBUL");
        assert_eq!(to_locale_upper_case("istanbul", &Locale::new("tr")), "İSTANBUL");
        assert_eq!(to_locale_upper_case("istanbul", &Locale::new("az")), "İSTANBUL");
        assert_eq!(
            to_locale_upper_case("istanbul", &Locale::from_tags(["tr", "en"])),
            "İSTANBUL"
        );
        assert_eq!(
            to_locale_upper_case("i", &Locale::from(vec!["tr".to_owned()])),
            "İ"
        );
    }

    #[test]
    fn lower_case_honours_the_locale() {
        assert_eq!(
            to_locale_lower_case("CONSTANTINOPLE", &Locale::default()),
            "constantinople"
        );
        assert_eq!(
            to_locale_lower_case("CONSTANTINOPLE", &Locale::new("tr")),
            "constantınople"
        );
    }

    #[test]
    fn ignored_locale_uses_the_default_conversion() {
        assert_eq!(to_locale_upper_case("i", &Locale::Ignored), "I");
        assert_eq!(to_locale_lower_case("I", &Locale::Ignored), "i");
        assert_eq!(to_locale_upper_case("istanbul", &Locale::ignored()), "ISTANBUL");
    }

    #[test]
    fn parse_rejects_malformed_tags() {
        assert_eq!(Locale::parse("tr"), Ok(Locale::new("tr")));
        assert_eq!(Locale::parse("en-US"), Ok(Locale::new("en-US")));
        assert!(Locale::parse("not a locale").is_err());
        assert!(Locale::try_new(String::from("tr")).is_ok());
        assert_eq!("tr".parse::<Locale>(), Ok(Locale::from("tr")));
        assert!("not a locale".parse::<Locale>().is_err());
    }

    #[test]
    fn char_mapping_keeps_a_single_character() {
        assert_eq!(char_to_locale_upper('a', &Locale::default()), 'A');
        assert_eq!(char_to_locale_lower('A', &Locale::default()), 'a');
        assert_eq!(char_to_locale_upper('ß', &Locale::default()), 'ß');
        assert_eq!(char_to_locale_upper('i', &Locale::new("tr")), 'İ');
        // The lower case of `İ` expands into two characters, so the simple
        // mapping is used to keep a single character.
        assert_eq!(char_to_locale_lower('İ', &Locale::default()), 'i');
    }

    #[test]
    fn trim_removes_javascript_whitespace() {
        assert_eq!(trim("  test  "), "test");
        assert_eq!(trim("\u{feff}test\u{a0}"), "test");
        assert_eq!(trim("test\n\r\t"), "test");
    }
}
