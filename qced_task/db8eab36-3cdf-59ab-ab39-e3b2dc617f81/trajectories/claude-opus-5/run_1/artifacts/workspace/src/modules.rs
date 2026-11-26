//! Resolution of extension names given as dotted module paths.
//!
//! `Markdown.build_extension` first looks a name up as an entry point and then
//! falls back to importing it. Reproducing the failures faithfully means
//! reproducing Python's import errors, including the "Did you mean" suggestion
//! `AttributeError` grows when the traceback is printed.

use crate::core::Error;
use crate::data::modules::{Kind, ModuleInfo, MODULES};

/// Base class of all extensions, named as the error messages name it.
const EXTENSION_BASE: &str = "markdown.extensions.Extension";

fn find(name: &str) -> Option<&'static ModuleInfo> {
    MODULES.iter().find(|m| m.name == name)
}

/// Resolve a module path and optional class name to an entry point name.
///
/// The returned name is one of the `markdown.extensions` entry point names,
/// which the caller turns into an extension.
pub fn resolve(module: &str, class: &str) -> Result<String, Error> {
    import_module(module)?;
    let info = find(module).expect("`import_module` succeeded");

    if class.is_empty() {
        if !info.has_make_extension {
            return Err(attribute_error(
                info,
                "makeExtension",
                Some(&format!("Failed to initiate extension '{module}': ")),
            ));
        }
        return Ok(entry_point_name(module));
    }

    match info.attribute_kinds.iter().find(|(a, ..)| *a == class) {
        Some((_, defining, name, Kind::Extension)) => {
            if format!("{defining}.{name}") == EXTENSION_BASE {
                // The base class can be instantiated but has no `extendMarkdown`.
                // The missing space in the message is the original's.
                return Err(Error::new(
                    "NotImplementedError",
                    format!(
                        "Extension \"{EXTENSION_BASE}\" must define an \"extendMarkdown\"method."
                    ),
                ));
            }
            Ok(entry_point_name(defining))
        }
        Some((_, defining, name, Kind::Class)) => Err(Error::new(
            "TypeError",
            format!("Extension \"{defining}.{name}\" must be of type: \"{EXTENSION_BASE}\""),
        )),
        Some((_, _, name, Kind::Callable)) => Err(Error::new(
            "TypeError",
            format!("{name}() got an unexpected call from the extension loader"),
        )),
        Some((_, _, _, Kind::Value)) => Err(Error::new(
            "TypeError",
            format!("'{class}' object is not callable"),
        )),
        None => Err(attribute_error(info, class, None)),
    }
}

/// The entry point name of one of the bundled extension modules.
fn entry_point_name(module: &str) -> String {
    module
        .strip_prefix("markdown.extensions.")
        .unwrap_or(module)
        .to_string()
}

/// `importlib.import_module` for the modules of the `markdown` package.
fn import_module(name: &str) -> Result<(), Error> {
    if name.is_empty() {
        return Err(Error::new("ValueError", "Empty module name"));
    }
    if name.starts_with('.') {
        return Err(Error::new(
            "TypeError",
            format!("the 'package' argument is required to perform a relative import for '{name}'"),
        ));
    }
    if find(name).is_some() {
        return Ok(());
    }
    // Python imports each prefix in turn and reports the first one that fails.
    let parts: Vec<&str> = name.split('.').collect();
    let mut prefix = String::new();
    for (i, part) in parts.iter().enumerate() {
        if i > 0 {
            prefix.push('.');
        }
        prefix.push_str(part);
        match find(&prefix) {
            Some(info) if i + 1 < parts.len() && !info.is_package => {
                return Err(Error::new(
                    "ModuleNotFoundError",
                    format!("No module named '{name}'; '{prefix}' is not a package"),
                ));
            }
            Some(_) => {}
            None => {
                return Err(Error::new(
                    "ModuleNotFoundError",
                    format!("No module named '{prefix}'"),
                ))
            }
        }
    }
    Err(Error::new(
        "ModuleNotFoundError",
        format!("No module named '{name}'"),
    ))
}

fn attribute_error(info: &ModuleInfo, attr: &str, prefix: Option<&str>) -> Error {
    let mut message = format!(
        "{}module '{}' has no attribute '{}'",
        prefix.unwrap_or(""),
        info.name,
        attr
    );
    if let Some(suggestion) = suggest(info.attributes, attr) {
        message.push_str(&format!(". Did you mean: '{suggestion}'?"));
    }
    Error::new("AttributeError", message)
}

/// Cost of moving a character, as `traceback._MOVE_COST`.
const MOVE_COST: usize = 2;
/// Cost of changing the case of a character, as `traceback._CASE_COST`.
const CASE_COST: usize = 1;
/// `traceback._MAX_CANDIDATE_ITEMS`.
const MAX_CANDIDATE_ITEMS: usize = 750;
/// `traceback._MAX_STRING_SIZE`.
const MAX_STRING_SIZE: usize = 40;

/// The name Python would suggest for a misspelled attribute.
///
/// A port of `traceback._compute_suggestion_error` restricted to the
/// `AttributeError` case.
fn suggest(candidates: &[&str], wrong_name: &str) -> Option<String> {
    if candidates.len() > MAX_CANDIDATE_ITEMS {
        return None;
    }
    let wrong: Vec<char> = wrong_name.chars().collect();
    if wrong.len() > MAX_STRING_SIZE {
        return None;
    }
    let mut best_distance = wrong.len();
    let mut suggestion = None;
    for candidate in candidates {
        if *candidate == wrong_name {
            continue;
        }
        let possible: Vec<char> = candidate.chars().collect();
        // No more than a third of the involved characters should need changing.
        let mut max_distance = (possible.len() + wrong.len() + 3) * MOVE_COST / 6;
        // Do not take matches already beaten.
        max_distance = max_distance.min(best_distance.saturating_sub(1));
        let distance = levenshtein(&wrong, &possible, max_distance);
        if distance > max_distance {
            continue;
        }
        if best_distance == 0 || distance < best_distance {
            best_distance = distance;
            suggestion = Some((*candidate).to_string());
        }
    }
    suggestion
}

fn substitution_cost(a: char, b: char) -> usize {
    if a == b {
        0
    } else if a.to_lowercase().eq(b.to_lowercase()) {
        CASE_COST
    } else {
        MOVE_COST
    }
}

/// A port of `Python/suggestions.c:levenshtein_distance`.
fn levenshtein(a: &[char], b: &[char], max_cost: usize) -> usize {
    if a == b {
        return 0;
    }
    // Trim away common affixes.
    let mut pre = 0usize;
    while pre < a.len() && pre < b.len() && a[pre] == b[pre] {
        pre += 1;
    }
    let (a, b) = (&a[pre..], &b[pre..]);
    let mut post = 0usize;
    while post < a.len() && post < b.len() && a[a.len() - 1 - post] == b[b.len() - 1 - post] {
        post += 1;
    }
    let (a, b) = (&a[..a.len() - post], &b[..b.len() - post]);
    if a.is_empty() || b.is_empty() {
        return MOVE_COST * (a.len() + b.len());
    }
    if a.len() > MAX_STRING_SIZE || b.len() > MAX_STRING_SIZE {
        return max_cost + 1;
    }

    // Prefer the shorter buffer.
    let (a, b) = if b.len() < a.len() { (b, a) } else { (a, b) };

    // Quick fail when a match is impossible.
    if (b.len() - a.len()) * MOVE_COST > max_cost {
        return max_cost + 1;
    }

    // Only one row of the full matrix is needed at a time.
    let mut row: Vec<usize> = (1..=a.len()).map(|i| i * MOVE_COST).collect();
    let mut result = 0usize;
    for (bindex, bchar) in b.iter().enumerate() {
        let mut distance = bindex * MOVE_COST;
        result = distance;
        let mut minimum = usize::MAX;
        for (index, achar) in a.iter().enumerate() {
            let substitute = distance + substitution_cost(*bchar, *achar);
            distance = row[index];
            let insert_delete = result.min(distance) + MOVE_COST;
            result = insert_delete.min(substitute);
            row[index] = result;
            minimum = minimum.min(result);
        }
        if minimum > max_cost {
            // Everything in this row is too big, so bail early.
            return max_cost + 1;
        }
    }
    result
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn entry_point_names_come_from_module_paths() {
        assert_eq!(
            resolve("markdown.extensions.toc", ""),
            Ok("toc".to_string())
        );
        assert_eq!(
            resolve("markdown.extensions.toc", "TocExtension"),
            Ok("toc".to_string())
        );
    }

    #[test]
    fn missing_modules_name_the_failing_prefix() {
        assert_eq!(
            resolve("a.b.c", ""),
            Err(Error::new("ModuleNotFoundError", "No module named 'a'"))
        );
        assert_eq!(
            resolve("markdown.util.x", ""),
            Err(Error::new(
                "ModuleNotFoundError",
                "No module named 'markdown.util.x'; 'markdown.util' is not a package"
            ))
        );
        assert_eq!(
            resolve("", ""),
            Err(Error::new("ValueError", "Empty module name"))
        );
    }

    #[test]
    fn missing_make_extension_suggests_a_name() {
        let err = resolve("markdown.core", "").unwrap_err();
        assert_eq!(
            err.message,
            "Failed to initiate extension 'markdown.core': module 'markdown.core' \
             has no attribute 'makeExtension'. Did you mean: 'Extension'?"
        );
        let err = resolve("markdown.util", "").unwrap_err();
        assert_eq!(
            err.message,
            "Failed to initiate extension 'markdown.util': module 'markdown.util' \
             has no attribute 'makeExtension'"
        );
    }

    #[test]
    fn non_extension_classes_are_rejected_by_their_defining_module() {
        assert_eq!(
            resolve("markdown", "Markdown"),
            Err(Error::new(
                "TypeError",
                "Extension \"markdown.core.Markdown\" must be of type: \
                 \"markdown.extensions.Extension\""
            ))
        );
    }

    #[test]
    fn the_base_class_has_no_extend_markdown() {
        assert_eq!(
            resolve("markdown", "Extension").unwrap_err().kind,
            "NotImplementedError"
        );
    }
}
