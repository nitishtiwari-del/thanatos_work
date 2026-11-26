//! Tools built on the forensic P3D debinarizer, plus the ACE arsenal helper.
//!
//! The debinarizer is an external binary shipped under `bin/`; when it is
//! absent these tools report that and stop, exactly as the originals did.

use std::collections::BTreeSet;
use std::path::{Path, PathBuf};
use std::process::Command;

use crate::py::argparse::{Nargs, Parser};
use crate::py::{fs, re, text};
use crate::Result;

/// The path the toolbox expects the forensic binary at.
pub fn debinarizer_path() -> PathBuf {
    crate::tools_root().join("bin").join("linux-x64").join("debinarizer")
}

/// Runs the debinarizer and returns its standard output, or `None` when it
/// could not be started.
fn run_debinarizer_info(binary: &Path, target: &Path, mode: &str) -> Option<String> {
    let output = Command::new(binary)
        .arg(fs::path_str(target))
        .arg(mode)
        .output()
        .ok()?;
    Some(String::from_utf8_lossy(&output.stdout).into_owned())
}

/// Vertex counts per level of detail, as reported by `-info`.
pub fn lod_vertex_counts(binary: &Path, target: &Path) -> Vec<(String, u64)> {
    if !fs::exists(binary) {
        return Vec::new();
    }
    let Some(stdout) = run_debinarizer_info(binary, target, "-info") else {
        return Vec::new();
    };
    let pattern = re::compile(r"-\s+([\d\.E\+\-]+):\s+(\d+)\s+pts");
    let mut out: Vec<(String, u64)> = Vec::new();
    for groups in re::findall_groups(&pattern, &stdout) {
        let key = groups[0].clone();
        let value = groups[1].parse::<u64>().unwrap_or(0);
        match out.iter_mut().find(|(k, _)| *k == key) {
            Some(slot) => slot.1 = value,
            None => out.push((key, value)),
        }
    }
    out
}

/// The VFS links a model refers to, as listed by `-info`.
pub fn vfs_links(binary: &Path, target: &Path) -> Vec<String> {
    if !fs::exists(binary) {
        return Vec::new();
    }
    let Some(stdout) = run_debinarizer_info(binary, target, "-info") else {
        return Vec::new();
    };
    let mut textures = Vec::new();
    let mut found_vfs = false;
    for line in stdout.lines() {
        if line.contains("[VFS Links]") {
            found_vfs = true;
            continue;
        }
        if found_vfs && text::strip(line).starts_with('-') {
            let texture = text::strip(&text::strip(line)[1..]).to_string();
            if !texture.is_empty() {
                textures.push(texture);
            }
        }
    }
    textures
}

/// The classification rules the asset classifier scores a model against.
const RULES: &[(&str, &[&str], &[&str], f64)] = &[
    (
        "uniform",
        &["face_hide", "hl_uniform", "unit_main"],
        &["proxy:.*person"],
        100.0,
    ),
    (
        "vest",
        &["vest_heavy", "vest_light", "pouch_"],
        &["proxy:.*vest"],
        80.0,
    ),
    (
        "helmet",
        &["helmet", "headgear", "nvg_"],
        &["proxy:.*helmet"],
        90.0,
    ),
    (
        "weapon",
        &["zasleh", "muzzle", "trigger", "magazine"],
        &["proxy:.*addon"],
        150.0,
    ),
];

/// Classifies a model by the named selections and proxies it contains.
pub fn classify_asset(p3d_path: &Path) -> String {
    let binary = debinarizer_path();
    if !fs::exists(&binary) {
        return "Unknown (Binary Missing)".to_string();
    }
    let Some(stdout) = run_debinarizer_info(&binary, p3d_path, "-info") else {
        return "Classification Error: debinarizer could not be started".to_string();
    };
    let output = stdout.to_lowercase();

    let mut best_category = "Generic Asset".to_string();
    let mut best_score = 0.0f64;
    for (name, patterns, proxies, weight) in RULES {
        let mut score = 0.0f64;
        for pattern in *patterns {
            if re::is_match(&re::compile(pattern), &output) {
                score += weight;
            }
        }
        for pattern in *proxies {
            if re::is_match(&re::compile(pattern), &output) {
                score += weight * 1.5;
            }
        }
        if score > best_score {
            best_score = score;
            best_category = (*name).to_string();
        }
    }
    text::capitalize(&best_category)
}

/// `asset_classifier.py`: prints the category of one model.
pub fn asset_classifier(args: &[String]) -> Result<i32> {
    let Some(target) = args.first() else {
        println!("Usage: asset_classifier.py <file.p3d>");
        return Ok(1);
    };
    let result = classify_asset(Path::new(target));
    println!("[*] Asset: {}", fs::basename(target));
    println!("[*] Classification: {result}");
    Ok(0)
}

/// Locates the debinarizer, falling back to one found on `PATH`.
pub fn debinarizer_binary() -> Option<String> {
    locate_binary()
}

/// Locates the debinarizer, falling back to one found on `PATH`.
fn locate_binary() -> Option<String> {
    let bundled = debinarizer_path();
    if fs::exists(&bundled) {
        return Some(fs::path_str(&bundled));
    }
    which("debinarizer")
}

/// A minimal `shutil.which` for executables on `PATH`.
pub fn which(program: &str) -> Option<String> {
    let path = std::env::var("PATH").ok()?;
    for directory in path.split(':') {
        let candidate = Path::new(directory).join(program);
        if candidate.metadata().map(|m| m.is_file()).unwrap_or(false) {
            return Some(fs::path_str(&candidate));
        }
    }
    None
}

/// `p3d_debinarizer.py`: a thin wrapper around the forensic binary.
pub fn p3d_debinarizer(args: &[String]) -> Result<i32> {
    let parser = Parser::new("p3d_debinarizer.py")
        .description("UKSFTA P3D Debinarizer Wrapper")
        .positional("input", Nargs::One, Some("Input file or directory"))
        .positional("output", Nargs::Optional, Some("Output file or directory"))
        .flag(&["-info"], Some("Show model info"))
        .flag(&["-map"], Some("Show binary structure map"))
        .flag(&["-r"], Some("Recursive directory processing"))
        .option(&["-rename"], Some("Rename texture/material paths"))
        .metavar("OLD NEW");
    let parsed = parser.parse(args)?;

    let Some(binary) = locate_binary() else {
        println!("[Error] P3D Debinarizer binary not found in bin/linux-x64/ or PATH.");
        return Ok(0);
    };

    let mut command = Command::new(&binary);
    command.arg(parsed.str_or_empty("input"));
    if let Some(output) = parsed.str("output") {
        command.arg(output);
    }
    if parsed.flag("info") {
        command.arg("-info");
    }
    if parsed.flag("map") {
        command.arg("-map");
    }
    if parsed.flag("r") {
        command.arg("-r");
    }
    let rename = parsed.list("rename");
    if rename.len() == 2 {
        command.arg("-rename").arg(&rename[0]).arg(&rename[1]);
    }
    let output = command.output()?;
    let stdout = String::from_utf8_lossy(&output.stdout);
    if !stdout.is_empty() {
        println!("{}", text::strip(&stdout));
    }
    let stderr = String::from_utf8_lossy(&output.stderr);
    if !stderr.is_empty() {
        eprintln!("{}", text::strip(&stderr));
    }
    Ok(0)
}

/// Structural metadata extracted from a model.
struct ModelInfo {
    mass: f64,
    lods: Vec<(String, u64)>,
    textures: BTreeSet<String>,
    selections: BTreeSet<String>,
    proxies: BTreeSet<String>,
}

/// Extracts a named `[Section]` from the debinarizer report.
fn extract_section(section: &str, blob: &str) -> BTreeSet<String> {
    let pattern = re::compile(&format!(
        r"{}(.*?)(?=\n\s*\[|$)",
        fancy_regex::escape(&format!("[{section}]"))
    ));
    let Some(found) = re::search(&pattern, blob) else {
        return BTreeSet::new();
    };
    let body = found.get(1).map(|m| m.as_str()).unwrap_or("");
    text::splitlines(text::strip(body))
        .into_iter()
        .filter(|line| text::strip(line).starts_with('-'))
        .map(|line| text::strip(&text::strip(&line)[1..]).to_string())
        .collect()
}

/// Parses the structural report of one model.
fn parse_p3d_info(path: &Path) -> Option<ModelInfo> {
    let binary = debinarizer_path();
    if !fs::exists(&binary) {
        return None;
    }
    let stdout = run_debinarizer_info(&binary, path, "-info")?;
    let mass = re::search(&re::compile(r"Mass:\s+([\d\.]+)"), &stdout)
        .and_then(|c| c.get(1).map(|m| m.as_str().to_string()))
        .and_then(|t| t.parse::<f64>().ok())
        .unwrap_or(0.0);
    let mut lods: Vec<(String, u64)> = Vec::new();
    for groups in re::findall_groups(&re::compile(r"-\s+([\d\.E\+\-]+):\s+(\d+)\s+pts"), &stdout) {
        let key = groups[0].clone();
        let value = groups[1].parse::<u64>().unwrap_or(0);
        match lods.iter_mut().find(|(k, _)| *k == key) {
            Some(slot) => slot.1 = value,
            None => lods.push((key, value)),
        }
    }
    Some(ModelInfo {
        mass,
        lods,
        textures: extract_section("VFS Links", &stdout),
        selections: extract_section("Named Selections", &stdout),
        proxies: extract_section("Proxies", &stdout),
    })
}

fn print_structural_diff(label: &str, before: &BTreeSet<String>, after: &BTreeSet<String>) {
    let added: Vec<&String> = after.difference(before).collect();
    let removed: Vec<&String> = before.difference(after).collect();
    println!("\n  [{label}]");
    if added.is_empty() && removed.is_empty() {
        println!("    ✅ Identical");
        return;
    }
    for item in removed {
        println!("    ➖ {item}");
    }
    for item in added {
        println!("    ➕ {item}");
    }
}

/// `model_diff.py`: compares the structure of two models.
pub fn model_diff(args: &[String]) -> Result<i32> {
    if args.len() < 2 {
        println!("Usage: model_diff.py <file_a.p3d> <file_b.p3d>");
        return Ok(1);
    }
    let (path_a, path_b) = (Path::new(&args[0]), Path::new(&args[1]));
    let (Some(info_a), Some(info_b)) = (parse_p3d_info(path_a), parse_p3d_info(path_b)) else {
        println!("❌ Error: Failed to parse one or both assets.");
        return Ok(0);
    };

    println!(
        "\n🔍 [Asset Comparison] {} vs {}",
        fs::basename(&args[0]),
        fs::basename(&args[1])
    );
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let delta = info_b.mass - info_a.mass;
    let status = if delta.abs() > 0.01 {
        "CHANGED"
    } else {
        "IDENTICAL"
    };
    println!(
        "  Mass: {:.2} -> {:.2} ({status})",
        info_a.mass, info_b.mass
    );

    let mut keys: Vec<String> = info_a
        .lods
        .iter()
        .map(|(k, _)| k.clone())
        .chain(info_b.lods.iter().map(|(k, _)| k.clone()))
        .collect::<BTreeSet<String>>()
        .into_iter()
        .collect();
    keys.sort_by(|a, b| {
        let fa = a.parse::<f64>().unwrap_or(0.0);
        let fb = b.parse::<f64>().unwrap_or(0.0);
        fa.total_cmp(&fb)
    });

    println!("\n  [LOD Integrity]");
    for key in &keys {
        let va = info_a
            .lods
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| *v)
            .unwrap_or(0);
        let vb = info_b
            .lods
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, v)| *v)
            .unwrap_or(0);
        let marker = if va == 0 {
            "➕"
        } else if vb == 0 {
            "➖"
        } else if va != vb {
            "⚡"
        } else {
            " "
        };
        println!(
            "    {marker} LOD {} | Vertices: {} -> {}",
            text::ljust(key, 10),
            text::rjust(&va.to_string(), 6),
            text::ljust(&vb.to_string(), 6)
        );
    }

    print_structural_diff("VFS Links", &info_a.textures, &info_b.textures);
    print_structural_diff("Named Selections", &info_a.selections, &info_b.selections);
    print_structural_diff("Proxies", &info_a.proxies, &info_b.proxies);
    println!("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    Ok(0)
}

/// `rebin_guard.py`: checks a model is ready for binarization.
pub fn rebin_guard(args: &[String]) -> Result<i32> {
    let Some(target) = args.first() else {
        println!("Usage: rebin_guard.py <file.p3d>");
        return Ok(1);
    };
    let binary = debinarizer_path();
    if !fs::exists(&binary) {
        // The original returns the "binary missing" marker, which is truthy,
        // so the guard succeeds silently.
        return Ok(0);
    }
    let path = Path::new(target);
    println!(
        "\n[*] Checking Binarization Readiness: {}",
        fs::basename(target)
    );
    if let Some(stdout) = run_debinarizer_info(&binary, path, "-audit-lods") {
        if stdout.contains("MISSING GEOMETRY") {
            println!("  ❌ FAIL: Missing Geometry LOD (Server crash risk).");
            return Ok(1);
        }
        if stdout.contains("MISSING SHADOW") {
            println!("  ⚠️  WARN: Missing Shadow Volume (Client visual artifact).");
        }
    }
    if let Some(stdout) = run_debinarizer_info(&binary, path, "-info") {
        if let Some(found) = re::search(&re::compile(r"(?i)[a-z]:\\"), &stdout) {
            println!(
                "  ❌ FAIL: Non-normalized path detected: {}",
                found.get(0).map(|m| m.as_str()).unwrap_or("")
            );
            return Ok(1);
        }
    }
    println!("  ✅ PASS: Asset is ready for binarization.");
    Ok(0)
}

/// `proxy_manager.py`: lists or reports on the proxies inside a model.
pub fn proxy_manager(args: &[String]) -> Result<i32> {
    let parser = Parser::new("proxy_manager.py")
        .description("UKSFTA Proxy Manager")
        .positional("file", Nargs::One, Some("Path to P3D file"))
        .positional("action", Nargs::One, Some("Action to perform"))
        .choices(&["list", "sanitize", "inject"])
        .option(&["--proxy"], Some("Proxy model name (for injection)"))
        .option(&["--pos"], Some("Position [x,y,z] (for injection)"));
    let parsed = parser.parse(args)?;

    let action = parsed.str_or_empty("action");
    let proxy = parsed.str("proxy");
    let position = parsed.str("pos");
    if action == "inject" && !(proxy.is_some() && position.is_some()) {
        println!("❌ Error: --proxy and --pos required for injection.");
        return Ok(1);
    }

    let file = parsed.str_or_empty("file");
    let binary = debinarizer_path();
    if !fs::exists(&binary) {
        println!("❌ Error: Forensic binary missing.");
        return Ok(0);
    }

    let name = fs::basename(&file);
    match action.as_str() {
        "list" => {
            let stdout = run_debinarizer_info(&binary, Path::new(&file), "-info").unwrap_or_default();
            let proxies = extract_section("Proxies", &stdout);
            if proxies.is_empty() {
                println!("\n[*] No proxies found in {name}.");
            } else {
                println!("\n[*] Proxies in {name}:");
                for line in proxies {
                    println!("  - {line}");
                }
            }
        }
        "sanitize" => {
            println!("[*] Sanitizing orphaned proxies in {name}...");
            println!("  ⚠️  Sanitization requires full P3D write support (Planned).");
        }
        _ => {
            println!(
                "[*] Injecting proxy '{}' at {} in {name}...",
                proxy.unwrap_or_default(),
                position.unwrap_or_default()
            );
            println!("  ⚠️  Injection requires full P3D write support (Planned).");
        }
    }
    Ok(0)
}

/// `ace_arsenal_helper.py`: derives ACE arsenal variant groups from a config.
pub fn ace_arsenal_helper(args: &[String]) -> Result<i32> {
    let Some(target) = args.first() else {
        println!("Usage: ace_arsenal_helper.py <config.cpp>");
        return Ok(1);
    };
    let path = fs::py_path(target);
    if !fs::exists(&path) {
        println!("❌ File not found: {target}");
        return Ok(0);
    }
    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    println!("\n🎒 [ACE Arsenal Helper] Processing: {}", fs::path_name(&path));
    println!("{separator}");

    let content = match fs::read_text_lossy(&path) {
        Ok(content) => content,
        Err(err) => {
            println!("❌ Error reading file: {err}");
            return Ok(0);
        }
    };

    let pattern = re::compile(r"(?i)class\s+([a-zA-Z0-9_]+)\s*:\s*([a-zA-Z0-9_]+)");
    let mut hierarchy: Vec<(String, Vec<String>)> = Vec::new();
    for groups in re::findall_groups(&pattern, &content) {
        let (child, parent) = (groups[0].clone(), groups[1].clone());
        match hierarchy.iter_mut().find(|(p, _)| *p == parent) {
            Some(slot) => slot.1.push(child),
            None => hierarchy.push((parent, vec![child])),
        }
    }

    let ignored = [
        "Vest_Camo_Base",
        "H_HelmetB",
        "B_Soldier_F",
        "Uniform_Base",
        "ItemCore",
        "VestItem",
    ];
    let groups: Vec<&(String, Vec<String>)> = hierarchy
        .iter()
        .filter(|(parent, children)| !ignored.contains(&parent.as_str()) && children.len() > 1)
        .collect();

    if groups.is_empty() {
        println!("  ℹ️  No variant groups detected.");
        return Ok(0);
    }

    let mut output: Vec<String> = vec!["\nclass ACE_Arsenal_Config {".to_string()];
    for (parent, children) in &groups {
        output.push(format!("    class Group_{parent} {{"));
        output.push(format!("        base = \"{parent}\";"));
        let variants: Vec<String> = children.iter().map(|c| format!("\"{c}\"")).collect();
        output.push(format!("        variants[] = {{{}}};", variants.join(", ")));
        output.push("    };".to_string());
    }
    output.push("};\n".to_string());
    println!("{}", output.join("\n"));
    println!("{separator}");
    println!(
        "✨ ACE Extended Arsenal config generated for {} groups.",
        groups.len()
    );
    Ok(0)
}
