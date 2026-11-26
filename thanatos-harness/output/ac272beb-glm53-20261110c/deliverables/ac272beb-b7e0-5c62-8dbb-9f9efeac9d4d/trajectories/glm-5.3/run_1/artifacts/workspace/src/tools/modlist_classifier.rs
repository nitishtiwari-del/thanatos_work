//! `modlist_classifier.py`: classifies every mod of a launcher preset or
//! mod sources file by which side of the server it belongs to.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::{fs, json, pyregex};
use crate::tools::outln;

use crate::tools::mod_classifier::classify_mod;

/// `get_mod_data_from_html`: the mod ids an Arma 3 preset carries, with their
/// names.
fn get_mod_data_from_html(file_path: &str) -> Vec<(String, String)> {
    if !fs::exists(file_path) {
        return Vec::new();
    }
    // The original opens with `errors='ignore'`, which drops broken bytes.
    let Ok(content) = fs::read_text_ignore(file_path) else {
        return Vec::new();
    };

    // Arma 3 presets carry the display name and the workshop link in a row.
    let entry_re = pyregex::compile(
        r#"<tr data-type="ModContainer">.*?<td name="displayName">(.*?)</td>.*?id=(\d{8,})"#,
        pyregex::Flags { dot_all: true, ..pyregex::Flags::default() },
    )
    .expect("static pattern");

    // An id keeps its first name, as `mods[mid] = name` never overwrites.
    let mut mods: Vec<(String, String)> = Vec::new();
    for m in entry_re.find_iter(&content) {
        let name = m.group(1).map(str::to_string).unwrap_or_default();
        let mid = m.group(2).map(str::to_string).unwrap_or_default();
        if !mods.iter().any(|(k, _)| k == &mid) {
            mods.push((mid, name));
        }
    }

    // Fallback: raw ids, as `mod_sources.txt` and other formats carry them.
    if mods.is_empty() {
        let id_re =
            pyregex::compile(r"(?:id=)?(\d{8,})", pyregex::Flags::default())
                .expect("static pattern");
        for m in id_re.find_iter(&content) {
            let mid = m.group(1).map(str::to_string).unwrap_or_default();
            if !mods.iter().any(|(k, _)| k == &mid) {
                mods.push((mid.clone(), format!("Mod {mid}")));
            }
        }
    }
    mods
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("modlist_classifier.py", Some("UKSFTA Modlist Classifier"), true);
    parser.add_positional(
        "file",
        Nargs::Optional,
        None,
        Some("mod_sources.txt"),
        Some("Path to modlist HTML or mod_sources.txt"),
    );
    parser.add_store_true(&["--json"], Some("Output results as JSON"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let input_file = args.str("file").unwrap_or("mod_sources.txt").to_string();
    if !fs::exists(&input_file) {
        outln(&format!("Error: {input_file} not found."));
        return 0;
    }

    let mod_data = get_mod_data_from_html(&input_file);
    if mod_data.is_empty() {
        outln("No Workshop IDs found in file.");
        return 0;
    }

    outln(&format!("Classifying {} mods...", mod_data.len()));
    let mut results: Vec<json::Value> = Vec::new();
    for (mid, _) in &mod_data {
        // A mod that cannot be fetched is skipped, as `if res` does.
        if let Some(res) = classify_mod(mid) {
            results.push(res);
        }
    }

    if args.flag("json") {
        outln(&json::dumps_indent(&json::Value::arr(results), 2));
        return 0;
    }

    // `sorted(results, key=lambda x: x['result'])`: by the verdict text.
    let mut sorted = results.clone();
    sorted.sort_by(|a, b| {
        let ka = a.get("result").and_then(|v| v.as_str()).unwrap_or("");
        let kb = b.get("result").and_then(|v| v.as_str()).unwrap_or("");
        ka.cmp(kb)
    });
    for r in &sorted {
        let result = r.get("result").and_then(|v| v.as_str()).unwrap_or("");
        let confidence = r.get("confidence").and_then(|v| v.as_f64()).unwrap_or(0.0);
        let title = r.get("title").and_then(|v| v.as_str()).unwrap_or("");
        outln(&format!(
            "{} | {}% | {}",
            crate::py::pynum::pad(result.to_string(), 12, true, ' '),
            crate::py::pynum::pad(crate::py::pynum::repr_float(confidence), 5, false, ' '),
            title
        ));
    }
    0
}
