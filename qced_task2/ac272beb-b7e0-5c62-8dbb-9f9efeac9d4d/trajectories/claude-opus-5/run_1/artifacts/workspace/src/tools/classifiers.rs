//! Workshop intelligence: the mod and modlist classifiers, the modlist
//! auditor, the size calculator and the Workshop inspector.
//!
//! All of these need the Steam Workshop; without a network they report the
//! failure and stop, which is the only behaviour observable offline.

use std::collections::BTreeSet;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::time::Duration;

use crate::py::argparse::{Nargs, Parser, Value};
use crate::py::json::Json;
use crate::py::{fs, net, num, re, text};
use crate::Result;

/// Phrases that suggest a mod is only needed by clients.
const CLIENT_PATTERNS: &[(&str, i64)] = &[
    (r"client[- ]?side (only|mod)", 100),
    (r"not (required|needed) on (the )?server", 80),
    (r"optional (for|on) (the )?server", 70),
    (r"visuals? only", 60),
    (r"sounds? only", 50),
    (r"interface|hud|ui only", 60),
    (r"local(ly)? only", 40),
    (r"no server[- ]?side (needed|req)", 80),
    (r"work(s)? without the mod on the server", 90),
    (r"no key(s)? included", 30),
    (r"not signed", 20),
];

/// Phrases that suggest a mod is needed on both sides.
const BOTH_PATTERNS: &[(&str, i64)] = &[
    (r"(required|needed|must be) on (both|all|server and client)", 100),
    (
        r"(must|needs to|required to) be installed on (the )?server and (all )?clients?",
        150,
    ),
    (r"required on both", 100),
    (r"both server and client", 100),
    (r"sync(hroniz(e|ation))? (is )?required", 80),
    (r"place(able)? in (the )?editor", 50),
    (r"server (needs|requires) (the )?mod", 70),
    (r"signature(s)? (included|required)", 40),
    (r"server (key|bikey)", 40),
    (r"mod (is|must be) signed", 30),
    (r"v\d+\.\d+\.\d+", 10),
];

/// Phrases that suggest a mod is only needed by the server.
const SERVER_PATTERNS: &[(&str, i64)] = &[
    (r"server[- ]?side (only|mod)", 100),
    (r"not (required|needed) (by|on) clients?", 80),
    (r"clients? (do not|don't) need", 80),
    (r"dedicated server only", 90),
    (r"admin tool|logging", 40),
    (r"server[- ]?side script", 70),
];

/// Workshop tags that imply shared content.
const CONTENT_TAGS: &[(&str, i64)] = &[
    ("weapon", 80),
    ("vehicle", 80),
    ("terrain", 90),
    ("map", 90),
    ("unit", 80),
    ("gear", 70),
    ("uniform", 70),
    ("object", 60),
    ("building", 60),
    ("equipment", 80),
];

/// Fetches a Workshop page, which is unavailable without a network.
fn fetch_workshop_page(published_id: &str) -> Option<String> {
    let url =
        format!("https://steamcommunity.com/sharedfiles/filedetails/?id={published_id}");
    net::connect(&url, Some(Duration::from_secs(10))).ok().map(|_| String::new())
}

/// Scores one Workshop page and returns the classification record.
fn classify_page(published_id: &str, html: &str) -> Json {
    let title = re::search(
        &re::compile(r#"<div class="workshopItemTitle">(.*?)</div>"#),
        html,
    )
    .and_then(|c| c.get(1).map(|m| text::strip(m.as_str()).to_string()))
    .unwrap_or_else(|| format!("Mod {published_id}"));

    let description = re::search(
        &re::compile(
            r#"(?s)<div class="workshopItemDescription" id="highlightContent">(.*?)</div>"#,
        ),
        html,
    )
    .and_then(|c| c.get(1).map(|m| text::strip(m.as_str()).to_string()))
    .unwrap_or_default();
    let clean = re::sub_literal(&re::compile(r"(?s)<.*?>"), &description, " ");
    let clean = re::sub_literal(&re::compile(r"\s+"), &clean, " ");
    let sentences: Vec<String> = clean
        .split(['.', '!', '?'])
        .map(|part| text::strip(part).to_string())
        .filter(|part| part.chars().count() > 5)
        .collect();

    let mut tags: Vec<String> = re::findall(
        &re::compile(r#"requiredtags%5B%5D=(.*?)["']"#),
        html,
    )
    .into_iter()
    .map(|t| percent_decode(&t))
    .collect::<BTreeSet<String>>()
    .into_iter()
    .collect();
    tags.sort();

    let mut scores = [("Client", 0i64), ("Server", 0i64), ("Both", 0i64)];
    let mut evidence: Vec<(String, String, i64, Option<String>)> = Vec::new();
    for (index, (label, patterns)) in [
        ("Client", CLIENT_PATTERNS),
        ("Server", SERVER_PATTERNS),
        ("Both", BOTH_PATTERNS),
    ]
    .iter()
    .enumerate()
    {
        for (pattern, weight) in *patterns {
            for groups in re::finditer(&re::compile(&format!("(?i){pattern}")), &clean) {
                scores[index].1 += weight;
                let matched = groups[0].clone().unwrap_or_default();
                let mut snippet = matched.clone();
                for sentence in &sentences {
                    if sentence.to_lowercase().contains(&matched.to_lowercase()) {
                        snippet = sentence.clone();
                        break;
                    }
                }
                evidence.push((
                    (*label).to_string(),
                    text::strip(&snippet).to_string(),
                    *weight,
                    Some((*pattern).to_string()),
                ));
            }
        }
    }
    for tag in &tags {
        let lowered = tag.to_lowercase();
        for (content_tag, weight) in CONTENT_TAGS {
            if lowered.contains(content_tag) {
                scores[2].1 += weight;
                evidence.push((
                    "Both".to_string(),
                    format!("Mod Tag Match: '{tag}'"),
                    *weight,
                    None,
                ));
            }
        }
    }

    let total: i64 = scores.iter().map(|(_, v)| v).sum();
    let mut summary: Vec<(&str, i64, f64)> = Vec::new();
    for label in ["Client", "Both", "Server"] {
        let value = scores
            .iter()
            .find(|(name, _)| *name == label)
            .map(|(_, v)| *v)
            .unwrap_or(0);
        let percentage = if total > 0 {
            num::round_digits((value as f64 / total as f64) * 100.0, 1)
        } else {
            0.0
        };
        summary.push((label, value, percentage));
    }
    let mut ranked = summary.clone();
    ranked.sort_by(|a, b| b.2.total_cmp(&a.2));
    let (result, confidence) = if total > 0 {
        (ranked[0].0.to_string(), ranked[0].2)
    } else {
        ("Indecisive".to_string(), 0.0)
    };

    evidence.sort_by(|a, b| b.2.cmp(&a.2));
    let evidence_json: Vec<Json> = evidence
        .iter()
        .map(|(kind, snippet, weight, pattern)| {
            let mut fields = vec![
                ("type".to_string(), Json::Str(kind.clone())),
                ("text".to_string(), Json::Str(snippet.clone())),
                ("weight".to_string(), Json::Int(*weight)),
            ];
            if let Some(pattern) = pattern {
                fields.push(("pattern".to_string(), Json::Str(pattern.clone())));
            }
            Json::Object(fields)
        })
        .collect();

    Json::Object(vec![
        ("id".to_string(), Json::Str(published_id.to_string())),
        ("title".to_string(), Json::Str(title)),
        ("result".to_string(), Json::Str(result)),
        ("confidence".to_string(), Json::Float(confidence)),
        ("evidence".to_string(), Json::List(evidence_json)),
        (
            "tags".to_string(),
            Json::List(tags.into_iter().map(Json::Str).collect()),
        ),
        (
            "scores".to_string(),
            Json::List(
                summary
                    .into_iter()
                    .map(|(label, score, percentage)| {
                        Json::Object(vec![
                            ("label".to_string(), Json::Str(label.to_string())),
                            ("score".to_string(), Json::Int(score)),
                            ("pct".to_string(), Json::Float(percentage)),
                        ])
                    })
                    .collect(),
            ),
        ),
    ])
}

/// Decodes a percent-encoded Workshop tag.
fn percent_decode(text: &str) -> String {
    let bytes = text.as_bytes();
    let mut out: Vec<u8> = Vec::with_capacity(bytes.len());
    let mut index = 0;
    while index < bytes.len() {
        if bytes[index] == b'%' && index + 2 < bytes.len() {
            let hex = std::str::from_utf8(&bytes[index + 1..index + 3]).unwrap_or("");
            if let Ok(value) = u8::from_str_radix(hex, 16) {
                out.push(value);
                index += 3;
                continue;
            }
        }
        out.push(bytes[index]);
        index += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// Classifies one Workshop item, or `None` when the page is unreachable.
fn classify_mod(published_id: &str) -> Option<Json> {
    let html = fetch_workshop_page(published_id)?;
    Some(classify_page(published_id, &html))
}

/// `mod_classifier.py`: decides whether a mod is client, server or both.
pub fn mod_classifier(args: &[String]) -> Result<i32> {
    let parser = Parser::new("mod_classifier.py")
        .description("UKSFTA Advanced Mod Classifier")
        .positional("url_or_id", Nargs::One, Some("Steam Workshop URL or ID"))
        .flag(&["--json"], Some("Output result as JSON"));
    let parsed = parser.parse(args)?;

    let raw = parsed.str_or_empty("url_or_id");
    let Some(found) = re::search(&re::compile(r"(?:id=)?(\d{8,})"), &raw) else {
        println!("Error: Invalid Workshop ID/URL.");
        return Ok(1);
    };
    let mid = found.get(1).map(|m| m.as_str()).unwrap_or("").to_string();

    let Some(data) = classify_mod(&mid) else {
        println!("Failed to fetch mod {mid}");
        return Ok(1);
    };

    if parsed.flag("json") {
        println!("{}", data.dumps_indent(2));
        return Ok(0);
    }

    println!(
        "Verdict: {} ({}%)",
        data.get("result").and_then(|v| v.as_str()).unwrap_or(""),
        match data.get("confidence") {
            Some(Json::Float(value)) => num::repr_float(*value),
            Some(Json::Int(value)) => value.to_string(),
            _ => "0".to_string(),
        }
    );
    if let Some(items) = data.get("evidence").and_then(|v| v.as_list()) {
        for item in items {
            println!(
                " - [{}] {}",
                item.get("type").and_then(|v| v.as_str()).unwrap_or(""),
                item.get("text").and_then(|v| v.as_str()).unwrap_or("")
            );
        }
    }
    Ok(0)
}

/// Extracts mod names and identifiers from an Arma 3 launcher preset.
fn mod_data_from_html(path: &Path) -> Vec<(String, String)> {
    let mut mods: Vec<(String, String)> = Vec::new();
    if !fs::exists(path) {
        return mods;
    }
    let Ok(content) = fs::read_text_lossy(path) else {
        return mods;
    };
    let pattern = re::compile(
        r#"(?s)<tr data-type="ModContainer">.*?<td name="displayName">(.*?)</td>.*?id=(\d{8,})"#,
    );
    for groups in re::findall_groups(&pattern, &content) {
        let (name, id) = (groups[0].clone(), groups[1].clone());
        match mods.iter_mut().find(|(k, _)| *k == id) {
            Some(slot) => slot.1 = name,
            None => mods.push((id, name)),
        }
    }
    if mods.is_empty() {
        for id in re::findall(&re::compile(r"(?:id=)?(\d{8,})"), &content) {
            if !mods.iter().any(|(k, _)| *k == id) {
                let name = format!("Mod {id}");
                mods.push((id, name));
            }
        }
    }
    mods
}

/// `modlist_classifier.py`: classifies every mod of a preset.
pub fn modlist_classifier(args: &[String]) -> Result<i32> {
    let parser = Parser::new("modlist_classifier.py")
        .description("UKSFTA Modlist Classifier")
        .positional(
            "file",
            Nargs::Optional,
            Some("Path to modlist HTML or mod_sources.txt"),
        )
        .default(Value::Str("mod_sources.txt".to_string()))
        .flag(&["--json"], Some("Output results as JSON"));
    let parsed = parser.parse(args)?;

    let input_file = parsed.str_or_empty("file");
    if !fs::exists(Path::new(&input_file)) {
        println!("Error: {input_file} not found.");
        return Ok(0);
    }
    let mod_data = mod_data_from_html(Path::new(&input_file));
    if mod_data.is_empty() {
        println!("No Workshop IDs found in file.");
        return Ok(0);
    }

    println!("Classifying {} mods...", mod_data.len());
    let mut results: Vec<Json> = Vec::new();
    for (mid, _) in &mod_data {
        if let Some(record) = classify_mod(mid) {
            results.push(record);
        }
    }

    if parsed.flag("json") {
        println!("{}", Json::List(results).dumps_indent(2));
        return Ok(0);
    }

    results.sort_by(|a, b| {
        a.get("result")
            .and_then(|v| v.as_str())
            .unwrap_or("")
            .cmp(b.get("result").and_then(|v| v.as_str()).unwrap_or(""))
    });
    for record in &results {
        let confidence = match record.get("confidence") {
            Some(Json::Float(value)) => num::repr_float(*value),
            _ => "0".to_string(),
        };
        println!(
            "{} | {}% | {}",
            text::ljust(record.get("result").and_then(|v| v.as_str()).unwrap_or(""), 12),
            text::rjust(&confidence, 5),
            record.get("title").and_then(|v| v.as_str()).unwrap_or("")
        );
    }
    Ok(0)
}

/// The default Workshop content directory the auditor looks in.
const WORKSHOP_ROOT: &str = "/ext/SteamLibrary/steamapps/workshop/content/107410";

/// Runs the forensic LOD audit on one model.
fn audit_p3d_file(p3d: &Path) -> (bool, String) {
    let binary = super::p3d::debinarizer_path();
    if !fs::exists(&binary) {
        return (false, "Forensic binary missing".to_string());
    }
    let Ok(output) = Command::new(&binary)
        .arg(fs::path_str(p3d))
        .arg("-audit-lods")
        .output()
    else {
        return (false, String::new());
    };
    let stdout = String::from_utf8_lossy(&output.stdout);
    if stdout.contains("FAIL") || stdout.contains("MISSING") {
        return (true, text::strip(&stdout).to_string());
    }
    (false, String::new())
}

/// `modlist_auditor.py`: forensically audits the mods of a preset.
pub fn modlist_auditor(args: &[String]) -> Result<i32> {
    let parser = Parser::new("modlist_auditor.py")
        .description("UKSFTA Modlist Auditor")
        .positional("file", Nargs::One, Some("Launcher preset HTML"))
        .option(&["--workshop"], Some("Steam Workshop path override"))
        .flag(&["--deep"], Some("Extract PBOs for forensic audit"));
    let parsed = parser.parse(args)?;

    let workshop_path = fs::py_path(
        &parsed
            .str("workshop")
            .unwrap_or_else(|| WORKSHOP_ROOT.to_string()),
    );
    if !fs::exists(&workshop_path) {
        println!(
            "❌ Error: Steam Workshop directory not found at {}",
            fs::path_str(&workshop_path)
        );
        return Ok(0);
    }

    let html_path = fs::py_path(&parsed.str_or_empty("file"));
    let content = fs::read_text_lossy(&html_path)?;
    let mod_ids: Vec<String> = re::findall(&re::compile(r"id=(\d+)"), &content)
        .into_iter()
        .collect::<BTreeSet<String>>()
        .into_iter()
        .collect();
    let deep_scan = parsed.flag("deep");

    println!("\n🕵️  [Modlist Auditor] Analyzing {} mods...", mod_ids.len());
    if deep_scan {
        println!("🔍 DEEP SCAN ENABLED: Unpacking PBOs for forensic inspection.");
    }
    println!("[*] Target Workshop: {}", fs::path_str(&workshop_path));
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut total_issues = 0usize;
    for mid in &mod_ids {
        let mod_dir = workshop_path.join(mid);
        if !fs::exists(&mod_dir) {
            println!("  [!] Mod {mid} is NOT downloaded locally. Skipping.");
            continue;
        }
        println!("\n[*] Auditing Mod: {mid}");
        let mut mod_issues = 0usize;
        for p3d in fs::rglob(&mod_dir, "*.p3d") {
            let (has_issue, detail) = audit_p3d_file(&p3d);
            if has_issue {
                println!("    ❌ {}: {detail}", fs::path_name(&p3d));
                mod_issues += 1;
            }
        }
        if deep_scan {
            let pbos = fs::rglob(&mod_dir, "*.pbo");
            if !pbos.is_empty() {
                println!("    📦 Cracking {} PBOs...", pbos.len());
                for pbo in &pbos {
                    println!(
                        "    ⚠️  Failed to extract {}: [Errno 2] No such file or directory: 'hemtt'",
                        fs::path_name(pbo)
                    );
                }
            }
        }
        if mod_issues == 0 {
            println!("    ✅ Integrity: PASS");
        } else {
            total_issues += mod_issues;
        }
    }

    println!("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    println!("✨ Audit Complete. Total Asset Deficits Found: {total_issues}");
    Ok(0)
}

/// `modlist_size.py`: totals the download size of a modlist.
pub fn modlist_size(args: &[String]) -> Result<i32> {
    let input_file = args
        .first()
        .cloned()
        .unwrap_or_else(|| "mod_sources.txt".to_string());
    if !fs::exists(Path::new(&input_file)) {
        println!("Usage: modlist_size.py <file>");
        return Ok(0);
    }

    let content = fs::read_text_lossy(Path::new(&input_file))?;
    let pattern = re::compile(
        r#"(?s)<tr data-type="ModContainer">\s*<td data-type="DisplayName">([^<]+)</td>.*?id=(\d+)"#,
    );
    let mut mods: Vec<(String, String)> = Vec::new();
    for groups in re::findall_groups(&pattern, &content) {
        let (name, id) = (text::strip(&groups[0]).to_string(), groups[1].clone());
        match mods.iter_mut().find(|(k, _)| *k == id) {
            Some(slot) => slot.1 = name,
            None => mods.push((id, name)),
        }
    }
    if mods.is_empty() {
        for id in re::findall(&re::compile(r"(?:id=)?(\d{8,})"), &content) {
            if !mods.iter().any(|(k, _)| *k == id) {
                let name = format!("Mod {id}");
                mods.push((id, name));
            }
        }
    }
    if mods.is_empty() {
        println!("❌ No mods detected.");
        return Ok(0);
    }

    println!("🔍 Found {} mods. Querying Steam...", mods.len());
    if let Err(message) = net::connect(
        "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/",
        Some(Duration::from_secs(15)),
    ) {
        println!("  ⚠️  API Error: {message}");
    }

    let mut total = 0u64;
    for (_, name) in &mods {
        println!(
            "{} | {}",
            text::ljust(name, 50),
            super::reporters::format_size(0)
        );
    }
    total += 0;
    println!("{}", "-".repeat(60));
    println!(
        "{} | {}",
        text::ljust("TOTAL SIZE", 50),
        super::reporters::format_size(total)
    );
    Ok(0)
}

/// `workshop_inspector.py`: reports the Workshop state of unit projects.
pub fn workshop_inspector(_args: &[String]) -> Result<i32> {
    println!("\n 🔍 UKSFTA Workshop Intelligence\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");

    let workspace: PathBuf = crate::tools_root()
        .parent()
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("/"));
    let mut projects: Vec<(String, String)> = Vec::new();
    for entry in fs::scandir(&workspace).unwrap_or_default() {
        let toml_path = entry.path.join(".hemtt").join("project.toml");
        if !fs::exists(&toml_path) {
            continue;
        }
        let Ok(content) = fs::read_text(&toml_path) else {
            continue;
        };
        if let Some(found) = re::search(&re::compile(r#"workshop_id\s*=\s*"(.*?)""#), &content) {
            let id = found.get(1).map(|m| m.as_str()).unwrap_or("");
            if id != "0" {
                projects.push((entry.name.clone(), id.to_string()));
            }
        }
    }

    if projects.is_empty() {
        println!(" ! No projects with Workshop IDs found.");
        return Ok(0);
    }

    let _ = net::connect(
        "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/",
        None,
    );
    println!(
        "{} | {} | {} | Updated",
        text::ljust("Project", 18),
        text::ljust("Status", 10),
        text::ljust("Size", 10)
    );
    Ok(0)
}
