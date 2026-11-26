//! `manage_mods.py`: syncs Workshop mods into `addons/` and `keys/`, writes
//! `mods.lock` and `.hemtt/launch.toml`, audits the workspace's integrity and
//! identifies where each PBO came from.

use std::collections::HashSet;

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::json::{self, Value};
use crate::py::{fs, proc, pyregex};
use crate::tools::workshop_utils::resolve_transitive_dependencies;
use crate::tools::{crash, outln};

const MOD_SOURCES_FILE: &str = "mod_sources.txt";
const LOCK_FILE: &str = "mods.lock";
const ADDONS_DIR: &str = "addons";
const KEYS_DIR: &str = "keys";
const STEAMAPP_ID: &str = "107410";

/// `PROJECT_ROOT`, the directory the tool was started in.
fn project_root() -> String {
    std::env::current_dir()
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_default()
}

/// `load_env`: the first readable `.env` overrides the environment.
fn load_env() {
    let root = project_root();
    let candidates = [
        fs::join(&root, ".env"),
        fs::join_all(&[&root, "..", "UKSFTA-Tools", ".env"]),
    ];
    for path in candidates {
        if !fs::exists(&path) {
            continue;
        }
        let text = fs::read_text(&path).unwrap_or_else(|e| crash(&e.to_string()));
        for line in fs::file_lines(&text) {
            let line = line.trim();
            if !line.is_empty() && !line.starts_with('#') && line.contains('=') {
                let (k, v) = line.split_once('=').expect("checked above");
                std::env::set_var(k.trim(), v.trim());
            }
        }
        return;
    }
}

/// Sets a key in an insertion-ordered map, like `d[key] = value`.
fn dict_set(map: &mut Vec<(String, String)>, key: &str, value: &str) {
    if let Some(slot) = map.iter_mut().find(|(k, _)| k == key) {
        slot.1 = value.to_string();
    } else {
        map.push((key.to_string(), value.to_string()));
    }
}

/// The mods named in `mod_sources.txt`, in file order: id -> display name.
pub fn get_mod_ids_from_file() -> Vec<(String, String)> {
    let mut mods: Vec<(String, String)> = Vec::new();
    if !fs::exists(MOD_SOURCES_FILE) {
        return mods;
    }
    let text = fs::read_text(MOD_SOURCES_FILE).unwrap_or_else(|e| crash(&e.to_string()));
    let re = pyregex::compile(r"(?:id=)?(\d{8,})", pyregex::Flags::default())
        .expect("static pattern");
    for line in fs::file_lines(&text) {
        let clean = line.trim();
        let lower = clean.to_lowercase();
        if clean.is_empty()
            || clean.starts_with('#')
            || lower.contains("[ignore]")
            || lower.contains("@ignore")
        {
            if lower.contains("[ignore]") || lower.contains("@ignore") {
                break;
            }
            continue;
        }
        let Some(mid) = re.search(clean).map(|m| m.group(1).unwrap_or("").to_string()) else {
            continue;
        };
        let name = match clean.find('#') {
            Some(_) => clean.split('#').nth(1).unwrap_or("").trim().to_string(),
            None => format!("Mod {mid}"),
        };
        dict_set(&mut mods, &mid, &name);
    }
    mods
}

/// The ids listed under `[ignore]`, after `ignore=` or behind `@ignore`.
pub fn get_ignored_ids_from_file() -> Vec<String> {
    let mut ignored: Vec<String> = Vec::new();
    if !fs::exists(MOD_SOURCES_FILE) {
        return ignored;
    }
    let text = fs::read_text(MOD_SOURCES_FILE).unwrap_or_else(|e| crash(&e.to_string()));
    let re = pyregex::compile(r"(\d{8,})", pyregex::Flags::default()).expect("static pattern");
    let mut in_block = false;
    for line in fs::file_lines(&text) {
        let cl = line.trim().to_lowercase();
        if cl.contains("[ignore]") {
            in_block = true;
            continue;
        }
        if in_block || cl.contains("ignore=") || cl.contains("@ignore") {
            for id in re.findall(&cl) {
                if !ignored.contains(&id) {
                    ignored.push(id);
                }
            }
        }
    }
    ignored
}

/// The Workshop content cache the mods are copied from.
fn get_workshop_cache_path() -> Option<String> {
    let home = std::env::var("HOME").unwrap_or_default();
    let content = "steamapps/workshop/content";
    let possible = [
        fs::join_all(&[&home, ".steam/steam", content, STEAMAPP_ID]),
        fs::join_all(&[&home, "Steam", content, STEAMAPP_ID]),
        fs::join_all(&[&home, ".local/share/Steam", content, STEAMAPP_ID]),
        format!("/ext/SteamLibrary/{content}/{STEAMAPP_ID}"),
        fs::join_all(&[&home, ".steam/steamcmd", content, STEAMAPP_ID]),
        project_root(),
    ];
    possible.iter().find(|p| fs::exists(p)).cloned()
}

/// Every `.pbo` under a directory, in walk order.
fn pbos_under(dir: &str) -> Vec<String> {
    let mut out = Vec::new();
    for item in fs::walk(dir) {
        for f in &item.files {
            if f.to_lowercase().ends_with(".pbo") {
                out.push(f.clone());
            }
        }
    }
    out
}

/// Audits that every PBO of every synced mod is present in `addons/`.
fn verify_integrity(resolved_info: &[(String, Value)], base_path: &str) -> bool {
    outln("🔍 Auditing repacking integrity...");
    let mut missing_pbos: Vec<String> = Vec::new();
    for (mid, info) in resolved_info {
        let mod_path = fs::join(base_path, mid);
        if !fs::exists(&mod_path) {
            continue;
        }
        let name = info
            .get("name")
            .and_then(Value::as_str)
            .unwrap_or_default()
            .to_string();
        for pbo in pbos_under(&mod_path) {
            let dest = fs::join(ADDONS_DIR, &pbo);
            if !fs::exists(&dest) {
                missing_pbos.push(format!("{name} ({mid}) -> {pbo}"));
            }
        }
    }
    if !missing_pbos.is_empty() {
        outln("\n❌ INTEGRITY FAILURE: Missing PBOs detected in workspace!");
        for miss in &missing_pbos {
            outln(&format!("  [MISSING] {miss}"));
        }
        return false;
    }
    outln("  ✅ Integrity Check: All dependency PBOs present.");
    true
}

/// The impact of a sync, as reported to the Discord notifier.
pub struct Impact {
    added: Vec<Value>,
    removed: Vec<String>,
    total_size: i64,
    added_size: i64,
}

impl Impact {
    fn new() -> Self {
        Impact { added: Vec::new(), removed: Vec::new(), total_size: 0, added_size: 0 }
    }

    /// `json.dumps(impact)` for the notifier's `--impact` argument.
    fn to_json(&self) -> Value {
        Value::obj(vec![
            ("added", Value::arr(self.added.clone())),
            ("removed", Value::arr(self.removed.iter().map(|s| Value::s(s)).collect())),
            ("total_size", Value::i(self.total_size)),
            ("added_size", Value::i(self.added_size)),
        ])
    }
}

/// Copies the mods into the workspace, updates `mods.lock` and the HEMTT
/// launch file, and returns what changed.
pub fn sync_mods(
    resolved_info: &[(String, Value)],
    initial_mods: &[String],
    dry_run: bool,
) -> Result<Impact, String> {
    let lock_mods = load_lock_mods()?;
    let mut current_mods: Vec<(String, Value)> = Vec::new();
    let mut impact = Impact::new();
    let base_path = match get_workshop_cache_path() {
        Some(p) => p,
        // The cache list ends with the working directory, so this is only
        // reachable when that directory was removed underneath the tool.
        None => {
            outln("Error: Cache not found.");
            std::process::exit(1);
        }
    };

    if !dry_run {
        if let Err(e) = fs::makedirs(ADDONS_DIR) {
            crash(&e.to_string());
        }
        if fs::exists(KEYS_DIR) {
            fs::rmtree_best_effort(KEYS_DIR);
        }
        if let Err(e) = fs::makedirs(KEYS_DIR) {
            crash(&e.to_string());
        }
    }

    for (mid, info) in resolved_info {
        let is_new = !lock_mods.iter().any(|(k, _)| k == mid);
        let is_dep = !initial_mods.contains(mid);
        let mod_path = fs::join(&base_path, mid);
        let locked_mod = lock_mods
            .iter()
            .find(|(k, _)| k == mid)
            .map(|(_, v)| v.clone())
            .unwrap_or_else(|| Value::obj(vec![]));
        let locked_ts = locked_mod
            .py_get("updated", Value::s("0"))
            .and_then(|v| Ok(v.as_str().map(String::from).unwrap_or_default()))
            .unwrap_or_default();
        let current_ts = info
            .py_get("updated", Value::s("1"))
            .and_then(|v| Ok(v.as_str().map(String::from).unwrap_or_default()))
            .unwrap_or_default();
        let files = locked_mod.py_get("files", Value::arr(vec![]))
            .unwrap_or_else(|_| Value::arr(vec![]));
        let file_list: Vec<String> = match &files {
            Value::Array(items) => items
                .iter()
                .filter_map(|v| v.as_str().map(String::from))
                .collect(),
            _ => Vec::new(),
        };
        let files_exist = if file_list.is_empty() {
            false
        } else {
            file_list.iter().all(|f| fs::exists(f))
        };

        let mut mod_size = info
            .py_get("size", Value::i(0))
            .and_then(|v| Ok(v.as_i64().unwrap_or(0)))
            .unwrap_or(0);
        if fs::exists(&mod_path) {
            let disk_sz: i64 = fs::walk(&mod_path)
                .iter()
                .flat_map(|item| {
                    item.files
                        .iter()
                        .map(|f| fs::getsize(&fs::join(&item.root, f)).unwrap_or(0) as i64)
                })
                .sum();
            if disk_sz > 0 {
                mod_size = disk_sz;
            }
        }

        impact.total_size += mod_size;
        if is_new {
            impact.added_size += mod_size;
            let deps: Vec<Value> = match info.get("dependencies") {
                Some(Value::Array(items)) => items
                    .iter()
                    .map(|d| Value::s(d.get("name").and_then(Value::as_str).unwrap_or_default()))
                    .collect(),
                _ => Vec::new(),
            };
            let name = info.get("name").and_then(Value::as_str).unwrap_or_default().to_string();
            impact.added.push(Value::obj(vec![
                ("name", Value::s(&name)),
                ("id", Value::s(mid)),
                ("size", Value::i(mod_size)),
                ("deps", Value::arr(deps)),
                ("is_dependency", Value::Bool(is_dep)),
            ]));
        }

        if current_ts == locked_ts && files_exist {
            dict_set_value(&mut current_mods, mid, locked_mod);
            continue;
        }
        if !fs::exists(&mod_path) {
            if !dry_run {
                let name = info.get("name").and_then(Value::as_str).unwrap_or_default();
                outln(&format!("Warning: Mod {name} missing from cache."));
            }
            continue;
        }
        if dry_run {
            let name = info.get("name").and_then(Value::as_str).unwrap_or_default();
            outln(&format!("--- [DRY-RUN] Would sync: {name} (v{current_ts}) ---"));
        } else {
            let name = info.get("name").and_then(Value::as_str).unwrap_or_default().to_string();
            outln(&format!("--- Syncing: {name} (v{current_ts}) ---"));
            let mut entry = Value::obj(vec![
                ("files", Value::arr(vec![])),
                ("name", Value::s(&name)),
                ("dependencies", info.get_or("dependencies", Value::arr(vec![]))),
                ("updated", Value::s(&current_ts)),
            ]);
            let mut copied: Vec<String> = Vec::new();
            for item in fs::walk(&mod_path) {
                for f in &item.files {
                    if f.to_lowercase().ends_with(".pbo") {
                        let dest = fs::join(ADDONS_DIR, f);
                        let src = fs::join(&item.root, f);
                        if let Err(e) = fs::copy2(&src, &dest) {
                            crash(&e.to_string());
                        }
                        // The copy's timestamps are refreshed, like `os.utime`.
                        let _ = fs::utime_now(&dest);
                        copied.push(fs::relpath(&dest, &project_root()));
                    }
                }
            }
            entry.obj_set("files", Value::arr(copied.into_iter().map(|p| Value::s(&p)).collect()));
            dict_set_value(&mut current_mods, mid, entry);
        }
    }

    for (old_mid, old_info) in &lock_mods {
        if !resolved_info.iter().any(|(k, _)| k == old_mid) {
            impact.removed.push(
                old_info
                    .get_or("name", Value::s(old_mid))
                    .as_str()
                    .map(String::from)
                    .unwrap_or_else(|| old_mid.clone()),
            );
            if dry_run {
                outln(&format!("--- [DRY-RUN] Would clean up: {old_mid} ---"));
            } else {
                let files: Vec<String> = match old_info.get("files") {
                    Some(Value::Array(items)) => {
                        items.iter().filter_map(|v| v.as_str().map(String::from)).collect()
                    }
                    _ => Vec::new(),
                };
                for f in files {
                    if fs::exists(&f) {
                        let _ = fs::remove(&f);
                    }
                }
            }
        }
    }

    if !dry_run {
        if !verify_integrity(resolved_info, &base_path) {
            outln("⚠️  Warning: Integrity Audit failed. Some PBOs are missing.");
        }
        let rendered = json::dumps_indent(&lock_from(current_mods), 2);
        if let Err(e) = fs::write_text(LOCK_FILE, &rendered) {
            crash(&e.to_string());
        }
        let ids: Vec<String> = resolved_info.iter().map(|(k, _)| k.clone()).collect();
        sync_hemtt_launch(&ids);
    }
    Ok(impact)
}

/// `{"mods": ...}` with the given entries.
fn lock_from(mods: Vec<(String, Value)>) -> Value {
    Value::obj(vec![(
        "mods",
        Value::Object(mods.into_iter().map(|(k, v)| (k.to_string(), v)).collect()),
    )])
}

/// `d[key] = value` for an insertion-ordered map of JSON values.
fn dict_set_value(map: &mut Vec<(String, Value)>, key: &str, value: Value) {
    if let Some(slot) = map.iter_mut().find(|(k, _)| k == key) {
        slot.1 = value;
    } else {
        map.push((key.to_string(), value));
    }
}

/// `mods.lock`'s `mods` mapping, or an empty one when it cannot be read.
fn load_lock_mods() -> Result<Vec<(String, Value)>, String> {
    if !fs::exists(LOCK_FILE) {
        return Ok(Vec::new());
    }
    let text = fs::read_text(LOCK_FILE).unwrap_or_default();
    let lock_data: Value = match json::loads(&text) {
        Ok(v) => v,
        // The original swallows a malformed lock file and starts over.
        Err(_) => Value::obj(vec![]),
    };
    let mods = lock_data.py_get("mods", Value::obj(vec![]))?;
    Ok(match mods.py_items() {
        Ok(entries) => entries,
        Err(e) => return Err(e),
    })
}

/// Rewrites `.hemtt/launch.toml`'s workshop list from the synced mod ids.
fn sync_hemtt_launch(mod_ids: &[String]) {
    let path = ".hemtt/launch.toml";
    if !fs::exists(path) {
        return;
    }
    let text = match fs::read_text(path) {
        Ok(t) => t,
        Err(e) => crash(&e.to_string()),
    };
    let lines = fs::file_lines_raw(&text);
    let mut sorted_ids: Vec<&String> = mod_ids.iter().collect();
    sorted_ids.sort();
    let mut new_lines: Vec<String> = Vec::new();
    let mut in_workshop = false;
    for line in lines {
        if line.contains("workshop =") {
            in_workshop = true;
            new_lines.push(line.clone());
            for mid in &sorted_ids {
                new_lines.push(format!("    \"{mid}\",\n"));
            }
            continue;
        }
        if in_workshop && line.contains(']') {
            in_workshop = false;
            new_lines.push(line.clone());
            continue;
        }
        if !in_workshop {
            new_lines.push(line.clone());
        }
    }
    let mut out = String::new();
    for line in &new_lines {
        out.push_str(line);
    }
    if let Err(e) = fs::write_text(path, &out) {
        crash(&e.to_string());
    }
}

/// The mods a release lists and the ids it must not treat as dependencies.
///
/// Mirrors `get_mod_categories` in the original's `manage_mods` module, which
/// `release.py` imports.
pub fn get_mod_categories() -> (Vec<(String, String)>, Vec<String>, HashSet<String>) {
    let initial = get_mod_ids_from_file();
    let ignored = get_ignored_ids_from_file();
    let all_ack: HashSet<String> = initial
        .iter()
        .map(|(k, _)| k.clone())
        .chain(ignored.iter().cloned())
        .collect();
    (initial, ignored, all_ack)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    load_env();
    let mut parser = Parser::new("manage_mods.py", Some("UKSFTA Mod Manager"), true);
    parser.add_positional(
        "command",
        Nargs::Optional,
        Some(vec!["sync".into(), "identify".into(), "verify".into()]),
        Some("sync"),
        None,
    );
    parser.add_store_true(&["--offline"], None);
    parser.add_store_true(&["--dry-run"], None);
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let initial = get_mod_ids_from_file();
    let ignored = get_ignored_ids_from_file();
    let all_ack: HashSet<String> = initial
        .iter()
        .map(|(k, _)| k.clone())
        .chain(ignored.iter().cloned())
        .collect();

    let command = args.str("command").unwrap_or("").to_string();
    if command == "identify" {
        let Some(cache) = get_workshop_cache_path() else {
            crash("Cache not found.");
        };
        outln("--- PBO Origins ---");
        let mut pbo_map: Vec<(String, String)> = Vec::new();
        for mid in fs::listdir_sorted(&cache).unwrap_or_default() {
            let mod_dir = fs::join(&cache, &mid);
            if !fs::is_dir(&mod_dir) {
                continue;
            }
            for item in fs::walk(&mod_dir) {
                for f in &item.files {
                    if f.ends_with(".pbo") {
                        dict_set(&mut pbo_map, f, &mid);
                    }
                }
            }
        }
        // `os.listdir` on a missing directory stops the tool, as in the
        // original's traceback.
        let addons = fs::listdir_sorted(ADDONS_DIR).unwrap_or_else(|e| crash(&e.to_string()));
        for f in addons {
            if f.ends_with(".pbo") {
                let origin = pbo_map
                    .iter()
                    .find(|(k, _)| *k == f)
                    .map(|(_, v)| v.clone())
                    .unwrap_or_else(|| "Internal".to_string());
                outln(&format!("{f}: {origin}"));
            }
        }
        return 0;
    }

    match run_sync(&command, &initial, &all_ack, args.flag("offline"), args.flag("dry_run")) {
        Ok(code) => code,
        Err(e) => {
            outln(&format!("\nError: {e}"));
            1
        }
    }
}

/// The `sync` and `verify` commands' shared body.
fn run_sync(
    command: &str,
    initial: &[(String, String)],
    all_ack: &HashSet<String>,
    offline: bool,
    dry_run: bool,
) -> Result<i32, String> {
    let initial_ids: Vec<String> = initial.iter().map(|(k, _)| k.clone()).collect();
    let resolved = if initial_ids.is_empty() {
        Vec::new()
    } else {
        resolve_transitive_dependencies(&initial_ids, all_ack)
    };
    let base_path = get_workshop_cache_path();

    if command == "verify" {
        let ok = match base_path {
            Some(base) => verify_integrity(&resolved, &base),
            None => crash("Cache not found."),
        };
        return Ok(if ok { 0 } else { 1 });
    }

    let is_offline = offline || std::env::var("UKSFTA_OFFLINE").ok().as_deref() == Some("1");
    if !initial_ids.is_empty() && !is_offline && !dry_run {
        let needs: Vec<&String> = resolved
            .iter()
            .filter(|(_, info)| {
info.py_get("updated", Value::s("0")).map(|v| v.as_str() != Some("0"))
                    .unwrap_or(true)
            })
            .map(|(mid, _)| mid)
            .collect();
        if !needs.is_empty() {
            outln(&format!("--- Updating {} mods via SteamCMD ---", needs.len()));
            for mid in needs {
                let username = std::env::var("STEAM_USERNAME")
                    .unwrap_or_else(|_| "anonymous".into());
                let cmd = [
                    "steamcmd",
                    "+login",
                    &username,
                    "+workshop_download_item",
                    "107410",
                    mid,
                    "validate",
                    "+quit",
                ];
                match proc::run_inherit(&cmd, None, false) {
                    Ok(0) => {}
                    Ok(status) => return Err(proc::called_process_message(&cmd, status)),
                    Err(e) => return Err(e.to_string()),
                }
            }
        }
    } else if dry_run {
        outln("\n[!] Dry-Run Mode Active.");
    }

    let impact = sync_mods(&resolved, &initial_ids, dry_run)?;
    if (!impact.added.is_empty() || !impact.removed.is_empty()) && !offline {
        let notifier = fs::join_all(&[&project_root(), "tools", "notify_discord.py"]);
        if fs::exists(&notifier) {
            let mut cmd = vec!["python3", notifier.as_str(), "--type", "update", "--impact"];
            let impact_json = json::dumps(&impact.to_json());
            cmd.push(impact_json.as_str());
            if dry_run {
                cmd.push("--dry-run");
            }
            // The notifier's output is inherited, exactly as the original's.
            if let Err(e) = proc::run_inherit(&cmd, None, false) {
                return Err(e.to_string());
            }
        }
    }
    outln("\nSuccess: Workspace synced.");
    Ok(0)
}
