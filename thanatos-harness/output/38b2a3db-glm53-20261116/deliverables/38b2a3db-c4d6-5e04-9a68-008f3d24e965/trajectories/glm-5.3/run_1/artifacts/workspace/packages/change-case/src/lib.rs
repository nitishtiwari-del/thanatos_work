//! Transform a string between `camelCase`, `PascalCase`, `Capital Case`,
//! `snake_case`, `kebab-case`, `CONSTANT_CASE` and others.
//!
//! Every function splits the input into words, transforms each word, and joins
//! them back together in the requested style. The behaviour of each function is
//! tuned with [`Options`], or with [`PascalCaseOptions`] for the pascal case
//! family.

pub mod keys;

use std::fmt;
use std::ops::{Deref, DerefMut};
use std::sync::{Arc, LazyLock};

pub use js_compat::Locale;
use js_compat::{to_locale_lower_case, to_locale_upper_case, trim};
use regex::Regex;

// Regexps involved with splitting words in various case formats.
static SPLIT_LOWER_UPPER: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"([\p{Ll}0-9])(\p{Lu})").expect("valid split regex"));
static SPLIT_UPPER_UPPER: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(\p{Lu})([\p{Lu}][\p{Ll}])").expect("valid split regex"));

// Used to iterate over the initial split result and separate numbers.
static SPLIT_SEPARATE_NUMBER: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"([0-9])\p{Ll}|(\p{L})[0-9]").expect("valid split regex"));

// Regexp involved with stripping non-word characters from the result.
static DEFAULT_STRIP: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[^\p{L}0-9]+").expect("valid strip regex"));

// The replacement value for splits.
const SPLIT_REPLACE_VALUE: &str = "$1\0$2";

// The default characters to keep after transforming case.
const DEFAULT_PREFIX_SUFFIX_CHARACTERS: &str = "";

/// Options used for converting strings to any case.
#[derive(Clone, Default)]
pub struct Options {
    /// Supported locale values. Use [`Locale::Ignored`] to ignore the locale.
    pub locale: Locale,
    /// Replaces the splitter used to break the input into words.
    pub split: Option<Arc<dyn Fn(&str) -> Vec<String> + Send + Sync>>,
    /// Separates numbers from adjacent letters.
    ///
    /// Deprecated by the original package: pass
    /// `split: Some(Arc::new(split_separate_numbers))` instead.
    pub separate_numbers: bool,
    /// Joins the transformed words, instead of the delimiter of the function.
    pub delimiter: Option<String>,
    /// Characters kept at the start of the input, instead of none.
    pub prefix_characters: Option<String>,
    /// Characters kept at the end of the input, instead of none.
    pub suffix_characters: Option<String>,
}

impl Options {
    /// Returns the delimiter to join the words with, or `default`.
    fn join_with<'a>(&'a self, default: &'a str) -> &'a str {
        self.delimiter.as_deref().unwrap_or(default)
    }

    /// Returns the characters kept at the start of the input.
    fn prefix(&self) -> &str {
        self.prefix_characters
            .as_deref()
            .unwrap_or(DEFAULT_PREFIX_SUFFIX_CHARACTERS)
    }

    /// Returns the characters kept at the end of the input.
    fn suffix(&self) -> &str {
        self.suffix_characters
            .as_deref()
            .unwrap_or(DEFAULT_PREFIX_SUFFIX_CHARACTERS)
    }
}

impl fmt::Debug for Options {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("Options")
            .field("locale", &self.locale)
            .field("split", &self.split.as_ref().map(|_| SplitFunction))
            .field("separate_numbers", &self.separate_numbers)
            .field("delimiter", &self.delimiter)
            .field("prefix_characters", &self.prefix_characters)
            .field("suffix_characters", &self.suffix_characters)
            .finish()
    }
}

/// Renders the optional custom splitter of [`Options`] in [`fmt::Debug`] output.
struct SplitFunction;

impl fmt::Debug for SplitFunction {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("<split function>")
    }
}

impl PartialEq for Options {
    /// Compares the options, treating two custom splitters as equal when they
    /// point at the same function.
    fn eq(&self, other: &Self) -> bool {
        self.locale == other.locale
            && self.separate_numbers == other.separate_numbers
            && self.delimiter == other.delimiter
            && self.prefix_characters == other.prefix_characters
            && self.suffix_characters == other.suffix_characters
            && match (&self.split, &other.split) {
                (Some(left), Some(right)) => Arc::ptr_eq(left, right),
                (None, None) => true,
                _ => false,
            }
    }
}

impl Eq for Options {}

impl From<Locale> for Options {
    fn from(locale: Locale) -> Self {
        Self {
            locale,
            ..Default::default()
        }
    }
}

/// Options used for converting strings to pascal/camel case.
#[derive(Clone, Debug, PartialEq, Eq, Default)]
pub struct PascalCaseOptions {
    /// The options shared with every case function.
    pub options: Options,
    /// Merges adjacent numbers and letters instead of separating them.
    pub merge_ambiguous_characters: bool,
}

impl Deref for PascalCaseOptions {
    type Target = Options;

    fn deref(&self) -> &Self::Target {
        &self.options
    }
}

impl DerefMut for PascalCaseOptions {
    fn deref_mut(&mut self) -> &mut Self::Target {
        &mut self.options
    }
}

impl From<Options> for PascalCaseOptions {
    fn from(options: Options) -> Self {
        Self {
            options,
            merge_ambiguous_characters: false,
        }
    }
}

/// Split any cased input string into a list of words.
pub fn split(value: &str) -> Vec<String> {
    let split = SPLIT_LOWER_UPPER.replace_all(trim(value), SPLIT_REPLACE_VALUE);
    let split = SPLIT_UPPER_UPPER.replace_all(&split, SPLIT_REPLACE_VALUE);
    let stripped = DEFAULT_STRIP.replace_all(&split, "\0");

    // Trim the delimiter from around the output string.
    let stripped = stripped.trim_matches('\0');

    if stripped.is_empty() {
        return Vec::new();
    }

    stripped.split('\0').map(str::to_owned).collect()
}

/// Split the input string into a list of words, separating numbers.
pub fn split_separate_numbers(value: &str) -> Vec<String> {
    let mut words = split(value);
    let mut index = 0;

    while index < words.len() {
        let Some(groups) = SPLIT_SEPARATE_NUMBER.captures(&words[index]) else {
            index += 1;
            continue;
        };

        // The word is replaced by the part before and after the boundary.
        let boundary = groups
            .get(1)
            .or_else(|| groups.get(2))
            .expect("digit or letter group")
            .end();
        let word = words.remove(index);
        let (first, second) = word.split_at(boundary);
        words.insert(index, first.to_owned());
        words.insert(index + 1, second.to_owned());
        index += 1;
    }

    words
}

/// Convert a string to space separated lower case (`foo bar`).
pub fn no_case(input: &str, options: Option<&Options>) -> String {
    let defaults = Options::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, options);
    let lowercase: Vec<String> = words
        .iter()
        .map(|word| to_locale_lower_case(word, &options.locale))
        .collect();

    format!("{prefix}{}{suffix}", lowercase.join(options.join_with(" ")))
}

/// Convert a string to camel case (`fooBar`).
pub fn camel_case(input: &str, options: Option<&PascalCaseOptions>) -> String {
    let defaults = PascalCaseOptions::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, &options.options);
    let transformed: Vec<String> = words
        .iter()
        .enumerate()
        .map(|(index, word)| {
            if index == 0 {
                to_locale_lower_case(word, &options.locale)
            } else {
                transform_word(word, &options.locale, index, options)
            }
        })
        .collect();

    format!("{prefix}{}{suffix}", transformed.join(options.join_with("")))
}

/// Convert a string to pascal case (`FooBar`).
pub fn pascal_case(input: &str, options: Option<&PascalCaseOptions>) -> String {
    let defaults = PascalCaseOptions::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, &options.options);
    let transformed: Vec<String> = words
        .iter()
        .enumerate()
        .map(|(index, word)| transform_word(word, &options.locale, index, options))
        .collect();

    format!("{prefix}{}{suffix}", transformed.join(options.join_with("")))
}

/// Convert a string to pascal snake case (`Foo_Bar`).
pub fn pascal_snake_case(input: &str, options: Option<&Options>) -> String {
    capital_case(input, Some(&with_delimiter(options, "_")))
}

/// Convert a string to capital case (`Foo Bar`).
pub fn capital_case(input: &str, options: Option<&Options>) -> String {
    let defaults = Options::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, options);
    let transformed: Vec<String> = words
        .iter()
        .map(|word| capital_case_transform(word, &options.locale))
        .collect();

    format!("{prefix}{}{suffix}", transformed.join(options.join_with(" ")))
}

/// Convert a string to constant case (`FOO_BAR`).
pub fn constant_case(input: &str, options: Option<&Options>) -> String {
    let defaults = Options::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, options);
    let uppercase: Vec<String> = words
        .iter()
        .map(|word| to_locale_upper_case(word, &options.locale))
        .collect();

    format!("{prefix}{}{suffix}", uppercase.join(options.join_with("_")))
}

/// Convert a string to dot case (`foo.bar`).
pub fn dot_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, ".")))
}

/// Convert a string to kebab case (`foo-bar`).
pub fn kebab_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "-")))
}

/// Convert a string to path case (`foo/bar`).
pub fn path_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "/")))
}

/// Convert a string to sentence case (`Foo bar`).
pub fn sentence_case(input: &str, options: Option<&Options>) -> String {
    let defaults = Options::default();
    let options = options.unwrap_or(&defaults);
    let (prefix, words, suffix) = split_prefix_suffix(input, options);
    let transformed: Vec<String> = words
        .iter()
        .enumerate()
        .map(|(index, word)| {
            if index == 0 {
                capital_case_transform(word, &options.locale)
            } else {
                to_locale_lower_case(word, &options.locale)
            }
        })
        .collect();

    format!("{prefix}{}{suffix}", transformed.join(options.join_with(" ")))
}

/// Convert a string to snake case (`foo_bar`).
pub fn snake_case(input: &str, options: Option<&Options>) -> String {
    no_case(input, Some(&with_delimiter(options, "_")))
}

/// Convert a string to header case (`Foo-Bar`).
pub fn train_case(input: &str, options: Option<&Options>) -> String {
    capital_case(input, Some(&with_delimiter(options, "-")))
}

/// Splits the input into a prefix, the words, and a suffix.
fn split_prefix_suffix(input: &str, options: &Options) -> (String, Vec<String>, String) {
    let characters: Vec<char> = input.chars().collect();
    let mut prefix_index = 0;

    while prefix_index < characters.len() && options.prefix().contains(characters[prefix_index]) {
        prefix_index += 1;
    }

    let mut suffix_index = characters.len();

    while suffix_index > prefix_index && options.suffix().contains(characters[suffix_index - 1]) {
        suffix_index -= 1;
    }

    let prefix: String = characters[..prefix_index].iter().collect();
    let middle: String = characters[prefix_index..suffix_index].iter().collect();
    let suffix: String = characters[suffix_index..].iter().collect();

    let words = if let Some(split) = options.split.as_deref() {
        split(&middle)
    } else if options.separate_numbers {
        split_separate_numbers(&middle)
    } else {
        split(&middle)
    };

    (prefix, words, suffix)
}

/// Extends the options with a delimiter, unless the caller provided one.
fn with_delimiter(options: Option<&Options>, delimiter: &str) -> Options {
    let mut merged = options.cloned().unwrap_or_default();

    if merged.delimiter.is_none() {
        merged.delimiter = Some(delimiter.to_owned());
    }

    merged
}

/// Transforms a word for the pascal case family.
fn transform_word(word: &str, locale: &Locale, index: usize, options: &PascalCaseOptions) -> String {
    if options.merge_ambiguous_characters {
        capital_case_transform(word, locale)
    } else {
        pascal_case_transform(word, locale, index)
    }
}

/// Capitalises the first character of a word and lower cases the rest.
fn capital_case_transform(word: &str, locale: &Locale) -> String {
    let mut buffer = [0; 4];
    let mut characters = word.chars();
    let mut transformed = String::with_capacity(word.len());

    if let Some(first) = characters.next() {
        transformed.push_str(&to_locale_upper_case(
            first.encode_utf8(&mut buffer),
            locale,
        ));
    }

    transformed.push_str(&to_locale_lower_case(characters.as_str(), locale));
    transformed
}

/// Upper cases the first character of a word and lower cases the rest, keeping
/// digits at the start of a word separate from the previous word.
fn pascal_case_transform(word: &str, locale: &Locale, index: usize) -> String {
    let mut buffer = [0; 4];
    let mut characters = word.chars();
    let mut transformed = String::with_capacity(word.len());
    let first = characters.next();

    match first {
        Some(first) if index > 0 && first.is_ascii_digit() => {
            transformed.push('_');
            transformed.push(first);
        }
        Some(first) => {
            transformed.push_str(&to_locale_upper_case(
                first.encode_utf8(&mut buffer),
                locale,
            ))
        }
        None => {}
    }

    transformed.push_str(&to_locale_lower_case(characters.as_str(), locale));
    transformed
}

#[cfg(test)]
mod tests {
    use super::*;

    /// The expected result of every case function for a single input.
    struct Expected {
        camel_case: &'static str,
        capital_case: &'static str,
        constant_case: &'static str,
        dot_case: &'static str,
        kebab_case: &'static str,
        no_case: &'static str,
        pascal_case: &'static str,
        pascal_snake_case: &'static str,
        path_case: &'static str,
        sentence_case: &'static str,
        snake_case: &'static str,
        train_case: &'static str,
    }

    macro_rules! expected {
        (
            $camel:literal, $capital:literal, $constant:literal, $dot:literal,
            $kebab:literal, $no:literal, $pascal:literal, $pascal_snake:literal,
            $path:literal, $sentence:literal, $snake:literal, $train:literal
        ) => {
            Expected {
                camel_case: $camel,
                capital_case: $capital,
                constant_case: $constant,
                dot_case: $dot,
                kebab_case: $kebab,
                no_case: $no,
                pascal_case: $pascal,
                pascal_snake_case: $pascal_snake,
                path_case: $path,
                sentence_case: $sentence,
                snake_case: $snake,
                train_case: $train,
            }
        };
    }

    fn assert_case(input: &str, expected: Expected, options: Option<Options>) {
        let pascal_options = options.clone().map(PascalCaseOptions::from);

        assert_eq!(camel_case(input, pascal_options.as_ref()), expected.camel_case);
        assert_eq!(capital_case(input, options.as_ref()), expected.capital_case);
        assert_eq!(constant_case(input, options.as_ref()), expected.constant_case);
        assert_eq!(dot_case(input, options.as_ref()), expected.dot_case);
        assert_eq!(kebab_case(input, options.as_ref()), expected.kebab_case);
        assert_eq!(no_case(input, options.as_ref()), expected.no_case);
        assert_eq!(pascal_case(input, pascal_options.as_ref()), expected.pascal_case);
        assert_eq!(
            pascal_snake_case(input, options.as_ref()),
            expected.pascal_snake_case
        );
        assert_eq!(path_case(input, options.as_ref()), expected.path_case);
        assert_eq!(sentence_case(input, options.as_ref()), expected.sentence_case);
        assert_eq!(snake_case(input, options.as_ref()), expected.snake_case);
        assert_eq!(train_case(input, options.as_ref()), expected.train_case);
    }

    #[test]
    fn empty_string() {
        assert_case(
            "",
            expected!("", "", "", "", "", "", "", "", "", "", "", ""),
            None,
        );
    }

    #[test]
    fn single_word() {
        assert_case(
            "test",
            expected!(
                "test", "Test", "TEST", "test", "test", "test", "Test", "Test", "test", "Test",
                "test", "Test"
            ),
            None,
        );
    }

    #[test]
    fn space_separated_words() {
        assert_case(
            "test string",
            expected!(
                "testString", "Test String", "TEST_STRING", "test.string", "test-string",
                "test string", "TestString", "Test_String", "test/string", "Test string",
                "test_string", "Test-String"
            ),
            None,
        );
    }

    #[test]
    fn capitalised_words() {
        assert_case(
            "Test String",
            expected!(
                "testString", "Test String", "TEST_STRING", "test.string", "test-string",
                "test string", "TestString", "Test_String", "test/string", "Test string",
                "test_string", "Test-String"
            ),
            None,
        );
    }

    #[test]
    fn custom_delimiter() {
        let options = Options {
            delimiter: Some(String::from("$")),
            ..Default::default()
        };

        assert_case(
            "Test String",
            expected!(
                "test$String", "Test$String", "TEST$STRING", "test$string", "test$string",
                "test$string", "Test$String", "Test$String", "test$string", "Test$string",
                "test$string", "Test$String"
            ),
            Some(options),
        );
    }

    #[test]
    fn version_number() {
        assert_case(
            "TestV2",
            expected!(
                "testV2", "Test V2", "TEST_V2", "test.v2", "test-v2", "test v2", "TestV2",
                "Test_V2", "test/v2", "Test v2", "test_v2", "Test-V2"
            ),
            None,
        );
    }

    #[test]
    fn surrounding_underscores() {
        assert_case(
            "_foo_bar_",
            expected!(
                "fooBar", "Foo Bar", "FOO_BAR", "foo.bar", "foo-bar", "foo bar", "FooBar",
                "Foo_Bar", "foo/bar", "Foo bar", "foo_bar", "Foo-Bar"
            ),
            None,
        );
    }

    #[test]
    fn dotted_versions() {
        assert_case(
            "version 1.2.10",
            expected!(
                "version_1_2_10", "Version 1 2 10", "VERSION_1_2_10", "version.1.2.10",
                "version-1-2-10", "version 1 2 10", "Version_1_2_10", "Version_1_2_10",
                "version/1/2/10", "Version 1 2 10", "version_1_2_10", "Version-1-2-10"
            ),
            None,
        );
    }

    #[test]
    fn dotted_long_versions() {
        assert_case(
            "version 1.21.0",
            expected!(
                "version_1_21_0", "Version 1 21 0", "VERSION_1_21_0", "version.1.21.0",
                "version-1-21-0", "version 1 21 0", "Version_1_21_0", "Version_1_21_0",
                "version/1/21/0", "Version 1 21 0", "version_1_21_0", "Version-1-21-0"
            ),
            None,
        );
    }

    #[test]
    fn separate_numbers_from_letters() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        assert_case(
            "TestV2",
            expected!(
                "testV_2", "Test V 2", "TEST_V_2", "test.v.2", "test-v-2", "test v 2",
                "TestV_2", "Test_V_2", "test/v/2", "Test v 2", "test_v_2", "Test-V-2"
            ),
            Some(options),
        );
    }

    #[test]
    fn separate_numbers_from_mathematical_letters() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        assert_case(
            "𝒳123",
            expected!(
                "𝒳_123", "𝒳 123", "𝒳_123", "𝒳.123", "𝒳-123", "𝒳 123", "𝒳_123", "𝒳_123",
                "𝒳/123", "𝒳 123", "𝒳_123", "𝒳-123"
            ),
            Some(options),
        );
    }

    #[test]
    fn separate_leading_numbers() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        assert_case(
            "1test",
            expected!(
                "1Test", "1 Test", "1_TEST", "1.test", "1-test", "1 test", "1Test", "1_Test",
                "1/test", "1 test", "1_test", "1-Test"
            ),
            Some(options),
        );
    }

    #[test]
    fn separate_numbers_between_letters() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        assert_case(
            "Foo12019Bar",
            expected!(
                "foo_12019Bar", "Foo 12019 Bar", "FOO_12019_BAR", "foo.12019.bar",
                "foo-12019-bar", "foo 12019 bar", "Foo_12019Bar", "Foo_12019_Bar",
                "foo/12019/bar", "Foo 12019 bar", "foo_12019_bar", "Foo-12019-Bar"
            ),
            Some(options),
        );
    }

    #[test]
    fn separate_inner_numbers() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        // The upstream fixture listed `ANumber_2_In` for the pascal snake case
        // value, but its own assertions never checked it; the package joins the
        // capital cased words with an underscore.
        assert_case(
            "aNumber2in",
            expected!(
                "aNumber_2In", "A Number 2 In", "A_NUMBER_2_IN", "a.number.2.in", "a-number-2-in",
                "a number 2 in", "ANumber_2In", "A_Number_2_In", "a/number/2/in", "A number 2 in",
                "a_number_2_in", "A-Number-2-In"
            ),
            Some(options),
        );
    }

    #[test]
    fn leading_number() {
        assert_case(
            "V1Test",
            expected!(
                "v1Test", "V1 Test", "V1_TEST", "v1.test", "v1-test", "v1 test", "V1Test",
                "V1_Test", "v1/test", "V1 test", "v1_test", "V1-Test"
            ),
            None,
        );
    }

    #[test]
    fn separate_numbers_in_sentence() {
        let options = Options {
            separate_numbers: true,
            ..Default::default()
        };

        assert_case(
            "V1Test with separateNumbers",
            expected!(
                "v_1TestWithSeparateNumbers", "V 1 Test With Separate Numbers",
                "V_1_TEST_WITH_SEPARATE_NUMBERS", "v.1.test.with.separate.numbers",
                "v-1-test-with-separate-numbers", "v 1 test with separate numbers",
                "V_1TestWithSeparateNumbers", "V_1_Test_With_Separate_Numbers",
                "v/1/test/with/separate/numbers", "V 1 test with separate numbers",
                "v_1_test_with_separate_numbers", "V-1-Test-With-Separate-Numbers"
            ),
            Some(options),
        );
    }

    #[test]
    fn prefix_characters() {
        let options = Options {
            prefix_characters: Some(String::from("_$")),
            ..Default::default()
        };

        assert_case(
            "__typename",
            expected!(
                "__typename", "__Typename", "__TYPENAME", "__typename", "__typename",
                "__typename", "__Typename", "__Typename", "__typename", "__Typename",
                "__typename", "__Typename"
            ),
            Some(options),
        );
    }

    #[test]
    fn suffix_characters() {
        let options = Options {
            suffix_characters: Some(String::from("_$")),
            ..Default::default()
        };

        assert_case(
            "type__",
            expected!(
                "type__", "Type__", "TYPE__", "type__", "type__", "type__", "Type__", "Type__",
                "type__", "Type__", "type__", "Type__"
            ),
            Some(options),
        );
    }

    #[test]
    fn prefix_and_suffix_characters() {
        let options = Options {
            prefix_characters: Some(String::from("_")),
            suffix_characters: Some(String::from("_")),
            ..Default::default()
        };

        assert_case(
            "__type__",
            expected!(
                "__type__", "__Type__", "__TYPE__", "__type__", "__type__", "__type__",
                "__Type__", "__Type__", "__type__", "__Type__", "__type__", "__Type__"
            ),
            Some(options),
        );
    }

    #[test]
    fn split_an_empty_string() {
        assert_eq!(split(""), Vec::<String>::new());
    }

    #[test]
    fn split_single_characters() {
        assert_eq!(split("a"), vec![String::from("a")]);
        assert_eq!(split("1"), vec![String::from("1")]);
    }

    #[test]
    fn split_pascal_case() {
        assert_eq!(
            split("PascalCase"),
            vec![String::from("Pascal"), String::from("Case")]
        );
        assert_eq!(split("already"), vec![String::from("already")]);
    }

    #[test]
    fn pascal_case_merge_option_merges_numbers() {
        let input = "version 1.2.10";
        let options = PascalCaseOptions {
            merge_ambiguous_characters: true,
            ..Default::default()
        };

        assert_eq!(camel_case(input, Some(&options)), String::from("version1210"));
        assert_eq!(pascal_case(input, Some(&options)), String::from("Version1210"));
    }

    #[test]
    fn custom_split_takes_precedence_over_the_default_splitter() {
        let options = Options {
            split: Some(Arc::new(|value: &str| {
                value.split_whitespace().map(str::to_owned).collect()
            })),
            ..Default::default()
        };

        assert_eq!(no_case("testString", Some(&options)), String::from("teststring"));
        assert_eq!(capital_case("aB", Some(&options)), String::from("Ab"));
    }

    #[test]
    fn custom_split_takes_precedence_over_separate_numbers() {
        let options = PascalCaseOptions {
            options: Options {
                split: Some(Arc::new(|value: &str| {
                    value.split_whitespace().map(str::to_owned).collect()
                })),
                separate_numbers: true,
                ..Default::default()
            },
            ..Default::default()
        };

        assert_eq!(camel_case("TestV2", Some(&options)), String::from("testv2"));

        let separate_numbers = PascalCaseOptions {
            options: Options {
                separate_numbers: true,
                ..Default::default()
            },
            ..Default::default()
        };

        assert_eq!(camel_case("TestV2", Some(&separate_numbers)), String::from("testV_2"));
    }

    #[test]
    fn custom_split_can_yield_empty_words() {
        let options = Options {
            split: Some(Arc::new(|_: &str| vec![String::from("a"), String::new()])),
            ..Default::default()
        };

        assert_eq!(no_case("anything", Some(&options)), String::from("a "));
    }

    #[test]
    fn split_separate_numbers_is_interchangeable_with_the_option() {
        let via_option = Options {
            separate_numbers: true,
            ..Default::default()
        };
        let via_split = Options {
            split: Some(Arc::new(split_separate_numbers)),
            ..Default::default()
        };

        for input in ["TestV2", "aNumber2in", "version 1.21.0"] {
            let via_option = PascalCaseOptions::from(via_option.clone());
            let via_split = PascalCaseOptions::from(via_split.clone());

            assert_eq!(
                camel_case(input, Some(&via_split)),
                camel_case(input, Some(&via_option))
            );
            assert_eq!(no_case(input, Some(&via_split)), no_case(input, Some(&via_option)));
        }
    }

    #[test]
    fn turkish_locale_dots_the_i() {
        let options = Options::from(Locale::new("tr"));

        assert_eq!(constant_case("istanbul", Some(&options)), String::from("İSTANBUL"));
        assert_eq!(capital_case("istanbul", Some(&options)), String::from("İstanbul"));
        assert_eq!(snake_case("IANA", Some(&options)), String::from("ıana"));
    }

    #[test]
    fn ignored_locale_uses_the_default_conversion() {
        let options = Options::from(Locale::ignored());

        assert_eq!(constant_case("istanbul", Some(&options)), String::from("ISTANBUL"));
        assert_eq!(
            constant_case("istanbul", None),
            constant_case("istanbul", Some(&options))
        );
    }

    #[test]
    fn locale_accepts_an_owned_tag() {
        let options = Options::from(Locale::new(String::from("tr")));

        assert_eq!(capital_case("istanbul", Some(&options)), String::from("İstanbul"));
    }

    #[test]
    fn pascal_case_options_deref_to_the_shared_options() {
        let mut options = PascalCaseOptions::from(Options {
            delimiter: Some(String::from("-")),
            ..Default::default()
        });

        assert_eq!(options.delimiter.as_deref(), Some("-"));
        assert_eq!(options.separate_numbers, false);

        options.separate_numbers = true;
        options.merge_ambiguous_characters = true;

        assert_eq!(options.options.separate_numbers, true);
        assert_eq!(camel_case("version 1.2.10", Some(&options)), String::from("version-1-2-10"));
    }

    #[test]
    fn options_are_debug_printable() {
        let options = Options {
            delimiter: Some(String::from("$")),
            ..Default::default()
        };
        let debug = format!("{:?}", options);

        assert!(debug.contains("Options {"));
        assert!(debug.contains("locale"));
        assert!(debug.contains("split"));
        assert!(debug.contains("delimiter: Some(\"$\")"));
    }

    #[test]
    fn options_are_comparable() {
        assert_eq!(Options::default(), Options::default());
        assert_ne!(
            Options::default(),
            Options {
                separate_numbers: true,
                ..Default::default()
            }
        );
    }
}
