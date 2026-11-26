//! Transform a string between `camelCase`, `PascalCase`, `Capital Case`,
//! `snake_case`, `kebab-case`, `CONSTANT_CASE` and others.

use std::fmt::{self, Debug, Formatter};
use std::ops::Deref;
use std::sync::{Arc, LazyLock};

use js_compat::{to_lower_case, to_upper_case};
pub use js_compat::Locale;
use regex::Regex;

pub mod keys;
pub use keys::Depth;

/// Split a lower case character or number from a following upper case
/// character, e.g. `fooBar` becomes `foo\0Bar`.
static SPLIT_LOWER_UPPER_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"([\p{Ll}0-9])(\p{Lu})").expect("valid split lower upper regex")
});

/// Split an upper case character from a following upper case character and
/// lower case character, e.g. `ABc` becomes `A\0Bc`.
static SPLIT_UPPER_UPPER_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"(\p{Lu})([\p{Lu}][\p{Ll}])").expect("valid split upper upper regex")
});

/// Match a number that is joined to a letter, used to separate numbers.
static SPLIT_SEPARATE_NUMBER_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"([0-9])\p{Ll}|(\p{L})[0-9]").expect("valid split separate number regex")
});

/// Strip characters that are not a letter or a number, e.g. `foo bar` becomes
/// `foo\0bar`.
static DEFAULT_STRIP_REGEXP: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[^\p{L}0-9]+").expect("valid default strip regex"));

/// The value inserted between two split characters.
const SPLIT_REPLACE_VALUE: &str = "$1\0$2";

/// The default characters to keep after transforming case.
const DEFAULT_PREFIX_SUFFIX_CHARACTERS: &str = "";

/// Options used for converting strings to any case.
#[derive(Clone)]
pub struct Options {
    /// Lower and upper case according to the specified locale.
    pub locale: Locale,
    /// A function to define how the input is split into words. Defaults to
    /// [`split`].
    pub split: Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>,
    /// Separate numbers from adjacent letters, like [`split_separate_numbers`].
    ///
    /// The TypeScript package deprecated this option in favour of
    /// `split: Some(Arc::new(split_separate_numbers))`, which behaves the same.
    pub separate_numbers: bool,
    /// The characters to use between words. Defaults to a case specific value,
    /// for example `_` in snake case.
    pub delimiter: Option<String>,
    /// Retain these characters at the beginning of the string. Defaults to
    /// `""`. For example, use `"_"` to keep the underscores in `__typename`.
    pub prefix_characters: String,
    /// Retain these characters at the end of the string. Defaults to `""`. For
    /// example, use `"_"` to keep the underscore in `type_`.
    pub suffix_characters: String,
}

impl Default for Options {
    fn default() -> Self {
        Options {
            locale: Locale::default(),
            split: None,
            separate_numbers: false,
            delimiter: None,
            prefix_characters: DEFAULT_PREFIX_SUFFIX_CHARACTERS.to_owned(),
            suffix_characters: DEFAULT_PREFIX_SUFFIX_CHARACTERS.to_owned(),
        }
    }
}

impl Debug for Options {
    fn fmt(&self, f: &mut Formatter<'_>) -> fmt::Result {
        f.debug_struct("Options")
            .field("locale", &self.locale)
            .field("split", &SplitFn(&self.split))
            .field("separate_numbers", &self.separate_numbers)
            .field("delimiter", &self.delimiter)
            .field("prefix_characters", &self.prefix_characters)
            .field("suffix_characters", &self.suffix_characters)
            .finish()
    }
}

/// Formats the [`Options::split`] function as `Some("<fn>")`.
struct SplitFn<'a>(&'a Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>);

impl Debug for SplitFn<'_> {
    fn fmt(&self, f: &mut Formatter<'_>) -> fmt::Result {
        match self.0 {
            Some(_) => write!(f, "Some(\"<fn>\")"),
            None => write!(f, "None"),
        }
    }
}

/// Options used for converting strings to pascal or camel case.
#[derive(Clone, Debug, Default)]
pub struct PascalCaseOptions {
    /// The options shared with every other case function.
    pub base: Options,
    /// Merge ambiguous characters, for example `V1.2` becomes `V12` instead of
    /// `V1_2`.
    pub merge_ambiguous_characters: bool,
}

impl From<Options> for PascalCaseOptions {
    fn from(base: Options) -> Self {
        PascalCaseOptions {
            base,
            merge_ambiguous_characters: false,
        }
    }
}

impl Deref for PascalCaseOptions {
    type Target = Options;

    fn deref(&self) -> &Self::Target {
        &self.base
    }
}

/// Split any cased input string into a list of words.
pub fn split(value: &str) -> Vec<String> {
    let lower_upper = SPLIT_LOWER_UPPER_RE.replace_all(value.trim(), SPLIT_REPLACE_VALUE);
    let upper_upper = SPLIT_UPPER_UPPER_RE.replace_all(&lower_upper, SPLIT_REPLACE_VALUE);
    let stripped = DEFAULT_STRIP_REGEXP.replace_all(&upper_upper, "\0");

    // Trim the delimiter from around the output string.
    let words = stripped.trim_matches('\0');

    if words.is_empty() {
        return Vec::new();
    }

    words.split('\0').map(str::to_owned).collect()
}

/// Split the input string into a list of words, separating numbers.
pub fn split_separate_numbers(value: &str) -> Vec<String> {
    let mut result = Vec::new();

    for word in split(value) {
        let mut rest = word;

        while let Some(captures) = SPLIT_SEPARATE_NUMBER_RE.captures(&rest) {
            // The matched group always starts where the match starts, so its
            // end is the offset that separates the number from the letter.
            let matched = captures
                .get(1)
                .or(captures.get(2))
                .expect("digit or letter group");

            let tail = rest.split_off(matched.end());
            result.push(rest);
            rest = tail;
        }

        result.push(rest);
    }

    result
}

/// Convert a string to space separated lower case, e.g. `foo bar`.
pub fn no_case(input: &str, options: Option<&Options>) -> String {
    let default = Options::default();

    case_words(input, options.unwrap_or(&default), " ", |_, word, locale| {
        to_lower_case(word, locale)
    })
}

/// Convert a string to camel case, e.g. `fooBar`.
pub fn camel_case(input: &str, options: Option<&PascalCaseOptions>) -> String {
    let default = PascalCaseOptions::default();
    let options = options.unwrap_or(&default);

    case_words(input, &options.base, "", |index, word, locale| match index {
        0 => to_lower_case(word, locale),
        _ if options.merge_ambiguous_characters => capital_case_transform(word, locale),
        _ => pascal_case_transform(word, index, locale),
    })
}

/// Convert a string to pascal case, e.g. `FooBar`.
pub fn pascal_case(input: &str, options: Option<&PascalCaseOptions>) -> String {
    let default = PascalCaseOptions::default();
    let options = options.unwrap_or(&default);

    case_words(input, &options.base, "", |index, word, locale| {
        if options.merge_ambiguous_characters {
            capital_case_transform(word, locale)
        } else {
            pascal_case_transform(word, index, locale)
        }
    })
}

/// Convert a string to capital case, e.g. `Foo Bar`.
pub fn capital_case(input: &str, options: Option<&Options>) -> String {
    let default = Options::default();

    case_words(input, options.unwrap_or(&default), " ", |_, word, locale| {
        capital_case_transform(word, locale)
    })
}

/// Convert a string to constant case, e.g. `FOO_BAR`.
pub fn constant_case(input: &str, options: Option<&Options>) -> String {
    let default = Options::default();

    case_words(input, options.unwrap_or(&default), "_", |_, word, locale| {
        to_upper_case(word, locale)
    })
}

/// Convert a string to dot case, e.g. `foo.bar`.
pub fn dot_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, ".")))
}

/// Convert a string to kebab case, e.g. `foo-bar`.
pub fn kebab_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "-")))
}

/// Convert a string to path case, e.g. `foo/bar`.
pub fn path_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "/")))
}

/// Convert a string to snake case, e.g. `foo_bar`.
pub fn snake_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "_")))
}

/// Convert a string to sentence case, e.g. `Foo bar`.
pub fn sentence_case(input: &str, options: Option<&Options>) -> String {
    let default = Options::default();

    case_words(
        input,
        options.unwrap_or(&default),
        " ",
        |index, word, locale| {
            if index == 0 {
                capital_case_transform(word, locale)
            } else {
                to_lower_case(word, locale)
            }
        },
    )
}

/// Convert a string to train case, e.g. `Foo-Bar`.
pub fn train_case(input: &str, options: Option<&Options>) -> String {
    capital_case(input, Some(&with_delimiter(options, "-")))
}

/// Convert a string to pascal snake case, e.g. `Foo_Bar`.
pub fn pascal_snake_case(input: &str, options: Option<&Options>) -> String {
    capital_case(input, Some(&with_delimiter(options, "_")))
}

/// Uppercase the first character of a word and lowercase the rest.
fn capital_case_transform(word: &str, locale: &Locale) -> String {
    let mut chars = word.chars();

    match chars.next() {
        Some(first) => {
            to_upper_case(&first.to_string(), locale) + &to_lower_case(chars.as_str(), locale)
        }
        None => String::new(),
    }
}

/// Uppercase the first character of a word, prefixing a number with `_` when
/// the word is not the first word, and lowercase the rest.
fn pascal_case_transform(word: &str, index: usize, locale: &Locale) -> String {
    let mut chars = word.chars();

    match chars.next() {
        Some(first) if index > 0 && first.is_ascii_digit() => {
            let mut result = String::from("_");
            result.push(first);
            result.push_str(&to_lower_case(chars.as_str(), locale));
            result
        }
        Some(first) => {
            to_upper_case(&first.to_string(), locale) + &to_lower_case(chars.as_str(), locale)
        }
        None => String::new(),
    }
}

/// Split the input into words and join every transformed word with the
/// delimiter, keeping the prefix and suffix intact.
fn case_words(
    input: &str,
    options: &Options,
    default_delimiter: &str,
    transform: impl Fn(usize, &str, &Locale) -> String,
) -> String {
    let (prefix, words, suffix) = split_prefix_suffix(input, options);
    let delimiter = options
        .delimiter
        .as_deref()
        .unwrap_or(default_delimiter);
    let mut result = String::with_capacity(input.len());

    result.push_str(&prefix);

    for (index, word) in words.iter().enumerate() {
        if index > 0 {
            result.push_str(delimiter);
        }

        result.push_str(&transform(index, word, &options.locale));
    }

    result.push_str(&suffix);

    result
}

/// Override `delimiter` with the option value, mirroring the spread of
/// `{ delimiter, ...options }` in the original implementation.
fn with_delimiter(options: Option<&Options>, delimiter: &str) -> Options {
    let mut merged = options.cloned().unwrap_or_default();

    if merged.delimiter.is_none() {
        merged.delimiter = Some(delimiter.to_owned());
    }

    merged
}

/// Split the input into a prefix to retain, the words to transform and a suffix
/// to retain.
fn split_prefix_suffix(input: &str, options: &Options) -> (String, Vec<String>, String) {
    let mut prefix_index = 0;
    let mut suffix_index = input.len();

    for character in input.chars() {
        if !options.prefix_characters.contains(character) {
            break;
        }

        prefix_index += character.len_utf8();
    }

    while suffix_index > prefix_index {
        match input[..suffix_index].chars().next_back() {
            Some(character) if options.suffix_characters.contains(character) => {
                suffix_index -= character.len_utf8();
            }
            _ => break,
        }
    }

    let middle = &input[prefix_index..suffix_index];

    let words = match &options.split {
        Some(split) => split(middle),
        None if options.separate_numbers => split_separate_numbers(middle),
        None => split(middle),
    };

    (
        input[..prefix_index].to_owned(),
        words,
        input[suffix_index..].to_owned(),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    /// The expected result of converting an input with every case function.
    #[derive(Clone, Copy)]
    struct Expected {
        camel_case: &'static str,
        capital_case: &'static str,
        constant_case: &'static str,
        dot_case: &'static str,
        kebab_case: &'static str,
        no_case: &'static str,
        pascal_case: &'static str,
        path_case: &'static str,
        sentence_case: &'static str,
        snake_case: &'static str,
        train_case: &'static str,
    }

    fn options(
        delimiter: Option<&str>,
        separate_numbers: bool,
        prefix_characters: &str,
        suffix_characters: &str,
    ) -> Options {
        Options {
            delimiter: delimiter.map(str::to_owned),
            separate_numbers,
            prefix_characters: prefix_characters.to_owned(),
            suffix_characters: suffix_characters.to_owned(),
            ..Options::default()
        }
    }

    fn tests() -> Vec<(&'static str, Expected, Option<Options>)> {
        vec![
            (
                "",
                Expected {
                    camel_case: "",
                    capital_case: "",
                    constant_case: "",
                    dot_case: "",
                    kebab_case: "",
                    no_case: "",
                    pascal_case: "",
                    path_case: "",
                    sentence_case: "",
                    snake_case: "",
                    train_case: "",
                },
                None,
            ),
            (
                "test",
                Expected {
                    camel_case: "test",
                    capital_case: "Test",
                    constant_case: "TEST",
                    dot_case: "test",
                    kebab_case: "test",
                    no_case: "test",
                    pascal_case: "Test",
                    path_case: "test",
                    sentence_case: "Test",
                    snake_case: "test",
                    train_case: "Test",
                },
                None,
            ),
            (
                "test string",
                Expected {
                    camel_case: "testString",
                    capital_case: "Test String",
                    constant_case: "TEST_STRING",
                    dot_case: "test.string",
                    kebab_case: "test-string",
                    no_case: "test string",
                    pascal_case: "TestString",
                    path_case: "test/string",
                    sentence_case: "Test string",
                    snake_case: "test_string",
                    train_case: "Test-String",
                },
                None,
            ),
            (
                "Test String",
                Expected {
                    camel_case: "testString",
                    capital_case: "Test String",
                    constant_case: "TEST_STRING",
                    dot_case: "test.string",
                    kebab_case: "test-string",
                    no_case: "test string",
                    pascal_case: "TestString",
                    path_case: "test/string",
                    sentence_case: "Test string",
                    snake_case: "test_string",
                    train_case: "Test-String",
                },
                None,
            ),
            (
                "Test String",
                Expected {
                    camel_case: "test$String",
                    capital_case: "Test$String",
                    constant_case: "TEST$STRING",
                    dot_case: "test$string",
                    kebab_case: "test$string",
                    no_case: "test$string",
                    pascal_case: "Test$String",
                    path_case: "test$string",
                    sentence_case: "Test$string",
                    snake_case: "test$string",
                    train_case: "Test$String",
                },
                Some(options(Some("$"), false, "", "")),
            ),
            (
                "TestV2",
                Expected {
                    camel_case: "testV2",
                    capital_case: "Test V2",
                    constant_case: "TEST_V2",
                    dot_case: "test.v2",
                    kebab_case: "test-v2",
                    no_case: "test v2",
                    pascal_case: "TestV2",
                    path_case: "test/v2",
                    sentence_case: "Test v2",
                    snake_case: "test_v2",
                    train_case: "Test-V2",
                },
                None,
            ),
            (
                "_foo_bar_",
                Expected {
                    camel_case: "fooBar",
                    capital_case: "Foo Bar",
                    constant_case: "FOO_BAR",
                    dot_case: "foo.bar",
                    kebab_case: "foo-bar",
                    no_case: "foo bar",
                    pascal_case: "FooBar",
                    path_case: "foo/bar",
                    sentence_case: "Foo bar",
                    snake_case: "foo_bar",
                    train_case: "Foo-Bar",
                },
                None,
            ),
            (
                "version 1.2.10",
                Expected {
                    camel_case: "version_1_2_10",
                    capital_case: "Version 1 2 10",
                    constant_case: "VERSION_1_2_10",
                    dot_case: "version.1.2.10",
                    kebab_case: "version-1-2-10",
                    no_case: "version 1 2 10",
                    pascal_case: "Version_1_2_10",
                    path_case: "version/1/2/10",
                    sentence_case: "Version 1 2 10",
                    snake_case: "version_1_2_10",
                    train_case: "Version-1-2-10",
                },
                None,
            ),
            (
                "version 1.21.0",
                Expected {
                    camel_case: "version_1_21_0",
                    capital_case: "Version 1 21 0",
                    constant_case: "VERSION_1_21_0",
                    dot_case: "version.1.21.0",
                    kebab_case: "version-1-21-0",
                    no_case: "version 1 21 0",
                    pascal_case: "Version_1_21_0",
                    path_case: "version/1/21/0",
                    sentence_case: "Version 1 21 0",
                    snake_case: "version_1_21_0",
                    train_case: "Version-1-21-0",
                },
                None,
            ),
            (
                "TestV2",
                Expected {
                    camel_case: "testV_2",
                    capital_case: "Test V 2",
                    constant_case: "TEST_V_2",
                    dot_case: "test.v.2",
                    kebab_case: "test-v-2",
                    no_case: "test v 2",
                    pascal_case: "TestV_2",
                    path_case: "test/v/2",
                    sentence_case: "Test v 2",
                    snake_case: "test_v_2",
                    train_case: "Test-V-2",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "𝒳123",
                Expected {
                    camel_case: "𝒳_123",
                    capital_case: "𝒳 123",
                    constant_case: "𝒳_123",
                    dot_case: "𝒳.123",
                    kebab_case: "𝒳-123",
                    no_case: "𝒳 123",
                    pascal_case: "𝒳_123",
                    path_case: "𝒳/123",
                    sentence_case: "𝒳 123",
                    snake_case: "𝒳_123",
                    train_case: "𝒳-123",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "1test",
                Expected {
                    camel_case: "1Test",
                    capital_case: "1 Test",
                    constant_case: "1_TEST",
                    dot_case: "1.test",
                    kebab_case: "1-test",
                    no_case: "1 test",
                    pascal_case: "1Test",
                    path_case: "1/test",
                    sentence_case: "1 test",
                    snake_case: "1_test",
                    train_case: "1-Test",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "Foo12019Bar",
                Expected {
                    camel_case: "foo_12019Bar",
                    capital_case: "Foo 12019 Bar",
                    constant_case: "FOO_12019_BAR",
                    dot_case: "foo.12019.bar",
                    kebab_case: "foo-12019-bar",
                    no_case: "foo 12019 bar",
                    pascal_case: "Foo_12019Bar",
                    path_case: "foo/12019/bar",
                    sentence_case: "Foo 12019 bar",
                    snake_case: "foo_12019_bar",
                    train_case: "Foo-12019-Bar",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "aNumber2in",
                Expected {
                    camel_case: "aNumber_2In",
                    capital_case: "A Number 2 In",
                    constant_case: "A_NUMBER_2_IN",
                    dot_case: "a.number.2.in",
                    kebab_case: "a-number-2-in",
                    no_case: "a number 2 in",
                    pascal_case: "ANumber_2In",
                    path_case: "a/number/2/in",
                    sentence_case: "A number 2 in",
                    snake_case: "a_number_2_in",
                    train_case: "A-Number-2-In",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "V1Test",
                Expected {
                    camel_case: "v1Test",
                    capital_case: "V1 Test",
                    constant_case: "V1_TEST",
                    dot_case: "v1.test",
                    kebab_case: "v1-test",
                    no_case: "v1 test",
                    pascal_case: "V1Test",
                    path_case: "v1/test",
                    sentence_case: "V1 test",
                    snake_case: "v1_test",
                    train_case: "V1-Test",
                },
                None,
            ),
            (
                "V1Test with separateNumbers",
                Expected {
                    camel_case: "v_1TestWithSeparateNumbers",
                    capital_case: "V 1 Test With Separate Numbers",
                    constant_case: "V_1_TEST_WITH_SEPARATE_NUMBERS",
                    dot_case: "v.1.test.with.separate.numbers",
                    kebab_case: "v-1-test-with-separate-numbers",
                    no_case: "v 1 test with separate numbers",
                    pascal_case: "V_1TestWithSeparateNumbers",
                    path_case: "v/1/test/with/separate/numbers",
                    sentence_case: "V 1 test with separate numbers",
                    snake_case: "v_1_test_with_separate_numbers",
                    train_case: "V-1-Test-With-Separate-Numbers",
                },
                Some(options(None, true, "", "")),
            ),
            (
                "__typename",
                Expected {
                    camel_case: "__typename",
                    capital_case: "__Typename",
                    constant_case: "__TYPENAME",
                    dot_case: "__typename",
                    kebab_case: "__typename",
                    no_case: "__typename",
                    pascal_case: "__Typename",
                    path_case: "__typename",
                    sentence_case: "__Typename",
                    snake_case: "__typename",
                    train_case: "__Typename",
                },
                Some(options(None, false, "_$", "")),
            ),
            (
                "type__",
                Expected {
                    camel_case: "type__",
                    capital_case: "Type__",
                    constant_case: "TYPE__",
                    dot_case: "type__",
                    kebab_case: "type__",
                    no_case: "type__",
                    pascal_case: "Type__",
                    path_case: "type__",
                    sentence_case: "Type__",
                    snake_case: "type__",
                    train_case: "Type__",
                },
                Some(options(None, false, "", "_$")),
            ),
            (
                "__type__",
                Expected {
                    camel_case: "__type__",
                    capital_case: "__Type__",
                    constant_case: "__TYPE__",
                    dot_case: "__type__",
                    kebab_case: "__type__",
                    no_case: "__type__",
                    pascal_case: "__Type__",
                    path_case: "__type__",
                    sentence_case: "__Type__",
                    snake_case: "__type__",
                    train_case: "__Type__",
                },
                Some(options(None, false, "_", "_")),
            ),
        ]
    }

    #[test]
    fn change_case() {
        for (input, expected, options) in tests() {
            let options = options.as_ref();
            let pascal_options = options.cloned().map(PascalCaseOptions::from);

            assert_eq!(
                camel_case(input, pascal_options.as_ref()),
                expected.camel_case,
                "camelCase of {input:?}"
            );
            assert_eq!(
                capital_case(input, options),
                expected.capital_case,
                "capitalCase of {input:?}"
            );
            assert_eq!(
                constant_case(input, options),
                expected.constant_case,
                "constantCase of {input:?}"
            );
            assert_eq!(dot_case(input, options), expected.dot_case, "dotCase of {input:?}");
            assert_eq!(
                train_case(input, options),
                expected.train_case,
                "trainCase of {input:?}"
            );
            assert_eq!(
                kebab_case(input, options),
                expected.kebab_case,
                "kebabCase of {input:?}"
            );
            assert_eq!(no_case(input, options), expected.no_case, "noCase of {input:?}");
            assert_eq!(
                pascal_case(input, pascal_options.as_ref()),
                expected.pascal_case,
                "pascalCase of {input:?}"
            );
            assert_eq!(
                path_case(input, options),
                expected.path_case,
                "pathCase of {input:?}"
            );
            assert_eq!(
                sentence_case(input, options),
                expected.sentence_case,
                "sentenceCase of {input:?}"
            );
            assert_eq!(
                snake_case(input, options),
                expected.snake_case,
                "snakeCase of {input:?}"
            );
        }
    }

    #[test]
    fn split_should_split_an_empty_string() {
        assert_eq!(split(""), Vec::<String>::new());
    }

    #[test]
    fn pascal_snake_case_joins_capital_words_with_an_underscore() {
        assert_eq!(pascal_snake_case("test string", None), "Test_String");
        assert_eq!(pascal_snake_case("version 1.2.10", None), "Version_1_2_10");
        assert_eq!(
            pascal_snake_case("aNumber2in", Some(&options(None, true, "", ""))),
            "A_Number_2_In"
        );
        assert_eq!(
            pascal_snake_case("test string", Some(&options(Some("$"), false, "", ""))),
            "Test$String"
        );
    }

    #[test]
    fn split_should_split_single_characters_and_pascal_case() {
        assert_eq!(split("a"), vec!["a"]);
        assert_eq!(split("A"), vec!["A"]);
        assert_eq!(split("FooBar"), vec!["Foo", "Bar"]);
        assert_eq!(split("FOOBar"), vec!["FOO", "Bar"]);
    }

    #[test]
    fn split_separate_numbers_should_separate_numbers_from_letters() {
        assert_eq!(
            split_separate_numbers("aNumber2in"),
            vec!["a", "Number", "2", "in"]
        );
        assert_eq!(split_separate_numbers("1test"), vec!["1", "test"]);
        assert_eq!(split_separate_numbers("Foo12019Bar"), vec!["Foo", "12019", "Bar"]);
        assert_eq!(split_separate_numbers("a1b2"), vec!["a", "1", "b", "2"]);
        assert_eq!(split_separate_numbers("TestV2"), vec!["Test", "V", "2"]);
    }

    #[test]
    fn pascal_case_merge_option_should_merge_numbers() {
        let input = "version 1.2.10";
        let merge = PascalCaseOptions {
            merge_ambiguous_characters: true,
            ..PascalCaseOptions::default()
        };

        assert_eq!(camel_case(input, Some(&merge)), "version1210");
        assert_eq!(pascal_case(input, Some(&merge)), "Version1210");
    }

    #[test]
    fn pascal_case_options_deref_to_the_shared_options() {
        let options = options(Some("$"), true, "_", "_");
        let pascal = PascalCaseOptions::from(options.clone());

        assert_eq!(pascal.locale, options.locale);
        assert_eq!(pascal.delimiter, options.delimiter);
        assert_eq!(pascal.separate_numbers, options.separate_numbers);
        assert_eq!(pascal.prefix_characters, options.prefix_characters);
        assert_eq!(pascal.suffix_characters, options.suffix_characters);
    }

    #[test]
    fn options_default_to_the_built_in_splitter() {
        let options = Options::default();

        assert!(options.split.is_none());
        assert_eq!(options.separate_numbers, false);
        assert_eq!(options.delimiter, None);
        assert_eq!(options.prefix_characters, "");
        assert_eq!(options.suffix_characters, "");
    }

    #[test]
    fn options_debug_prints_a_set_splitter_as_a_function() {
        let options = Options {
            split: Some(Arc::new(|value: &str| split_separate_numbers(value))),
            ..Options::default()
        };

        assert!(format!("{:?}", options).contains("split: Some(\"<fn>\")"));
        assert!(format!("{:?}", Options::default()).contains("split: None"));
    }

    #[test]
    fn split_option_takes_precedence_over_the_default_splitter() {
        let options = Options {
            split: Some(Arc::new(|_: &str| vec!["foo".to_owned(), "Bar".to_owned()])),
            ..Options::default()
        };

        assert_eq!(no_case("TEST STRING", Some(&options)), "foo bar");
        assert_eq!(capital_case("TEST STRING", Some(&options)), "Foo Bar");
        assert_eq!(constant_case("TEST STRING", Some(&options)), "FOO_BAR");
    }

    #[test]
    fn split_option_takes_precedence_over_separate_numbers() {
        let options = Options {
            split: Some(Arc::new(|value: &str| split(value))),
            separate_numbers: true,
            ..Options::default()
        };

        assert_eq!(no_case("TestV2", Some(&options)), "test v2");
    }

    #[test]
    fn split_option_may_yield_empty_words() {
        let options = Options {
            split: Some(Arc::new(|value: &str| {
                value.split(' ').map(str::to_owned).collect()
            })),
            ..Options::default()
        };

        assert_eq!(no_case("foo bar", Some(&options)), "foo bar");
        assert_eq!(no_case("foo  bar", Some(&options)), "foo  bar");
        assert_eq!(kebab_case("foo  bar", Some(&options)), "foo--bar");
    }

    #[test]
    fn split_option_is_interchangeable_with_separate_numbers() {
        let as_splitter = Options {
            split: Some(Arc::new(split_separate_numbers)),
            ..Options::default()
        };
        let as_flag = Options {
            separate_numbers: true,
            ..Options::default()
        };
        let inputs = ["TestV2", "aNumber2in", "Foo12019Bar", "1test", "version 1.2.10"];

        for input in inputs {
            assert_eq!(
                no_case(input, Some(&as_splitter)),
                no_case(input, Some(&as_flag)),
                "noCase of {input:?} with the split option"
            );

            for (name, options) in [("split", &as_splitter), ("separate_numbers", &as_flag)] {
                let options = PascalCaseOptions::from(options.clone());

                assert_eq!(
                    camel_case(input, Some(&options)),
                    camel_case(input, Some(&PascalCaseOptions::from(as_flag.clone()))),
                    "camelCase of {input:?} with the {name} option"
                );
                assert_eq!(
                    pascal_case(input, Some(&options)),
                    pascal_case(input, Some(&PascalCaseOptions::from(as_flag.clone()))),
                    "pascalCase of {input:?} with the {name} option"
                );
            }
        }
    }

    #[test]
    fn honours_the_turkish_locale() {
        let options = Options {
            locale: Locale::from("tr"),
            ..Options::default()
        };
        let pascal = PascalCaseOptions::from(options.clone());

        assert_eq!(camel_case("I AM SPARTACUS", Some(&pascal)), "ıAmSpartacus");
        assert_eq!(
            capital_case("i am spartacus", Some(&options)),
            "İ Am Spartacus"
        );
        assert_eq!(
            constant_case("i am spartacus", Some(&options)),
            "İ_AM_SPARTACUS"
        );
        assert_eq!(
            sentence_case("i am spartacus", Some(&options)),
            "İ am spartacus"
        );
    }

    #[test]
    fn ignored_locale_uses_the_default_case_conversion() {
        let options = Options {
            locale: Locale::Ignore,
            ..Options::default()
        };

        assert_eq!(
            camel_case(
                "I AM SPARTACUS",
                Some(&PascalCaseOptions::from(options.clone()))
            ),
            "iAmSpartacus"
        );
        assert_eq!(capital_case("i am spartacus", Some(&options)), "I Am Spartacus");
        assert_eq!(
            constant_case("i am spartacus", Some(&options)),
            "I_AM_SPARTACUS"
        );
    }

    #[test]
    fn accepts_an_owned_locale_tag() {
        let options = Options {
            locale: Locale::from(String::from("tr")),
            ..Options::default()
        };

        assert_eq!(no_case("I AM SPARTACUS", Some(&options)), "ı am spartacus");
    }
}

