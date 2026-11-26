//! `workshop_inspector.py`: the unit's Workshop presence, read from the
//! projects' `workshop_id` and Steam's published file details.

use crate::py::{fs, json, proc, pyregex};
use crate::tools::{outln, tools_root};

/// The Steam endpoint the published file details come from.
const STEAM_API_URL: &str =
    "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/";

/// The browser identity the original's requests carry.
const USER_AGENT: &str = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36";

/// `get_workshop_details`: the details Steam returns for the ids, which is
/// nothing when the request cannot leave.
fn get_workshop_details(published_ids: &[String]) -> Vec<json::Value> {
    if published_ids.is_empty() {
        return Vec::new();
    }
    // The original posts a form; without an HTTP client of our own the request
    // goes out through `curl`, as the port allows.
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
        "-H".to_string(),
        format!("User-Agent: {USER_AGENT}"),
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
        _ => Vec::new(),
    }
}

/// The tool's entry point; the original defines no command line of its own.
pub fn run(_argv: &[String]) -> i32 {
    outln("\n 🔍 UKSFTA Workshop Intelligence\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n");

    // 1. The projects that publish to the Workshop.
    let mut projects: Vec<(String, String)> = Vec::new();
    let parent_dir = fs::PyPath::new(&tools_root()).parent();
    if let Ok(entries) = parent_dir.iterdir() {
        for d in entries {
            let toml_path = d.join(".hemtt").join("project.toml");
            if !toml_path.exists() {
                continue;
            }
            if let Ok(content) = fs::read_text(toml_path.as_str()) {
                let re = pyregex::compile(r#"workshop_id\s*=\s*"(.*?)""#, pyregex::Flags::default())
                    .expect("static pattern");
                if let Some(m) = re.search(&content) {
                    if let Some(id) = m.group(1) {
                        if id != "0" {
                            projects.push((d.name(), id.to_string()));
                        }
                    }
                }
            }
        }
    }

    if projects.is_empty() {
        outln(" ! No projects with Workshop IDs found.");
        return 0;
    }

    // 2. The data, which stays empty while the network is closed.
    let ids: Vec<String> = projects.iter().map(|(_, id)| id.clone()).collect();
    let details = get_workshop_details(&ids);
    let mut results: Vec<(String, String, String, String)> = Vec::new();
    for detail in &details {
        let pid = detail.get("publishedfileid").and_then(|v| v.as_str()).unwrap_or("");
        let Some((name, _)) = projects.iter().find(|(_, id)| id == pid) else {
            continue;
        };
        let res_code = detail.get("result").and_then(|v| v.as_i64()).unwrap_or(0);
        let status = if res_code == 1 { "Public" } else { "Unlisted" };
        // The published details carry the times the dates print from.
        results.push((
            name.clone(),
            status.to_string(),
            "0.00 MB".to_string(),
            "Never".to_string(),
        ));
    }

    // 3. The table, in name order.
    let mut sorted = results.clone();
    sorted.sort_by(|a, b| a.0.cmp(&b.0));
    outln(&format!(
        "{} | {} | {} | Updated",
        crate::py::pynum::pad("Project".to_string(), 18, true, ' '),
        crate::py::pynum::pad("Status".to_string(), 10, true, ' '),
        crate::py::pynum::pad("Size".to_string(), 10, true, ' ')
    ));
    for (name, status, size, updated) in &sorted {
        outln(&format!(
            "{} | {} | {} | {updated}",
            crate::py::pynum::pad(name.clone(), 18, true, ' '),
            crate::py::pynum::pad(status.clone(), 10, true, ' '),
            crate::py::pynum::pad(size.clone(), 10, true, ' ')
        ));
    }
    0
}
