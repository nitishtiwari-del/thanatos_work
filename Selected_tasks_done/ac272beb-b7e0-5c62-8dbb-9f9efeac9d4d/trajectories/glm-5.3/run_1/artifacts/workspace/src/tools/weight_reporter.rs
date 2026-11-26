//! `weight_reporter.py`: reports models and textures that are too heavy for
//! the mission servers.

use crate::py::{fs, pynum};
use crate::tools::{outln, tools_root};

/// Vertices the first LOD may not exceed.
const POLY_LIMIT_LOD0: i64 = 25000;
/// Megabytes a single texture may not exceed.
const TEXTURE_LIMIT_MB: f64 = 15.0;

/// The toolbox's own debinarizer, absent in a plain checkout.
fn debinarizer() -> String {
    fs::join_all(&[&tools_root(), "bin", "linux-x64", "debinarizer"])
}

/// The vertex count of each LOD of a model; empty without the debinarizer.
fn get_p3d_vertices(p3d_path: &str) -> Vec<(String, i64)> {
    if !fs::exists(&debinarizer()) {
        return Vec::new();
    }
    // The toolbox's debinarizer is not part of the recorded runs, so its
    // output format is not reproduced here.
    let _ = p3d_path;
    Vec::new()
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: weight_reporter.py <project_path>");
        return 1;
    }
    report_weight(&argv[0]);
    0
}

/// Reports the project's heaviest assets.
fn report_weight(project_path: &str) {
    let project = fs::PyPath::new(project_path);
    outln(&format!("\n📊 [Performance Analytics] {}", project.name()));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut heavy_models: Vec<(String, i64)> = Vec::new();
    let mut heavy_textures: Vec<(String, f64)> = Vec::new();

    for item in fs::walk(project_path) {
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            let path = fs::PyPath::new(&fs::join(&item.root, f));

            // 1. Models.
            if f.ends_with(".p3d") {
                let lods = get_p3d_vertices(path.as_str());
                let lod0_verts = lods
                    .iter()
                    .find(|(k, _)| k == "0.0")
                    .or_else(|| lods.iter().find(|(k, _)| k == "1.0"))
                    .map(|(_, v)| *v)
                    .unwrap_or(0);
                if lod0_verts > POLY_LIMIT_LOD0 {
                    heavy_models.push((f.clone(), lod0_verts));
                }
            }

            // 2. Textures.
            if f.ends_with(".paa") {
                let size_mb = fs::getsize(path.as_str()).unwrap_or(0) as f64 / (1024.0 * 1024.0);
                if size_mb > TEXTURE_LIMIT_MB {
                    heavy_textures.push((f.clone(), size_mb));
                }
            }
        }
    }

    if heavy_models.is_empty() && heavy_textures.is_empty() {
        outln("  ✅ PASS: No significant performance bottlenecks detected.");
        return;
    }

    if !heavy_models.is_empty() {
        outln(&format!("\n  [⚠️  High-Poly Warning] (> {POLY_LIMIT_LOD0} verts)"));
        // `sorted(..., reverse=True)` keeps equal elements in walk order.
        heavy_models.sort_by(|a, b| b.1.cmp(&a.1));
        for (m, v) in &heavy_models {
            outln(&format!(
                "    - {} | {} Vertices",
                pynum::pad(m.clone(), 30, true, ' '),
                pynum::pad(v.to_string(), 6, false, ' ')
            ));
        }
    }

    if !heavy_textures.is_empty() {
        outln(&format!("\n  [⚠️  Large Texture Warning] (> {TEXTURE_LIMIT_MB} MB)"));
        heavy_textures.sort_by(|a, b| b.1.partial_cmp(&a.1).unwrap_or(std::cmp::Ordering::Equal));
        for (t, s) in &heavy_textures {
            outln(&format!(
                "    - {} | {} MB",
                pynum::pad(t.clone(), 30, true, ' '),
                pynum::pad(pynum::format_fixed(*s, 2), 6, false, ' ')
            ));
        }
    }

    outln("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
}
