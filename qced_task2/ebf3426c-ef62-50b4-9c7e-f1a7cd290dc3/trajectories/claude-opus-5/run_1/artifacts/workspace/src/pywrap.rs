//! A port of the subset of Python's `textwrap` module and Click's
//! `click.formatting` helpers that the help output of `sqlite-utils` depends on.
//!
//! Reproducing the original byte-for-byte requires the same word splitting and
//! line breaking decisions that CPython makes, including its slightly unusual
//! rules for breaking hyphenated words, so the algorithms are ported directly
//! rather than approximated.

/// Characters Python's `textwrap` treats as whitespace.
fn is_py_space(c: char) -> bool {
    matches!(c, '\t' | '\n' | '\u{b}' | '\u{c}' | '\r' | ' ')
}

/// `[\w!"'&.,?]` from Python's `textwrap.TextWrapper.wordsep_re`.
fn is_word_punct(c: char) -> bool {
    c.is_alphanumeric() || c == '_' || matches!(c, '!' | '"' | '\'' | '&' | '.' | ',' | '?')
}

/// `[^\d\W]` from Python's `textwrap.TextWrapper.wordsep_re`: a word
/// character that is not a digit.
fn is_letter(c: char) -> bool {
    (c.is_alphanumeric() && !c.is_numeric()) || c == '_'
}

/// Python's `str.expandtabs()` with the default tab size of 8.
pub fn expandtabs(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut col = 0usize;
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

/// Split `text` into the chunks Python's `wordsep_re` would produce.
///
/// The regular expression relies on look-behind assertions, which the `regex`
/// crate does not support, so the scan is written out by hand. Alternatives are
/// tried in the same order as the original pattern: whitespace runs, em-dashes
/// between words, then the shortest "word, possibly hyphenated".
fn split_chunks(text: &str) -> Vec<String> {
    let chars: Vec<char> = text.chars().collect();
    let n = chars.len();
    let mut chunks: Vec<String> = Vec::new();
    let mut i = 0usize;
    let take = |a: usize, b: usize| -> String { chars[a..b].iter().collect() };
    while i < n {
        // Alternative 1: a run of whitespace.
        if is_py_space(chars[i]) {
            let mut j = i;
            while j < n && is_py_space(chars[j]) {
                j += 1;
            }
            chunks.push(take(i, j));
            i = j;
            continue;
        }
        // Alternative 2: an em-dash between words.
        if chars[i] == '-' && i > 0 && is_word_punct(chars[i - 1]) {
            let mut j = i;
            while j < n && chars[j] == '-' {
                j += 1;
            }
            if j - i >= 2 && j < n && (chars[j].is_alphanumeric() || chars[j] == '_') {
                chunks.push(take(i, j));
                i = j;
                continue;
            }
        }
        // Alternative 3: `[^\s]+?` followed by a hyphen break, the end of the
        // word, or the start of an em-dash.
        let mut end: Option<usize> = None;
        let mut j = i;
        while j < n {
            if is_py_space(chars[j]) {
                // The lazy `[^\s]+?` cannot cross whitespace; the word ends here.
                end = Some(j);
                break;
            }
            j += 1;
            // Candidate match of `chars[i..j]`, now test the follow set at `j`.
            // (a) hyphenated word: consume a '-' at `j`.
            if j < n && chars[j] == '-' {
                let lb_two = j >= 2 && is_letter(chars[j - 2]) && is_letter(chars[j - 1]);
                let lb_alt = j >= 3
                    && is_letter(chars[j - 3])
                    && chars[j - 2] == '-'
                    && is_letter(chars[j - 1]);
                if lb_two || lb_alt {
                    // Look-ahead after the hyphen: `lt -? lt`.
                    let ok = if j + 2 < n && is_letter(chars[j + 1]) && is_letter(chars[j + 2]) {
                        true
                    } else {
                        j + 3 < n
                            && is_letter(chars[j + 1])
                            && chars[j + 2] == '-'
                            && is_letter(chars[j + 3])
                    };
                    if ok {
                        end = Some(j + 1);
                        break;
                    }
                }
            }
            // (b) end of the word.
            if j >= n || is_py_space(chars[j]) {
                end = Some(j);
                break;
            }
            // (c) immediately before an em-dash.
            if is_word_punct(chars[j - 1]) {
                let mut k = j;
                while k < n && chars[k] == '-' {
                    k += 1;
                }
                if k - j >= 2 && k < n && (chars[k].is_alphanumeric() || chars[k] == '_') {
                    end = Some(j);
                    break;
                }
            }
        }
        let e = end.unwrap_or(n);
        let e = if e <= i { n } else { e };
        chunks.push(take(i, e));
        i = e;
    }
    chunks
}

/// Click's `TextWrapper`, a `textwrap.TextWrapper` with a simplified
/// `_handle_long_word` and `replace_whitespace=False`.
pub struct Wrapper {
    pub width: usize,
    pub initial_indent: String,
    pub subsequent_indent: String,
}

impl Wrapper {
    pub fn new(width: usize, initial_indent: &str, subsequent_indent: &str) -> Self {
        Wrapper {
            width,
            initial_indent: initial_indent.to_string(),
            subsequent_indent: subsequent_indent.to_string(),
        }
    }

    /// `TextWrapper.fill()`: wrap `text` and join the lines with newlines.
    pub fn fill(&self, text: &str) -> String {
        self.wrap(text).join("\n")
    }

    fn wrap(&self, text: &str) -> Vec<String> {
        let text = expandtabs(text);
        let mut chunks = split_chunks(&text);
        chunks.reverse();
        let mut lines: Vec<String> = Vec::new();
        while !chunks.is_empty() {
            let indent = if lines.is_empty() {
                &self.initial_indent
            } else {
                &self.subsequent_indent
            };
            let indent_len = indent.chars().count();
            let width = self.width.saturating_sub(indent_len);
            let mut cur_line: Vec<String> = Vec::new();
            let mut cur_len = 0usize;
            // drop_whitespace: skip leading whitespace on continuation lines.
            if !lines.is_empty() {
                if let Some(last) = chunks.last() {
                    if last.trim().is_empty() {
                        chunks.pop();
                    }
                }
            }
            while let Some(last) = chunks.last() {
                let l = last.chars().count();
                if cur_len + l <= width {
                    cur_len += l;
                    cur_line.push(chunks.pop().unwrap());
                } else {
                    break;
                }
            }
            if let Some(last) = chunks.last() {
                if last.chars().count() > width {
                    // Click's `_handle_long_word`.
                    let space_left = if width > cur_len { width - cur_len } else { 1 };
                    let last = chunks.pop().unwrap();
                    let cut: String = last.chars().take(space_left).collect();
                    let res: String = last.chars().skip(space_left).collect();
                    cur_line.push(cut);
                    chunks.push(res);
                    cur_len = cur_line.iter().map(|s| s.chars().count()).sum();
                }
            }
            // drop_whitespace: strip trailing whitespace on the line.
            if let Some(last) = cur_line.last() {
                if last.trim().is_empty() {
                    cur_len -= last.chars().count();
                    cur_line.pop();
                }
            }
            let _ = cur_len;
            if !cur_line.is_empty() {
                lines.push(format!("{}{}", indent, cur_line.concat()));
            }
        }
        lines
    }

    /// Click's `TextWrapper.indent_only()`: apply indentation without wrapping.
    fn indent_only(&self, text: &str) -> String {
        let mut rv: Vec<String> = Vec::new();
        for (idx, line) in text.split('\n').enumerate() {
            let indent = if idx == 0 {
                &self.initial_indent
            } else {
                &self.subsequent_indent
            };
            rv.push(format!("{}{}", indent, line));
        }
        rv.join("\n")
    }
}

/// Click's `wrap_text()` with `preserve_paragraphs=False`.
pub fn wrap_text(
    text: &str,
    width: usize,
    initial_indent: &str,
    subsequent_indent: &str,
) -> String {
    Wrapper::new(width, initial_indent, subsequent_indent).fill(text)
}

/// Click's `wrap_text()` with `preserve_paragraphs=True`.
///
/// Paragraphs are separated by blank lines. A paragraph whose first line is the
/// `\b` marker is indented but not re-wrapped.
pub fn wrap_text_paragraphs(
    text: &str,
    width: usize,
    initial_indent: &str,
    subsequent_indent: &str,
) -> String {
    let text = expandtabs(text);
    // (extra indent, raw, text)
    let mut paragraphs: Vec<(usize, bool, String)> = Vec::new();
    let mut buf: Vec<String> = Vec::new();
    let mut indent: Option<usize> = None;
    fn flush(
        buf: &mut Vec<String>,
        indent: &Option<usize>,
        paragraphs: &mut Vec<(usize, bool, String)>,
    ) {
        if buf.is_empty() {
            return;
        }
        let ind = indent.unwrap_or(0);
        if buf[0].trim() == "\u{8}" {
            paragraphs.push((ind, true, buf[1..].join("\n")));
        } else {
            paragraphs.push((ind, false, buf.join(" ")));
        }
        buf.clear();
    }
    for line in text.split('\n') {
        if line.is_empty() {
            flush(&mut buf, &indent, &mut paragraphs);
            indent = None;
        } else {
            let mut line = line.to_string();
            if indent.is_none() {
                let orig_len = line.chars().count();
                line = line.trim_start().to_string();
                indent = Some(orig_len - line.chars().count());
            }
            buf.push(line);
        }
    }
    flush(&mut buf, &indent, &mut paragraphs);

    let mut rv: Vec<String> = Vec::new();
    for (extra, raw, body) in paragraphs {
        let pad: String = " ".repeat(extra);
        let wrapper = Wrapper::new(
            width,
            &format!("{}{}", initial_indent, pad),
            &format!("{}{}", subsequent_indent, pad),
        );
        if raw {
            rv.push(wrapper.indent_only(&body));
        } else {
            rv.push(wrapper.fill(&body));
        }
    }
    rv.join("\n\n")
}

/// Python's `inspect.cleandoc()`.
pub fn cleandoc(doc: &str) -> String {
    let expanded = expandtabs(doc);
    let mut lines: Vec<String> = expanded.split('\n').map(|s| s.to_string()).collect();
    let mut margin = usize::MAX;
    for line in lines.iter().skip(1) {
        let content = line.trim_start_matches(' ').chars().count();
        if content > 0 {
            let indent = line.chars().count() - content;
            margin = margin.min(indent);
        }
    }
    if !lines.is_empty() {
        lines[0] = lines[0].trim_start_matches(' ').to_string();
    }
    if margin < usize::MAX {
        for line in lines.iter_mut().skip(1) {
            *line = line.chars().skip(margin).collect();
        }
    }
    while lines.last().map(|l| l.is_empty()).unwrap_or(false) {
        lines.pop();
    }
    while lines.first().map(|l| l.is_empty()).unwrap_or(false) {
        lines.remove(0);
    }
    lines.join("\n")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn wraps_on_hyphens_like_python() {
        // Python: textwrap.TextWrapper(34).fill(
        //   "Coordinate dimensions. Use XYZ for three-dimensional geometries.")
        let out = wrap_text(
            "Coordinate dimensions. Use XYZ for three-dimensional geometries.",
            34,
            "",
            "",
        );
        assert_eq!(
            out,
            "Coordinate dimensions. Use XYZ for\nthree-dimensional geometries."
        );
    }

    #[test]
    fn breaks_long_words() {
        assert_eq!(wrap_text("aaaaaaaa", 3, "", ""), "aaa\naaa\naa");
    }

    #[test]
    fn cleandoc_strips_margin() {
        assert_eq!(cleandoc("\n    Hello\n\n      World\n    "), "Hello\n\n  World");
    }

    #[test]
    fn preserves_marked_paragraphs() {
        let out = wrap_text_paragraphs("a b c\n\n\u{8}\nkeep  this\nand this", 5, "", "");
        assert_eq!(out, "a b c\n\nkeep  this\nand this");
    }
}
