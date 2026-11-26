//! Port of the parts of Python's `csv` module that the tool relies on: the
//! reader state machine, the writer and `Sniffer`.

use indexmap::IndexMap;

#[derive(Clone, Debug)]
pub struct Dialect {
    pub delimiter: char,
    pub quotechar: char,
    pub doublequote: bool,
    pub skipinitialspace: bool,
}

impl Default for Dialect {
    fn default() -> Self {
        Dialect::excel()
    }
}

impl Dialect {
    pub fn excel() -> Dialect {
        Dialect {
            delimiter: ',',
            quotechar: '"',
            doublequote: true,
            skipinitialspace: false,
        }
    }

    pub fn excel_tab() -> Dialect {
        Dialect {
            delimiter: '\t',
            ..Dialect::excel()
        }
    }
}

#[derive(Clone, Copy, PartialEq)]
enum State {
    StartRecord,
    StartField,
    InField,
    InQuotedField,
    QuoteInQuotedField,
}

/// Parse CSV text into records, following `_csv.c`'s state machine.
///
/// The input is expected to have been read through Python's universal newline
/// translation, so `\r\n` and `\r` have become `\n`.
pub fn read_all(text: &str, dialect: &Dialect) -> Vec<Vec<String>> {
    let mut records: Vec<Vec<String>> = Vec::new();
    let mut record: Vec<String> = Vec::new();
    let mut field = String::new();
    let mut state = State::StartRecord;
    let mut had_field = false;

    let mut chars = text.chars().peekable();
    let mut at_end = false;
    loop {
        let c = match chars.next() {
            Some(c) => c,
            None => {
                if at_end {
                    break;
                }
                at_end = true;
                // End of input acts as a final end of line.
                if state == State::StartRecord && !had_field {
                    break;
                }
                '\n'
            }
        };
        match state {
            State::StartRecord => {
                if c == '\n' {
                    // A blank line produces an empty record.
                    records.push(Vec::new());
                } else {
                    state = State::StartField;
                    push_start_field(
                        c,
                        dialect,
                        &mut state,
                        &mut field,
                        &mut record,
                        &mut records,
                        &mut had_field,
                    );
                }
            }
            State::StartField => push_start_field(
                c,
                dialect,
                &mut state,
                &mut field,
                &mut record,
                &mut records,
                &mut had_field,
            ),
            State::InField => {
                if c == dialect.delimiter {
                    record.push(std::mem::take(&mut field));
                    state = State::StartField;
                } else if c == '\n' {
                    record.push(std::mem::take(&mut field));
                    records.push(std::mem::take(&mut record));
                    had_field = false;
                    state = State::StartRecord;
                } else {
                    field.push(c);
                }
            }
            State::InQuotedField => {
                if c == dialect.quotechar {
                    state = State::QuoteInQuotedField;
                } else {
                    field.push(c);
                }
            }
            State::QuoteInQuotedField => {
                if dialect.doublequote && c == dialect.quotechar {
                    field.push(dialect.quotechar);
                    state = State::InQuotedField;
                } else if c == dialect.delimiter {
                    record.push(std::mem::take(&mut field));
                    state = State::StartField;
                } else if c == '\n' {
                    record.push(std::mem::take(&mut field));
                    records.push(std::mem::take(&mut record));
                    had_field = false;
                    state = State::StartRecord;
                } else {
                    // Not strict mode: keep the character.
                    field.push(c);
                    state = State::InField;
                }
            }
        }
        if at_end {
            break;
        }
    }
    records
}

#[allow(clippy::too_many_arguments)]
fn push_start_field(
    c: char,
    dialect: &Dialect,
    state: &mut State,
    field: &mut String,
    record: &mut Vec<String>,
    records: &mut Vec<Vec<String>>,
    had_field: &mut bool,
) {
    *had_field = true;
    if c == '\n' {
        record.push(std::mem::take(field));
        records.push(std::mem::take(record));
        *had_field = false;
        *state = State::StartRecord;
    } else if c == dialect.quotechar {
        *state = State::InQuotedField;
    } else if c == dialect.delimiter {
        record.push(std::mem::take(field));
        *state = State::StartField;
    } else if dialect.skipinitialspace && c == ' ' {
        // stay in StartField
    } else {
        field.push(c);
        *state = State::InField;
    }
}

/// Python's `csv.writer(...).writerow()` for one row.
pub fn write_row(fields: &[String], dialect: &Dialect) -> String {
    let mut out = String::new();
    for (i, field) in fields.iter().enumerate() {
        if i > 0 {
            out.push(dialect.delimiter);
        }
        let needs_quotes = field.chars().any(|c| {
            c == dialect.delimiter || c == dialect.quotechar || c == '\r' || c == '\n'
        });
        if needs_quotes {
            out.push(dialect.quotechar);
            for c in field.chars() {
                if c == dialect.quotechar {
                    out.push(dialect.quotechar);
                }
                out.push(c);
            }
            out.push(dialect.quotechar);
        } else {
            out.push_str(field);
        }
    }
    if out.is_empty() && !fields.is_empty() {
        // A record consisting of a single empty field is written as "".
        out.push(dialect.quotechar);
        out.push(dialect.quotechar);
    }
    out.push_str("\r\n");
    out
}

fn is_delim_candidate(c: char) -> bool {
    // [^\w\n"']
    !(c.is_alphanumeric() || c == '_' || c == '\n' || c == '"' || c == '\'')
}

/// Scan a quoted body starting at `i`, returning the index of the closing
/// quote. Doubled quotes are part of the body.
fn scan_body(chars: &[char], mut i: usize, quote: char) -> Option<usize> {
    while i < chars.len() {
        if chars[i] == quote {
            if i + 1 < chars.len() && chars[i + 1] == quote {
                i += 2;
                continue;
            }
            return Some(i);
        }
        i += 1;
    }
    None
}

struct QuoteMatch {
    quote: char,
    delim: Option<char>,
    space: bool,
}

/// `Sniffer._guess_quote_and_delimiter`
fn guess_quote_and_delimiter(data: &[char]) -> (Option<char>, bool, Option<char>, bool) {
    let mut matches: Vec<QuoteMatch> = Vec::new();
    for pattern in 0..4 {
        matches.clear();
        let mut i = 0usize;
        while i < data.len() {
            if let Some((m, end)) = try_match(data, i, pattern) {
                matches.push(m);
                i = end;
            } else {
                i += 1;
            }
        }
        if !matches.is_empty() {
            break;
        }
    }
    if matches.is_empty() {
        return (None, false, None, false);
    }

    let mut quotes: IndexMap<char, usize> = IndexMap::new();
    let mut delims: IndexMap<char, usize> = IndexMap::new();
    let mut spaces = 0usize;
    for m in &matches {
        *quotes.entry(m.quote).or_insert(0) += 1;
        if let Some(delim) = m.delim {
            *delims.entry(delim).or_insert(0) += 1;
            if m.space {
                spaces += 1;
            }
        }
    }
    let quotechar = *quotes
        .iter()
        .max_by_key(|(_, count)| **count)
        .map(|(c, _)| c)
        .unwrap();

    let (mut delim, mut skipinitialspace) = (None, false);
    if !delims.is_empty() {
        let best = *delims
            .iter()
            .max_by_key(|(_, count)| **count)
            .map(|(c, _)| c)
            .unwrap();
        skipinitialspace = delims[&best] == spaces;
        if best != '\n' {
            delim = Some(best);
        }
    }

    let mut doublequote = false;
    if let Some(d) = delim {
        // Look for a doubled quote inside a complete quoted field.
        let dq: Vec<char> = vec![quotechar, quotechar];
        let mut i = 0usize;
        while i < data.len() {
            let at_field_start = i == 0 || data[i - 1] == d;
            if at_field_start {
                let mut j = i;
                if d != ' ' {
                    while j < data.len() && data[j] == ' ' {
                        j += 1;
                    }
                }
                if j < data.len() && data[j] == quotechar {
                    if let Some(end) = scan_body(data, j + 1, quotechar) {
                        let after = end + 1;
                        if after == data.len() || data[after] == d {
                            let body = &data[j + 1..end];
                            if body.windows(2).any(|w| w == dq.as_slice()) {
                                doublequote = true;
                                break;
                            }
                        }
                    }
                }
            }
            i += 1;
        }
    }

    (Some(quotechar), doublequote, delim, skipinitialspace)
}

/// Try to match one of the four Sniffer patterns at position `i`.
fn try_match(data: &[char], i: usize, pattern: usize) -> Option<(QuoteMatch, usize)> {
    match pattern {
        // (?P<delim>[^\w\n"'])(?P<space> ?)(?P<quote>["'])BODY(?P=quote)(?P=delim)
        0 | 2 => {
            let delim = *data.get(i)?;
            if !is_delim_candidate(delim) {
                return None;
            }
            let mut j = i + 1;
            let mut space = false;
            if data.get(j) == Some(&' ') {
                space = true;
                j += 1;
            }
            let quote = *data.get(j)?;
            if quote != '"' && quote != '\'' {
                return None;
            }
            let end = scan_body(data, j + 1, quote)?;
            let after = end + 1;
            if pattern == 0 {
                if data.get(after) != Some(&delim) {
                    return None;
                }
                Some((
                    QuoteMatch {
                        quote,
                        delim: Some(delim),
                        space,
                    },
                    after + 1,
                ))
            } else {
                if after != data.len() && data.get(after) != Some(&'\n') {
                    return None;
                }
                let consumed = if after == data.len() { after } else { after + 1 };
                Some((
                    QuoteMatch {
                        quote,
                        delim: Some(delim),
                        space,
                    },
                    consumed,
                ))
            }
        }
        // (?:^|\n)(?P<quote>["'])BODY(?P=quote)(?P<delim>[^\w\n"'])(?P<space> ?)
        1 | 3 => {
            let mut j = i;
            if i > 0 {
                if data[i] != '\n' {
                    return None;
                }
                j = i + 1;
            }
            let quote = *data.get(j)?;
            if quote != '"' && quote != '\'' {
                return None;
            }
            let end = scan_body(data, j + 1, quote)?;
            let after = end + 1;
            if pattern == 1 {
                let delim = *data.get(after)?;
                if !is_delim_candidate(delim) {
                    return None;
                }
                let mut consumed = after + 1;
                let mut space = false;
                if data.get(consumed) == Some(&' ') {
                    space = true;
                    consumed += 1;
                }
                Some((
                    QuoteMatch {
                        quote,
                        delim: Some(delim),
                        space,
                    },
                    consumed,
                ))
            } else {
                if after != data.len() && data.get(after) != Some(&'\n') {
                    return None;
                }
                let consumed = if after == data.len() { after } else { after + 1 };
                Some((
                    QuoteMatch {
                        quote,
                        delim: None,
                        space: false,
                    },
                    consumed,
                ))
            }
        }
        _ => None,
    }
}

/// `Sniffer._guess_delimiter`
fn guess_delimiter(data: &str) -> (Option<char>, bool) {
    let lines: Vec<&str> = data.split('\n').filter(|l| !l.is_empty()).collect();
    if lines.is_empty() {
        return (None, false);
    }
    let ascii: Vec<char> = (0u8..127).map(|c| c as char).collect();
    let chunk_length = std::cmp::min(10, lines.len());
    let mut iteration = 0usize;
    let mut char_frequency: IndexMap<char, IndexMap<usize, usize>> = IndexMap::new();
    let mut modes: IndexMap<char, (usize, isize)> = IndexMap::new();
    let mut delims: IndexMap<char, (usize, isize)> = IndexMap::new();
    let (mut start, mut end) = (0usize, chunk_length);

    while start < lines.len() {
        iteration += 1;
        for line in lines.iter().take(end).skip(start) {
            for ch in &ascii {
                let freq = line.chars().filter(|c| c == ch).count();
                let meta = char_frequency.entry(*ch).or_default();
                *meta.entry(freq).or_insert(0) += 1;
            }
        }
        for (ch, meta) in char_frequency.iter() {
            let items: Vec<(usize, usize)> = meta.iter().map(|(k, v)| (*k, *v)).collect();
            if items.len() == 1 && items[0].0 == 0 {
                continue;
            }
            if items.len() > 1 {
                let best = items
                    .iter()
                    .copied()
                    .max_by_key(|(_, count)| *count)
                    .unwrap();
                let others: isize = items
                    .iter()
                    .filter(|item| **item != best)
                    .map(|(_, count)| *count as isize)
                    .sum();
                modes.insert(*ch, (best.0, best.1 as isize - others));
            } else {
                modes.insert(*ch, (items[0].0, items[0].1 as isize));
            }
        }

        let total = std::cmp::min(chunk_length * iteration, lines.len()) as f64;
        let mut consistency = 1.0f64;
        let threshold = 0.9f64;
        while delims.is_empty() && consistency >= threshold {
            for (k, v) in modes.iter() {
                if v.0 > 0 && v.1 > 0 && (v.1 as f64 / total) >= consistency {
                    delims.insert(*k, *v);
                }
            }
            consistency -= 0.01;
        }

        if delims.len() == 1 {
            let delim = *delims.keys().next().unwrap();
            return (Some(delim), skipinitialspace_for(lines[0], delim));
        }

        start = end;
        end += chunk_length;
    }

    if delims.is_empty() {
        return (None, false);
    }
    if delims.len() > 1 {
        for preferred in [',', '\t', ';', ' ', ':'] {
            if delims.contains_key(&preferred) {
                return (Some(preferred), skipinitialspace_for(lines[0], preferred));
            }
        }
    }
    let mut items: Vec<((usize, isize), char)> = delims.iter().map(|(k, v)| (*v, *k)).collect();
    items.sort();
    let delim = items[items.len() - 1].1;
    (Some(delim), skipinitialspace_for(lines[0], delim))
}

fn skipinitialspace_for(first_line: &str, delim: char) -> bool {
    let count = first_line.chars().filter(|c| *c == delim).count();
    let with_space = first_line.matches(&format!("{} ", delim)).count();
    count == with_space
}

/// `csv.Sniffer().sniff(sample)` - returns `None` when no delimiter is found.
pub fn sniff(sample: &str) -> Option<Dialect> {
    let sample = sample.replace("\r\n", "\n").replace('\r', "\n");
    let chars: Vec<char> = sample.chars().collect();
    let (quotechar, doublequote, delimiter, skipinitialspace) =
        guess_quote_and_delimiter(&chars);
    let (delimiter, skipinitialspace) = match delimiter {
        Some(d) => (Some(d), skipinitialspace),
        None => guess_delimiter(&sample),
    };
    let delimiter = delimiter?;
    Some(Dialect {
        delimiter,
        quotechar: quotechar.unwrap_or('"'),
        doublequote,
        skipinitialspace,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_simple_csv() {
        let rows = read_all("id,name\n1,Cleo\n", &Dialect::excel());
        assert_eq!(rows, vec![vec!["id", "name"], vec!["1", "Cleo"]]);
    }

    #[test]
    fn reads_quoted_fields() {
        let rows = read_all("a,\"b,c\"\"d\"\n", &Dialect::excel());
        assert_eq!(rows, vec![vec!["a".to_string(), "b,c\"d".to_string()]]);
    }

    #[test]
    fn writes_rows_with_crlf() {
        assert_eq!(
            write_row(&["a".into(), "b,c".into()], &Dialect::excel()),
            "a,\"b,c\"\r\n"
        );
        assert_eq!(write_row(&["".into()], &Dialect::excel()), "\"\"\r\n");
    }

    #[test]
    fn sniffs_comma() {
        let dialect = sniff("id,name\n1,Cleo\n2,Pancakes\n").unwrap();
        assert_eq!(dialect.delimiter, ',');
    }

    #[test]
    fn sniffs_tab() {
        let dialect = sniff("id\tname\n1\tCleo\n2\tPancakes\n").unwrap();
        assert_eq!(dialect.delimiter, '\t');
    }
}
