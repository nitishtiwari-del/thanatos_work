//! Transform a string into title case following English rules, e.g. `this is
//! a test` becomes `This Is a Test`.

use std::collections::HashSet;
use std::sync::LazyLock;

pub use js_compat::Locale;
use js_compat::to_locale_upper_case;
use regex::Regex;

// Matches a run of non-whitespace characters, or a single whitespace character.
static TOKENS: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(\S+)|\s").expect("valid token regex"));

// Matches tokens like `example.com` or `#tag`, which keep their own casing.
static IS_SPECIAL_CASE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[.#][\p{L}\p{N}]").expect("valid special case regex"));

// Matches words with an internal capital, like `iPhone` or `iOS`.
static IS_MANUAL_CASE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[\p{Ll}][\p{Lu}]").expect("valid manual case regex"));

// Matches runs of letters and numbers.
static ALPHANUMERIC: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"[\p{L}\p{N}]+").expect("valid alphanumeric regex"));

// Matches tokens that are acronyms, like `U.N.` or `i.e.`.
static IS_ACRONYM: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(r"^([^\p{L}])*(?:\p{L}\.){2,}([^\p{L}])*$").expect("valid acronym regex")
});

/// The characters that separate the words of a single token.
pub static WORD_SEPARATORS: LazyLock<HashSet<char>> =
    LazyLock::new(|| HashSet::from(['—', '–', '-', '―', '/']));

/// The characters that end a sentence.
pub static SENTENCE_TERMINATORS: LazyLock<HashSet<char>> =
    LazyLock::new(|| HashSet::from(['.', '!', '?', '\n', '\r']));

/// The characters that end a title, extending the sentence terminators.
pub static TITLE_TERMINATORS: LazyLock<HashSet<char>> = LazyLock::new(|| {
    SENTENCE_TERMINATORS
        .iter()
        .copied()
        .chain([':', '"', '\'', '”'])
        .collect()
});

/// The words that stay lower case, except at the start or end of a sentence.
pub static SMALL_WORDS: LazyLock<HashSet<String>> = LazyLock::new(|| {
    [
        "a",
        "an",
        "and",
        "as",
        "at",
        "because",
        "but",
        "by",
        "en",
        "for",
        "if",
        "in",
        "neither",
        "nor",
        "of",
        "on",
        "only",
        "or",
        "over",
        "per",
        "so",
        "some",
        "than",
        "that",
        "the",
        "to",
        "up",
        "upon",
        "v",
        "versus",
        "via",
        "vs",
        "when",
        "with",
        "without",
        "yet",
    ]
    .into_iter()
    .map(str::to_owned)
    .collect()
});

/// Options used for converting strings to title case.
#[derive(Clone, Debug, PartialEq, Eq, Default)]
pub struct Options {
    /// Supported locale values. Use [`Locale::Ignored`] to ignore the locale.
    pub locale: Locale,
    /// Capitalises the first word of every sentence, instead of every word.
    pub sentence_case: bool,
    /// The characters that end a sentence, instead of
    /// [`SENTENCE_TERMINATORS`].
    pub sentence_terminators: Option<HashSet<char>>,
    /// The words that stay lower case, instead of [`SMALL_WORDS`].
    pub small_words: Option<HashSet<String>>,
    /// The characters that end a title, instead of [`TITLE_TERMINATORS`].
    pub title_terminators: Option<HashSet<char>>,
    /// The characters that separate the words of a token, instead of
    /// [`WORD_SEPARATORS`].
    pub word_separators: Option<HashSet<char>>,
}

impl From<Locale> for Options {
    fn from(locale: Locale) -> Self {
        Self {
            locale,
            ..Default::default()
        }
    }
}

/// Transform a string into title case following English rules.
///
/// URLs, email addresses, acronyms, and words with an internal capital keep
/// their own casing. The locale, which defaults to the host locale, decides
/// which upper case conversion applies.
pub fn title_case(input: &str, options: Option<&Options>) -> String {
    let defaults = Options::default();
    let options = options.unwrap_or(&defaults);
    let locale = &options.locale;
    let sentence_case = options.sentence_case;
    let small_words = options.small_words.as_ref().unwrap_or(&SMALL_WORDS);
    let word_separators = options
        .word_separators
        .as_ref()
        .unwrap_or(&WORD_SEPARATORS);
    let terminators = if sentence_case {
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

    let is_terminator =
        |char: Option<char>| char.is_some_and(|char| terminators.contains(&char));
    let is_word_separator =
        |char: Option<char>| char.is_some_and(|char| word_separators.contains(&char));

    let mut result = String::with_capacity(input.len());
    let mut is_new_sentence = true;

    for token_match in TOKENS.captures_iter(input) {
        let matched = token_match.get(0).expect("token match");

        // Whitespace is copied and may end the current sentence.
        let Some(token) = token_match.get(1) else {
            result.push_str(matched.as_str());

            if is_terminator(matched.as_str().chars().next()) {
                is_new_sentence = true;
            }

            continue;
        };

        let token = token.as_str();
        let is_final_token = matched.start() + token.len() == input.len();

        // Ignore URLs, email addresses, acronyms, etc.
        if IS_SPECIAL_CASE.is_match(token) {
            if let Some(acronym) = IS_ACRONYM.captures(token) {
                let prefix = acronym.get(1).map_or(0, |group| group.len());
                let suffix = acronym.get(2).map_or("", |group| group.as_str());

                // The period at the end of an acronym is not a new sentence,
                // but we should uppercase first for i.e., e.g., etc.
                let value = if sentence_case && !is_new_sentence {
                    token.to_owned()
                } else {
                    upper_at(token, prefix, locale)
                };

                result.push_str(&value);
                is_new_sentence = is_terminator(suffix.chars().next());
                continue;
            }

            result.push_str(token);
            is_new_sentence = is_terminator(token.chars().next_back());
            continue;
        }

        let words: Vec<_> = ALPHANUMERIC.find_iter(token).collect();
        let mut value = String::with_capacity(token.len());
        let mut copied = 0;
        let mut is_sentence_end = false;

        for (index, word) in words.iter().enumerate() {
            let word_start = word.start();
            let word_end = word.end();
            let word = &token[word_start..word_end];
            let next_char = token[word_end..].chars().next();
            let previous_char = token[..word_start].chars().next_back();

            is_sentence_end = is_terminator(next_char);

            let uppercase = if is_new_sentence {
                // Always capitalize the first word and reset "new sentence".
                is_new_sentence = false;
                true
            } else if sentence_case || IS_MANUAL_CASE.is_match(word) {
                // Skip capitalizing all words if sentence case is enabled.
                false
            } else if words.len() == 1 {
                // Avoid capitalizing small words, except at the end of a sentence.
                !small_words.contains(word) || is_final_token || is_sentence_end
            } else if index > 0 {
                // Avoid capitalizing words without a valid word separator,
                // e.g. "apple's" or "test(ing)".
                if !is_word_separator(previous_char) {
                    false
                } else {
                    // Ignore small words in the middle of hyphenated words.
                    !(small_words.contains(word) && is_word_separator(next_char))
                }
            } else {
                true
            };

            if uppercase {
                value.push_str(&token[copied..word_start]);
                let first = word.chars().next().expect("alphanumeric word");
                let mut buffer = [0; 4];
                value.push_str(&to_locale_upper_case(
                    first.encode_utf8(&mut buffer),
                    locale,
                ));
                copied = word_start + first.len_utf8();
            }
        }

        value.push_str(&token[copied..]);
        result.push_str(&value);
        is_new_sentence = is_sentence_end || is_terminator(token.chars().next_back());
    }

    result
}

/// Upper cases the character at `index`, leaving the rest of the string alone.
fn upper_at(input: &str, index: usize, locale: &Locale) -> String {
    let Some(char) = input[index..].chars().next() else {
        return input.to_owned();
    };

    let mut buffer = [0; 4];

    format!(
        "{}{}{}",
        &input[..index],
        to_locale_upper_case(char.encode_utf8(&mut buffer), locale),
        &input[index + char.len_utf8()..]
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    fn sentence_case() -> Options {
        Options {
            sentence_case: true,
            ..Default::default()
        }
    }

    fn without_small_words() -> Options {
        Options {
            small_words: Some(HashSet::new()),
            ..Default::default()
        }
    }

    /// Original tests from https://github.com/gouch/to-title-case/blob/master/test/tests.json.
    #[test]
    fn follows_the_english_rules() {
        let cases = [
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
            ("one sentence. two sentences.", "One Sentence. Two Sentences.", None),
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
            (
                "your hair[cut] looks (nice)",
                "Your Hair[cut] Looks (Nice)",
                None,
            ),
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
            ("“‘a twice quoted subtitle’”", "“‘A Twice Quoted Subtitle’”", None),
            (
                "have you read “The Lottery”?",
                "Have You Read “The Lottery”?",
                None,
            ),
            ("one: two", "One: Two", None),
            ("one two: three four", "One Two: Three Four", None),
            ("one two: \"three four\"", "One Two: \"Three Four\"", None),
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
            // Contractions with a period are not supported due to sentence support.
            // It's difficult to tell if a period is part of a contraction or not.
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
            ("a thing. the thing. and more.", "A Thing. The Thing. And More.", None),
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
            (
                "the U.N. and me",
                "The U.N. And Me",
                Some(without_small_words()),
            ),
            ("start-and-end", "Start-and-End", None),
            ("go-to-iPhone", "Go-to-iPhone", None),
            ("the go-to", "The Go-To", None),
            ("the go-to", "The go-to", Some(sentence_case())),
            ("this to-go", "This To-Go", None),
            ("test(ing)", "Test(ing)", None),
            ("test(s)", "Test(s)", None),
            ("Keep #tag", "Keep #tag", None),
            ("\"Hello world\", says John.", "\"Hello World\", Says John.", None),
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
        ];

        for (input, expected, options) in cases {
            assert_eq!(title_case(input, options.as_ref()), expected);
        }
    }

    #[test]
    fn replaces_the_separator_and_terminator_sets() {
        let separators = Options {
            word_separators: Some(HashSet::from(['+'])),
            ..Default::default()
        };

        assert_eq!(title_case("a+b", Some(&separators)), "A+B");
        assert_eq!(title_case("a+b", None), "A+b");
        assert_eq!(title_case("a+and+b", Some(&separators)), "A+and+B");

        let terminators = Options {
            title_terminators: Some(HashSet::from(['~'])),
            ..Default::default()
        };

        assert_eq!(title_case("one~ the end", Some(&terminators)), "One~ The End");
        assert_eq!(title_case("one~ the end", None), "One~ the End");

        let sentence = Options {
            sentence_case: true,
            sentence_terminators: Some(HashSet::from(['~'])),
            ..Default::default()
        };

        assert_eq!(
            title_case("one~ the end", Some(&sentence)),
            "One~ The end"
        );
        assert_eq!(
            title_case("one~ the end", Some(&sentence_case())),
            "One~ the end"
        );
    }

    #[test]
    fn builds_options_from_a_locale() {
        let options = Options::from(Locale::new("tr"));

        assert_eq!(options.locale, Locale::new("tr"));
        assert_eq!(title_case("istanbul", Some(&options)), "İstanbul");
    }

    #[test]
    fn leaves_acronyms_behind_a_multibyte_prefix_alone() {
        assert_eq!(title_case("‘U.N.’ end", None), "‘U.N.’ End");
        assert_eq!(title_case("‘i.e.’ end", None), "‘I.e.’ End");
    }
}
