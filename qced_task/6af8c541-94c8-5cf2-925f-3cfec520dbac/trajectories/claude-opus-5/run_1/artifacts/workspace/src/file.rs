//! Source code locations and errors, mirroring the `file` package of the Go
//! implementation.

use std::fmt;

/// A half-open range of rune offsets inside a source.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Location {
    pub from: usize,
    pub to: usize,
}

impl Location {
    pub fn new(from: usize, to: usize) -> Self {
        Location { from, to }
    }
}

/// The expression source text.
#[derive(Clone, Debug, Default)]
pub struct Source {
    raw: String,
}

impl Source {
    pub fn new(contents: impl Into<String>) -> Self {
        Source {
            raw: contents.into(),
        }
    }

    pub fn as_str(&self) -> &str {
        &self.raw
    }

    /// Returns the given one-based line of the source, if it exists.
    pub fn snippet(&self, line: usize) -> Option<&str> {
        if self.raw.is_empty() {
            return None;
        }
        let mut start = 0usize;
        for _ in 1..line {
            match self.raw[start..].find('\n') {
                Some(pos) => start += pos + 1,
                None => return None,
            }
        }
        let end = match self.raw[start..].find('\n') {
            Some(pos) => start + pos,
            None => self.raw.len(),
        };
        Some(&self.raw[start..end])
    }
}

/// An error that carries a source location, a line/column and a snippet.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Error {
    pub location: Location,
    pub line: usize,
    pub column: usize,
    pub message: String,
    pub snippet: String,
}

impl Error {
    pub fn new(location: Location, message: impl Into<String>) -> Self {
        Error {
            location,
            line: 0,
            column: 0,
            message: message.into(),
            snippet: String::new(),
        }
    }

    /// Computes line, column and snippet of the error from the given source.
    pub fn bind(mut self, source: &Source) -> Self {
        let src = source.as_str();

        let mut line_start = 0usize;
        self.line = 1;
        self.column = 0;
        for (rune_count, (i, r)) in src.char_indices().enumerate() {
            if rune_count == self.location.from {
                break;
            }
            if r == '\n' {
                line_start = i + 1;
                self.line += 1;
                self.column = 0;
            } else {
                self.column += 1;
            }
        }

        let line_end = match src[line_start..].find('\n') {
            Some(pos) => line_start + pos,
            None => src.len(),
        };
        if line_start == line_end {
            return self;
        }

        const PREFIX: &str = "\n | ";
        let line = &src[line_start..line_end];
        let mut snippet = String::with_capacity(2 * PREFIX.len() + line.len() + self.column + 1);
        snippet.push_str(PREFIX);
        for c in line.chars() {
            if c == '\t' {
                snippet.push(' ');
            } else {
                snippet.push(c);
            }
        }
        snippet.push_str(PREFIX);
        for _ in 0..self.column {
            snippet.push('.');
        }
        snippet.push('^');
        self.snippet = snippet;
        self
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        if self.snippet.is_empty() {
            write!(f, "{}", self.message)
        } else {
            // The column is zero based, add one for display.
            write!(
                f,
                "{} ({}:{}){}",
                self.message,
                self.line,
                self.column + 1,
                self.snippet
            )
        }
    }
}

impl std::error::Error for Error {}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn snippet_returns_requested_line() {
        let source = Source::new("a\nbb\nccc");
        assert_eq!(source.snippet(1), Some("a"));
        assert_eq!(source.snippet(2), Some("bb"));
        assert_eq!(source.snippet(3), Some("ccc"));
        assert_eq!(source.snippet(4), None);
    }

    #[test]
    fn bind_formats_message_with_pointer() {
        let source = Source::new("foo + bar");
        let err = Error::new(Location::new(6, 9), "unknown name bar").bind(&source);
        assert_eq!(
            err.to_string(),
            "unknown name bar (1:7)\n | foo + bar\n | ......^"
        );
    }
}
