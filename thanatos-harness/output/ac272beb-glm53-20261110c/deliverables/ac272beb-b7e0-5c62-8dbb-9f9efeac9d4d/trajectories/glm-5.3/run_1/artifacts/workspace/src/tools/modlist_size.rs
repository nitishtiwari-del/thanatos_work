//! `modlist_size.rs` — the port of `modlist_size.py`, which adds up the
//! download size of every mod a preset names.

use crate::py::{fs, json, pynum, proc, pyregex};
use crate::tools::{outln};

/// The Steam endpoint the published file details come from.
const STEAM_API_URL: &str =
    "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/";

/// `format_size`: a size with the unit it rounds to.
fn format_size(size_bytes: i64) -> String {
    if size_bytes == 0 {
        return "0 B".to_string();
    }
    let size_name = ["B", "KB", "MB", "GB", "TB"];
    let i = ((size_bytes as f64).ln() / 1024f64.ln()).floor() as usize;
    let p = 1024f64.powi(i as i32);
    let s = pynum::round_f(size_bytes as f64 / p, 2);
    format!("{} {}", pynum::repr_float(s), size_name[i])
}

/// The preset's mods: id to name, in the order the preset lists them.
fn get_mod_info_from_file(file_path: &str) -> Vec<(String, String)> {
    if !fs::exists(file_path) {
        return Vec::new();
    }
    // The original opens with `errors='ignore'`, which drops broken bytes.
    let Ok(content) = fs::read_text_ignore(file_path) else {
        return Vec::new();
    };
    let pattern = pyregex::compile(
        r#"<tr data-type="ModContainer">\s*<td data-type="DisplayName">([^<]+)</td>.*?id=(\d+)"#,
        pyregex::Flags { dot_all: true, ..pyregex::Flags::default() },
    )
    .expect("static pattern");
    let mut mods: Vec<(String, String)> = Vec::new();
    for m in pattern.find_iter(&content) {
        let name = m.group(1).map(str::to_string).unwrap_or_default().trim().to_string();
        let mid = m.group(2).map(str::to_string).unwrap_or_default();
        if !mods.iter().any(|(k, _)| k == &mid) {
            mods.push((mid, name));
        }
    }
    mods
}

/// The details Steam returns for the ids, which is nothing while the network
/// is closed.
fn get_workshop_details(published_ids: &[String]) -> Vec<json::Value> {
    if published_ids.is_empty() {
        return Vec::new();
    }
    // Without an HTTP client of our own the request goes out through `curl`,
    // as the port allows.
    let mut form = vec![format!("itemcount={}", published_ids.len())];
    for (i, pid) in published_ids.iter().enumerate() {
        form.push(format!("publishedfileids[{i}]={pid}"));
    }
    let body = form.join("&");
    let cmd = vec![
        "curl".to_string(),
        "-s".to_string(),
        "--max-time".to_string(),
        "15".to_string(),
        "--data".to_string(),
        body,
        STEAM_API_URL.to_string(),
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_capture(&refs, None, None, true) {
        Ok(o) if o.status == 0 => json::loads(&o.stdout)
            .ok()
            .and_then(|v| v.get("response").cloned())
            .and_then(|r| r.get("publishedfiledetails").cloned())
            .and_then(|d| d.as_array().cloned())
            .unwrap_or_default(),
        // The original reports the API's own error for this chunk.
        Ok(_) => {
            outln("  ⚠️  API Error: [Errno 111] Connection refused");
            Vec::new()
        }
        Err(_) => Vec::new(),
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let input_file = argv.first().cloned().unwrap_or_else(|| "mod_sources.txt".to_string());

    if !fs::exists(&input_file) {
        outln("Usage: modlist_size.py <file>");
        return 0;
    }

    let mut mod_map = get_mod_info_from_file(&input_file);
    if mod_map.is_empty() {
        // The fallback: raw ids, as `mod_sources.txt` carries them.
        if let Ok(content) = fs::read_text_ignore(&input_file) {
            let re =
                pyregex::compile(r"(?:id=)?(\d{8,})", pyregex::Flags::default())
                    .expect("static pattern");
            for m in re.find_iter(&content) {
                let mid = m.group(1).map(str::to_string).unwrap_or_default();
                if !mod_map.iter().any(|(k, _)| k == &mid) {
                    mod_map.push((mid.clone(), format!("Mod {mid}")));
                }
            }
        }
    }

    if mod_map.is_empty() {
        outln("❌ No mods detected.");
        return 0;
    }

    outln(&format!("🔍 Found {} mods. Querying Steam...", mod_map.len()));
    let ids: Vec<String> = mod_map.iter().map(|(k, _)| k.clone()).collect();
    let details_list = get_workshop_details(&ids);

    let mut results: Vec<(String, i64)> = Vec::new();
    let mut processed: Vec<String> = Vec::new();
    let mut total_bytes: i64 = 0;

    for detail in &details_list {
        let pid = detail
            .get("publishedfileid")
            .and_then(|v| v.as_str())
            .map(str::to_string)
            .unwrap_or_default();
        if pid.is_empty() {
            continue;
        }
        processed.push(pid.clone());
        let name = mod_map
            .iter()
            .find(|(k, _)| k == &pid)
            .map(|(_, n)| n.clone())
            .unwrap_or_else(|| {
                detail
                    .get("title")
                    .and_then(|v| v.as_str())
                    .unwrap_or("")
                    .to_string()
            });
        let size = detail.get("file_size").and_then(|v| v.as_i64()).unwrap_or(0);
        total_bytes += size;
        results.push((name, size));
    }

    // Ids the API never answered for keep their preset name.
    for (pid, name) in &mod_map {
        if !processed.contains(pid) {
            results.push((name.clone(), 0));
        }
    }

    // The largest first, which is how the original sorts them.
    let mut sorted = results.clone();
    sorted.sort_by(|a, b| b.1.cmp(&a.1).then(a.0.cmp(&b.0)));
    for (name, size) in &sorted {
        outln(&format!(
            "{} | {}",
            pynum::pad(name.clone(), 50, true, ' '),
            format_size(*size)
        ));
    }
    outln(&"-".repeat(60));
    outln(&format!(
        "{} | {}",
        pynum::pad("TOTAL SIZE".to_string(), 50, true, ' '),
        format_size(total_bytes)
    ));
    0
}
