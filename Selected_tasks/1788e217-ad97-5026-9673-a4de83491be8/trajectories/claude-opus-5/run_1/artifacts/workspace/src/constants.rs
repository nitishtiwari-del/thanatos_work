// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! The regular expression fragments a glob compiles to, for posix and for
//! windows paths, and the character sets of POSIX brackets.

pub const MAX_LENGTH: usize = 1024 * 64;
pub const DEFAULT_MAX_EXTGLOB_RECURSION: f64 = 0.0;

/// The fragments one platform's paths are built from.
pub struct GlobChars {
    pub dot_literal: &'static str,
    pub plus_literal: &'static str,
    pub qmark_literal: &'static str,
    pub slash_literal: &'static str,
    pub one_char: &'static str,
    pub qmark: &'static str,
    pub end_anchor: &'static str,
    pub dots_slash: &'static str,
    pub no_dot: &'static str,
    pub no_dots: &'static str,
    pub no_dot_slash: &'static str,
    pub no_dots_slash: &'static str,
    pub qmark_no_dot: &'static str,
    pub star: &'static str,
    pub start_anchor: &'static str,
    pub sep: &'static str,
}

/// Posix glob regex
pub static POSIX_CHARS: GlobChars = GlobChars {
    dot_literal: r"\.",
    plus_literal: r"\+",
    qmark_literal: r"\?",
    slash_literal: r"\/",
    one_char: "(?=.)",
    qmark: "[^/]",
    end_anchor: r"(?:\/|$)",
    dots_slash: r"\.{1,2}(?:\/|$)",
    no_dot: r"(?!\.)",
    no_dots: r"(?!(?:^|\/)\.{1,2}(?:\/|$))",
    no_dot_slash: r"(?!\.{0,1}(?:\/|$))",
    no_dots_slash: r"(?!\.{1,2}(?:\/|$))",
    qmark_no_dot: r"[^.\/]",
    star: "[^/]*?",
    start_anchor: r"(?:^|\/)",
    sep: "/",
};

/// Windows glob regex
pub static WINDOWS_CHARS: GlobChars = GlobChars {
    slash_literal: r"[\\/]",
    qmark: r"[^\\/]",
    star: r"[^\\/]*?",
    dots_slash: r"\.{1,2}(?:[\\/]|$)",
    no_dot: r"(?!\.)",
    no_dots: r"(?!(?:^|[\\/])\.{1,2}(?:[\\/]|$))",
    no_dot_slash: r"(?!\.{0,1}(?:[\\/]|$))",
    no_dots_slash: r"(?!\.{1,2}(?:[\\/]|$))",
    qmark_no_dot: r"[^.\\/]",
    start_anchor: r"(?:^|[\\/])",
    end_anchor: r"(?:[\\/]|$)",
    sep: "\\",
    ..POSIX_CHARS
};

/// Create GLOB_CHARS
pub fn glob_chars(win32: bool) -> &'static GlobChars {
    if win32 {
        &WINDOWS_CHARS
    } else {
        &POSIX_CHARS
    }
}

/// The kinds of extglob, named after the character that opens them.
#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum ExtglobKind {
    Negate,
    Qmark,
    Plus,
    Star,
    At,
}

/// What an extglob of one kind opens and closes with.
pub struct ExtglobChars {
    pub kind: ExtglobKind,
    pub open: &'static str,
    pub close: String,
}

/// Create EXTGLOB_CHARS
pub fn extglob_chars(chars: &GlobChars, value: u16) -> Option<ExtglobChars> {
    let (kind, open, close) = match value {
        0x21 => (
            ExtglobKind::Negate,
            "(?:(?!(?:",
            format!(")){})", chars.star),
        ),
        0x3f => (ExtglobKind::Qmark, "(?:", ")?".to_string()),
        0x2b => (ExtglobKind::Plus, "(?:", ")+".to_string()),
        0x2a => (ExtglobKind::Star, "(?:", ")*".to_string()),
        0x40 => (ExtglobKind::At, "(?:", ")".to_string()),
        _ => return None,
    };
    Some(ExtglobChars { kind, open, close })
}

/// POSIX Bracket Regex
pub fn posix_regex_source(name: &str) -> Option<&'static str> {
    Some(match name {
        "alnum" => "a-zA-Z0-9",
        "alpha" => "a-zA-Z",
        "ascii" => r"\x00-\x7F",
        "blank" => r" \t",
        "cntrl" => r"\x00-\x1F\x7F",
        "digit" => "0-9",
        "graph" => r"\x21-\x7E",
        "lower" => "a-z",
        "print" => r"\x20-\x7E ",
        "punct" => r##"\-!"#$%&'()\*+,./:;<=>?@[\\\]^_`{|}~"##,
        "space" => r" \t\r\n\v\f",
        "upper" => "A-Z",
        "word" => "A-Za-z0-9_",
        "xdigit" => "A-Fa-f0-9",
        _ => return None,
    })
}

/// Replace globs with equivalent patterns to reduce parsing time.
pub fn replacement(input: &str) -> Option<&'static str> {
    match input {
        "***" => Some("*"),
        "**/**" | "**/**/**" => Some("**"),
        _ => None,
    }
}

// The code units the scanner and the parser compare against.
pub const CHAR_ASTERISK: u16 = 42; /* * */
pub const CHAR_AT: u16 = 64; /* @ */
pub const CHAR_BACKWARD_SLASH: u16 = 92; /* \ */
pub const CHAR_COMMA: u16 = 44; /* , */
pub const CHAR_DOT: u16 = 46; /* . */
pub const CHAR_EXCLAMATION_MARK: u16 = 33; /* ! */
pub const CHAR_FORWARD_SLASH: u16 = 47; /* / */
pub const CHAR_LEFT_CURLY_BRACE: u16 = 123; /* { */
pub const CHAR_LEFT_PARENTHESES: u16 = 40; /* ( */
pub const CHAR_LEFT_SQUARE_BRACKET: u16 = 91; /* [ */
pub const CHAR_PLUS: u16 = 43; /* + */
pub const CHAR_QUESTION_MARK: u16 = 63; /* ? */
pub const CHAR_RIGHT_CURLY_BRACE: u16 = 125; /* } */
pub const CHAR_RIGHT_PARENTHESES: u16 = 41; /* ) */
pub const CHAR_RIGHT_SQUARE_BRACKET: u16 = 93; /* ] */
