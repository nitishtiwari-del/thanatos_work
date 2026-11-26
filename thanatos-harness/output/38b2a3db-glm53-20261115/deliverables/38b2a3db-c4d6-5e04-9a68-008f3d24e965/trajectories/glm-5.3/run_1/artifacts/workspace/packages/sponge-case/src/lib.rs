//! Transform into a string with random capitalization applied.

pub use js_compat::Locale;

use js_compat::{to_lower_case, to_upper_case};
use rand::RngExt;

/// Convert a string to random case, e.g. `sTrInG`.
///
/// Every character is upper or lower cased at random, like the original
/// `Math.random() > 0.5` coin flip.
pub fn sponge_case(input: &str, locale: Option<&Locale>) -> String {
    let default = Locale::default();
    let locale = locale.unwrap_or(&default);
    let mut rng = rand::rng();
    let mut result = String::with_capacity(input.len());

    for character in input.chars() {
        let character = character.to_string();

        if rng.random::<f64>() > 0.5 {
            result.push_str(&to_upper_case(&character, locale));
        } else {
            result.push_str(&to_lower_case(&character, locale));
        }
    }

    result
}

#[cfg(test)]
mod tests {
    use super::*;

    // The output is not deterministic, so the tests assert the length of the
    // result to ensure the integrity of the string.

    #[test]
    fn preserves_the_character_count() {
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
    fn honours_the_locale() {
        let turkish = Locale::from("tr");

        for _ in 0..100 {
            let result = sponge_case("i", Some(&turkish));

            assert!(result == "i" || result == "İ");
        }
    }
}
