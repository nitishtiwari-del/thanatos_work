//! Workspace scanners: the asset catalog, the unit manifest, the launcher
//! preset, the dependency graph, the compliance audit and the API manual.

use std::collections::{BTreeMap, BTreeSet};
use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::time::UNIX_EPOCH;

use crate::py::argparse::Parser;
use crate::py::json::Json;
use crate::py::{fs, re, text};
use crate::Result;

/// The workspace directory that holds the unit's projects next to the toolbox.
fn workspace_dir() -> PathBuf {
    let parent = crate::tools_root()
        .parent()
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("/"));
    parent
}

/// The workspace directory with symbolic links resolved.
fn workspace_dir_resolved() -> PathBuf {
    let dir = workspace_dir();
    stdfs::canonicalize(&dir).unwrap_or(dir)
}

/// The `UKSFTA-*` directories of the workspace, in listing order.
fn unit_projects(root: &Path) -> Vec<PathBuf> {
    fs::scandir(root)
        .unwrap_or_default()
        .into_iter()
        .filter(|entry| entry.is_dir() && entry.name.starts_with("UKSFTA-"))
        .map(|entry| entry.path)
        .collect()
}

/// A timestamp formatted the way `datetime.strftime` would render it.
fn now_timestamp(format_date_only: bool) -> String {
    let seconds = std::time::SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs() as i64)
        .unwrap_or(0);
    let (year, month, day, hour, minute, second) = civil_from_unix(seconds);
    if format_date_only {
        format!("{year:04}-{month:02}-{day:02}")
    } else {
        format!("{year:04}-{month:02}-{day:02} {hour:02}:{minute:02}:{second:02}")
    }
}

/// Converts Unix seconds into a UTC calendar date and time.
pub fn civil_from_unix(seconds: i64) -> (i64, u32, u32, u32, u32, u32) {
    let days = seconds.div_euclid(86400);
    let rem = seconds.rem_euclid(86400);
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z.rem_euclid(146_097);
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146_096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    let year = if m <= 2 { y + 1 } else { y };
    (
        year,
        m as u32,
        d as u32,
        (rem / 3600) as u32,
        ((rem % 3600) / 60) as u32,
        (rem % 60) as u32,
    )
}

/// One scoped class found in a project config.
struct Asset {
    class_name: String,
    display_name: String,
    parent: String,
    author: String,
    project: String,
}

/// Extracts the public (scope 2) classes declared in one config file.
fn parse_config(config_path: &Path) -> Vec<Asset> {
    let Ok(content) = fs::read_text_lossy(config_path) else {
        return Vec::new();
    };
    let class_pattern = re::compile(r"(?i)class\s+([a-zA-Z0-9_]+)\s*:\s*([a-zA-Z0-9_]+)");
    let display_pattern = re::compile(r#"(?i)displayName\s*=\s*"([^"]+)""#);
    let scope_pattern = re::compile(r"(?i)scope\s*=\s*(\d)");
    let author_pattern = re::compile(r#"(?i)author\s*=\s*"([^"]+)""#);

    let project = config_path
        .parent()
        .and_then(|p| p.parent())
        .and_then(|p| p.parent())
        .map(|p| fs::path_name(p))
        .unwrap_or_default();

    let splitter = re::compile(r"class\s+");
    let mut blocks: Vec<String> = Vec::new();
    let mut last = 0usize;
    for found in splitter.find_iter(&content).filter_map(|m| m.ok()) {
        blocks.push(content[last..found.start()].to_string());
        last = found.end();
    }
    blocks.push(content[last..].to_string());

    let mut assets = Vec::new();
    for block in blocks.iter().skip(1) {
        let full_block = format!("class {block}");
        let Some(header) = re::search(&class_pattern, &full_block) else {
            continue;
        };
        let class_name = header.get(1).map(|m| m.as_str()).unwrap_or("").to_string();
        let parent = header.get(2).map(|m| m.as_str()).unwrap_or("").to_string();
        let scope = re::search(&scope_pattern, &full_block)
            .and_then(|c| c.get(1).map(|m| m.as_str().to_string()))
            .and_then(|s| s.parse::<i32>().ok())
            .unwrap_or(0);
        if scope != 2 {
            continue;
        }
        let display_name = re::search(&display_pattern, &full_block)
            .and_then(|c| c.get(1).map(|m| m.as_str().to_string()))
            .unwrap_or_else(|| class_name.clone());
        let author = re::search(&author_pattern, &full_block)
            .and_then(|c| c.get(1).map(|m| m.as_str().to_string()))
            .unwrap_or_else(|| "UKSFTA".to_string());
        assets.push(Asset {
            class_name,
            display_name,
            parent,
            author,
            project: project.clone(),
        });
    }
    assets
}

/// `catalog_generator.py`: indexes every public class of the workspace.
pub fn catalog_generator(_args: &[String]) -> Result<i32> {
    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    println!("\n🛡️  [Virtual Armory] Indexing Unit Assets...");
    println!("{separator}");

    let mut projects = unit_projects(&workspace_dir_resolved());
    projects.sort();
    let mut all_assets: Vec<Asset> = Vec::new();
    for project in &projects {
        for config in fs::rglob(project, "config.cpp") {
            if fs::path_str(&config).contains(".hemttout") {
                continue;
            }
            let found = parse_config(&config);
            if !found.is_empty() {
                println!(
                    "  ✅ {}: Found {} assets.",
                    fs::path_name(project),
                    found.len()
                );
                all_assets.extend(found);
            }
        }
    }

    if all_assets.is_empty() {
        println!("  ❌ No assets found in workspace.");
        return Ok(0);
    }

    let root = crate::tools_root();
    let payload = Json::List(
        all_assets
            .iter()
            .map(|asset| {
                Json::Object(vec![
                    ("className".to_string(), Json::Str(asset.class_name.clone())),
                    (
                        "displayName".to_string(),
                        Json::Str(asset.display_name.clone()),
                    ),
                    ("parent".to_string(), Json::Str(asset.parent.clone())),
                    ("author".to_string(), Json::Str(asset.author.clone())),
                    ("project".to_string(), Json::Str(asset.project.clone())),
                ])
            })
            .collect(),
    );
    stdfs::write(root.join("unit_assets.json"), payload.dumps_indent(2))?;

    let mut lines = vec![
        "# 🛡️ UKSFTA Virtual Armory".to_string(),
        format!("\n*Generated on: {}*", now_timestamp(false)),
        "\n| Display Name | Class Name | Author | Project |".to_string(),
        "| :--- | :--- | :--- | :--- |".to_string(),
    ];
    let mut sorted: Vec<&Asset> = all_assets.iter().collect();
    sorted.sort_by(|a, b| {
        (a.project.as_str(), a.display_name.as_str())
            .cmp(&(b.project.as_str(), b.display_name.as_str()))
    });
    for asset in sorted {
        lines.push(format!(
            "| {} | `{}` | {} | {} |",
            asset.display_name, asset.class_name, asset.author, asset.project
        ));
    }
    stdfs::write(root.join("ASSET_CATALOG.md"), lines.join("\n"))?;

    println!("{separator}");
    println!("✨ Catalog Complete: {} assets indexed.", all_assets.len());
    Ok(0)
}

/// Parses the `mod_sources.txt` entries the scanners share.
fn mod_sources_entries(path: &Path) -> Vec<(String, String)> {
    let Ok(content) = fs::read_text(path) else {
        return Vec::new();
    };
    let pattern = re::compile(r"(\d{8,})");
    let mut out = Vec::new();
    for line in text::splitlines_keepends(&content) {
        if line.to_lowercase().contains("[ignore]") {
            break;
        }
        let Some(found) = re::search(&pattern, &line) else {
            continue;
        };
        let id = found.get(1).map(|m| m.as_str()).unwrap_or("").to_string();
        let name = match line.split_once('#') {
            Some((_, rest)) => text::strip(rest).to_string(),
            None => format!("Mod {id}"),
        };
        out.push((id, name));
    }
    out
}

/// `manifest_generator.py`: writes the machine-readable workspace manifest.
pub fn manifest_generator(args: &[String]) -> Result<i32> {
    let parser = Parser::new("manifest_generator.py")
        .description("UKSFTA Manifest Generator")
        .flag(&["--dry-run"], Some("Preview manifest in console"));
    let parsed = parser.parse(args)?;
    let dry_run = parsed.flag("dry_run");

    let root = crate::tools_root();
    let mut projects: Vec<Json> = Vec::new();
    let mut entries: Vec<PathBuf> = fs::scandir(&root)
        .unwrap_or_default()
        .into_iter()
        .map(|e| e.path)
        .collect();
    entries.sort();

    for directory in entries {
        let name = fs::path_name(&directory);
        if !fs::is_dir(&directory)
            || !name.starts_with("UKSFTA-")
            || !fs::exists(&directory.join(".hemtt").join("project.toml"))
        {
            continue;
        }

        let mut version = "0.0.0".to_string();
        let version_file = directory
            .join("addons")
            .join("main")
            .join("script_version.hpp");
        if fs::exists(&version_file) {
            if let Ok(content) = fs::read_text(&version_file) {
                let major = re::search(&re::compile(r"#define MAJOR (.*)"), &content);
                let minor = re::search(&re::compile(r"#define MINOR (.*)"), &content);
                let patch = re::search(&re::compile(r"#define PATCHLVL (.*)"), &content);
                if let (Some(a), Some(b), Some(c)) = (major, minor, patch) {
                    version = format!(
                        "{}.{}.{}",
                        text::strip(a.get(1).map(|m| m.as_str()).unwrap_or("")),
                        text::strip(b.get(1).map(|m| m.as_str()).unwrap_or("")),
                        text::strip(c.get(1).map(|m| m.as_str()).unwrap_or(""))
                    );
                }
            }
        }

        let addons = directory.join("addons");
        let mut components: Vec<String> = fs::scandir(&addons)
            .unwrap_or_default()
            .into_iter()
            .filter(|e| e.is_dir() && !e.name.starts_with('.'))
            .map(|e| e.name)
            .collect();
        components.sort();

        let external: Vec<Json> = mod_sources_entries(&directory.join("mod_sources.txt"))
            .into_iter()
            .map(|(id, name)| {
                Json::Object(vec![
                    ("id".to_string(), Json::Str(id)),
                    ("name".to_string(), Json::Str(name)),
                ])
            })
            .collect();

        projects.push(Json::Object(vec![
            ("name".to_string(), Json::Str(name)),
            ("version".to_string(), Json::Str(version)),
            (
                "components".to_string(),
                Json::List(components.into_iter().map(Json::Str).collect()),
            ),
            ("external_mods".to_string(), Json::List(external)),
        ]));
    }

    let manifest = Json::Object(vec![
        (
            "unit".to_string(),
            Json::Str("UKSF Taskforce Alpha".to_string()),
        ),
        ("generated".to_string(), Json::Float(own_mtime())),
        ("projects".to_string(), Json::List(projects)),
    ]);

    if dry_run {
        println!("\n--- [DRY-RUN] Global Manifest Preview ---");
        println!("{}", manifest.dumps_indent(2));
        println!("-----------------------------------------\n");
    } else {
        let target = root.join("unit_manifest.json");
        stdfs::write(&target, manifest.dumps_indent(4))?;
        println!("✅ Manifest generated: {}", fs::path_str(&target));
    }
    Ok(0)
}

/// The modification time of the running program, standing in for the
/// `__file__` timestamp the original stamped into the manifest.
fn own_mtime() -> f64 {
    std::env::current_exe()
        .and_then(stdfs::metadata)
        .and_then(|m| m.modified())
        .ok()
        .and_then(|t| t.duration_since(UNIX_EPOCH).ok())
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0)
}

const HTML_HEADER: &str = r#"<?xml version="1.0" encoding="utf-8"?>
<html>
  <head>
    <meta name="arma:Type" content="preset" />
    <meta name="arma:PresetName" content="UKSFTA Global Master" />
    <title>Arma 3</title>
    <style>
      body { background: #000; color: #fff; font-family: Segoe UI, Tahoma, Arial; }
      .mod-list { background: #222; padding: 20px; }
      .mod-name { color: #D18F21; font-weight: bold; }
      .mod-id { color: #449EBD; font-size: 0.8em; }
    </style>
  </head>
  <body>
    <h1>UKSFTA Master Preset</h1>
    <div class="mod-list">
      <table>
"#;

const HTML_FOOTER: &str = r#"      </table>
    </div>
  </body>
</html>
"#;

/// `preset_generator.py`: builds the master Arma 3 launcher preset.
pub fn preset_generator(args: &[String]) -> Result<i32> {
    let parser = Parser::new("preset_generator.py")
        .description("UKSFTA Preset Generator")
        .flag(&["--dry-run"], Some("Preview preset content in console"));
    let parsed = parser.parse(args)?;
    let dry_run = parsed.flag("dry_run");

    let root = crate::tools_root();
    let mut names: BTreeMap<String, String> = BTreeMap::new();
    let mut ids: BTreeSet<String> = BTreeSet::new();
    for entry in fs::scandir(&root).unwrap_or_default() {
        if !entry.is_dir() || !entry.name.starts_with("UKSFTA-") {
            continue;
        }
        let sources = entry.path.join("mod_sources.txt");
        if !fs::exists(&sources) {
            continue;
        }
        let Ok(content) = fs::read_text(&sources) else {
            continue;
        };
        let pattern = re::compile(r"(\d{8,})");
        for line in text::splitlines_keepends(&content) {
            if line.to_lowercase().contains("[ignore]") {
                break;
            }
            let Some(found) = re::search(&pattern, &line) else {
                continue;
            };
            let id = found.get(1).map(|m| m.as_str()).unwrap_or("").to_string();
            ids.insert(id.clone());
            if let Some((_, rest)) = line.split_once('#') {
                names.insert(id, text::strip(rest).to_string());
            }
        }
    }

    if dry_run {
        println!("\n--- [DRY-RUN] Global Preset Preview ---");
        println!("Found {} unique mods.", ids.len());
        for id in ids.iter().take(5) {
            println!(" • {}", names.get(id).cloned().unwrap_or_else(|| id.clone()));
        }
        if ids.len() > 5 {
            println!(" ... and {} more.", ids.len() - 5);
        }
        println!("---------------------------------------\n");
        return Ok(0);
    }

    let mut html = String::from(HTML_HEADER);
    for id in &ids {
        let name = names.get(id).cloned().unwrap_or_else(|| format!("Mod {id}"));
        let url = format!("https://steamcommunity.com/sharedfiles/filedetails/?id={id}");
        html.push_str("        <tr data-type=\"ModContainer\">\n");
        html.push_str(&format!("          <td class=\"mod-name\">{name}</td>\n"));
        html.push_str(&format!(
            "          <td><a href=\"{url}\" class=\"mod-id\">Workshop ID: {id}</a></td>\n"
        ));
        html.push_str("        </tr>\n");
    }
    html.push_str(HTML_FOOTER);

    let output = root.join("uksfta_master_preset.html");
    stdfs::write(&output, html)?;
    println!("✅ Global Preset generated at: {}", fs::path_str(&output));
    Ok(0)
}

/// `dependency_graph.py`: maps and checks inter-project dependencies.
pub fn dependency_graph(_args: &[String]) -> Result<i32> {
    let projects: Vec<PathBuf> = unit_projects(&workspace_dir())
        .into_iter()
        .filter(|p| fs::exists(&p.join(".hemtt").join("project.toml")))
        .collect();

    let mut patch_owner: BTreeMap<String, String> = BTreeMap::new();
    let mut graph: Vec<(String, BTreeSet<String>)> = Vec::new();
    let patch_pattern =
        re::compile(r"(?s)class\s+CfgPatches\s*\{[^}]*class\s+([a-zA-Z0-9_]+)");
    let requires_pattern = re::compile(r"(?s)requiredAddons\[\]\s*=\s*\{([^}]*)\}");

    for project in &projects {
        let name = fs::path_name(project);
        for config in fs::rglob(project, "config.cpp") {
            if fs::path_str(&config).contains(".hemttout") {
                continue;
            }
            let Ok(content) = fs::read_text_lossy(&config) else {
                continue;
            };
            for patch in re::findall(&patch_pattern, &content) {
                patch_owner.insert(patch, name.clone());
            }
        }
        graph.push((name, BTreeSet::new()));
    }

    for project in &projects {
        let name = fs::path_name(project);
        for config in fs::rglob(project, "config.cpp") {
            if fs::path_str(&config).contains(".hemttout") {
                continue;
            }
            let Ok(content) = fs::read_text_lossy(&config) else {
                continue;
            };
            let Some(found) = re::search(&requires_pattern, &content) else {
                continue;
            };
            let body = found.get(1).map(|m| m.as_str()).unwrap_or("");
            for raw in body.split(',') {
                let cleaned = text::strip(raw).replace('"', "").replace('\'', "");
                if text::strip(raw).is_empty() {
                    continue;
                }
                if let Some(owner) = patch_owner.get(&cleaned) {
                    if *owner != name {
                        if let Some(slot) = graph.iter_mut().find(|(n, _)| *n == name) {
                            slot.1.insert(owner.clone());
                        }
                    }
                }
            }
        }
    }

    let circular = find_circular(&graph);

    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    println!("\n🕸️  [Strategic Intelligence] Unit Dependency Map");
    println!("{separator}");
    let mut sorted: Vec<&(String, BTreeSet<String>)> = graph.iter().collect();
    sorted.sort_by(|a, b| a.0.cmp(&b.0));
    for (name, deps) in sorted {
        let rendered = if deps.is_empty() {
            "None".to_string()
        } else {
            deps.iter().cloned().collect::<Vec<_>>().join(", ")
        };
        println!("  {} -> {rendered}", text::ljust(name, 20));
    }
    if circular.is_empty() {
        println!("\n  ✅ PASS: No circular dependencies detected.");
    } else {
        println!("\n  [🚨 CIRCULAR DEPENDENCY ALERT]");
        for path in &circular {
            println!("    ❌ {}", path.join(" -> "));
        }
    }
    println!("{separator}\n");
    Ok(0)
}

/// Finds dependency cycles with the original's depth-first walk.
fn find_circular(graph: &[(String, BTreeSet<String>)]) -> Vec<Vec<String>> {
    let mut circular = Vec::new();
    for (start, _) in graph {
        let mut visited: BTreeSet<String> = BTreeSet::new();
        let mut stack: Vec<(String, Vec<String>)> = vec![(start.clone(), vec![start.clone()])];
        while let Some((node, path)) = stack.pop() {
            let Some((_, deps)) = graph.iter().find(|(n, _)| n == &node) else {
                continue;
            };
            for neighbour in deps {
                if neighbour == start {
                    let mut cycle = path.clone();
                    cycle.push(neighbour.clone());
                    circular.push(cycle);
                } else if !visited.contains(neighbour) {
                    visited.insert(neighbour.clone());
                    let mut next = path.clone();
                    next.push(neighbour.clone());
                    stack.push((neighbour.clone(), next));
                }
            }
        }
    }
    circular
}

/// Files every compliant project is expected to carry.
const CORE_FILES: &[&str] = &[
    "build.sh",
    "release.sh",
    "bootstrap.sh",
    "VERSION",
    "mod.cpp",
    "meta.cpp",
    ".hemtt/project.toml",
    "CODE_OF_CONDUCT.md",
    "SECURITY.md",
    "CONTRIBUTORS",
    ".gitignore",
];

/// Directories every compliant project is expected to carry.
const CORE_DIRS: &[&str] = &[".hemtt/hooks", ".hemtt/scripts", "tools", "addons/main"];

/// `unit_compliance_auditor.py`: scores projects against the unit standard.
pub fn unit_compliance_auditor(_args: &[String]) -> Result<i32> {
    let mut projects = unit_projects(&workspace_dir_resolved());
    projects.sort();

    println!("\n🛡️  [Unit Intelligence] Diamond Standard Compliance Audit");
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut results: Vec<(String, f64, Vec<String>)> = Vec::new();
    for project in &projects {
        let mut present = 0usize;
        let mut missing: Vec<String> = Vec::new();
        for file in CORE_FILES {
            if fs::exists(&fs::py_join(project, file)) {
                present += 1;
            } else {
                missing.push((*file).to_string());
            }
        }
        for dir in CORE_DIRS {
            let path = fs::py_join(project, dir);
            let is_link = path
                .symlink_metadata()
                .map(|m| m.is_symlink())
                .unwrap_or(false);
            if fs::is_dir(&path) || is_link {
                present += 1;
            } else {
                missing.push((*dir).to_string());
            }
        }
        let total = (CORE_FILES.len() + CORE_DIRS.len()) as f64;
        results.push((fs::path_name(project), (present as f64 / total) * 100.0, missing));
    }

    results.sort_by(|a, b| b.1.total_cmp(&a.1));
    for (name, score, missing) in &results {
        let shown: Vec<String> = missing.iter().take(3).cloned().collect();
        println!(
            "  {} | {}% | Missing: [{}]",
            text::ljust(name, 25),
            text::rjust(&format!("{score:.0}"), 3),
            shown
                .iter()
                .map(|m| text::repr(m))
                .collect::<Vec<_>>()
                .join(", ")
        );
    }
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");
    Ok(0)
}

/// The documentation fields extracted from a BIS-style function header.
struct FunctionDoc {
    name: String,
    description: String,
    params: Vec<String>,
    returns: String,
    example: Option<String>,
}

/// Extracts the documented fields of one function header.
fn parse_header(content: &str) -> (String, Vec<String>, String, Option<String>) {
    let description = re::search(&re::compile(r"(?i)Description:\s*([^\n]*)"), content)
        .and_then(|c| c.get(1).map(|m| text::strip(m.as_str()).to_string()))
        .unwrap_or_else(|| "No description provided.".to_string());

    let mut params = re::findall(&re::compile(r"(?i)Parameter\(s\)?:\s*([^\n]*)"), content);
    if params.is_empty() {
        params = re::findall(&re::compile(r"(?i)Arguments:\s*([^\n]*)"), content);
    }
    let params: Vec<String> = params
        .into_iter()
        .map(|p| text::strip(&p).to_string())
        .filter(|p| !p.is_empty())
        .collect();

    let returns = re::search(&re::compile(r"(?i)Return:\s*([^\n]*)"), content)
        .and_then(|c| c.get(1).map(|m| text::strip(m.as_str()).to_string()))
        .unwrap_or_else(|| "Nothing".to_string());

    let example = re::search(
        &re::compile(r"(?is)Example:\s*\n?\s*(.*?)(?=\n\n|\*/)"),
        content,
    )
    .and_then(|c| c.get(1).map(|m| text::strip(m.as_str()).to_string()));

    (description, params, returns, example)
}

/// `doc_generator.py`: renders the unit's function library manual.
pub fn doc_generator(args: &[String]) -> Result<i32> {
    let Some(project) = args.first() else {
        println!("Usage: doc_generator.py <project_path>");
        return Ok(1);
    };
    let root = fs::py_path(project);
    println!(
        "📖 Generating Master API Manual for: {}",
        fs::path_name(&root)
    );

    let mut output = format!(
        "# 🛠 UKSFTA Function Library: {}\n\n",
        fs::path_name(&root)
    );
    output.push_str("Automatically generated API reference for unit components.\n\n");

    let addons = fs::py_join(&root, "addons");
    if !fs::exists(&addons) {
        return Ok(0);
    }

    let mut categories: Vec<(String, Vec<FunctionDoc>)> = Vec::new();
    for sqf in fs::rglob(&addons, "fn_*.sqf") {
        let Some(relative) = fs::relative_to(&sqf, &addons) else {
            continue;
        };
        let parts = fs::path_parts(&relative);
        let category = text::capitalize(parts.first().map(|s| s.as_str()).unwrap_or(""));
        let content = match fs::read_text_lossy(&sqf) {
            Ok(content) => content,
            Err(err) => {
                println!("  ⚠️ Error parsing {}: {err}", fs::path_name(&sqf));
                continue;
            }
        };
        let (description, params, returns, example) = parse_header(&content);
        let doc = FunctionDoc {
            name: fs::path_stem(&sqf).replace("fn_", "uksf_"),
            description,
            params,
            returns,
            example,
        };
        match categories.iter_mut().find(|(c, _)| *c == category) {
            Some(slot) => slot.1.push(doc),
            None => categories.push((category, vec![doc])),
        }
    }

    if categories.is_empty() {
        println!("  No functions found.");
        return Ok(0);
    }

    categories.sort_by(|a, b| a.0.cmp(&b.0));
    for (category, functions) in &mut categories {
        output.push_str(&format!("## 📦 Component: {category}\n\n"));
        functions.sort_by(|a, b| a.name.cmp(&b.name));
        for function in functions.iter() {
            output.push_str(&format!("### `{}`\n", function.name));
            output.push_str(&format!("{}\n\n", function.description));
            if !function.params.is_empty() {
                output.push_str("**Arguments:**\n");
                for param in &function.params {
                    output.push_str(&format!("- {param}\n"));
                }
                output.push('\n');
            }
            output.push_str(&format!("**Returns:** {}\n\n", function.returns));
            if let Some(example) = &function.example {
                output.push_str("**Example:**\n");
                output.push_str(&format!("```sqf\n{example}\n```\n\n"));
            }
            output.push_str("---\n\n");
        }
    }

    let docs_out = fs::py_join(&fs::py_join(&root, "docs"), "FUNCTION_LIBRARY.md");
    if let Some(parent) = docs_out.parent() {
        stdfs::create_dir_all(parent)?;
    }
    stdfs::write(&docs_out, output)?;
    let shown = fs::relative_to(&docs_out, Path::new(project.as_str()))
        .map(|p| fs::path_str(&p))
        .unwrap_or_else(|| fs::path_str(&docs_out));
    println!("  ✅ Manual generated: {shown}");
    Ok(0)
}

/// Today's date, as `datetime.now().strftime('%Y-%m-%d')` renders it.
pub fn today() -> String {
    now_timestamp(true)
}

/// The current date and time, as `datetime.now().strftime('%Y-%m-%d %H:%M:%S')`
/// renders it.
pub fn now_text() -> String {
    now_timestamp(false)
}
