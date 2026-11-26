//! Port of `click.formatting.HelpFormatter` and the help page layout.

use crate::pytext::textwrap::wrap_text;

pub const WIDTH: isize = 78;

pub struct Formatter {
    width: isize,
    current_indent: isize,
    buf: String,
}

impl Default for Formatter {
    fn default() -> Self {
        Formatter::new()
    }
}

impl Formatter {
    pub fn new() -> Formatter {
        Formatter {
            width: WIDTH,
            current_indent: 0,
            buf: String::new(),
        }
    }

    fn write(&mut self, s: &str) {
        self.buf.push_str(s);
    }

    fn indent(&mut self) {
        self.current_indent += 2;
    }

    fn dedent(&mut self) {
        self.current_indent -= 2;
    }

    pub fn write_usage(&mut self, prog: &str, args: &str) {
        let prefix = "Usage: ";
        let usage_prefix = format!("{}{} ", prefix, prog);
        let text_width = self.width - self.current_indent;

        if args.is_empty() {
            let trimmed = usage_prefix.trim_end_matches(' ').to_string();
            self.write(&trimmed);
            self.write("\n");
            return;
        }

        if text_width >= usage_prefix.chars().count() as isize + 20 {
            let indent = " ".repeat(usage_prefix.chars().count());
            let wrapped = wrap_text(args, text_width, &usage_prefix, &indent, false);
            self.write(&wrapped);
        } else {
            self.write(&usage_prefix);
            self.write("\n");
            let indent = " ".repeat(
                std::cmp::max(self.current_indent, prefix.chars().count() as isize) as usize + 4,
            );
            let wrapped = wrap_text(args, text_width, &indent, &indent, false);
            self.write(&wrapped);
        }
        self.write("\n");
    }

    fn write_heading(&mut self, heading: &str) {
        let indent = " ".repeat(self.current_indent as usize);
        self.write(&format!("{}{}:\n", indent, heading));
    }

    fn write_paragraph(&mut self) {
        if !self.buf.is_empty() {
            self.write("\n");
        }
    }

    pub fn write_text(&mut self, text: &str) {
        let indent = " ".repeat(self.current_indent as usize);
        let wrapped = wrap_text(text, self.width, &indent, &indent, true);
        self.write(&wrapped);
        self.write("\n");
    }

    pub fn write_dl(&mut self, rows: &[(String, String)]) {
        let col_max: isize = 30;
        let col_spacing: isize = 2;
        let widest = rows
            .iter()
            .map(|(first, _)| first.chars().count() as isize)
            .max()
            .unwrap_or(0);
        let first_col = std::cmp::min(widest, col_max) + col_spacing;

        for (first, second) in rows {
            let indent = " ".repeat(self.current_indent as usize);
            self.write(&format!("{}{}", indent, first));
            if second.is_empty() {
                self.write("\n");
                continue;
            }
            let first_len = first.chars().count() as isize;
            if first_len <= first_col - col_spacing {
                self.write(&" ".repeat((first_col - first_len) as usize));
            } else {
                self.write("\n");
                self.write(&" ".repeat((first_col + self.current_indent) as usize));
            }
            let text_width = std::cmp::max(self.width - first_col - 2, 10);
            let wrapped = wrap_text(second, text_width, "", "", true);
            let lines: Vec<&str> = crate::pytext::textwrap::split_lines(&wrapped);
            if lines.is_empty() {
                self.write("\n");
            } else {
                self.write(&format!("{}\n", lines[0]));
                for line in &lines[1..] {
                    self.write(&format!(
                        "{}{}\n",
                        " ".repeat((first_col + self.current_indent) as usize),
                        line
                    ));
                }
            }
        }
    }

    pub fn section(&mut self, name: &str, body: impl FnOnce(&mut Formatter)) {
        self.write_paragraph();
        self.write_heading(name);
        self.indent();
        body(self);
        self.dedent();
    }

    pub fn write_help_text(&mut self, text: &str) {
        if text.is_empty() {
            return;
        }
        self.write_paragraph();
        self.indent();
        self.write_text(text);
        self.dedent();
    }

    pub fn finish(self) -> String {
        self.buf
    }
}

/// Port of `click.utils.make_default_short_help`.
pub fn make_default_short_help(help: &str, max_length: usize) -> String {
    let help = match help.find("\n\n") {
        Some(pos) => &help[..pos],
        None => help,
    };
    let mut words: Vec<&str> = help.split_whitespace().collect();
    if words.is_empty() {
        return String::new();
    }
    if words[0] == "\u{8}" {
        words.remove(0);
    }
    if words.is_empty() {
        return String::new();
    }
    let last_index = words.len() - 1;
    let mut total_length = 0usize;
    let mut broke_at: Option<usize> = None;
    for (i, word) in words.iter().enumerate() {
        total_length += word.chars().count() + usize::from(i > 0);
        if total_length > max_length {
            broke_at = Some(i);
            break;
        }
        if word.ends_with('.') {
            return words[..i + 1].join(" ");
        }
        if total_length == max_length && i != last_index {
            broke_at = Some(i);
            break;
        }
    }
    let mut i = match broke_at {
        None => return words.join(" "),
        Some(i) => i,
    };
    total_length += "...".len();
    while i > 0 {
        total_length -= words[i].chars().count() + usize::from(i > 0);
        if total_length <= max_length {
            break;
        }
        i -= 1;
    }
    format!("{}...", words[..i].join(" "))
}
