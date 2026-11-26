//! Transform a string into a string with random capitalization applied.

pub use js_compat::Locale;
use js_compat::{char_to_locale_lower, char_to_locale_upper};
use rand::RngExt;

/// Transform a string into a string with random capitalization applied,
/// e.g. `foo Bar bAz`.
///
/// Each character is randomly upper cased or lower cased using the given
/// locale, which defaults to the host locale when it is `None`.
pub fn sponge_case(input: &str, locale: Option<&Locale>) -> String {
    let default_locale = Locale::default();
    let locale = locale.unwrap_or(&default_locale);
    let mut rng = rand::rng();

    input
        .chars()
        .map(|char| {
            if rng.random::<bool>() {
                char_to_locale_upper(char, locale)
            } else {
                char_to_locale_lower(char, locale)
            }
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    /// Since strings are non-deterministic, we test string length to ensure integrity.
    #[test]
    fn preserves_the_number_of_characters() {
        for (input, length) in [
            ("", 0),
            ("test", 4),
            ("test string", 11),
            ("Test String", 11),
            ("TestV2", 6),
            ("rAnDoM cAsE", 11),
        ] {
            assert_eq!(sponge_case(input, None).chars().count(), length);
        }
    }

    #[test]
    fn converts_case_with_the_locale() {
        let tr = Locale::new("tr");

        // The Turkish locale dots the upper case i, but the count is stable.
        assert_eq!(sponge_case("i", Some(&tr)).chars().count(), 1);
        assert_eq!(sponge_case("istanbul", Some(&tr)).chars().count(), 8);
    }
}
