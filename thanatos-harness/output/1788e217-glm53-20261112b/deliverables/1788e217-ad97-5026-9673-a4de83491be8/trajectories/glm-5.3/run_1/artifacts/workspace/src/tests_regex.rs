// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Tests for the regular expression engine against the semantics of the
//! JavaScript runtime.

use crate::regex::Regex;
use crate::utf16;

fn exec(pattern: &str, input: &str) -> Option<(usize, usize, Vec<Option<String>>)> {
    let mut re = Regex::new(&utf16(pattern), "").expect("compile");
    let m = re.exec(&utf16(input))?;
    let caps = m
        .captures
        .iter()
        .map(|c| c.map(|(a, b)| String::from_utf16_lossy(&utf16(input)[a..b])))
        .collect();
    Some((m.index, m.end, caps))
}

fn matches(pattern: &str, input: &str) -> bool {
    let mut re = Regex::new(&utf16(pattern), "").expect("compile");
    re.is_match(&utf16(input))
}

#[test]
fn literals_and_anchors() {
    let m = exec("a(b)c", "xabc").unwrap();
    assert_eq!(m.0, 1);
    assert_eq!(m.2, vec![Some("abc".into()), Some("b".into())]);
    assert!(matches("^abc$", "abc"));
    assert!(!matches("^abc$", "abcd"));
}

#[test]
fn quantifiers() {
    assert!(matches("a*", ""));
    assert!(matches("a*", "aaa"));
    assert!(matches("a+", "a"));
    assert!(!matches("a+", ""));
    assert!(matches("a{2,3}", "aa"));
    assert!(!matches("a{2,3}", "a"));
    assert!(matches("a{2,}", "aaaa"));
    assert!(matches("a{0}", ""));
    // Lazy quantifiers.
    let m = exec("a+?", "aaa").unwrap();
    assert_eq!(m.1, 1);
    // Empty iterations end the loop.
    assert!(matches("(?:)*", ""));
    assert!(matches("(a?)+", ""));
}

#[test]
fn captures_reset_across_iterations() {
    // The group inside the quantifier is cleared at the start of every
    // iteration, but the last iteration's capture survives when the loop
    // ends.
    let m = exec("(?:(a)|b)+", "ba").unwrap();
    assert_eq!(m.2, vec![Some("ba".into()), Some("a".into())]);
    let m = exec("(?:(a)|b)+", "ab").unwrap();
    assert_eq!(m.2, vec![Some("ab".into()), None]);
    let m = exec("((a)|b)+", "ab").unwrap();
    assert_eq!(m.2, vec![Some("ab".into()), Some("b".into()), None]);
    let m = exec("(?:(a)*)*", "aa").unwrap();
    assert_eq!(m.2, vec![Some("aa".into()), Some("a".into())]);
}

#[test]
fn lookbehind_runs_backwards() {
    let m = exec("(?<=(a*))b", "aab").unwrap();
    assert_eq!(m.0, 2);
    assert_eq!(m.2, vec![Some("b".into()), Some("aa".into())]);
    let m = exec("(?<=(a*?))b", "aab").unwrap();
    assert_eq!(m.2, vec![Some("b".into()), Some("".into())]);
    let m = exec("(?<=(a|ab))b", "ab").unwrap();
    assert_eq!(m.2, vec![Some("b".into()), Some("a".into())]);
    assert!(!matches("(?<=(?=(a)))b", "ab"));
    assert!(!matches("(?<!a)b", "ab"));
    assert!(matches("(?<!x)b", "ab"));
}

#[test]
fn lookahead_and_negative() {
    assert!(matches("a(?=b)", "ab"));
    assert!(!matches("a(?=b)", "ac"));
    assert!(matches("a(?!b)", "ac"));
    assert!(!matches("a(?!b)", "ab"));
    // Captures inside a lookahead persist.
    let m = exec(r"(a)(?=(b))", "ab").unwrap();
    assert_eq!(
        m.2,
        vec![Some("a".into()), Some("a".into()), Some("b".into())]
    );
    // Quantified assertions are allowed in non-unicode mode.
    assert!(matches("(?=a)*", "a"));
}

#[test]
fn backreferences() {
    assert!(matches(r"(a)\1", "aa"));
    assert!(!matches(r"(a)\1", "ab"));
    assert!(matches(r"(a)?\1", "a"));
    assert!(matches(r"(\w)\1", "aa"));
    let m = exec(r"(a)(b)\2\1", "abba").unwrap();
    assert_eq!(m.0, 0);
    // Case-insensitive backreferences.
    assert!(Regex::new(&utf16(r"(a)\1"), "i")
        .unwrap()
        .is_match(&utf16("aA")));
    // A backreference to a group that took no part matches the empty string.
    assert!(matches(r"(?:(a)|b)\1", "ab"));
    let m = exec(r"(?:(a)|b)\1", "ab").unwrap();
    assert_eq!(m.0, 1);
    assert_eq!(m.2, vec![Some("b".into()), None]);
}

#[test]
fn quantifier_rules() {
    // Quantifiers on assertions are rejected; lookaheads are quantifiable.
    for p in [
        "$*",
        "${2,}",
        "^*",
        "^?",
        r"\b*",
        r"\B*",
        r"\b{2}",
        "(?<=a)*",
        "(?<=a){2}",
        "a**",
        "a+{2}",
        "a{2}{3}",
        "(?:a)+{2}",
        "(a)*{2}",
        "(?:a)**",
        "a??*",
        "a*?+",
        "(?:(a)|b)+{2}",
    ] {
        assert!(Regex::new(&utf16(p), "").is_err(), "{p} should not compile");
    }
    assert!(matches("(?=a)*", "a"));
    assert!(matches("(?=a)+", "a"));
    assert!(matches("(?=a){2}", "a"));
    assert!(matches("(?!a)*", "b"));
}

#[test]
fn k_escape_falls_back_to_a_literal() {
    // With no named group in the pattern, `\k<n>` is the literal `k<n>`.
    assert!(matches(r"\k<n>", "k<n>"));
    assert!(!matches(r"\k<n>", "k"));
    assert!(matches(r"\k<n>x", "k<n>x"));
    assert!(matches(r"\k", "k"));
    // With a named group declared, an unknown name is an error.
    assert!(Regex::new(&utf16(r"(?<m>a)\k<n>"), "").is_err());
    assert!(Regex::new(&utf16(r"(?<a>a)\k<a>\k<b>"), "").is_err());
    assert!(matches(r"(?<m>a)\k<m>", "aa"));
}

#[test]
fn empty_class() {
    assert!(Regex::new(&utf16("[]"), "")
        .unwrap()
        .exec(&utf16("a"))
        .is_none());
    assert!(matches("[^]", "a"));
    assert!(matches("[]*", ""));
    assert!(!matches("[]]", "]"));
    assert!(Regex::new(&utf16("[^]]"), "")
        .unwrap()
        .exec(&utf16("]"))
        .is_none());
}

#[test]
fn lookbehind_matches_terms_right_to_left() {
    let mut re = Regex::new(&utf16(r"(?<=^a)b"), "").unwrap();
    let m = re.exec(&utf16("ab")).unwrap();
    assert_eq!(m.index, 1);
    let mut re = Regex::new(&utf16(r"(?<=a$)b"), "").unwrap();
    assert!(re.exec(&utf16("ab")).is_none());
    let mut re = Regex::new(&utf16(r"(?<=a$)"), "").unwrap();
    let m = re.exec(&utf16("ba")).unwrap();
    assert_eq!(m.index, 2);
    let mut re = Regex::new(&utf16(r"(?<=ab)c"), "").unwrap();
    assert!(re.exec(&utf16("abc")).is_some());
    // Alternations keep their order.
    let mut re = Regex::new(&utf16(r"(?<=(a|aa))b"), "").unwrap();
    let m = re.exec(&utf16("aab")).unwrap();
    assert_eq!(m.captures[1], Some((1, 2)));
    let mut re = Regex::new(&utf16(r"(?<=(aa|a))b"), "").unwrap();
    let m = re.exec(&utf16("aab")).unwrap();
    assert_eq!(m.captures[1], Some((0, 2)));
    // A nested lookbehind fails when it reaches the start.
    let mut re = Regex::new(&utf16(r"(?<=(?<=a))a"), "").unwrap();
    assert!(re.exec(&utf16("a")).is_none());
}

#[test]
fn annex_b_escapes() {
    // Legacy octal escapes.
    assert!(matches(r"\1", "\u{1}"));
    assert!(matches(r"\12", "\u{a}"));
    assert!(matches(r"\377", "\u{ff}"));
    assert!(matches(r"\401", " 1"));
    assert!(matches(r"\08", "\u{0}8"));
    assert!(matches(r"\8", "8"));
    assert!(matches(r"\9", "9"));
    // A backreference wins over octal when a group exists.
    let m = exec(r"(a)(b)(c)(d)(e)(f)(g)(h)\8", "abcdefghh").unwrap();
    assert_eq!(m.2[8], Some("h".into()));
    // `\c` without a letter matches a literal backslash.
    assert!(matches(r"\c", "\\c"));
    assert!(matches(r"\ca", "\u{1}"));
    assert!(matches(r"[\c]", "c"));
    assert!(matches(r"[\c1]", "\u{11}"));
    assert!(matches(r"[\c]", "\\"));
    // Identity escapes of any character.
    assert!(matches(r"\a", "a"));
    assert!(matches(r"\p", "p"));
    assert!(matches(r"\k", "k"));
    // `\x` and `\u` without digits fall back to the letter.
    assert!(matches(r"\x", "x"));
    assert!(matches(r"\u{41}", &"u".repeat(41)));
    assert!(!matches(r"[]", "a"));
    assert!(matches(r"[^]", "a"));
    assert!(matches(r"[[]", "["));
    assert!(matches(r"[\d-z]", "z"));
    assert!(matches(r"[a-\d]", "-"));
    // Quantifiers on `{`.
    assert!(matches("a{,3}", "a{,3}"));
    assert!(matches("a{2", "a{2"));
    assert!(matches("]", "]"));
    assert!(matches("}", "}"));
    assert!(matches("{", "{"));
}

#[test]
fn syntax_errors() {
    for pattern in [
        "a**",
        "a*+",
        "*",
        "+",
        "?",
        "a{1,0}",
        "(a",
        "a)",
        "[",
        "\\",
        "(?<=a)*",
        r"(?<a>a)\k<b>",
        r"(?<a>a)(?<a>b)",
        r"(?<>a)",
        r"(?<1>a)",
        r"(?<a b>a)",
        "[z-a]",
        r"[\",
    ] {
        assert!(
            Regex::new(&utf16(pattern), "").is_err(),
            "{pattern} should not compile"
        );
    }
}

#[test]
fn dot_and_classes() {
    assert!(matches(r".", "\u{0}"));
    for c in ["\n", "\r", "\u{2028}", "\u{2029}"] {
        assert!(!matches(r".", c), "{c:?} is a line terminator");
    }
    assert!(Regex::new(&utf16("."), "s").unwrap().is_match(&utf16("\n")));
    assert!(matches(r"[\s\S]", "\u{0}"));
    assert!(matches(r"\s", "\u{a0}"));
    assert!(matches(r"\s", "\u{feff}"));
    assert!(!matches(r"\w", "ſ"));
    // Lone surrogates are code units.
    let lone: Vec<u16> = vec![0xD800];
    let mut re = Regex::new(&utf16("."), "").unwrap();
    assert!(re.is_match(&lone));
    let mut re = Regex::new(&utf16("[^/]"), "").unwrap();
    assert!(re.is_match(&lone));
    // Code unit counting: `.` matches the first half of a surrogate pair.
    let pair: Vec<u16> = vec![0xD83D, 0xDE00];
    let m = Regex::new(&utf16("(.)"), "").unwrap().exec(&pair).unwrap();
    assert_eq!(m.end, 1);
}

#[test]
fn case_folding() {
    let m = |p: &str, i: &str| Regex::new(&utf16(p), "i").unwrap().is_match(&utf16(i));
    assert!(m("[a-z]+", "S"));
    assert!(m(r"\u017f", "ſ"));
    assert!(!m(r"\u017f", "s"));
    assert!(!m(r"\u017f", "S"));
    assert!(!m("s", "ſ"));
    assert!(!m(r"\u0131", "i"));
    assert!(!m("k", "\u{212a}"));
    assert!(m(r"\u00e9", "É"));
    assert!(m(r"\u00c9", "é"));
    assert!(!m(r"\u00df", "\u{1e9e}"));
    assert!(m(r"\u0253", "Ɓ"));
    assert!(m(r"[\u00e0-\u00ff]", "É"));
    assert!(!m(r"[^\u00e9]", "É"));
    assert!(!m(r"\ufb00", "F"));
}

#[test]
fn word_boundaries_and_multiline() {
    assert!(matches(r"\babc\b", "abc"));
    assert!(!matches(r"\Babc\B", "abc"));
    assert!(matches(r"\B", ""));
    let m = |p: &str, i: &str| Regex::new(&utf16(p), "m").unwrap().is_match(&utf16(i));
    assert!(m("^a$", "a"));
    assert!(m("^a$", "a\nb"));
    assert!(m("a$", "b\na"));
    assert!(!Regex::new(&utf16("^a$"), "")
        .unwrap()
        .is_match(&utf16("a\nb")));
}

#[test]
fn named_groups() {
    let mut re = Regex::new(&utf16(r"(?<b>b)(?<a>a)"), "").unwrap();
    let m = re.exec(&utf16("ba")).unwrap();
    assert_eq!(m.groups.len(), 2);
    assert_eq!(m.groups[0].0, "b");
    assert_eq!(m.groups[1].0, "a");
    // Only groups that take part appear in `groups`.
    let mut re = Regex::new(&utf16(r"(?<a>x)|y"), "").unwrap();
    let m = re.exec(&utf16("y")).unwrap();
    assert!(m.groups.is_empty());
    assert!(matches(r"\k<a>(?<a>x)", "x"));
    let mut re = Regex::new(&utf16(r"(?<a>)"), "").unwrap();
    let m = re.exec(&utf16("")).unwrap();
    assert_eq!(m.groups, vec![("a".to_string(), (0, 0))]);
}

#[test]
fn last_index_across_calls() {
    let mut re = Regex::new(&utf16("a"), "g").unwrap();
    assert!(re.is_match(&utf16("a")));
    // lastIndex is now at the end of the first match.
    assert!(!re.is_match(&utf16("a")));
    // ... and reset to 0 after the failure.
    assert!(re.is_match(&utf16("a")));

    // Sticky: only the position at lastIndex is tried.
    let mut re = Regex::new(&utf16("a"), "y").unwrap();
    assert!(!re.is_match(&utf16("ba")));
    assert!(!re.is_match(&utf16("ba")));

    let mut re = Regex::new(&utf16("a"), "y").unwrap();
    assert!(re.is_match(&utf16("ab")));
    // lastIndex is 1 now, so "ca" matches at index 1.
    assert!(re.is_match(&utf16("ca")));
}

#[test]
fn flags_are_validated() {
    assert!(Regex::new(&utf16("a"), "gg").is_err());
    assert!(Regex::new(&utf16("a"), "q").is_err());
    assert!(Regex::new(&utf16("a"), "").is_ok());
}
