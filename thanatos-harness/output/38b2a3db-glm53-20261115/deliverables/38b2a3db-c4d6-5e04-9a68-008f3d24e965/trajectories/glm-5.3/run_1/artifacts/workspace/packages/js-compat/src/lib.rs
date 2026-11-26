//! Internal shim for the ECMAScript-shaped helpers the case conversion crates
//! reuse, most notably locale aware case conversion.

use icu_casemap::{CaseMapper, CaseMapperBorrowed};
use icu_locale_core::LanguageIdentifier;

/// The locale used for case conversion, mirroring the `locale` option of the
/// ECMAScript methods `String.prototype.toLocaleLowerCase`,
/// `String.prototype.toLocaleUpperCase` and friends.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Locale {
    /// Ignore the locale and apply the Unicode default case conversion.
    ///
    /// This is the behaviour of the `locale: false` option of the original
    /// packages, and of the default `locale: undefined`, since a Rust program
    /// has no host environment locale to consult.
    Ignore,
    /// Apply the case conversion rules of a specific locale, for example
    /// `"tr"` for the Turkish dotted and dotless `i`.
    Tag(LanguageIdentifier),
}

impl Default for Locale {
    fn default() -> Self {
        Locale::Ignore
    }
}

impl From<&str> for Locale {
    fn from(value: &str) -> Self {
        // Invalid or unsupported locale tags fall back to the default case
        // conversion, the same way `toLocaleLowerCase` ignores them.
        LanguageIdentifier::try_from_str(value).map_or(Locale::Ignore, Locale::Tag)
    }
}

impl From<String> for Locale {
    fn from(value: String) -> Self {
        Locale::from(value.as_str())
    }
}

/// The case mapping data shared by every conversion.
static CASE_MAPPER: CaseMapperBorrowed<'static> = CaseMapper::new();

/// The root locale, used when no locale is specified.
static ROOT: LanguageIdentifier = LanguageIdentifier::UNKNOWN;

/// Convert `input` to lower case, like `String.prototype.toLocaleLowerCase`.
pub fn to_lower_case(input: &str, locale: &Locale) -> String {
    let langid = match locale {
        Locale::Tag(langid) => langid,
        Locale::Ignore => &ROOT,
    };

    CASE_MAPPER.lowercase_to_string(input, langid).into_owned()
}

/// Convert `input` to upper case, like `String.prototype.toLocaleUpperCase`.
pub fn to_upper_case(input: &str, locale: &Locale) -> String {
    let langid = match locale {
        Locale::Tag(langid) => langid,
        Locale::Ignore => &ROOT,
    };

    CASE_MAPPER.uppercase_to_string(input, langid).into_owned()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn defaults_to_the_default_case_conversion() {
        assert_eq!(Locale::default(), Locale::Ignore);
        assert_eq!(to_lower_case("STRING", &Locale::default()), "string");
        assert_eq!(to_upper_case("string", &Locale::default()), "STRING");
    }

    #[test]
    fn parses_locale_tags() {
        assert_eq!(Locale::from("tr"), Locale::Tag("tr".parse().unwrap()));
        assert_eq!(Locale::from(String::from("tr")), Locale::from("tr"));
    }

    #[test]
    fn falls_back_for_invalid_locale_tags() {
        assert_eq!(Locale::from("not a locale!"), Locale::Ignore);
        assert_eq!(to_lower_case("I", &Locale::from("not a locale!")), "i");
    }

    #[test]
    fn honours_the_turkish_locale() {
        let turkish = Locale::from("tr");

        assert_eq!(to_lower_case("I", &turkish), "ı");
        assert_eq!(to_upper_case("i", &turkish), "İ");
    }
}
