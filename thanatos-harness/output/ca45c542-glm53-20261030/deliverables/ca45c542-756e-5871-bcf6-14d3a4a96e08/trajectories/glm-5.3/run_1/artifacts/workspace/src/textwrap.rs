//! A port of the text wrapping that the original program uses to format its
//! help text: python's `textwrap.TextWrapper`, as its cli library configures
//! it.

use std::sync::LazyLock;

use fancy_regex::Regex;

/// Splits text into the indivisible chunks that the wrapper moves between
/// lines.  Runs of whitespace, and hyphens between the letters of a word, each
/// form their own chunk.
static WORDSEP_RE: LazyLock<Regex> = LazyLock::new(|| {
    Regex::new(
        r#"([ \t\n\r\x0b\x0c]+|(?<=[\w!"'&.,?]) -{2,} (?=\w)|[^ \t\n\r\x0b\x0c]+?(?:-(?:(?<=[^\d\W]{2}-)|(?<=[^\d\W]-[^\d\W]-))(?=[^\d\W]-?[^\d\W])|(?=[ \t\n\r\x0b\x0c]|\z)|(?<=[\w!"'&.,?])(?=-{2,}\w)))"#,
    )
    .unwrap()
});

/// Wraps a single paragraph of text into lines.
///
/// Whitespace at the ends of lines is dropped, words that are longer than the
/// width are broken, and the whitespace inside a line is preserved.  Lines
/// are prefixed with `initial_indent` (for the first line) and
/// `subsequent_indent` (for the rest).
pub fn wrap(
    text: &str,
    width: usize,
    initial_indent: &str,
    subsequent_indent: &str,
) -> Vec<String> {
    let mut chunks: Vec<String> = Vec::new();
    let mut last = 0;
    for m in WORDSEP_RE.find_iter(text).flatten() {
        // the text before the match and the match itself are both chunks
        if m.start() > last {
            chunks.push(text[last..m.start()].to_owned());
        }
        chunks.push(m.as_str().to_owned());
        last = m.end();
    }
    if last < text.len() {
        chunks.push(text[last..].to_owned());
    }
    chunks.retain(|c| !c.is_empty());
    // the chunks are consumed from the end
    chunks.reverse();

    let mut lines: Vec<String> = Vec::new();
    // each chunk is either a word or a run of whitespace
    while !chunks.is_empty() {
        let indent = if lines.is_empty() {
            initial_indent
        } else {
            subsequent_indent
        };
        let line_width = width.saturating_sub(indent.chars().count());

        // drop the whitespace chunk at the start of a line
        if !lines.is_empty() && chunks.last().is_some_and(|c| c.trim().is_empty()) {
            chunks.pop();
        }

        let mut cur_line: Vec<String> = Vec::new();
        let mut cur_len = 0;
        while let Some(chunk) = chunks.last() {
            let len = chunk.chars().count();
            if cur_len + len <= line_width {
                cur_line.push(chunks.pop().expect("chunk"));
                cur_len += len;
            } else {
                break;
            }
        }

        // break a word that is longer than the line
        let is_too_long = chunks
            .last()
            .is_some_and(|c| c.chars().count() > line_width);
        if is_too_long {
            let space_left = line_width.saturating_sub(cur_len).max(1);
            let word = chunks.pop().expect("chunk");
            let head: String = word.chars().take(space_left).collect();
            let tail: String = word.chars().skip(space_left).collect();
            cur_line.push(head);
            if !tail.is_empty() {
                chunks.push(tail);
            }
        }

        // drop whitespace at the ends of the line
        while cur_line.first().is_some_and(|c| c.trim().is_empty()) {
            cur_line.remove(0);
        }
        while cur_line.last().is_some_and(|c| c.trim().is_empty()) {
            cur_line.pop();
        }

        if !cur_line.is_empty() {
            lines.push(format!("{indent}{}", cur_line.join("")));
        }
    }

    lines
}

/// Wraps text into lines and joins them with a newline.
pub fn fill(text: &str, width: usize, initial_indent: &str, subsequent_indent: &str) -> String {
    wrap(text, width, initial_indent, subsequent_indent).join("\n")
}
