//! Formats usage and help text the way click does.
//!
//! click wraps help text with Python's `textwrap` at a width of 78 columns
//! (the default 80-column terminal, less two), and lays the options out in two
//! columns.

/// The width click uses when the output is not a terminal: the default
/// terminal width of 80, less two columns.
pub const WIDTH: usize = 78;
const COL_MAX: usize = 30;
const COL_SPACING: usize = 2;
const INDENT: usize = 2;

/// True for the characters Python's `textwrap` treats as letters when it
/// decides whether a hyphenated word may be split.
fn is_letter(c: char) -> bool {
    (c.is_alphanumeric() && !c.is_numeric()) || c == '_'
}

/// Splits text into the chunks Python's `textwrap` would split it into:
/// whitespace runs, and words that may be broken after a hyphen.
fn chunks(text: &str) -> Vec<String> {
    let mut chunks: Vec<String> = Vec::new();
    for (is_space, run) in runs(text) {
        if is_space {
            chunks.push(run);
            continue;
        }
        let word: Vec<char> = run.chars().collect();
        let mut start = 0;
        for i in 0..word.len() {
            if word[i] != '-' || !splits_after_hyphen(&word, i) {
                continue;
            }
            chunks.push(word[start..=i].iter().collect());
            start = i + 1;
        }
        if start < word.len() {
            chunks.push(word[start..].iter().collect());
        }
    }
    chunks
}

/// A hyphenated word may be split after the hyphen at `i` when the hyphen
/// follows two letters (or a letter, a hyphen and a letter) and is followed by
/// another hyphenated or plain pair of letters.
fn splits_after_hyphen(word: &[char], i: usize) -> bool {
    let preceded = (i >= 2 && is_letter(word[i - 1]) && is_letter(word[i - 2]))
        || (i >= 3 && is_letter(word[i - 1]) && word[i - 2] == '-' && is_letter(word[i - 3]));
    let followed = match (word.get(i + 1), word.get(i + 2), word.get(i + 3)) {
        (Some(a), Some(b), c) => {
            is_letter(*a) && (is_letter(*b) || (*b == '-' && c.is_some_and(|c| is_letter(*c))))
        }
        _ => false,
    };
    preceded && followed
}

/// Splits text into runs of whitespace and runs of other characters.
fn runs(text: &str) -> Vec<(bool, String)> {
    let mut runs: Vec<(bool, String)> = Vec::new();
    for c in text.chars() {
        let is_space = c.is_whitespace();
        match runs.last_mut() {
            Some((last_is_space, run)) if *last_is_space == is_space => run.push(c),
            _ => runs.push((is_space, c.to_string())),
        }
    }
    runs
}

/// Greedily wraps a single paragraph, like `textwrap.TextWrapper.fill`.
pub fn fill(text: &str, width: usize, initial_indent: &str, subsequent_indent: &str) -> String {
    let mut chunks: Vec<String> = chunks(text);
    chunks.reverse();
    let mut lines: Vec<String> = Vec::new();

    while !chunks.is_empty() {
        let indent = if lines.is_empty() {
            initial_indent
        } else {
            subsequent_indent
        };
        let width = width.saturating_sub(indent.chars().count()).max(1);

        if !lines.is_empty() && chunks.last().is_some_and(|c| c.trim().is_empty()) {
            chunks.pop();
        }

        let mut cur_line: Vec<String> = Vec::new();
        let mut cur_len = 0;
        while let Some(chunk) = chunks.last() {
            let chunk_len = chunk.chars().count();
            if cur_len + chunk_len > width {
                break;
            }
            cur_len += chunk_len;
            cur_line.push(chunks.pop().expect("chunk was just inspected"));
        }

        // a chunk that is too long for a whole line is broken
        if let Some(chunk) = chunks.pop_if(|chunk| chunk.chars().count() > width) {
            let space_left = if width < 1 { 1 } else { width - cur_len };
            let head: String = chunk.chars().take(space_left).collect();
            let tail: String = chunk.chars().skip(space_left).collect();
            cur_line.push(head);
            chunks.push(tail);
        }

        if cur_line.last().is_some_and(|c| c.trim().is_empty()) {
            cur_line.pop();
        }

        if !cur_line.is_empty() {
            lines.push(format!("{indent}{}", cur_line.concat()));
        }
    }

    lines.join("\n")
}

/// Wraps text, preserving the paragraphs separated by blank lines, like
/// click's `wrap_text(preserve_paragraphs=True)`.
pub fn wrap_paragraphs(text: &str, width: usize, indent: &str) -> String {
    let mut paragraphs: Vec<String> = Vec::new();
    let mut buf: Vec<&str> = Vec::new();
    for line in text.lines() {
        if line.trim().is_empty() {
            if !buf.is_empty() {
                paragraphs.push(buf.join(" "));
                buf.clear();
            }
        } else {
            buf.push(line.trim_start());
        }
    }
    if !buf.is_empty() {
        paragraphs.push(buf.join(" "));
    }

    paragraphs
        .iter()
        .map(|p| fill(p, width, indent, indent))
        .collect::<Vec<_>>()
        .join("\n\n")
}

/// Writes a definition list in two columns, like click's
/// `HelpFormatter.write_dl`.
pub fn write_definitions(rows: &[(String, &str)]) -> String {
    let widest = rows
        .iter()
        .map(|(first, _)| first.chars().count())
        .max()
        .unwrap_or(0);
    let first_col = widest.min(COL_MAX) + COL_SPACING;
    let text_width = (WIDTH - first_col - 2).max(10);
    let indent = " ".repeat(INDENT);

    let mut out = String::new();
    for (first, second) in rows {
        out.push_str(&indent);
        out.push_str(first);
        if second.is_empty() {
            out.push('\n');
            continue;
        }
        let first_len = first.chars().count();
        if first_len <= first_col - COL_SPACING {
            out.push_str(&" ".repeat(first_col - first_len));
        } else {
            out.push('\n');
            out.push_str(&" ".repeat(first_col + INDENT));
        }
        let wrapped = fill(second, text_width, "", "");
        let continuation = " ".repeat(first_col + INDENT);
        for (i, line) in wrapped.lines().enumerate() {
            if i > 0 {
                out.push_str(&continuation);
            }
            out.push_str(line);
            out.push('\n');
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn wraps_greedily() {
        assert_eq!("one two\nthree", fill("one two three", 8, "", ""));
        assert_eq!("  one two\n  three", fill("one two three", 10, "  ", "  "));
    }

    #[test]
    fn breaks_hyphenated_words_but_not_numbers() {
        assert_eq!("all non-\ncritical", fill("all non-critical", 9, "", ""));
        assert_eq!("add\n15-20%", fill("add 15-20%", 6, "", ""));
    }

    #[test]
    fn breaks_a_word_that_is_longer_than_a_line() {
        assert_eq!("abcd\nefgh", fill("abcdefgh", 4, "", ""));
    }

    #[test]
    fn keeps_paragraphs_apart() {
        assert_eq!(
            "  one two\n\n  three",
            wrap_paragraphs("one\ntwo\n\nthree", WIDTH, "  ")
        );
    }

    #[test]
    fn lays_out_definitions_in_two_columns() {
        let rows = vec![
            ("--check".to_string(), "Fail with an exit code of 1."),
            (
                "-d, --dialect [polyglot|clickhouse]".to_string(),
                "The SQL dialect.",
            ),
        ];
        let out = write_definitions(&rows);
        // the text column starts at column 34: two spaces of indent, plus the
        // 30-character name column and two of spacing
        assert_eq!(
            concat!(
                "  --check                         Fail with an exit code of 1.\n",
                "  -d, --dialect [polyglot|clickhouse]\n",
                "                                  The SQL dialect.\n",
            ),
            out
        );
    }
}
