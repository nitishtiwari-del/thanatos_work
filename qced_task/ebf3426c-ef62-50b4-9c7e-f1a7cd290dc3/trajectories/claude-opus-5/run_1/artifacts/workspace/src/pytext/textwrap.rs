//! Port of `textwrap.TextWrapper` as used by Click's help formatter:
//! `replace_whitespace=False`, `break_long_words=True`, `break_on_hyphens=True`
//! and `drop_whitespace=True`.
//!
//! Widths are measured in Unicode code points, exactly like Python's `len()`.

fn is_ws(c: char) -> bool {
    matches!(c, ' ' | '\t' | '\n' | '\x0b' | '\x0c' | '\r')
}

/// Equivalent of Python's `\w` for the characters that appear in help text.
fn is_word(c: char) -> bool {
    c.is_alphanumeric() || c == '_'
}

/// Equivalent of Python's `[^\d\W]`: a word character that is not a digit.
fn is_letter(c: char) -> bool {
    is_word(c) && !c.is_numeric()
}

/// Equivalent of Python's `word_punct` character class: `[\w!"'&.,?]`.
fn is_word_punct(c: char) -> bool {
    is_word(c) || matches!(c, '!' | '"' | '\'' | '&' | '.' | ',' | '?')
}

/// Split text into the chunks that `textwrap.wordsep_re` would produce.
fn split_chunks(text: &str) -> Vec<String> {
    let cs: Vec<char> = text.chars().collect();
    let n = cs.len();
    let mut chunks: Vec<String> = Vec::new();
    let mut i = 0;
    while i < n {
        if is_ws(cs[i]) {
            let start = i;
            while i < n && is_ws(cs[i]) {
                i += 1;
            }
            chunks.push(cs[start..i].iter().collect());
            continue;
        }
        // Em-dash between words: (?<=[\w!"'&.,?]) -{2,} (?=\w)
        if cs[i] == '-' && i > 0 && is_word_punct(cs[i - 1]) {
            let mut j = i;
            while j < n && cs[j] == '-' {
                j += 1;
            }
            if j - i >= 2 && j < n && is_word(cs[j]) {
                chunks.push(cs[i..j].iter().collect());
                i = j;
                continue;
            }
        }
        // A word, possibly hyphenated. `\S+?` is non-greedy, so grow the chunk
        // one character at a time and stop at the first position where one of
        // the three terminators matches.
        let start = i;
        let mut k = i + 1;
        loop {
            // Hyphenated word: the hyphen itself belongs to this chunk.
            if k < n && cs[k] == '-' {
                let behind = (k >= 2 && is_letter(cs[k - 1]) && is_letter(cs[k - 2]))
                    || (k >= 3
                        && is_letter(cs[k - 1])
                        && cs[k - 2] == '-'
                        && is_letter(cs[k - 3]));
                let ahead = k + 2 < n
                    && is_letter(cs[k + 1])
                    && (is_letter(cs[k + 2])
                        || (cs[k + 2] == '-' && k + 3 < n && is_letter(cs[k + 3])));
                if behind && ahead {
                    chunks.push(cs[start..=k].iter().collect());
                    i = k + 1;
                    break;
                }
            }
            // End of word.
            if k == n || is_ws(cs[k]) {
                chunks.push(cs[start..k].iter().collect());
                i = k;
                break;
            }
            // Just before an em-dash.
            if is_word_punct(cs[k - 1]) {
                let mut j = k;
                while j < n && cs[j] == '-' {
                    j += 1;
                }
                if j - k >= 2 && j < n && is_word(cs[j]) {
                    chunks.push(cs[start..k].iter().collect());
                    i = k;
                    break;
                }
            }
            k += 1;
        }
    }
    chunks
}

fn char_len(s: &str) -> isize {
    s.chars().count() as isize
}

pub struct TextWrapper {
    pub width: isize,
    pub initial_indent: String,
    pub subsequent_indent: String,
}

impl TextWrapper {
    pub fn with_indents(width: isize, initial: &str, subsequent: &str) -> Self {
        TextWrapper {
            width,
            initial_indent: initial.to_string(),
            subsequent_indent: subsequent.to_string(),
        }
    }

    fn wrap_chunks(&self, chunks: Vec<String>) -> Vec<String> {
        let mut lines: Vec<String> = Vec::new();
        let mut chunks = chunks;
        chunks.reverse();

        while !chunks.is_empty() {
            let mut cur_line: Vec<String> = Vec::new();
            let mut cur_len: isize = 0;

            let indent = if lines.is_empty() {
                &self.initial_indent
            } else {
                &self.subsequent_indent
            };
            let width = self.width - char_len(indent);

            // drop_whitespace: skip leading whitespace on continuation lines
            if !lines.is_empty() && chunks.last().map(|c| c.trim().is_empty()) == Some(true) {
                chunks.pop();
            }

            while let Some(last) = chunks.last() {
                let l = char_len(last);
                if cur_len + l <= width {
                    cur_len += l;
                    cur_line.push(chunks.pop().unwrap());
                } else {
                    break;
                }
            }

            if let Some(last) = chunks.last() {
                if char_len(last) > width {
                    let space_left = std::cmp::max(width - cur_len, 1) as usize;
                    let last = chunks.pop().unwrap();
                    let cut: String = last.chars().take(space_left).collect();
                    let rest: String = last.chars().skip(space_left).collect();
                    cur_line.push(cut);
                    chunks.push(rest);
                    cur_len = cur_line.iter().map(|c| char_len(c)).sum();
                }
            }

            if let Some(last) = cur_line.last() {
                if last.trim().is_empty() {
                    cur_len -= char_len(last);
                    let _ = cur_len;
                    cur_line.pop();
                }
            }

            if !cur_line.is_empty() {
                lines.push(format!("{}{}", indent, cur_line.concat()));
            }
        }
        lines
    }

    pub fn fill(&self, text: &str) -> String {
        self.wrap_chunks(split_chunks(text)).join("\n")
    }

    /// Click's `TextWrapper.indent_only`: apply indents without re-wrapping.
    pub fn indent_only(&self, text: &str) -> String {
        let mut out: Vec<String> = Vec::new();
        for (idx, line) in split_lines(text).iter().enumerate() {
            let indent = if idx > 0 {
                &self.subsequent_indent
            } else {
                &self.initial_indent
            };
            out.push(format!("{}{}", indent, line));
        }
        out.join("\n")
    }
}

/// Python's `str.splitlines()` restricted to the line endings that occur here.
pub fn split_lines(text: &str) -> Vec<&str> {
    if text.is_empty() {
        return Vec::new();
    }
    let mut out: Vec<&str> = text.split('\n').collect();
    if text.ends_with('\n') {
        out.pop();
    }
    out
}

/// Python's `str.expandtabs()` with the default tab size of 8.
pub fn expand_tabs(text: &str) -> String {
    if !text.contains('\t') {
        return text.to_string();
    }
    let mut out = String::new();
    let mut col = 0;
    for c in text.chars() {
        match c {
            '\t' => {
                let spaces = 8 - (col % 8);
                for _ in 0..spaces {
                    out.push(' ');
                }
                col += spaces;
            }
            '\n' | '\r' => {
                out.push(c);
                col = 0;
            }
            _ => {
                out.push(c);
                col += 1;
            }
        }
    }
    out
}

/// Port of `click.formatting.wrap_text`.
pub fn wrap_text(
    text: &str,
    width: isize,
    initial_indent: &str,
    subsequent_indent: &str,
    preserve_paragraphs: bool,
) -> String {
    let text = expand_tabs(text);
    let mut wrapper = TextWrapper::with_indents(width, initial_indent, subsequent_indent);
    if !preserve_paragraphs {
        return wrapper.fill(&text);
    }

    // (indent, raw, text) triples, one per paragraph
    let mut paragraphs: Vec<(usize, bool, String)> = Vec::new();
    let mut buf: Vec<String> = Vec::new();
    let mut indent: Option<usize> = None;

    fn flush(
        buf: &mut Vec<String>,
        indent: Option<usize>,
        paragraphs: &mut Vec<(usize, bool, String)>,
    ) {
        if buf.is_empty() {
            return;
        }
        if buf[0].trim() == "\u{8}" {
            paragraphs.push((indent.unwrap_or(0), true, buf[1..].join("\n")));
        } else {
            paragraphs.push((indent.unwrap_or(0), false, buf.join(" ")));
        }
        buf.clear();
    }

    for line in split_lines(&text) {
        if line.is_empty() {
            flush(&mut buf, indent, &mut paragraphs);
            indent = None;
        } else {
            let mut line = line;
            if indent.is_none() {
                let orig_len = line.chars().count();
                line = line.trim_start();
                indent = Some(orig_len - line.chars().count());
            }
            buf.push(line.to_string());
        }
    }
    flush(&mut buf, indent, &mut paragraphs);

    let base_initial = wrapper.initial_indent.clone();
    let base_subsequent = wrapper.subsequent_indent.clone();
    let mut rv: Vec<String> = Vec::new();
    for (extra, raw, para) in paragraphs {
        let pad = " ".repeat(extra);
        wrapper.initial_indent = format!("{}{}", base_initial, pad);
        wrapper.subsequent_indent = format!("{}{}", base_subsequent, pad);
        if raw {
            rv.push(wrapper.indent_only(&para));
        } else {
            rv.push(wrapper.fill(&para));
        }
    }
    rv.join("\n\n")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn splits_on_hyphens_like_python() {
        assert_eq!(
            split_chunks("Output newline-delimited JSON"),
            vec!["Output", " ", "newline-", "delimited", " ", "JSON"]
        );
        assert_eq!(split_chunks("a-b"), vec!["a-b"]);
        assert_eq!(split_chunks("three-dimensional"), vec!["three-", "dimensional"]);
    }

    #[test]
    fn wraps_like_python() {
        let w = TextWrapper::with_indents(20, "", "");
        assert_eq!(
            w.fill("Coordinate dimensions. Use XYZ for three-dimensional geometries."),
            "Coordinate\ndimensions. Use XYZ\nfor three-\ndimensional\ngeometries."
        );
    }
}
