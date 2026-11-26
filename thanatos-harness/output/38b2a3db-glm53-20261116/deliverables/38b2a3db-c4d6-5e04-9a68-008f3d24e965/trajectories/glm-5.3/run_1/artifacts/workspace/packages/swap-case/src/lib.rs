//! Transform a string by swapping every character from upper to lower case, or
//! lower to upper case.

pub use js_compat::Locale;
use js_compat::{to_locale_lower_case, to_locale_upper_case};

/// Transform a string by swapping every character from upper to lower case, or
/// lower to upper case, e.g. `foo Bar` becomes `FOO bAR`.
///
/// Characters without a case conversion are left unchanged. The locale, which
/// defaults to the host locale when it is `None`, decides which conversion
/// applies.
pub fn swap_case(input: &str, locale: Option<&Locale>) -> String {
    let default_locale = Locale::default();
    let locale = locale.unwrap_or(&default_locale);
    let mut swapped = String::with_capacity(input.len());

    for char in input.chars() {
        let mut buffer = [0; 4];
        let current: &str = char.encode_utf8(&mut buffer);
        let lower = to_locale_lower_case(current, locale);

        if current != lower {
            swapped.push_str(&lower);
        } else {
            swapped.push_str(&to_locale_upper_case(current, locale));
        }
    }

    swapped
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn swaps_every_letter() {
        for (input, result) in [
            ("", ""),
            ("test", "TEST"),
            ("test string", "TEST STRING"),
            ("Test String", "tEST sTRING"),
            ("TestV2", "tESTv2"),
            ("sWaP cAsE", "SwAp CaSe"),
        ] {
            assert_eq!(swap_case(input, None), result);
        }
    }

    #[test]
    fn keeps_other_characters_unchanged() {
        assert_eq!(swap_case("2018", None), "2018");
        assert_eq!(swap_case("_foo-bar_?!", None), "_FOO-BAR_?!");
        assert_eq!(swap_case("  \n\t", None), "  \n\t");
    }

    #[test]
    fn honours_the_locale() {
        let tr = Locale::new("tr");

        assert_eq!(swap_case("i", Some(&tr)), "İ");
        assert_eq!(swap_case("I", Some(&tr)), "ı");
        assert_eq!(swap_case("test", Some(&Locale::ignored())), "TEST");
    }
}
