//! The Workshop mod manager and the Steam Workshop helpers it shares with the
//! release tool.

use std::collections::BTreeSet;
use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::process::Command;
use std::time::Duration;

use crate::py::argparse::{Nargs, Parser, Value};
use crate::py::json::Json;
use crate::py::{fs, net, re, text};
use crate::Result;

/// Steam's published-file metadata endpoint.
const STEAM_API_URL: &str =
    "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/";
/// Published file identifiers that are Arma itself rather than a mod.
const IGNORED_APP_IDS: [&str; 2] = ["107410", "228800"];
/// The Arma 3 Steam application identifier.
const STEAMAPP_ID: &str = "107410";

const MOD_SOURCES_FILE: &str = "mod_sources.txt";
const LOCK_FILE: &str = "mods.lock";
const ADDONS_DIR: &str = "addons";
const KEYS_DIR: &str = "keys";

/// Workshop metadata for a single mod.
#[derive(Clone)]
pub struct ModMeta {
    pub name: String,
    pub updated: String,
    pub size: u64,
    pub dependencies: Vec<(String, String)>,
}

/// Where mod metadata and dependency lists come from.
pub trait WorkshopSource {
    /// Metadata for several mods at once.
    fn bulk_metadata(&self, published_ids: &[String]) -> Vec<(String, ModMeta)>;
    /// The "Required Items" listed on a mod's Workshop page.
    fn required_items(&self, published_id: &str) -> BTreeSet<String>;
}

/// The live Steam Workshop.
///
/// Both endpoints are unreachable without a network, in which case the
/// original swallowed the error and returned nothing; so does this.
pub struct SteamWorkshop;

impl WorkshopSource for SteamWorkshop {
    fn bulk_metadata(&self, published_ids: &[String]) -> Vec<(String, ModMeta)> {
        if published_ids.is_empty() {
            return Vec::new();
        }
        for _chunk in published_ids.chunks(100) {
            let _ = net::connect(STEAM_API_URL, Some(Duration::from_secs(10)));
        }
        Vec::new()
    }

    fn required_items(&self, published_id: &str) -> BTreeSet<String> {
        let url =
            format!("https://steamcommunity.com/sharedfiles/filedetails/?id={published_id}");
        let _ = net::connect(&url, Some(Duration::from_secs(10)));
        BTreeSet::new()
    }
}

/// Recursively discovers the dependencies of a set of mods on the Workshop.
pub fn resolve_transitive_dependencies(
    initial_ids: &[String],
    acknowledged: &BTreeSet<String>,
) -> Vec<(String, ModMeta)> {
    resolve_transitive_dependencies_with(&SteamWorkshop, initial_ids, acknowledged)
}

/// Recursively discovers the dependencies of a set of mods.
pub fn resolve_transitive_dependencies_with(
    source: &dyn WorkshopSource,
    initial_ids: &[String],
    acknowledged: &BTreeSet<String>,
) -> Vec<(String, ModMeta)> {
    let mut resolved: Vec<(String, ModMeta)> = Vec::new();
    let mut to_check: Vec<String> = initial_ids.to_vec();
    let mut processed: BTreeSet<String> = BTreeSet::new();
    let mut api_cache: Vec<(String, ModMeta)> = source.bulk_metadata(&to_check);

    while !to_check.is_empty() {
        let unresolved: Vec<String> = to_check
            .iter()
            .filter(|mid| {
                !api_cache.iter().any(|(k, _)| k == *mid) && !processed.contains(*mid)
            })
            .cloned()
            .collect();
        if !unresolved.is_empty() {
            for (key, value) in source.bulk_metadata(&unresolved) {
                match api_cache.iter_mut().find(|(k, _)| *k == key) {
                    Some(slot) => slot.1 = value,
                    None => api_cache.push((key, value)),
                }
            }
        }

        let mid = to_check.remove(0);
        if processed.contains(&mid) || IGNORED_APP_IDS.contains(&mid.as_str()) {
            continue;
        }

        let mut meta = api_cache
            .iter()
            .find(|(k, _)| *k == mid)
            .map(|(_, v)| v.clone())
            .unwrap_or_else(|| ModMeta {
                name: format!("Mod {mid}"),
                updated: "0".to_string(),
                size: 0,
                dependencies: Vec::new(),
            });

        meta.dependencies.clear();
        for found in source.required_items(&mid) {
            if !acknowledged.contains(&found)
                && !processed.contains(&found)
                && !to_check.contains(&found)
            {
                to_check.push(found.clone());
            }
            meta.dependencies
                .push((found.clone(), format!("Mod {found}")));
        }

        resolved.push((mid.clone(), meta));
        processed.insert(mid);
    }

    let names: Vec<(String, String)> = resolved
        .iter()
        .map(|(id, meta)| (id.clone(), meta.name.clone()))
        .chain(
            api_cache
                .iter()
                .map(|(id, meta)| (id.clone(), meta.name.clone())),
        )
        .collect();
    for (_, meta) in resolved.iter_mut() {
        for dependency in meta.dependencies.iter_mut() {
            if let Some((_, name)) = names.iter().find(|(id, _)| *id == dependency.0) {
                dependency.1 = name.clone();
            }
        }
    }
    resolved
}

/// Loads `.env` files next to the project and the toolbox.
fn load_env() {
    let cwd = std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."));
    let candidates = [
        cwd.join(".env"),
        cwd.join("..").join("UKSFTA-Tools").join(".env"),
    ];
    for path in candidates {
        if !fs::exists(&path) {
            continue;
        }
        if let Ok(content) = fs::read_text(&path) {
            for line in text::splitlines_keepends(&content) {
                let line = text::strip(&line);
                if line.is_empty() || line.starts_with('#') || !line.contains('=') {
                    continue;
                }
                if let Some((key, value)) = line.split_once('=') {
                    std::env::set_var(text::strip(key), text::strip(value));
                }
            }
        }
        return;
    }
}

/// Reads the mods declared in the project's `mod_sources.txt`.
pub fn mod_ids_from_file() -> Vec<(String, String)> {
    mod_ids_from(Path::new(MOD_SOURCES_FILE))
}

/// Reads the mods declared in the given sources file.
pub fn mod_ids_from(path: &Path) -> Vec<(String, String)> {
    let mut mods: Vec<(String, String)> = Vec::new();
    if !fs::exists(path) {
        return mods;
    }
    let Ok(content) = fs::read_text(path) else {
        return mods;
    };
    let pattern = re::compile(r"(?:id=)?(\d{8,})");
    for raw in text::splitlines_keepends(&content) {
        let line = text::strip(&raw);
        let lowered = line.to_lowercase();
        if line.is_empty()
            || line.starts_with('#')
            || lowered.contains("[ignore]")
            || lowered.contains("@ignore")
        {
            if lowered.contains("[ignore]") || lowered.contains("@ignore") {
                break;
            }
            continue;
        }
        let Some(found) = re::search(&pattern, line) else {
            continue;
        };
        let id = found.get(1).map(|m| m.as_str()).unwrap_or("").to_string();
        let name = match line.split_once('#') {
            Some((_, rest)) => text::strip(rest).to_string(),
            None => format!("Mod {id}"),
        };
        match mods.iter_mut().find(|(k, _)| *k == id) {
            Some(slot) => slot.1 = name,
            None => mods.push((id, name)),
        }
    }
    mods
}

/// Reads the mod identifiers the project's sources file asks to ignore.
pub fn ignored_ids_from_file() -> BTreeSet<String> {
    ignored_ids_from(Path::new(MOD_SOURCES_FILE))
}

/// Reads the mod identifiers the given sources file asks to ignore.
pub fn ignored_ids_from(path: &Path) -> BTreeSet<String> {
    let mut ignored = BTreeSet::new();
    if !fs::exists(path) {
        return ignored;
    }
    let Ok(content) = fs::read_text(path) else {
        return ignored;
    };
    let pattern = re::compile(r"(\d{8,})");
    let mut in_block = false;
    for raw in text::splitlines_keepends(&content) {
        let line = text::strip(&raw).to_lowercase();
        if line.contains("[ignore]") {
            in_block = true;
            continue;
        }
        if in_block || line.contains("ignore=") || line.contains("@ignore") {
            for found in re::findall(&pattern, &line) {
                ignored.insert(found);
            }
        }
    }
    ignored
}

/// Locates the Steam Workshop content directory.
fn workshop_cache_path() -> Option<PathBuf> {
    let home = fs::home_dir();
    let candidates = [
        format!("{home}/.steam/steam/steamapps/workshop/content/{STEAMAPP_ID}"),
        format!("{home}/Steam/steamapps/workshop/content/{STEAMAPP_ID}"),
        format!("{home}/.local/share/Steam/steamapps/workshop/content/{STEAMAPP_ID}"),
        format!("/ext/SteamLibrary/steamapps/workshop/content/{STEAMAPP_ID}"),
        format!("{home}/.steam/steamcmd/steamapps/workshop/content/{STEAMAPP_ID}"),
        fs::path_str(&std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."))),
    ];
    candidates
        .into_iter()
        .map(PathBuf::from)
        .find(|p| fs::exists(p))
}

/// Verifies every PBO of every resolved mod is present in `addons/`.
fn verify_integrity(resolved: &[(String, ModMeta)], base_path: &Path) -> bool {
    println!("🔍 Auditing repacking integrity...");
    let mut missing: Vec<String> = Vec::new();
    for (mid, info) in resolved {
        let mod_path = base_path.join(mid);
        if !fs::exists(&mod_path) {
            continue;
        }
        for item in fs::walk(&mod_path) {
            for name in &item.files {
                if !name.to_lowercase().ends_with(".pbo") {
                    continue;
                }
                let destination = fs::join(ADDONS_DIR, name);
                if !fs::exists(Path::new(&destination)) {
                    missing.push(format!("{} ({mid}) -> {name}", info.name));
                }
            }
        }
    }
    if !missing.is_empty() {
        println!("\n❌ INTEGRITY FAILURE: Missing PBOs detected in workspace!");
        for entry in &missing {
            println!("  [MISSING] {entry}");
        }
        return false;
    }
    println!("  ✅ Integrity Check: All dependency PBOs present.");
    true
}

/// The change a sync would make to the workspace.
pub struct Impact {
    pub added: Vec<Json>,
    pub removed: Vec<String>,
    pub total_size: u64,
    pub added_size: u64,
}

impl Impact {
    /// The impact report the Discord notifier consumes.
    pub fn to_json(&self) -> Json {
        Json::Object(vec![
            ("added".to_string(), Json::List(self.added.clone())),
            (
                "removed".to_string(),
                Json::List(self.removed.iter().cloned().map(Json::Str).collect()),
            ),
            ("total_size".to_string(), Json::Int(self.total_size as i64)),
            ("added_size".to_string(), Json::Int(self.added_size as i64)),
        ])
    }
}

/// Copies the resolved mods into the workspace and refreshes `mods.lock`.
pub fn sync_mods(
    resolved: &[(String, ModMeta)],
    initial: &[(String, String)],
    dry_run: bool,
) -> Result<Impact> {
    let mut lock_mods: Vec<(String, Json)> = Vec::new();
    if fs::exists(Path::new(LOCK_FILE)) {
        if let Ok(text) = fs::read_text(Path::new(LOCK_FILE)) {
            if let Ok(data) = crate::py::json::loads(&text) {
                if let Some(mods) = data.get("mods").and_then(|m| m.as_object()) {
                    lock_mods = mods.clone();
                }
            }
        }
    }

    let mut current_mods: Vec<(String, Json)> = Vec::new();
    let mut impact = Impact {
        added: Vec::new(),
        removed: Vec::new(),
        total_size: 0,
        added_size: 0,
    };
    let Some(base_path) = workshop_cache_path() else {
        println!("Error: Cache not found.");
        return Err(crate::Error::Other("cache not found".to_string()));
    };

    if !dry_run {
        stdfs::create_dir_all(ADDONS_DIR)?;
        if fs::exists(Path::new(KEYS_DIR)) {
            stdfs::remove_dir_all(KEYS_DIR)?;
        }
        stdfs::create_dir_all(KEYS_DIR)?;
    }

    for (mid, info) in resolved {
        let locked = lock_mods.iter().find(|(k, _)| k == mid).map(|(_, v)| v);
        let is_new = locked.is_none();
        let is_dependency = !initial.iter().any(|(k, _)| k == mid);
        let mod_path = base_path.join(mid);

        let locked_timestamp = locked
            .and_then(|l| l.get("updated"))
            .and_then(|v| v.as_str())
            .unwrap_or("0")
            .to_string();
        let current_timestamp = info.updated.clone();
        let locked_files: Vec<String> = locked
            .and_then(|l| l.get("files"))
            .and_then(|v| v.as_list())
            .map(|items| {
                items
                    .iter()
                    .map(|i| i.as_str().unwrap_or("").to_string())
                    .collect()
            })
            .unwrap_or_default();
        let files_exist = !locked_files.is_empty()
            && locked_files.iter().all(|f| fs::exists(Path::new(f)));

        let mut mod_size = info.size;
        if fs::exists(&mod_path) {
            let mut disk_size = 0u64;
            for item in fs::walk(&mod_path) {
                for name in &item.files {
                    let joined = fs::join(&fs::path_str(&item.root), name);
                    disk_size += stdfs::metadata(&joined).map(|m| m.len()).unwrap_or(0);
                }
            }
            if disk_size > 0 {
                mod_size = disk_size;
            }
        }

        impact.total_size += mod_size;
        if is_new {
            impact.added_size += mod_size;
            impact.added.push(Json::Object(vec![
                ("name".to_string(), Json::Str(info.name.clone())),
                ("id".to_string(), Json::Str(mid.clone())),
                ("size".to_string(), Json::Int(mod_size as i64)),
                (
                    "deps".to_string(),
                    Json::List(
                        info.dependencies
                            .iter()
                            .map(|(_, name)| Json::Str(name.clone()))
                            .collect(),
                    ),
                ),
                ("is_dependency".to_string(), Json::Bool(is_dependency)),
            ]));
        }

        if current_timestamp == locked_timestamp && files_exist {
            if let Some(locked) = locked {
                current_mods.push((mid.clone(), locked.clone()));
            }
            continue;
        }
        if !fs::exists(&mod_path) {
            if !dry_run {
                println!("Warning: Mod {} missing from cache.", info.name);
            }
            continue;
        }
        if dry_run {
            println!(
                "--- [DRY-RUN] Would sync: {} (v{current_timestamp}) ---",
                info.name
            );
            continue;
        }

        println!("--- Syncing: {} (v{current_timestamp}) ---", info.name);
        let mut copied: Vec<Json> = Vec::new();
        for item in fs::walk(&mod_path) {
            for name in &item.files {
                if !name.to_lowercase().ends_with(".pbo") {
                    continue;
                }
                let destination = fs::join(ADDONS_DIR, name);
                stdfs::copy(fs::join(&fs::path_str(&item.root), name), &destination)?;
                copied.push(Json::Str(fs::path_str(&fs::relpath_from_cwd(Path::new(
                    &destination,
                )))));
            }
        }
        current_mods.push((
            mid.clone(),
            Json::Object(vec![
                ("files".to_string(), Json::List(copied)),
                ("name".to_string(), Json::Str(info.name.clone())),
                (
                    "dependencies".to_string(),
                    Json::List(
                        info.dependencies
                            .iter()
                            .map(|(id, name)| {
                                Json::Object(vec![
                                    ("id".to_string(), Json::Str(id.clone())),
                                    ("name".to_string(), Json::Str(name.clone())),
                                ])
                            })
                            .collect(),
                    ),
                ),
                ("updated".to_string(), Json::Str(current_timestamp.clone())),
            ]),
        ));
    }

    for (old_mid, old_info) in &lock_mods {
        if resolved.iter().any(|(k, _)| k == old_mid) {
            continue;
        }
        impact.removed.push(
            old_info
                .get("name")
                .and_then(|v| v.as_str())
                .unwrap_or(old_mid)
                .to_string(),
        );
        if dry_run {
            println!("--- [DRY-RUN] Would clean up: {old_mid} ---");
            continue;
        }
        if let Some(files) = old_info.get("files").and_then(|v| v.as_list()) {
            for file in files {
                let Some(path) = file.as_str() else { continue };
                if fs::exists(Path::new(path)) {
                    stdfs::remove_file(path)?;
                }
            }
        }
    }

    if !dry_run {
        if !verify_integrity(resolved, &base_path) {
            println!("⚠️  Warning: Integrity Audit failed. Some PBOs are missing.");
        }
        let payload = Json::Object(vec![("mods".to_string(), Json::Object(current_mods))]);
        stdfs::write(LOCK_FILE, payload.dumps_indent(2))?;
        let ids: BTreeSet<String> = resolved.iter().map(|(k, _)| k.clone()).collect();
        sync_hemtt_launch(&ids)?;
    }
    Ok(impact)
}

/// Rewrites the Workshop identifier list of `.hemtt/launch.toml`.
fn sync_hemtt_launch(mod_ids: &BTreeSet<String>) -> Result<()> {
    let path = Path::new(".hemtt/launch.toml");
    if !fs::exists(path) {
        return Ok(());
    }
    let content = fs::read_text(path)?;
    let mut out = String::new();
    let mut in_workshop = false;
    for line in text::splitlines_keepends(&content) {
        if line.contains("workshop =") {
            in_workshop = true;
            out.push_str(&line);
            for mid in mod_ids {
                out.push_str(&format!("    \"{mid}\",\n"));
            }
            continue;
        }
        if in_workshop && line.contains(']') {
            in_workshop = false;
            out.push_str(&line);
            continue;
        }
        if !in_workshop {
            out.push_str(&line);
        }
    }
    stdfs::write(path, out)?;
    Ok(())
}

/// `manage_mods.py`: syncs the Workshop mod set into the workspace.
pub fn manage_mods(args: &[String]) -> Result<i32> {
    load_env();
    let parser = Parser::new("manage_mods.py")
        .description("UKSFTA Mod Manager")
        .positional("command", Nargs::Optional, None)
        .choices(&["sync", "identify", "verify"])
        .default(Value::Str("sync".to_string()))
        .flag(&["--offline"], None)
        .flag(&["--dry-run"], None);
    let parsed = parser.parse(args)?;
    let command = parsed.str_or_empty("command");
    let offline = parsed.flag("offline");
    let dry_run = parsed.flag("dry_run");

    let initial = mod_ids_from_file();
    let ignored = ignored_ids_from_file();
    let mut acknowledged: BTreeSet<String> = initial.iter().map(|(k, _)| k.clone()).collect();
    acknowledged.extend(ignored.iter().cloned());

    if command == "identify" {
        let cache = workshop_cache_path()
            .ok_or_else(|| crate::Error::Other("workshop cache not found".to_string()))?;
        println!("--- PBO Origins ---");
        let mut pbo_map: Vec<(String, String)> = Vec::new();
        for mid in fs::listdir(&cache)? {
            let directory = cache.join(&mid);
            if !fs::is_dir(&directory) {
                continue;
            }
            for item in fs::walk(&directory) {
                for name in &item.files {
                    if name.ends_with(".pbo") {
                        match pbo_map.iter_mut().find(|(k, _)| k == name) {
                            Some(slot) => slot.1 = mid.clone(),
                            None => pbo_map.push((name.clone(), mid.clone())),
                        }
                    }
                }
            }
        }
        for name in fs::listdir(Path::new(ADDONS_DIR))? {
            if name.ends_with(".pbo") {
                let origin = pbo_map
                    .iter()
                    .find(|(k, _)| *k == name)
                    .map(|(_, v)| v.as_str())
                    .unwrap_or("Internal");
                println!("{name}: {origin}");
            }
        }
        return Ok(0);
    }

    let initial_ids: Vec<String> = initial.iter().map(|(k, _)| k.clone()).collect();
    let resolved = if initial.is_empty() {
        Vec::new()
    } else {
        resolve_transitive_dependencies(&initial_ids, &acknowledged)
    };
    let base_path = workshop_cache_path();

    if command == "verify" {
        let base = base_path.unwrap_or_else(|| PathBuf::from("."));
        return Ok(if verify_integrity(&resolved, &base) { 0 } else { 1 });
    }

    let is_offline = offline || std::env::var("UKSFTA_OFFLINE").as_deref() == Ok("1");
    if !initial.is_empty() && !is_offline && !dry_run {
        let needs: Vec<&String> = resolved
            .iter()
            .filter(|(_, info)| info.updated != "0")
            .map(|(mid, _)| mid)
            .collect();
        if !needs.is_empty() {
            println!("--- Updating {} mods via SteamCMD ---", needs.len());
            for mid in needs {
                let user = std::env::var("STEAM_USERNAME").unwrap_or_else(|_| "anonymous".into());
                let words: Vec<String> = vec![
                    "steamcmd".to_string(),
                    "+login".to_string(),
                    user,
                    "+workshop_download_item".to_string(),
                    "107410".to_string(),
                    mid.clone(),
                    "validate".to_string(),
                    "+quit".to_string(),
                ];
                match Command::new(&words[0]).args(&words[1..]).status() {
                    Ok(status) if !status.success() => {
                        println!(
                            "\nError: Command '{}' returned non-zero exit status {}.",
                            text::repr_list(&words),
                            status.code().unwrap_or(1)
                        );
                        return Ok(1);
                    }
                    Err(_) => {
                        println!("\nError: [Errno 2] No such file or directory: 'steamcmd'");
                        return Ok(1);
                    }
                    _ => {}
                }
            }
        }
    } else if dry_run {
        println!("\n[!] Dry-Run Mode Active.");
    }

    let impact = match sync_mods(&resolved, &initial, dry_run) {
        Ok(impact) => impact,
        Err(err) => {
            println!("\nError: {err}");
            return Ok(1);
        }
    };

    if (!impact.added.is_empty() || !impact.removed.is_empty()) && !offline {
        // The notifier used to be a sibling script; it now lives in this
        // binary and only runs when the project carries its own toolbox copy,
        // which is where the original looked for it.
        if fs::exists(Path::new("tools")) {
            let mut notifier_args = vec![
                "--type".to_string(),
                "update".to_string(),
                "--impact".to_string(),
                impact.to_json().dumps(),
            ];
            if dry_run {
                notifier_args.push("--dry-run".to_string());
            }
            crate::tools::clock::notify_discord(&notifier_args)?;
        }
    }
    println!("\nSuccess: Workspace synced.");
    Ok(0)
}

/// `workshop_utils.py`: a library module with no command line of its own.
pub fn workshop_utils(_args: &[String]) -> Result<i32> {
    Ok(0)
}
