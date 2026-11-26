/*
Copyright 2017 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

use std::fmt;
use std::rc::Rc;

/// A source file.
///
/// The diagnostic file name is the imported path or a special string for
/// indicating stdin, extvars and other non-imported sources.  It might be a
/// dummy value, such as `<std>` or `<extvar:something>`, and should never be
/// passed to an importer.
#[derive(Debug)]
pub struct Source {
    pub diagnostic_file_name: String,
    pub lines: Vec<String>,
}

impl Source {
    /// Transforms a source file string into a `Source`.
    pub fn build(diagnostic_file_name: &str, s: &str) -> Rc<Source> {
        let mut lines = Vec::new();
        let mut line_buf = String::new();
        for c in s.chars() {
            line_buf.push(c);
            if c == '\n' {
                lines.push(std::mem::take(&mut line_buf));
            }
        }
        // Stuff after last end-of-line (EOF or some more code).
        line_buf.push('\n');
        lines.push(line_buf);
        Rc::new(Source {
            diagnostic_file_name: diagnostic_file_name.to_string(),
            lines,
        })
    }
}

/// A single location in an (unspecified) file.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct Location {
    pub line: usize,
    /// A byte offset from the beginning of the line.
    pub column: usize,
}

impl Location {
    /// Returns if this location has been set.
    pub fn is_set(&self) -> bool {
        self.line != 0
    }
}

impl fmt::Display for Location {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}:{}", self.line, self.column)
    }
}

/// A range of a source file.
#[derive(Clone, Debug, Default)]
pub struct LocationRange {
    pub file: Option<Rc<Source>>,
    /// The imported path or "" for snippets etc.
    pub file_name: Rc<str>,
    pub begin: Location,
    pub end: Location,
}

impl LocationRange {
    pub fn new(
        file_name: Rc<str>,
        file: Option<Rc<Source>>,
        begin: Location,
        end: Location,
    ) -> LocationRange {
        LocationRange {
            file,
            file_name,
            begin,
            end,
        }
    }

    /// Creates a pseudo-LocationRange with a message but no location
    /// information.  This is useful for special locations, e.g. the
    /// manifestation entry point.
    pub fn message(msg: &str) -> LocationRange {
        LocationRange {
            file: None,
            file_name: Rc::from(msg),
            begin: Location::default(),
            end: Location::default(),
        }
    }

    /// Returns if this location range has been set.
    pub fn is_set(&self) -> bool {
        self.begin.is_set()
    }

    /// Returns true iff the location range is linked to code.
    pub fn with_code(&self) -> bool {
        self.begin.line != 0
    }

    /// A code snippet corresponding to this location range.
    ///
    /// Columns are byte offsets, so the snippet is assembled from bytes.
    pub fn snippet(&self) -> String {
        let mut result: Vec<u8> = Vec::new();
        if self.begin.line == 0 {
            return String::new();
        }
        let file = match &self.file {
            Some(file) => file,
            None => return String::new(),
        };
        for i in self.begin.line..=self.end.line {
            let in_line_range = self.trim_to_line(i);
            let line = file.lines[i - 1].as_bytes();
            for j in in_line_range.begin.column..in_line_range.end.column {
                result.push(line[j - 1]);
            }
            if i != self.end.line {
                result.push(b'\n');
            }
        }
        String::from_utf8_lossy(&result).into_owned()
    }

    fn trim_to_line(&self, line: usize) -> LocationRange {
        assert!(self.begin.line <= line && self.end.line >= line, "invalid");
        let mut loc = self.clone();
        if loc.begin.line != line {
            loc.begin.column = 1;
        }
        loc.begin.line = line;
        if loc.end.line != line {
            loc.end.column = self.file.as_ref().map_or(1, |f| f.lines[line - 1].len());
        }
        loc.end.line = line;
        loc
    }
}

impl fmt::Display for LocationRange {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        if !self.is_set() {
            return write!(f, "{}", self.file_name);
        }

        let diagnostic_name = self
            .file
            .as_ref()
            .map_or("", |file| file.diagnostic_file_name.as_str());
        let file_prefix = if !diagnostic_name.is_empty() {
            format!("{}:", diagnostic_name)
        } else {
            String::new()
        };
        if self.begin.line == self.end.line {
            if self.begin.column == self.end.column {
                return write!(f, "{}{}", file_prefix, self.begin);
            }
            return write!(f, "{}{}-{}", file_prefix, self.begin, self.end.column);
        }

        write!(f, "{}({})-({})", file_prefix, self.begin, self.end)
    }
}

/// Returns a location range containing both `a` and `b`.
pub fn location_range_between(a: &LocationRange, b: &LocationRange) -> LocationRange {
    LocationRange::new(a.file_name.clone(), a.file.clone(), a.begin, b.end)
}

/// The part of a line directly before a location range, for example:
///
/// ```text
/// local x = foo()
///           ^^^^^ <- loc
/// then
/// local x = foo()
/// ^^^^^^^^^^ <- line_beginning(loc)
/// ```
pub fn line_beginning(loc: &LocationRange) -> LocationRange {
    LocationRange {
        begin: Location {
            line: loc.begin.line,
            column: 1,
        },
        end: loc.begin,
        file_name: loc.file_name.clone(),
        file: loc.file.clone(),
    }
}

/// The part of a line directly after a location range, for example:
///
/// ```text
/// local x = foo() + test
///           ^^^^^ <- loc
/// then
/// local x = foo() + test
///                ^^^^^^^ <- line_ending(loc)
/// ```
pub fn line_ending(loc: &LocationRange) -> LocationRange {
    let end_column = loc
        .file
        .as_ref()
        .map_or(1, |f| f.lines[loc.end.line - 1].len());
    LocationRange {
        begin: loc.end,
        end: Location {
            line: loc.end.line,
            column: end_column,
        },
        file_name: loc.file_name.clone(),
        file: loc.file.clone(),
    }
}
