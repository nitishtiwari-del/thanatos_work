//! `asset_classifier.py`: names a model after the features its debinarised
//! text shows.

use crate::py::{fs, pyregex};
use crate::tools::outln;

/// One category's tell-tale patterns and how strongly each one counts.
struct Rule {
    patterns: &'static [&'static str],
    proxies: &'static [&'static str],
    weight: i64,
}

/// The classification rules, in the order the original scores them.
fn rules() -> Vec<(&'static str, Rule)> {
    vec![
        (
            "uniform",
            Rule {
                patterns: &[r"face_hide", r"hl_uniform", r"unit_main"],
                proxies: &[r"proxy:.*person"],
                weight: 100,
            },
        ),
        (
            "vest",
            Rule {
                patterns: &[r"vest_heavy", r"vest_light", r"pouch_"],
                proxies: &[r"proxy:.*vest"],
                weight: 80,
            },
        ),
        (
            "helmet",
            Rule {
                patterns: &[r"helmet", r"headgear", r"nvg_"],
                proxies: &[r"proxy:.*helmet"],
                weight: 90,
            },
        ),
        (
            "weapon",
            Rule {
                patterns: &[r"zasleh", r"muzzle", r"trigger", r"magazine"],
                proxies: &[r"proxy:.*addon"],
                weight: 150,
            },
        ),
    ]
}

/// `classify_asset`: the category a model belongs to, or a note that the
/// debinarizer that would tell is missing.
pub fn classify_asset(p3d_path: &str) -> String {
    let debinarizer =
        fs::join_all(&[&crate::tools::tools_root(), "bin", "linux-x64", "debinarizer"]);
    if !fs::exists(&debinarizer) {
        return "Unknown (Binary Missing)".to_string();
    }

    // The debinarizer's text output is scored against every rule.
    let flags = pyregex::Flags::default();
    let output = match crate::py::proc::run_capture(
        &[&debinarizer, p3d_path, "-info"],
        None,
        Some(15.0),
        true,
    ) {
        Ok(out) => out.stdout.to_lowercase(),
        // The original reports the failed run as a classification error.
        Err(e) => return format!("Classification Error: {e}"),
    };

    let mut best_cat = "Generic Asset".to_string();
    let mut best_score = 0.0f64;
    for (cat, rule) in rules() {
        let mut score = 0.0f64;
        for p in rule.patterns {
            if let Ok(re) = pyregex::compile(p, flags) {
                if re.is_match(&output) {
                    score += rule.weight as f64;
                }
            }
        }
        for p in rule.proxies {
            if let Ok(re) = pyregex::compile(p, flags) {
                if re.is_match(&output) {
                    score += rule.weight as f64 * 1.5;
                }
            }
        }
        if score > best_score {
            best_score = score;
            best_cat = cat.to_string();
        }
    }

    crate::py::text::capitalize(&best_cat)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: asset_classifier.py <file.p3d>");
        return 1;
    }
    let p3d = &argv[0];
    let result = classify_asset(p3d);
    outln(&format!("[*] Asset: {}", fs::basename(p3d)));
    outln(&format!("[*] Classification: {result}"));
    0
}
