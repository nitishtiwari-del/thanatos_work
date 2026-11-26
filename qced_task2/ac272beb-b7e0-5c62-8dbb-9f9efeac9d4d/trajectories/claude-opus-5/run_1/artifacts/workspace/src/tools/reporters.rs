//! Read-only reporters: the security, performance, signing-key, weight and
//! size scans.

use std::fs as stdfs;
use std::io::Write;
use std::path::Path;

use crate::py::{fs, num, re, text};
use crate::Result;

/// Renders a byte count the way the toolbox's shared helper does.
pub fn format_size(size_bytes: u64) -> String {
    if size_bytes == 0 {
        return "0 B".to_string();
    }
    let names = ["B", "KB", "MB", "GB", "TB"];
    let index = ((size_bytes as f64).ln() / 1024f64.ln()).floor() as i64;
    let power = 1024f64.powi(index as i32);
    let scaled = num::round_digits(size_bytes as f64 / power, 2);
    let unit = names
        .get(index.max(0) as usize)
        .copied()
        .unwrap_or("TB");
    format!("{} {unit}", num::repr_float(scaled))
}

/// The secret patterns the guardian scan looks for, in declaration order.
const SECRET_PATTERNS: &[(&str, &str)] = &[
    (
        "Discord Webhook",
        r"https://discord\.com/api/webhooks/\d+/[A-Za-z0-9_-]+",
    ),
    ("GitHub Token", r"gh[p|o|u|s|r]_[A-Za-z0-9_]{36,255}"),
    ("Private Key", r"-----BEGIN [A-Z ]+ PRIVATE KEY-----"),
    (
        "Generic Token",
        r#"(?i)(api[_-]key|secret|password|token)\s*[:=]\s*['"][A-Za-z0-9_-]{16,}['"]"#,
    ),
];

/// `security_auditor.py`: scans a project for committed secrets.
pub fn security_auditor(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: security_auditor.py <project_path>");
        return Ok(1);
    };
    println!("[SECURITY] Guardian Scan: {}", fs::basename(project));
    let root = fs::py_path(project);
    let mut leaks: Vec<String> = Vec::new();

    let env_file = fs::py_join(&root, ".env");
    if fs::exists(&env_file) {
        let gitignore = fs::py_join(&root, ".gitignore");
        let ignored = fs::exists(&gitignore)
            && fs::read_text(&gitignore)
                .map(|t| t.contains(".env"))
                .unwrap_or(false);
        if !ignored {
            leaks.push("CRITICAL: .env file found and NOT ignored in .gitignore".to_string());
        }
    }

    let extensions = [
        ".cpp", ".hpp", ".sqf", ".py", ".sh", ".yml", ".json", ".xml",
    ];
    let patterns: Vec<(&str, fancy_regex::Regex)> = SECRET_PATTERNS
        .iter()
        .map(|(label, pattern)| (*label, re::compile(pattern)))
        .collect();

    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in item.files {
            let path = fs::py_join(&item.root, &name);
            if !extensions.contains(&fs::path_suffix(&path).to_lowercase().as_str()) {
                continue;
            }
            let Ok(content) = fs::read_text_lossy(&path) else {
                continue;
            };
            for (label, pattern) in &patterns {
                if re::is_match(pattern, &content) {
                    let shown = fs::relative_to(&path, &root)
                        .map(|p| fs::path_str(&p))
                        .unwrap_or_else(|| fs::path_str(&path));
                    leaks.push(format!("LEAK: {label} detected in {shown}"));
                }
            }
        }
    }

    if leaks.is_empty() {
        println!("  [OK] No secrets detected. Repository is clean.");
    } else {
        println!("  [!] Security risks identified!");
        for leak in &leaks {
            println!("     - {leak}");
        }
    }
    Ok(0)
}

/// `performance_auditor.py`: flags oversized and badly named textures.
pub fn performance_auditor(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: performance_auditor.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!("⚡ Performance Audit: {}", fs::path_name(&root));

    let mut issues: Vec<String> = Vec::new();
    let suffixes = ["_ca", "_co", "_no", "_smdi", "_nohq", "_as", "_ads"];
    for paa in fs::rglob(&root, "*.paa") {
        if fs::path_str(&paa).contains(".hemttout") {
            continue;
        }
        let size = stdfs::metadata(&paa)?.len();
        let size_mb = size as f64 / (1024.0 * 1024.0);
        let name = fs::path_name(&paa);
        if size_mb > 10.0 {
            issues.push(format!(
                "[bold yellow]⚠️  OVERSIZED[/] : {name} ({size_mb:.2} MB)"
            ));
        }
        let stem = fs::path_stem(&paa).to_lowercase();
        if !suffixes.iter().any(|s| stem.contains(s)) {
            issues.push(format!(
                "[dim]ℹ️  NAMING   [/] : {name} (Missing Arma suffix like _co or _ca)"
            ));
        }
    }

    if issues.is_empty() {
        println!("  ✅ No critical asset performance issues found.");
    } else {
        issues.sort();
        for issue in &issues {
            println!("  {issue}");
        }
    }
    Ok(0)
}

/// `key_auditor.py`: checks the unit's public signing keys.
pub fn key_auditor(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: audit_keys.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!("🔑 Auditing Keys for: {}", fs::path_name(&root));

    let keys_dir = fs::py_join(&root, "keys");
    if !fs::exists(&keys_dir) {
        println!("  i No keys directory found.");
        return Ok(0);
    }

    let official = ["uksfta.bikey", "uksfta_v1.bikey"];
    let mut rogue: Vec<String> = Vec::new();
    let mut found_official = false;
    for key in fs::glob(&keys_dir, "*.bikey") {
        let name = fs::path_name(&key);
        if official.contains(&name.to_lowercase().as_str()) {
            found_official = true;
        } else {
            rogue.push(name);
        }
    }

    if found_official {
        println!("  [bold green]✅ OK[/] : Official UKSFTA key found.");
    } else {
        println!("  [bold red]❌ CRITICAL[/] : Missing official UKSFTA public key!");
    }
    if !rogue.is_empty() {
        println!("  [bold yellow]⚠️  WARNING[/] : Rogue public keys detected (remove these!):");
        for name in &rogue {
            println!("     - {name}");
        }
    }
    Ok(0)
}

/// The vertex limit above which a model is reported as high-poly.
const POLY_LIMIT_LOD0: u64 = 25000;
/// The size in megabytes above which a texture is reported as heavy.
const TEXTURE_LIMIT_MB: f64 = 15.0;

/// `weight_reporter.py`: reports heavy models and textures.
pub fn weight_reporter(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: weight_reporter.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!("\n📊 [Performance Analytics] {}", fs::path_name(&root));
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let debinarizer = crate::tools::p3d::debinarizer_path();
    let mut heavy_models: Vec<(String, u64)> = Vec::new();
    let mut heavy_textures: Vec<(String, f64)> = Vec::new();

    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in item.files {
            let path = fs::py_join(&item.root, &name);
            if name.ends_with(".p3d") {
                let lods = crate::tools::p3d::lod_vertex_counts(&debinarizer, &path);
                let vertices = lods
                    .iter()
                    .find(|(k, _)| k == "0.0")
                    .or_else(|| lods.iter().find(|(k, _)| k == "1.0"))
                    .map(|(_, v)| *v)
                    .unwrap_or(0);
                if vertices > POLY_LIMIT_LOD0 {
                    heavy_models.push((name.clone(), vertices));
                }
            }
            if name.ends_with(".paa") {
                let size_mb = stdfs::metadata(&path)?.len() as f64 / (1024.0 * 1024.0);
                if size_mb > TEXTURE_LIMIT_MB {
                    heavy_textures.push((name.clone(), size_mb));
                }
            }
        }
    }

    if heavy_models.is_empty() && heavy_textures.is_empty() {
        println!("  ✅ PASS: No significant performance bottlenecks detected.");
        return Ok(0);
    }

    if !heavy_models.is_empty() {
        println!("\n  [⚠️  High-Poly Warning] (> {POLY_LIMIT_LOD0} verts)");
        heavy_models.sort_by(|a, b| b.1.cmp(&a.1));
        for (name, vertices) in &heavy_models {
            println!(
                "    - {} | {} Vertices",
                text::ljust(name, 30),
                text::rjust(&vertices.to_string(), 6)
            );
        }
    }
    if !heavy_textures.is_empty() {
        println!(
            "\n  [⚠️  Large Texture Warning] (> {} MB)",
            num::repr_float(TEXTURE_LIMIT_MB)
        );
        heavy_textures.sort_by(|a, b| b.1.total_cmp(&a.1));
        for (name, size) in &heavy_textures {
            println!(
                "    - {} | {} MB",
                text::ljust(name, 30),
                text::rjust(&format!("{size:.2}"), 6)
            );
        }
    }
    println!("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    Ok(0)
}

/// `size_reporter.py`: summarises the built mod size, with a CI step summary.
pub fn size_reporter(_args: &[String]) -> Result<i32> {
    let build_dir = Path::new(".hemttout/build");
    if !fs::exists(build_dir) {
        println!("No build directory found.");
        return Ok(0);
    }

    println!("📊 Mod Size Report");
    println!("===================");

    let mut total: u64 = 0;
    let mut files: Vec<(String, u64)> = Vec::new();
    for item in fs::walk(build_dir) {
        let dir = fs::path_str(&item.root);
        for name in item.files {
            let joined = fs::join(&dir, &name);
            let path = Path::new(&joined);
            if path
                .symlink_metadata()
                .map(|m| m.is_symlink())
                .unwrap_or(false)
            {
                continue;
            }
            let size = stdfs::metadata(path)?.len();
            total += size;
            files.push((joined, size));
        }
    }

    let mut pbos: Vec<(String, u64)> = Vec::new();
    for (path, size) in &files {
        if path.ends_with(".pbo") {
            let name = fs::basename(path);
            match pbos.iter_mut().find(|(n, _)| *n == name) {
                Some(slot) => slot.1 = *size,
                None => pbos.push((name, *size)),
            }
        }
    }

    println!("\n📦 Total Size: {}", format_size(total));
    println!("🧩 PBO Count:  {}", pbos.len());
    println!("\nLargest Components:");
    pbos.sort_by(|a, b| b.1.cmp(&a.1));
    for (name, size) in pbos.iter().take(10) {
        println!("  - {} {}", text::ljust(name, 30), format_size(*size));
    }

    if let Ok(summary) = std::env::var("GITHUB_STEP_SUMMARY") {
        let mut file = stdfs::OpenOptions::new()
            .create(true)
            .append(true)
            .open(summary)?;
        writeln!(file, "### 📊 Mod Size Report\n")?;
        writeln!(file, "**Total Size:** `{}`  ", format_size(total))?;
        writeln!(file, "**PBO Count:** `{}`  \n", pbos.len())?;
        writeln!(file, "| PBO Name | Size |")?;
        writeln!(file, "| :--- | :---: |")?;
        for (name, size) in &pbos {
            writeln!(file, "| {name} | {} |", format_size(*size))?;
        }
    }
    Ok(0)
}
