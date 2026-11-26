//! Transform a string by swapping every character from upper to lower case, or
//! lower to upper case.

pub use js_compat::Locale;

use js_compat::{to_lower_case, to_upper_case};

/// Convert a string by inverting the case of every character, e.g. `sTrInG`.
///
/// Every character that lower cases to itself is upper cased, and every other
/// character is lower cased, leaving anything without a case unchanged.
pub fn swap_case(input: &str, locale: Option<&Locale>) -> String {
    let default = Locale::default();
    let locale = locale.unwrap_or(&default);
    let mut result = String::with_capacity(input.len());

    for character in input.chars() {
        let character = character.to_string();
        let lower = to_lower_case(&character, locale);

        if lower == character {
            result.push_str(&to_upper_case(&character, locale));
        } else {
            result.push_str(&lower);
        }
    }

    result
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn swaps_the_case_of_every_character() {
        for (input, expected) in [
            ("", ""),
            ("test", "TEST"),
            ("test string", "TEST STRING"),
            ("Test String", "tEST sTRING"),
            ("TestV2", "tESTv2"),
            ("sWaP cAsE", "SwAp CaSe"),
        ] {
            assert_eq!(swap_case(input, None), expected);
        }
    }

    #[test]
    fn leaves_characters_without_a_case_unchanged() {
        assert_eq!(swap_case("TestV2 1.2.10!", None), "tESTv2 1.2.10!");
        assert_eq!(swap_case("foo_bar-baz", None), "FOO_BAR-BAZ");
    }

    #[test]
    fn honours_the_locale() {
        assert_eq!(swap_case("iI", Some(&Locale::from("tr"))), "İı");
        assert_eq!(swap_case("iI", None), "Ii");
    }
}
