/*
Copyright 2018 Google Inc. All rights reserved.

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

//! Fodder is stuff that is usually thrown away by lexers/preprocessors but is
//! kept so that the source can be round tripped with near full fidelity.

/// The kind of a piece of fodder.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum FodderKind {
    /// A line ending.
    ///
    /// It indicates that the next token, paragraph, or interstitial should be
    /// on a new line.
    ///
    /// A single comment string is allowed, which flows before the new line.
    ///
    /// The LineEnd fodder specifies the indentation level and vertical spacing
    /// before whatever comes next.
    LineEnd,

    /// A comment in middle of a line.
    ///
    /// They must be `/* C-style */` comments.
    ///
    /// If it follows a token (i.e., it is the first fodder element) then it
    /// appears after the token on the same line.  If it follows another
    /// interstitial, it will also flow after it on the same line.  If it
    /// follows a new line or a paragraph, it is the first thing on the
    /// following line, after the blank lines and indentation specified by the
    /// previous fodder.
    ///
    /// There is exactly one comment string.
    Interstitial,

    /// A comment consisting of at least one line.
    ///
    /// `//` and `#` style comments have exactly one line.  C-style comments
    /// can have more than one line.
    ///
    /// All lines of the comment are indented according to the indentation
    /// level of the previous new line / paragraph fodder.
    ///
    /// The Paragraph fodder specifies the indentation level and vertical
    /// spacing before whatever comes next.
    Paragraph,
}

/// A single piece of fodder.
#[derive(Clone, Debug)]
pub struct FodderElement {
    pub comment: Vec<String>,
    pub kind: FodderKind,
    pub blanks: usize,
    pub indent: usize,
}

impl FodderElement {
    /// Creates a fodder element, checking some preconditions.
    pub fn new(kind: FodderKind, blanks: usize, indent: usize, comment: Vec<String>) -> Self {
        debug_assert!(
            kind != FodderKind::LineEnd || comment.len() <= 1,
            "LineEnd fodder with more than one comment line"
        );
        debug_assert!(
            kind != FodderKind::Interstitial || (blanks == 0 && indent == 0),
            "Interstitial fodder with blanks or indent"
        );
        debug_assert!(
            kind != FodderKind::Interstitial || comment.len() == 1,
            "Interstitial fodder without exactly one comment line"
        );
        debug_assert!(
            kind != FodderKind::Paragraph || !comment.is_empty(),
            "Paragraph fodder with empty comment"
        );
        FodderElement {
            comment,
            kind,
            blanks,
            indent,
        }
    }

    /// The number of new line chars represented by the fodder element.
    pub fn count_newlines(&self) -> usize {
        match self.kind {
            FodderKind::Interstitial => 0,
            FodderKind::LineEnd => 1,
            FodderKind::Paragraph => self.comment.len() + self.blanks,
        }
    }
}

/// A sequence of fodder elements.
pub type Fodder = Vec<FodderElement>;

/// True if the fodder doesn't end with an interstitial.
pub fn fodder_has_clean_endline(fodder: &[FodderElement]) -> bool {
    match fodder.last() {
        Some(last) => last.kind != FodderKind::Interstitial,
        None => false,
    }
}

/// Appends to the fodder but preserves constraints.
///
/// See `fodder_concat`.
pub fn fodder_append(a: &mut Fodder, elem: FodderElement) {
    if fodder_has_clean_endline(a) && elem.kind == FodderKind::LineEnd {
        if !elem.comment.is_empty() {
            // The line end had a comment, so create a single line paragraph for it.
            a.push(FodderElement::new(
                FodderKind::Paragraph,
                elem.blanks,
                elem.indent,
                elem.comment,
            ));
        } else {
            // Merge it into the previous line end.
            let back = a.last_mut().unwrap();
            back.indent = elem.indent;
            back.blanks += elem.blanks;
        }
    } else {
        if !fodder_has_clean_endline(a) && elem.kind == FodderKind::Paragraph {
            a.push(FodderElement::new(
                FodderKind::LineEnd,
                0,
                elem.indent,
                Vec::new(),
            ));
        }
        a.push(elem);
    }
}

/// Concatenates the two fodders but also preserves constraints.
///
/// Namely, a LineEnd is not allowed to follow a Paragraph or a LineEnd.
pub fn fodder_concat(a: Fodder, b: Fodder) -> Fodder {
    if a.is_empty() {
        return b;
    }
    if b.is_empty() {
        return a;
    }
    let mut r = a;
    let mut it = b.into_iter();
    // Carefully add the first element of b.
    fodder_append(&mut r, it.next().unwrap());
    // Add the rest of b.
    r.extend(it);
    r
}

/// Moves `b` to the front of `a`.
pub fn fodder_move_front(a: &mut Fodder, b: &mut Fodder) {
    *a = fodder_concat(std::mem::take(b), std::mem::take(a));
}

/// Adds a LineEnd to the fodder if necessary.
pub fn fodder_ensure_clean_newline(fodder: &mut Fodder) {
    if !fodder_has_clean_endline(fodder) {
        fodder_append(
            fodder,
            FodderElement::new(FodderKind::LineEnd, 0, 0, Vec::new()),
        );
    }
}

/// The number of new line chars represented by the fodder.
pub fn fodder_count_newlines(fodder: &[FodderElement]) -> usize {
    fodder.iter().map(FodderElement::count_newlines).sum()
}
