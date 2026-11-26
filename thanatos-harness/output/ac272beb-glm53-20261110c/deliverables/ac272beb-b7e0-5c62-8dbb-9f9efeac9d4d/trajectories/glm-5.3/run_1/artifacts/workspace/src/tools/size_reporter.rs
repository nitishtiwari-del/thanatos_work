//! `size_reporter.py`: measures the build output and reports its largest
//! components, plus a step summary when a CI asks for one.

use crate::py::{fs, pynum};
use crate::tools::outln;

/// Every file's size below `start_path`, with symlinks skipped.
fn get_size(start_path: &str) -> (u64, Vec<(String, u64)>) {
    let mut total_size = 0u64;
    let mut file_sizes: Vec<(String, u64)> = Vec::new();
    for item in fs::walk(start_path) {
        for f in &item.files {
            let fp = fs::join(&item.root, f);
            if fs::is_link(&fp) {
                continue;
            }
            if let Ok(size) = fs::getsize(&fp) {
                total_size += size;
                file_sizes.push((fp, size));
            }
        }
    }
    (total_size, file_sizes)
}

/// `format_size`: the size and the unit it rounds to.
fn format_size(size_bytes: u64) -> String {
    if size_bytes == 0 {
        return "0 B".to_string();
    }
    let size_name = ["B", "KB", "MB", "GB", "TB"];
    // `math.log(x, base)` is `log(x) / log(base)`.
    let log = (size_bytes as f64).ln() / 1024f64.ln();
    let i = log.floor() as usize;
    let p = 1024f64.powi(i as i32);
    let s = pynum::round_f(size_bytes as f64 / p, 2);
    format!("{} {}", pynum::repr_float(s), size_name[i])
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    let build_dir = fs::PyPath::new(".hemttout/build");
    if !build_dir.exists() {
        outln("No build directory found.");
        return 0;
    }

    outln("📊 Mod Size Report");
    outln("===================");

    let (total_size, files) = get_size(build_dir.as_str());

    // Group by PBO; every other file is reported separately.
    let mut pbos: Vec<(String, u64)> = Vec::new();
    let mut other_files: Vec<(String, u64)> = Vec::new();

    for (f, s) in &files {
        if f.ends_with(".pbo") {
            let name = fs::basename(f);
            match pbos.iter_mut().find(|(n, _)| n == &name) {
                Some(entry) => entry.1 = *s,
                None => pbos.push((name, *s)),
            }
        } else {
            other_files.push((f.clone(), *s));
        }
    }
    let _ = &other_files;

    outln(&format!("\n📦 Total Size: {}", format_size(total_size)));
    outln(&format!("🧩 PBO Count:  {}", pbos.len()));

    outln("\nLargest Components:");
    let mut sorted_pbos = pbos.clone();
    sorted_pbos.sort_by(|a, b| b.1.cmp(&a.1));
    for (name, size) in sorted_pbos.iter().take(10) {
        outln(&format!("  - {} {}", pynum::pad(name.clone(), 30, true, ' '), format_size(*size)));
    }

    // A CI's step summary, when the job asks for one.
    if let Ok(summary) = std::env::var("GITHUB_STEP_SUMMARY") {
        let mut text = String::new();
        text.push_str("### 📊 Mod Size Report\n\n");
        text.push_str(&format!("**Total Size:** `{}`  \n", format_size(total_size)));
        text.push_str(&format!("**PBO Count:** `{}`  \n\n", pbos.len()));
        text.push_str("| PBO Name | Size |\n");
        text.push_str("| :--- | :---: |\n");
        for (name, size) in &sorted_pbos {
            text.push_str(&format!("| {name} | {} |\n", format_size(*size)));
        }
        if let Err(e) = fs::append_text(&summary, &text) {
            crate::tools::crash(&e.to_string());
        }
    }
    0
}
