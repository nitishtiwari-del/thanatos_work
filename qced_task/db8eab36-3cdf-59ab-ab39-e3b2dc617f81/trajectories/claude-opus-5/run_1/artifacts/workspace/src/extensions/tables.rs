// Tables Extension for Python-Markdown
// ====================================
//
// Original code Copyright 2009 Waylan Limberg (https://github.com/waylan)
//
// All changes Copyright 2008-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Parsing of tables.
//!
//! Mirrors `markdown.extensions.tables`.

use std::rc::Rc;
use std::sync::OnceLock;

use crate::blockprocessors::BlockProc;
use crate::core::{Error, Md};
use crate::etree::ElementId;
use crate::extensions::{config_bool, entries, unknown_key, Config, RegisteredExt};
use crate::pyre::Pattern;

const PIPE_NONE: u8 = 0;
const PIPE_LEFT: u8 = 1;
const PIPE_RIGHT: u8 = 2;

/// Options of the extension.
#[derive(Clone, Debug, Default)]
pub struct TableConfig {
    /// Use an `align` attribute instead of a `style` attribute.
    pub use_align_attribute: bool,
}

impl TableConfig {
    /// Build the configuration from a JSON value.
    pub fn build(config: Option<&Config>) -> Result<TableConfig, Error> {
        let mut out = TableConfig::default();
        for (key, value) in entries(config)? {
            match key.as_str() {
                "use_align_attribute" => out.use_align_attribute = config_bool(&value)?,
                other => return Err(unknown_key(other)),
            }
        }
        Ok(out)
    }
}

/// Register the processor.
pub fn extend(md: &mut Md, config: &TableConfig) {
    if !md.escaped_chars.contains(&'|') {
        md.escaped_chars.push('|');
    }
    md.register_extension(RegisteredExt::Tables);
    md.blockprocessors
        .register(BlockProc::Table(Rc::new(config.clone())), "table", 75.0);
}

fn re_code_pipes() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?:(\\\\)|(\\`+)|(`+)|(\\\|)|(\|))"))
}

fn re_end_border() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(r"(?<!\\)(?:\\\\)*\|(?=\n?\z)"))
}

/// Ensure the first two rows (column header and separator row) are valid.
///
/// The border check and the separator row are kept for `run` to reuse.
pub fn test(md: &mut Md, block: &str) -> bool {
    let rows: Vec<&str> = block.split('\n').map(|r| r.trim_matches(' ')).collect();
    if rows.len() <= 1 {
        return false;
    }
    let header0 = rows[0];
    md.ps.table_border = PIPE_NONE;
    if header0.starts_with('|') {
        md.ps.table_border |= PIPE_LEFT;
    }
    if re_end_border().is_match(header0) {
        md.ps.table_border |= PIPE_RIGHT;
    }
    let row = split_row(md, header0);
    let row0_len = row.len();
    let mut is_table = row0_len > 1;

    // Each row in a single column table needs at least one pipe.
    if !is_table && row0_len == 1 && md.ps.table_border != PIPE_NONE {
        for row in &rows[1..] {
            is_table = row.starts_with('|') || re_end_border().is_match(row);
            if !is_table {
                break;
            }
        }
    }

    if is_table {
        let row = split_row(md, rows[1]);
        is_table = row.len() == row0_len
            && row
                .concat()
                .chars()
                .all(|c| matches!(c, '|' | ':' | '-' | ' '));
        if is_table {
            md.ps.table_separator = row;
        }
    }

    is_table
}

/// Parse a table block and build the table.
pub fn run(md: &mut Md, config: &TableConfig, parent: ElementId, blocks: &mut Vec<String>) {
    let block = blocks.remove(0);
    let lines: Vec<&str> = block.split('\n').collect();
    let header = lines[0].trim_matches(' ').to_string();
    let rows: Vec<&str> = if lines.len() < 3 {
        Vec::new()
    } else {
        lines[2..].to_vec()
    };

    // Get the alignment of the columns.
    let align: Vec<Option<&'static str>> = md
        .ps
        .table_separator
        .clone()
        .iter()
        .map(|c| {
            let c = c.trim_matches(' ');
            match (c.starts_with(':'), c.ends_with(':')) {
                (true, true) => Some("center"),
                (true, false) => Some("left"),
                (false, true) => Some("right"),
                (false, false) => None,
            }
        })
        .collect();

    let table = md.arena.sub_element(parent, "table");
    let thead = md.arena.sub_element(table, "thead");
    build_row(md, config, &header, thead, &align);
    let tbody = md.arena.sub_element(table, "tbody");
    if rows.is_empty() {
        let tr = md.arena.sub_element(tbody, "tr");
        for _ in &align {
            md.arena.sub_element(tr, "td");
        }
    } else {
        for row in rows {
            build_row(md, config, row.trim_matches(' '), tbody, &align);
        }
    }
}

/// Given a row of text, build the table cells.
fn build_row(
    md: &mut Md,
    config: &TableConfig,
    row: &str,
    parent: ElementId,
    align: &[Option<&'static str>],
) {
    let tr = md.arena.sub_element(parent, "tr");
    let tag = if md.arena.tag(parent) == "thead" {
        "th"
    } else {
        "td"
    };
    let cells = split_row(md, row);
    // The alignment list is used rather than the cells so that every row
    // contains the same number of columns.
    for (i, a) in align.iter().enumerate() {
        let c = md.arena.sub_element(tr, tag);
        let text = cells.get(i).map(|s| s.trim_matches(' ')).unwrap_or("");
        md.arena.set_text(c, text);
        if let Some(a) = a {
            if config.use_align_attribute {
                md.arena.set(c, "align", *a);
            } else {
                md.arena.set(c, "style", format!("text-align: {a};"));
            }
        }
    }
}

/// Split a row of text into a list of cells.
fn split_row(md: &Md, row: &str) -> Vec<String> {
    let mut row = row.to_string();
    if md.ps.table_border != PIPE_NONE {
        if let Some(rest) = row.strip_prefix('|') {
            row = rest.to_string();
        }
        row = re_end_border().replace_all_str(&row, "");
    }
    split(&row)
}

/// Split a row of text with some code into a list of cells.
fn split(row: &str) -> Vec<String> {
    let mut pipes: Vec<usize> = Vec::new();
    let mut tics: Vec<usize> = Vec::new();
    let mut tic_points: Vec<(usize, usize, usize)> = Vec::new();
    let mut tic_region: Vec<(usize, usize)> = Vec::new();

    // Parse the row, throwing out `\\` and `\|`.
    for m in re_code_pipes().find_iter(row, 0) {
        if let Some(g) = m.group(row, 2) {
            // `\`+`: store the length of the tic group, less the backslash.
            tics.push(g.len() - 1);
            tic_points.push((m.group_start(2), m.group_end(2) - 1, 1));
        } else if let Some(g) = m.group(row, 3) {
            // `` ` ``+
            tics.push(g.len());
            tic_points.push((m.group_start(3), m.group_end(3) - 1, 0));
        } else if m.span(5).is_some() {
            pipes.push(m.group_start(5));
        }
    }

    // Pair up tics according to size if possible, subtracting the escape
    // length only from the opening, and store the region each pair spans.
    let mut pos = 0usize;
    while pos < tics.len() {
        let tic_size = tics[pos].saturating_sub(tic_points[pos].2);
        if tic_size == 0 || tics[pos] < tic_points[pos].2 {
            pos += 1;
            continue;
        }
        match tics[pos + 1..].iter().position(|t| *t == tic_size) {
            Some(offset) => {
                let index = offset + 1;
                tic_region.push((tic_points[pos].0, tic_points[pos + index].1));
                pos += index + 1;
            }
            None => pos += 1,
        }
    }

    // Resolve the pipes: a pipe inside a tic pair region is not a delimiter.
    let mut good_pipes: Vec<usize> = Vec::new();
    for pipe in pipes {
        let mut throw_out = false;
        for region in &tic_region {
            if pipe < region.0 {
                break;
            }
            if region.0 <= pipe && pipe <= region.1 {
                throw_out = true;
                break;
            }
        }
        if !throw_out {
            good_pipes.push(pipe);
        }
    }

    // Split the row according to the table delimiters.
    let mut elements: Vec<String> = Vec::new();
    let mut pos = 0usize;
    for pipe in good_pipes {
        elements.push(row[pos..pipe].to_string());
        pos = pipe + 1;
    }
    elements.push(row[pos..].to_string());
    elements
}
