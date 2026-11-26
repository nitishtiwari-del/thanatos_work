// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

//! Constants of the glob parser: the platform character classes, the POSIX
//! bracket sources and the character codes, ported from `lib/constants.js`.

/// The default of the `maxExtglobRecursion` option.
pub const DEFAULT_MAX_EXTGLOB_RECURSION: f64 = 0.0;

/// `MAX_LENGTH`: the default of the `maxLength` option.
pub const MAX_LENGTH: f64 = 65536.0;

/// The glob characters of a platform, `constants.globChars(win32)`.
#[derive(Clone, Copy, Debug)]
pub struct GlobChars {
    pub dot_literal: &'static str,
    pub plus_literal: &'static str,
    pub qmark_literal: &'static str,
    pub slash_literal: &'static str,
    pub one_char: &'static str,
    pub qmark: &'static str,
    pub end_anchor: &'static str,
    pub start_anchor: &'static str,
    pub dots_slash: &'static str,
    pub no_dot: &'static str,
    pub no_dots: &'static str,
    pub no_dot_slash: &'static str,
    pub no_dots_slash: &'static str,
    pub qmark_no_dot: &'static str,
    pub star: &'static str,
    pub sep: &'static str,
}

const POSIX_CHARS: GlobChars = GlobChars {
    dot_literal: r"\.",
    plus_literal: r"\+",
    qmark_literal: r"\?",
    slash_literal: r"\/",
    one_char: "(?=.)",
    qmark: "[^/]",
    end_anchor: r"(?:\/|$)",
    start_anchor: r"(?:^|\/)",
    dots_slash: r"\.{1,2}(?:\/|$)",
    no_dot: r"(?!\.)",
    no_dots: r"(?!(?:^|\/)\.{1,2}(?:\/|$))",
    no_dot_slash: r"(?!\.{0,1}(?:\/|$))",
    no_dots_slash: r"(?!\.{1,2}(?:\/|$))",
    qmark_no_dot: r"[^.\/]",
    star: r"[^/]*?",
    sep: "/",
};

const WINDOWS_CHARS: GlobChars = GlobChars {
    dot_literal: r"\.",
    plus_literal: r"\+",
    qmark_literal: r"\?",
    slash_literal: r"[\\/]",
    one_char: "(?=.)",
    qmark: r"[^\\/]",
    end_anchor: r"(?:[\\/]|$)",
    start_anchor: r"(?:^|[\\/])",
    dots_slash: r"\.{1,2}(?:[\\/]|$)",
    no_dot: r"(?!\.)",
    no_dots: r"(?!(?:^|[\\/])\.{1,2}(?:[\\/]|$))",
    no_dot_slash: r"(?!\.{0,1}(?:[\\/]|$))",
    no_dots_slash: r"(?!\.{1,2}(?:[\\/]|$))",
    qmark_no_dot: r"[^.\\]",
    star: r"[^\\/]*?",
    sep: r"\",
};

/// `constants.globChars(win32)`: `win32 === true` selects the Windows classes.
pub fn glob_chars(win32: bool) -> GlobChars {
    if win32 {
        WINDOWS_CHARS
    } else {
        POSIX_CHARS
    }
}

/// One extglob kind, `constants.extglobChars(chars)[ch]`.
#[derive(Clone, Debug)]
pub struct ExtglobChar {
    pub kind: &'static str,
    pub open: String,
    pub close: String,
}

/// `constants.extglobChars(chars)`: the `open` and `close` regex sources of the
/// five extglob kinds, in the order `!`, `?`, `+`, `*`, `@`.
pub fn extglob_chars(chars: GlobChars) -> [ExtglobChar; 5] {
    [
        ExtglobChar {
            kind: "negate",
            open: "(?:(?!(?:".to_string(),
            close: format!(")){})", chars.star),
        },
        ExtglobChar {
            kind: "qmark",
            open: "(?:".to_string(),
            close: ")?".to_string(),
        },
        ExtglobChar {
            kind: "plus",
            open: "(?:".to_string(),
            close: ")+".to_string(),
        },
        ExtglobChar {
            kind: "star",
            open: "(?:".to_string(),
            close: ")*".to_string(),
        },
        ExtglobChar {
            kind: "at",
            open: "(?:".to_string(),
            close: ")".to_string(),
        },
    ]
}

/// The index of an extglob kind in [`extglob_chars`]'s result.
pub const EXTGLOB_NEGATE: usize = 0;
pub const EXTGLOB_QMARK: usize = 1;
pub const EXTGLOB_PLUS: usize = 2;
pub const EXTGLOB_STAR: usize = 3;
pub const EXTGLOB_AT: usize = 4;

/// The regex source of one POSIX bracket class, `POSIX_REGEX_SOURCE[name]`.
pub fn posix_regex_source(name: &str) -> Option<&'static str> {
    Some(match name {
        "alnum" => "a-zA-Z0-9",
        "alpha" => "a-zA-Z",
        "ascii" => r"\x00-\x7F",
        "blank" => " \t",
        "cntrl" => r"\x00-\x1F\x7F",
        "digit" => "0-9",
        "graph" => r"\x21-\x7E",
        "lower" => "a-z",
        "print" => r"\x20-\x7E ",
        "punct" => r##"\-!"#$%&'()\*+,./:;<=>?@[\\\]^_`{|}~"##,
        "space" => r" \t\r\n\v\f",
        "upper" => "A-Z",
        "word" => r"A-Za-z0-9_",
        "xdigit" => "A-Fa-f0-9",
        _ => return None,
    })
}

/// `REPLACEMENTS`: patterns replaced before parsing to reduce work.
pub fn replacement(input: &str) -> Option<&'static str> {
    match input {
        "***" => Some("*"),
        "**/**" => Some("**"),
        "**/**/**" => Some("**"),
        _ => None,
    }
}
