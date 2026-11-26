//! `preset_generator.py`: builds the master Arma 3 launcher preset from every
//! project's mod sources.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, pyregex};
use crate::tools::{crash, outln, tools_root};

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

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("preset_generator.py", Some("UKSFTA Preset Generator"), true);
    parser.add_store_true(&["--dry-run"], Some("Preview preset content in console"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let root = fs::PyPath::new(&tools_root());
    let output_path = root.join("uksfta_master_preset.html");

    // 1. Collect every project's mods.
    let mut mod_ids: Vec<String> = Vec::new();
    let mut mod_info: Vec<(String, String)> = Vec::new();
    if let Ok(entries) = root.iterdir() {
        for p in entries {
            if !p.is_dir() || !p.name().starts_with("UKSFTA-") {
                continue;
            }
            let src = p.join("mod_sources.txt");
            if !src.exists() {
                continue;
            }
            if let Ok(content) = fs::read_text(src.as_str()) {
                'lines: for line in fs::file_lines(&content) {
                    if line.to_lowercase().contains("[ignore]") {
                        break 'lines;
                    }
                    let mid = pyregex::compile(r"(\d{8,})", pyregex::Flags::default())
                        .expect("static pattern")
                        .search(&line)
                        .and_then(|m| m.group(1).map(str::to_string));
                    let Some(mid) = mid else { continue };
                    if !mod_ids.contains(&mid) {
                        mod_ids.push(mid.clone());
                    }
                    if let Some((_comment, text)) = line.split_once('#') {
                        match mod_info.iter_mut().find(|(id, _)| id == &mid) {
                            Some(entry) => entry.1 = text.trim().to_string(),
                            None => mod_info.push((mid.clone(), text.trim().to_string())),
                        }
                    }
                }
            }
        }
    }

    // 2. Build the HTML.
    let mut html = String::from(HTML_HEADER);
    let mut sorted_ids = mod_ids.clone();
    sorted_ids.sort();
    for mid in &sorted_ids {
        let name = mod_info
            .iter()
            .find(|(id, _)| id == mid)
            .map(|(_, name)| name.clone())
            .unwrap_or_else(|| format!("Mod {mid}"));
        html.push_str("        <tr data-type=\"ModContainer\">\n");
        html.push_str(&format!("          <td class=\"mod-name\">{name}</td>\n"));
        html.push_str(&format!(
            "          <td><a href=\"https://steamcommunity.com/sharedfiles/filedetails/?id={mid}\" class=\"mod-id\">Workshop ID: {mid}</a></td>\n"
        ));
        html.push_str("        </tr>\n");
    }
    html.push_str(HTML_FOOTER);

    if args.flag("dry_run") {
        outln("\n--- [DRY-RUN] Global Preset Preview ---");
        outln(&format!("Found {} unique mods.", mod_ids.len()));
        for mid in sorted_ids.iter().take(5) {
            let name = mod_info
                .iter()
                .find(|(id, _)| id == mid)
                .map(|(_, name)| name.clone())
                .unwrap_or_else(|| mid.clone());
            outln(&format!(" • {name}"));
        }
        if mod_ids.len() > 5 {
            outln(&format!(" ... and {} more.", mod_ids.len() - 5));
        }
        outln("---------------------------------------\n");
    } else {
        if let Err(e) = fs::write_text(output_path.as_str(), &html) {
            crash(&e.to_string());
        }
        outln(&format!("✅ Global Preset generated at: {}", output_path.as_str()));
    }
    0
}
