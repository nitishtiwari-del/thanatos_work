//! `catalog_generator.py`: indexes every unit project's config classes into
//! `unit_assets.json` and the Markdown armory catalog.

use crate::py::{fs, json, pyregex, pytime};
use crate::tools::{crash, outln, tools_root};

/// The config patterns the catalog reads.
struct Patterns {
    class: pyregex::PyRe,
    display_name: pyregex::PyRe,
    scope: pyregex::PyRe,
    author: pyregex::PyRe,
    split: pyregex::PyRe,
}

/// Compiles the patterns the catalog uses, all case-insensitive.
fn patterns() -> Patterns {
    let icase = pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() };
    Patterns {
        class: pyregex::compile(r"class\s+([a-zA-Z0-9_]+)\s*:\s*([a-zA-Z0-9_]+)", icase)
        .expect("static pattern"),
        display_name: pyregex::compile(r#"displayName\s*=\s*"([^"]+)""#, icase)
        .expect("static pattern"),
        scope: pyregex::compile(r"scope\s*=\s*(\d)", icase).expect("static pattern"),
        author: pyregex::compile(r#"author\s*=\s*"([^"]+)""#, icase).expect("static pattern"),
        split: pyregex::compile(r"class\s+", pyregex::Flags::default()).expect("static pattern"),
    }
}

/// The unit's projects: the `UKSFTA-` folders beside the toolbox.
fn get_projects() -> Vec<fs::PyPath> {
    let parent = fs::resolve(&fs::dirname(&tools_root()));
    let mut out = Vec::new();
    if let Ok(entries) = fs::PyPath::new(&parent).iterdir() {
        for d in entries {
            if d.is_dir() && d.name().starts_with("UKSFTA-") {
                out.push(d);
            }
        }
    }
    out.sort();
    out
}

/// One config file's public classes.
fn parse_config(config_path: &fs::PyPath, pats: &Patterns) -> Vec<json::Value> {
    let Ok(content) = fs::read_text_ignore(config_path.as_str()) else {
        // The original ignores files it cannot read.
        return Vec::new();
    };
    let mut assets = Vec::new();
    let blocks = pats.split.split(&content);
    for block in blocks.into_iter().skip(1) {
        let full_block = format!("class {block}");
        let Some(header) = pats.class.search(&full_block) else {
            continue;
        };
        let classname = header.group(1).unwrap_or("").to_string();
        let parent = header.group(2).unwrap_or("").to_string();
        let scope = pats
            .scope
            .search(&full_block)
            .and_then(|m| m.group(1).map(str::to_string))
            .and_then(|s| s.parse::<i64>().ok())
            .unwrap_or(0);
        if scope != 2 {
            continue;
        }
        let display_name = pats
            .display_name
            .search(&full_block)
            .and_then(|m| m.group(1).map(str::to_string))
            .unwrap_or_else(|| classname.clone());
        let author = pats
            .author
            .search(&full_block)
            .and_then(|m| m.group(1).map(str::to_string))
            .unwrap_or_else(|| "UKSFTA".to_string());
        assets.push(json::Value::obj(vec![
            ("className", json::Value::s(&classname)),
            ("displayName", json::Value::s(&display_name)),
            ("parent", json::Value::s(&parent)),
            ("author", json::Value::s(&author)),
            ("project", json::Value::s(&config_path.parent().parent().parent().name())),
        ]));
    }
    assets
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    let pats = patterns();
    let projects = get_projects();
    let mut all_assets: Vec<json::Value> = Vec::new();
    let header = "\n🛡️  [Virtual Armory] Indexing Unit Assets...";
    let separator = " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━";
    outln(header);
    outln(separator);
    for p in &projects {
        for cfg in p.rglob("config.cpp") {
            if cfg.as_str().contains(".hemttout") {
                continue;
            }
            let found = parse_config(&cfg, &pats);
            if !found.is_empty() {
                outln(&format!("  ✅ {}: Found {} assets.", p.name(), found.len()));
                all_assets.extend(found);
            }
        }
    }
    if all_assets.is_empty() {
        outln("  ❌ No assets found in workspace.");
        return 0;
    }

    let toolbox = tools_root();
    let output_json = fs::join(&toolbox, "unit_assets.json");
    let rendered = json::dumps_indent(&json::Value::Array(all_assets.clone()), 2);
    if let Err(e) = fs::write_text(&output_json, &rendered) {
        crash(&e.to_string());
    }

    let output_md = fs::join(&toolbox, "ASSET_CATALOG.md");
    let now = pytime::DateTime::now().strftime("%Y-%m-%d %H:%M:%S");
    let mut md_lines = vec![
        "# 🛡️ UKSFTA Virtual Armory".to_string(),
        format!("\n*Generated on: {now}*"),
        "\n| Display Name | Class Name | Author | Project |".to_string(),
        "| :--- | :--- | :--- | :--- |".to_string(),
    ];
    let mut sorted_assets = all_assets.clone();
    sorted_assets.sort_by(|a, b| {
        let key = |v: &json::Value| {
            (
                v.get("project").and_then(|x| x.as_str()).unwrap_or("").to_string(),
                v.get("displayName").and_then(|x| x.as_str()).unwrap_or("").to_string(),
            )
        };
        key(a).cmp(&key(b))
    });
    for a in &sorted_assets {
        let get = |k: &str| a.get(k).and_then(|v| v.as_str()).unwrap_or_default();
        md_lines.push(format!(
            "| {} | `{}` | {} | {} |",
            get("displayName"),
            get("className"),
            get("author"),
            get("project")
        ));
    }
    if let Err(e) = fs::write_text(&output_md, &md_lines.join("\n")) {
        crash(&e.to_string());
    }

    outln(separator);
    outln(&format!("✨ Catalog Complete: {} assets indexed.", all_assets.len()));
    0
}
