// Attribute List Extension for Python-Markdown
// ============================================
//
// Original code Copyright 2011 Waylan Limberg (https://github.com/waylan).
//
// All changes Copyright 2011-2014 The Python Markdown Project
//
// License: BSD (https://opensource.org/licenses/bsd-license.php)

//! Attribute list syntax.
//!
//! Mirrors `markdown.extensions.attr_list`.

use std::sync::OnceLock;

use crate::core::Md;
use crate::etree::ElementId;
use crate::extensions::RegisteredExt;
use crate::pyre::Pattern;
use crate::pystr;
use crate::treeprocessors::TreeProc;

/// Register the processor.
pub fn extend(md: &mut Md) {
    md.treeprocessors
        .register(TreeProc::AttrList, "attr_list", 8.0);
    md.register_extension(RegisteredExt::AttrList);
    md.ext.attr_list = true;
}

/// Everything that is not allowed in an XML Name, minus the colon.
const NAME_RE_SRC: &str = concat!(
    r"[^A-Z_a-z\u{00c0}-\u{00d6}\u{00d8}-\u{00f6}\u{00f8}-\u{02ff}",
    r"\u{0370}-\u{037d}\u{037f}-\u{1fff}\u{200c}-\u{200d}",
    r"\u{2070}-\u{218f}\u{2c00}-\u{2fef}\u{3001}-\u{d7ff}",
    r"\u{f900}-\u{fdcf}\u{fdf0}-\u{fffd}",
    r"\:\-\.0-9\u{00b7}\u{0300}-\u{036f}\u{203f}-\u{2040}]+"
);

fn name_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(NAME_RE_SRC))
}

/// Sanitize a name as "an XML Name, minus the `:`".
///
/// See <https://www.w3.org/TR/REC-xml-names/#NT-NCName>.
pub fn sanitize_name(name: &str) -> String {
    name_re().replace_all_str(name, "_")
}

const BASE_RE: &str = r"\{\:?[ ]*([^\}\n ][^\n]*)[ ]*\}";

fn header_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"[ ]+{BASE_RE}[ ]*{}", crate::pyre::EOS)))
}

fn block_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"\n[ ]*{BASE_RE}[ ]*{}", crate::pyre::EOS)))
}

fn inline_re() -> &'static Pattern {
    static RE: OnceLock<Pattern> = OnceLock::new();
    RE.get_or_init(|| Pattern::new(&format!(r"^{BASE_RE}")))
}

fn is_header(tag: &str) -> bool {
    matches!(tag, "h1" | "h2" | "h3" | "h4" | "h5" | "h6")
}

fn has_tail(md: &Md, elem: ElementId) -> bool {
    md.arena.tail(elem).is_some_and(|t| !t.is_empty())
}

/// Parse an attribute list and return its attribute pairs.
///
/// Additionally return any text that remained after a curly brace. In typical
/// cases its presence means the input does not match the intended syntax.
pub fn get_attrs_and_remainder(attrs_string: &str) -> (Vec<(String, String)>, String) {
    let (attrs, remainder) = scan(attrs_string);
    // To keep historic behavior, discard all unparsable text prior to `}`.
    let remainder = match remainder.find('}') {
        Some(i) => remainder[i..].to_string(),
        None => String::new(),
    };
    (attrs, remainder)
}

fn token_patterns() -> &'static [Pattern; 5] {
    static RE: OnceLock<[Pattern; 5]> = OnceLock::new();
    RE.get_or_init(|| {
        [
            Pattern::new(r#"[^ =}]+=".*?""#),
            Pattern::new(r"[^ =}]+='.*?'"),
            Pattern::new(r"[^ =}]+=[^ =}]+"),
            Pattern::new(r"[^ =}]+"),
            Pattern::new(" "),
        ]
    })
}

/// `re.Scanner` over the five token patterns of the attribute list syntax.
///
/// The scanner stops at the first position where no pattern matches and
/// returns the remaining text.
fn scan(text: &str) -> (Vec<(String, String)>, String) {
    let mut attrs = Vec::new();
    let mut pos = 0usize;
    'outer: while pos < text.len() {
        for (i, re) in token_patterns().iter().enumerate() {
            let Some(m) = re.match_at(text, pos) else {
                continue;
            };
            if m.end() == pos {
                // A zero width match would loop forever; `re.Scanner` stops.
                break 'outer;
            }
            let token = m.as_str(text);
            match i {
                0 => attrs.push(split_quoted(token, '"')),
                1 => attrs.push(split_quoted(token, '\'')),
                2 => {
                    let (k, v) = token.split_once('=').expect("the pattern requires `=`");
                    attrs.push((k.to_string(), v.to_string()));
                }
                3 => attrs.push(handle_word(token)),
                // A space produces no token.
                _ => {}
            }
            pos = m.end();
            continue 'outer;
        }
        break;
    }
    (attrs, text[pos..].to_string())
}

fn split_quoted(token: &str, quote: char) -> (String, String) {
    let (k, v) = token.split_once('=').expect("the pattern requires `=`");
    (k.to_string(), v.trim_matches(quote).to_string())
}

fn handle_word(token: &str) -> (String, String) {
    if let Some(rest) = token.strip_prefix('.') {
        return (".".to_string(), rest.to_string());
    }
    if let Some(rest) = token.strip_prefix('#') {
        return ("id".to_string(), rest.to_string());
    }
    (token.to_string(), token.to_string())
}

/// `AttrListTreeprocessor.run`.
pub fn run(md: &mut Md, doc: ElementId) {
    for elem in md.arena.iter(doc) {
        let tag = md.arena.tag(elem).to_string();
        if md.is_block_level(&tag) {
            // Block level: check for attributes on the last line of the text.
            let re: &Pattern = if is_header(&tag) || matches!(tag.as_str(), "dt" | "td" | "th") {
                header_re()
            } else {
                block_re()
            };
            if md.arena.len(elem) > 0 && tag == "li" {
                // List items are special: children may include a list.
                let children = md.arena.children(elem);
                let pos = children
                    .iter()
                    .position(|c| matches!(md.arena.tag(*c), "ul" | "ol"));
                let last = *children.last().expect("non-empty");
                if pos.is_none() && has_tail(md, last) {
                    // Use the tail of the last child; there is no list.
                    apply_to_tail(md, re, elem, last, false);
                } else if pos.is_some_and(|p| p > 0 && has_tail(md, children[p - 1])) {
                    // Use the tail of the last child before the list.
                    apply_to_tail(md, re, elem, children[pos.expect("checked") - 1], false);
                } else {
                    // Use the text; the list is the first child.
                    apply_to_text(md, re, elem, false);
                }
            } else if md.arena.len(elem) > 0
                && has_tail(md, *md.arena.children(elem).last().expect("non-empty"))
            {
                // Has children: take the attributes from the tail of the last.
                let last = *md.arena.children(elem).last().expect("non-empty");
                apply_to_tail(md, re, elem, last, is_header(&tag));
            } else {
                // No children: take the attributes from the text.
                apply_to_text(md, re, elem, is_header(&tag));
            }
        } else if let Some(tail) = md.arena.tail(elem).map(|t| t.to_string()) {
            // Inline: check for attributes at the start of the tail.
            if let Some(m) = inline_re().match_str(&tail) {
                let attrs = m.group(&tail, 1).unwrap_or("").to_string();
                let remainder = assign_attrs(md, elem, &attrs, false);
                md.arena
                    .set_tail(elem, format!("{}{}", &tail[m.end()..], remainder));
            }
        }
    }
}

/// Look for an attribute list in the tail of `child` and strip it when found.
fn apply_to_tail(md: &mut Md, re: &Pattern, elem: ElementId, child: ElementId, strip_hashes: bool) {
    let Some(tail) = md.arena.tail(child).map(|t| t.to_string()) else {
        return;
    };
    if tail.is_empty() {
        return;
    }
    let Some(m) = re.search(&tail) else {
        return;
    };
    let attrs = m.group(&tail, 1).unwrap_or("").to_string();
    if assign_attrs(md, elem, &attrs, true).is_empty() {
        let mut kept = tail[..m.start()].to_string();
        if strip_hashes {
            kept = pystr::rstrip(pystr::rstrip_chars(&kept, "#")).to_string();
        }
        md.arena.set_tail(child, kept);
    }
}

/// Look for an attribute list in the text of `elem` and strip it when found.
fn apply_to_text(md: &mut Md, re: &Pattern, elem: ElementId, strip_hashes: bool) {
    let Some(text) = md.arena.text(elem).map(|t| t.to_string()) else {
        return;
    };
    if text.is_empty() {
        return;
    }
    let Some(m) = re.search(&text) else {
        return;
    };
    let attrs = m.group(&text, 1).unwrap_or("").to_string();
    if assign_attrs(md, elem, &attrs, true).is_empty() {
        let mut kept = text[..m.start()].to_string();
        if strip_hashes {
            kept = pystr::rstrip(pystr::rstrip_chars(&kept, "#")).to_string();
        }
        md.arena.set_text(elem, kept);
    }
}

/// Assign attributes to an element.
///
/// If the attribute list has an extra closing curly brace, the remaining text
/// is returned. `strict` keeps the attributes unassigned in that case.
fn assign_attrs(md: &mut Md, elem: ElementId, attrs_string: &str, strict: bool) -> String {
    let (attrs, remainder) = get_attrs_and_remainder(attrs_string);
    if strict && !remainder.is_empty() {
        return remainder;
    }
    for (k, v) in attrs {
        if k == "." {
            match md.arena.get(elem, "class").map(|c| c.to_string()) {
                Some(cls) if !cls.is_empty() => md.arena.set(elem, "class", format!("{cls} {v}")),
                _ => md.arena.set(elem, "class", v),
            }
        } else {
            md.arena.set(elem, &sanitize_name(&k), v);
        }
    }
    // The text that was initially over-matched is put back.
    remainder
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn scans_quoted_and_bare_values() {
        let (attrs, rest) = get_attrs_and_remainder(r#"#id .cls k="a b" j='c' n=v"#);
        assert_eq!(
            attrs,
            vec![
                ("id".to_string(), "id".to_string()),
                (".".to_string(), "cls".to_string()),
                ("k".to_string(), "a b".to_string()),
                ("j".to_string(), "c".to_string()),
                ("n".to_string(), "v".to_string()),
            ]
        );
        assert_eq!(rest, "");
    }

    #[test]
    fn returns_text_after_a_closing_brace() {
        let (_, rest) = get_attrs_and_remainder(".cls} trailing");
        assert_eq!(rest, "} trailing");
    }

    #[test]
    fn sanitizes_names() {
        assert_eq!(sanitize_name("a b"), "a_b");
        assert_eq!(sanitize_name("-x"), "-x");
    }
}
