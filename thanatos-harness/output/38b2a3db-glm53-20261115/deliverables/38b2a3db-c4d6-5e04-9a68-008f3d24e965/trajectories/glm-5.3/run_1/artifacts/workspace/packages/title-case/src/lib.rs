//! Transform a string into [title case](https://en.wikipedia.org/wiki/Letter_case#Title_case)
//! following English rules.

use std::collections::HashSet;
use std::sync::LazyLock;

pub use js_compat::Locale;
use js_compat::to_upper_case;
use regex::Regex;

/// Matches either a run of non-whitespace characters or a single whitespace
/// character, e.g. the tokens of `foo bar` are `foo`, ` ` and `bar`.
static TOKENS: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(\S+)|\s").expect("valid token regex"));

/// Matches a `.` or `#` followed by a letter or number, e.g. `#tag`,
/// `example.com` and `foo.bar.com`.
static IS_SPECIAL_CASE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[.#][\p{L}\p{N}]").expect("valid special case regex"));

/// Matches a word that is manually cased, e.g. `iPhone` or `iOS`.
///
/// The original package used the lookahead `/\p{Ll}(?=[\p{Lu}])/u`, which the
/// regular expression engine used here does not support. Matching the two
/// characters together finds the exact same words.
static IS_MANUAL_CASE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[\p{Ll}][\p{Lu}]").expect("valid manual case regex"));

/// Matches the words of a token, e.g. `one-two` contains `one` and `two`.
static ALPHANUMERIC_PATTERN: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[\p{L}\p{N}]+").expect("valid alphanumeric regex"));

/// Matches an acronym, e.g. `U.N.` or `i.e.`, optionally surrounded by
/// characters that are not a letter.
static IS_ACRONYM: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"^([^\p{L}])*(?:\p{L}\.){2,}([^\p{L}])*$").expect("valid acronym regex")
});

/// The characters that separate words inside a token, such as hyphenation.
pub static WORD_SEPARATORS: LazyLock<HashSet<char>> =
    LazyLock::new(|| HashSet::from(['—', '–', '-', '―', '/']));

/// The characters that end a sentence, e.g. `.` or `?`.
pub static SENTENCE_TERMINATORS: LazyLock<HashSet<char>> =
    LazyLock::new(|| HashSet::from(['.', '!', '?', '\n', '\r']));

/// The characters that end a title, e.g. `:` or a closing quote.
pub static TITLE_TERMINATORS: LazyLock<HashSet<char>> = LazyLock::new(|| {
    SENTENCE_TERMINATORS
        .iter()
        .copied()
        .chain([':', '"', '\'', '”'])
        .collect()
});

/// The words that stay lower case when they fall between larger words.
pub static SMALL_WORDS: LazyLock<HashSet<String>> = LazyLock::new(|| {
    [
        "a", "an", "and", "as", "at", "because", "but", "by", "en", "for", "if", "in", "neither",
        "nor", "of", "on", "only", "or", "over", "per", "so", "some", "than", "that", "the", "to",
        "up", "upon", "v", "versus", "via", "vs", "when", "with", "without", "yet",
    ]
    .into_iter()
    .map(str::to_owned)
    .collect()
});

/// Options used for converting strings to title case.
#[derive(Clone, Debug)]
pub struct Options {
    /// The characters that separate words inside a token. Defaults to
    /// [`WORD_SEPARATORS`].
    pub word_separators: Option<HashSet<char>>,
    /// The characters that end a title. Defaults to [`TITLE_TERMINATORS`].
    pub title_terminators: Option<HashSet<char>>,
    /// The characters that end a sentence. Defaults to
    /// [`SENTENCE_TERMINATORS`].
    pub sentence_terminators: Option<HashSet<char>>,
    /// The words that stay lower case when they fall between larger words.
    /// Defaults to [`SMALL_WORDS`].
    pub small_words: Option<HashSet<String>>,
    /// Only capitalize the first word of each sentence. Defaults to `false`.
    pub sentence_case: bool,
    /// Upper case according to the specified locale.
    pub locale: Locale,
}

impl Default for Options {
    fn default() -> Self {
        Options {
            word_separators: None,
            title_terminators: None,
            sentence_terminators: None,
            small_words: None,
            sentence_case: false,
            locale: Locale::default(),
        }
    }
}

impl From<Locale> for Options {
    fn from(locale: Locale) -> Self {
        Options {
            locale,
            ..Options::default()
        }
    }
}

impl From<&str> for Options {
    fn from(locale: &str) -> Self {
        Options::from(Locale::from(locale))
    }
}

/// Convert a string to title case, e.g. `Foo Bar`.
pub fn title_case(input: &str, options: Option<&Options>) -> String {
    let default = Options::default();
    let options = options.unwrap_or(&default);

    let terminators = if options.sentence_case {
        options
            .sentence_terminators
            .as_ref()
            .unwrap_or(&SENTENCE_TERMINATORS)
    } else {
        options
            .title_terminators
            .as_ref()
            .unwrap_or(&TITLE_TERMINATORS)
    };

    let word_separators = options
        .word_separators
        .as_ref()
        .unwrap_or(&WORD_SEPARATORS);

    let small_words = options.small_words.as_ref().unwrap_or(&SMALL_WORDS);

    let mut result = String::with_capacity(input.len());
    let mut is_new_sentence = true;

    for captures in TOKENS.captures_iter(input) {
        let separator = captures.get(0).expect("whole match");

        let Some(token) = captures.get(1) else {
            // Whitespace is copied as is, but a terminator starts a sentence.
            result.push_str(separator.as_str());

            if separator.as_str().chars().any(|c| terminators.contains(&c)) {
                is_new_sentence = true;
            }

            continue;
        };

        // Ignore URLs, email addresses, acronyms, etc.
        if IS_SPECIAL_CASE.is_match(token.as_str()) {
            if let Some(captures) = IS_ACRONYM.captures(token.as_str()) {
                let prefix = captures.get(1).map_or("", |m| m.as_str());
                let suffix = captures.get(2).map_or("", |m| m.as_str());

                if options.sentence_case && !is_new_sentence {
                    result.push_str(token.as_str());
                } else {
                    // The period at the end of an acronym is not a new
                    // sentence, but we should uppercase first for i.e.,
                    // e.g., etc.
                    result.push_str(&upper_at(token.as_str(), prefix.len(), &options.locale));
                }

                is_new_sentence = suffix
                    .chars()
                    .next()
                    .is_some_and(|c| terminators.contains(&c));
            } else {
                result.push_str(token.as_str());

                is_new_sentence = token
                    .as_str()
                    .chars()
                    .next_back()
                    .is_some_and(|c| terminators.contains(&c));
            }

            continue;
        }

        let words: Vec<_> = ALPHANUMERIC_PATTERN.find_iter(token.as_str()).collect();
        let mut value = token.as_str().to_owned();
        let mut is_sentence_end = false;

        for (index, word) in words.iter().enumerate() {
            let next_character = token.as_str()[word.end()..].chars().next();
            let previous_character = token.as_str()[..word.start()].chars().next_back();

            is_sentence_end = next_character.is_some_and(|c| terminators.contains(&c));

            // Always capitalize the first word and reset "new sentence".
            if is_new_sentence {
                is_new_sentence = false;
            }
            // Skip capitalizing all words if sentence case is enabled.
            else if options.sentence_case || IS_MANUAL_CASE.is_match(word.as_str()) {
                continue;
            }
            // Handle simple words.
            else if words.len() == 1 {
                // Avoid capitalizing small words, except at the end of a
                // sentence.
                if small_words.contains(word.as_str()) {
                    let is_final_token = token.start() + token.len() == input.len();

                    if !is_final_token && !is_sentence_end {
                        continue;
                    }
                }
            }
            // Multi-word tokens need to be parsed differently.
            else if index > 0 {
                // Avoid capitalizing words without a valid word separator,
                // e.g. `apple's` or `test(ing)`.
                if !previous_character.is_some_and(|c| word_separators.contains(&c)) {
                    continue;
                }

                // Ignore small words in the middle of hyphenated words.
                if small_words.contains(word.as_str())
                    && next_character.is_some_and(|c| word_separators.contains(&c))
                {
                    continue;
                }
            }

            value = upper_at(&value, word.start(), &options.locale);
        }

        result.push_str(&value);

        is_new_sentence = is_sentence_end
            || token
                .as_str()
                .chars()
                .next_back()
                .is_some_and(|c| terminators.contains(&c));
    }

    result
}

/// Upper case the character at `index`, leaving the rest of the input alone.
fn upper_at(input: &str, index: usize, locale: &Locale) -> String {
    let character = match input.as_bytes().get(index) {
        // An index at the end of the input leaves it unchanged.
        None => return input.to_owned(),
        Some(_) => input[index..].chars().next().expect("character at index"),
    };

    let mut result = String::with_capacity(input.len());

    result.push_str(&input[..index]);
    result.push_str(&to_upper_case(&character.to_string(), locale));
    result.push_str(&input[index + character.len_utf8()..]);

    result
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sentence_case() -> Options {
        Options {
            sentence_case: true,
            ..Options::default()
        }
    }

    fn small_words(words: &[&str]) -> Options {
        Options {
            small_words: Some(words.iter().map(|word| word.to_string()).collect()),
            ..Options::default()
        }
    }

    /// The test cases of https://github.com/gouch/to-title-case.
    fn tests() -> Vec<(&'static str, &'static str, Option<Options>)> {
        vec![
            ("one two", "One Two", None),
            ("one two three", "One Two Three", None),
            (
                "Start a an and as at but by en for if in nor of on or per the to v vs via end",
                "Start a an and as at but by en for if in nor of on or per the to v vs via End",
                None,
            ),
            ("a small word starts", "A Small Word Starts", None),
            ("small word ends on", "Small Word Ends On", None),
            ("questions?", "Questions?", None),
            ("Two questions?", "Two Questions?", None),
            (
                "one sentence. two sentences.",
                "One Sentence. Two Sentences.",
                None,
            ),
            ("we keep NASA capitalized", "We Keep NASA Capitalized", None),
            ("pass camelCase through", "Pass camelCase Through", None),
            ("this sub-phrase is nice", "This Sub-Phrase Is Nice", None),
            (
                "follow step-by-step instructions",
                "Follow Step-by-Step Instructions",
                None,
            ),
            ("easy as one-two-three end", "Easy as One-Two-Three End", None),
            ("start on-demand end", "Start On-Demand End", None),
            ("start in-or-out end", "Start In-or-Out End", None),
            ("start e-commerce end", "Start E-Commerce End", None),
            ("start e-mail end", "Start E-Mail End", None),
            ("your hair[cut] looks (nice)", "Your Hair[cut] Looks (Nice)", None),
            ("keep that colo(u)r", "Keep that Colo(u)r", None),
            ("leave Q&A unscathed", "Leave Q&A Unscathed", None),
            (
                "piña colada while you listen to ænima",
                "Piña Colada While You Listen to Ænima",
                None,
            ),
            ("start title – end title", "Start Title – End Title", None),
            ("start title–end title", "Start Title–End Title", None),
            ("start title — end title", "Start Title — End Title", None),
            ("start title—end title", "Start Title—End Title", None),
            ("start title - end title", "Start Title - End Title", None),
            ("don't break", "Don't Break", None),
            ("\"double quotes\"", "\"Double Quotes\"", None),
            (
                "double quotes \"inner\" word",
                "Double Quotes \"Inner\" Word",
                None,
            ),
            (
                "fancy double quotes “inner” word",
                "Fancy Double Quotes “Inner” Word",
                None,
            ),
            ("'single quotes'", "'Single Quotes'", None),
            ("single quotes 'inner' word", "Single Quotes 'Inner' Word", None),
            (
                "fancy single quotes ‘inner’ word",
                "Fancy Single Quotes ‘Inner’ Word",
                None,
            ),
            (
                "“‘a twice quoted subtitle’”",
                "“‘A Twice Quoted Subtitle’”",
                None,
            ),
            (
                "have you read “The Lottery”?",
                "Have You Read “The Lottery”?",
                None,
            ),
            ("one: two", "One: Two", None),
            ("one two: three four", "One Two: Three Four", None),
            ("one two: \"Three Four\"", "One Two: \"Three Four\"", None),
            ("one on: an end", "One On: An End", None),
            ("one on: \"an end\"", "One On: \"An End\"", None),
            (
                "email email@example.com address",
                "Email email@example.com Address",
                None,
            ),
            (
                "you have an https://example.com/ title",
                "You Have an https://example.com/ Title",
                None,
            ),
            ("_underscores around words_", "_Underscores Around Words_", None),
            ("*asterisks around words*", "*Asterisks Around Words*", None),
            ("this vs that", "This vs That", None),
            ("this *vs* that", "This *vs* That", None),
            ("this v that", "This v That", None),
            ("this vs. that", "This Vs. That", None),
            ("this v. that", "This V. That", None),
            ("", "", None),
            (
                "Scott Moritz and TheStreet.com’s million iPhone la-la land",
                "Scott Moritz and TheStreet.com’s Million iPhone La-La Land",
                None,
            ),
            (
                "Notes and observations regarding Apple’s announcements from ‘The Beat Goes On’ special event",
                "Notes and Observations Regarding Apple’s Announcements From ‘The Beat Goes On’ Special Event",
                None,
            ),
            ("2018", "2018", None),
            (
                "the quick brown fox jumps over the lazy dog",
                "The Quick Brown Fox Jumps over the Lazy Dog",
                None,
            ),
            ("newcastle upon tyne", "Newcastle upon Tyne", None),
            ("newcastle *upon* tyne", "Newcastle *upon* Tyne", None),
            (
                "Is human activity responsible for the climate emergency? New report calls it ‘unequivocal.’",
                "Is Human Activity Responsible for the Climate Emergency? New Report Calls It ‘Unequivocal.’",
                None,
            ),
            ("лев николаевич толстой", "Лев Николаевич Толстой", None),
            ("Read foo-bar.com", "Read foo-bar.com", None),
            ("cowboy bebop: the movie", "Cowboy Bebop: The Movie", None),
            (
                "a thing. the thing. and more.",
                "A Thing. The Thing. And More.",
                None,
            ),
            ("\"a quote.\" a test.", "\"A Quote.\" A Test.", None),
            ("\"The U.N.\" a quote.", "\"The U.N.\" A Quote.", None),
            ("\"The U.N.\". a quote.", "\"The U.N.\". A Quote.", None),
            (
                "\"The U.N.\". a quote.",
                "\"The U.N.\". A quote.",
                Some(sentence_case()),
            ),
            ("\"go without\"", "\"Go Without\"", None),
            ("the iPhone: a quote", "The iPhone: A Quote", None),
            (
                "the iPhone: a quote",
                "The iPhone: a quote",
                Some(sentence_case()),
            ),
            ("the U.N. and me", "The U.N. and Me", None),
            ("the *U.N.* and me", "The *U.N.* and Me", None),
            (
                "the U.N. and me",
                "The U.N. and me",
                Some(sentence_case()),
            ),
            ("the U.N. and me", "The U.N. And Me", Some(small_words(&[]))),
            ("start-and-end", "Start-and-End", None),
            ("go-to-iPhone", "Go-to-iPhone", None),
            ("the go-to", "The Go-To", None),
            ("the go-to", "The go-to", Some(sentence_case())),
            ("this to-go", "This To-Go", None),
            ("test(ing)", "Test(ing)", None),
            ("test(s)", "Test(s)", None),
            ("Keep #tag", "Keep #tag", None),
            (
                "\"Hello world\", says John.",
                "\"Hello World\", Says John.",
                None,
            ),
            (
                "\"Hello world\", says John.",
                "\"Hello world\", says John.",
                Some(sentence_case()),
            ),
            ("foo/bar", "Foo/Bar", None),
            ("this is the *end.*", "This Is the *End.*", None),
            (
                "*something about me?* and you.",
                "*Something About Me?* And You.",
                None,
            ),
            (
                "*something about me?* and you.",
                "*Something about me?* And you.",
                Some(sentence_case()),
            ),
            (
                "something about _me-too?_ and you.",
                "Something About _Me-Too?_ And You.",
                None,
            ),
            (
                "something about _me_? and you.",
                "Something About _Me_? And You.",
                None,
            ),
            (
                "something about _me_? and you.",
                "Something about _me_? And you.",
                Some(sentence_case()),
            ),
            (
                "something about _me-too_? and you too.",
                "Something About _Me-Too_? And You Too.",
                None,
            ),
            ("an example. i.e. test.", "An Example. I.e. Test.", None),
            ("an example, i.e. test.", "An Example, I.e. Test.", None),
            (
                "an example. \"i.e. test.\"",
                "An Example. \"I.e. Test.\"",
                None,
            ),
            (
                "an example. i.e. test.",
                "An example. I.e. test.",
                Some(sentence_case()),
            ),
            (
                "an example, i.e. test.",
                "An example, i.e. test.",
                Some(sentence_case()),
            ),
            (
                "an example. \"i.e. test.\"",
                "An example. \"I.e. test.\"",
                Some(sentence_case()),
            ),
            ("friday the 13th", "Friday the 13th", None),
            ("21st century", "21st Century", None),
            ("foo\nbar", "Foo\nBar", None),
            ("foo\nbar\nbaz", "Foo\nBar\nBaz", None),
            ("friday\nthe 13th", "Friday\nThe 13th", None),
        ]
    }

    #[test]
    fn title_cases_the_input() {
        for (input, expected, options) in tests() {
            assert_eq!(
                title_case(input, options.as_ref()),
                expected,
                "title case of {input:?}"
            );
        }
    }

    #[test]
    fn replaces_the_word_separators() {
        let options = Options {
            word_separators: Some(HashSet::from(['+', '/'])),
            ..Options::default()
        };

        assert_eq!(title_case("foo+bar/baz", Some(&options)), "Foo+Bar/Baz");
        assert_eq!(title_case("foo-bar", Some(&options)), "Foo-bar");
    }

    #[test]
    fn replaces_the_title_terminators() {
        let options = Options {
            title_terminators: Some(HashSet::from(['.', '!', '?', '\n', '\r', '+'])),
            ..Options::default()
        };

        assert_eq!(title_case("a+ of b", Some(&options)), "A+ Of B");
        assert_eq!(title_case("a+ of b", None), "A+ of B");
    }

    #[test]
    fn replaces_the_sentence_terminators() {
        let options = Options {
            sentence_case: true,
            sentence_terminators: Some(HashSet::from(['.', '!', '?', '\n', '\r', '+'])),
            ..Options::default()
        };

        assert_eq!(
            title_case("hello world. of the. +of the", Some(&options)),
            "Hello world. Of the. +Of the"
        );
    }

    #[test]
    fn honours_the_locale_when_upper_casing() {
        assert_eq!(
            title_case("istanbul", Some(&Options::from("tr"))),
            "İstanbul"
        );
        assert_eq!(title_case("istanbul", None), "Istanbul");
    }

    #[test]
    fn builds_options_from_a_locale() {
        assert_eq!(
            title_case("i i", Some(&Options::from(Locale::from("tr")))),
            "İ İ"
        );
    }

    #[test]
    fn leaves_an_acronym_behind_a_multi_byte_prefix_alone() {
        // The fancy quote is a multi byte character, so the acronym is only
        // found behind a multi byte prefix.
        assert_eq!(title_case("‘U.N.’", None), "‘U.N.’");
        assert_eq!(title_case("‘u.n.’", None), "‘U.n.’");
        assert_eq!(title_case("‘u.n.’", Some(&sentence_case())), "‘U.n.’");
    }
}

