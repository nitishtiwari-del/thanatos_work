//! `workshop_utils.py`: the Steam Workshop metadata and dependency helpers the
//! mod manager and the classifiers share.
//!
//! The two web calls go through `curl` and, as in the original, any failure
//! leaves the results empty: offline the tools carry on with default metadata
//! and no dependencies.

use std::collections::HashSet;

use crate::py::json::{self, Value};
use crate::py::{http, pyregex};

const STEAM_API_URL: &str =
    "https://api.steampowered.com/ISteamRemoteStorage/GetPublishedFileDetails/v1/";
const IGNORED_APP_IDS: [&str; 2] = ["107410", "228800"];

/// An insertion-ordered `dict` of id -> metadata.
pub type Metadata = Vec<(String, Value)>;

/// `d[key] = value` for [`Metadata`].
fn dict_set(map: &mut Metadata, key: &str, value: Value) {
    if let Some(slot) = map.iter_mut().find(|(k, _)| k == key) {
        slot.1 = value;
    } else {
        map.push((key.to_string(), value));
    }
}

/// Fetches metadata for several mods at once through the Steam API.
///
/// A failing request discards the whole chunk's results, like the original's
/// bare `except`.
pub fn get_bulk_metadata(published_ids: &[String]) -> Metadata {
    if published_ids.is_empty() {
        return Vec::new();
    }
    let mut results: Metadata = Vec::new();
    for chunk in published_ids.chunks(100) {
        let mut form: Vec<(String, String)> = vec![("itemcount".into(), chunk.len().to_string())];
        for (j, pid) in chunk.iter().enumerate() {
            form.push((format!("publishedfileids[{j}]"), pid.clone()));
        }
        let Ok(response) = http::post_form(STEAM_API_URL, &form, 10.0) else {
            continue;
        };
        let Ok(parsed) = json::loads(&response.body) else {
            continue;
        };
        let details = parsed
            .get("response")
            .and_then(|r| r.get("publishedfiledetails"))
            .and_then(|d| d.as_array().cloned())
            .unwrap_or_default();
        for d in details {
            let Some(mid) = d
        .get("publishedfileid")
        .and_then(|v| v.as_str().map(String::from))
    else {
                continue;
            };
            let name = d
                .get("title")
                .and_then(|v| v.as_str().map(String::from))
                .unwrap_or_else(|| format!("Mod {mid}"));
            let updated = match d.get("time_updated") {
                Some(v) => match v {
                    Value::Int(_) | Value::BigInt(_) | Value::Float(_) => {
                        format!("{}", v.as_i64().unwrap_or(0))
                    }
                    _ => String::from("0"),
                },
                None => String::from("0"),
            };
            let size = d.get("file_size").and_then(|v| v.as_i64()).unwrap_or(0);
            let creator = d.get("creator").cloned().unwrap_or(Value::Null);
            dict_set(
                &mut results,
                &mid,
                Value::obj(vec![
                    ("name", Value::s(&name)),
                    ("updated", Value::s(&updated)),
                    ("size", Value::i(size)),
                    ("creator_id", creator),
                    ("dependencies", Value::arr(vec![])),
                ]),
            );
        }
    }
    results
}

/// Scrapes the 'Required Items' section of a mod's Workshop page.
///
/// Any failure yields an empty set, as in the original.
pub fn scrape_required_items(published_id: &str) -> Vec<String> {
    let url = format!("https://steamcommunity.com/sharedfiles/filedetails/?id={published_id}");
    let mut req_ids: Vec<String> = Vec::new();
    let Ok(response) = http::get(
        &url,
        &[("User-Agent".to_string(), "Mozilla/5.0".to_string())],
        10.0,
    )
    else {
        return req_ids;
    };
    let re = pyregex::compile(
        r#"class="requiredItem".*?id=(\d+)"#,
        pyregex::Flags { dot_all: true, ..Default::default() },
    )
    .expect("static pattern");
    for m in re.findall(&response.body) {
        if !IGNORED_APP_IDS.contains(&m.as_str()) && !req_ids.contains(&m) {
            req_ids.push(m);
        }
    }
    req_ids
}

/// Walks a mod's dependencies transitively and returns metadata for every mod
/// involved, in the order they were discovered.
///
/// The metadata comes from the Workshop's own bulk endpoint and the required
/// items are scraped from each mod's page, exactly as the original does.
pub fn resolve_transitive_dependencies(
    initial_ids: &[String],
    all_acknowledged_ids: &HashSet<String>,
) -> Vec<(String, Value)> {
    resolve_transitive_dependencies_with(
        initial_ids,
        all_acknowledged_ids,
        &get_bulk_metadata,
        &scrape_required_items,
    )
}

/// The dependency walk itself, with the metadata and the required items
/// supplied by the caller, which is what the tests use to walk a known set.
pub fn resolve_transitive_dependencies_with(
    initial_ids: &[String],
    all_acknowledged_ids: &HashSet<String>,
    bulk: &dyn Fn(&[String]) -> Metadata,
    scrape: &dyn Fn(&str) -> Vec<String>,
) -> Vec<(String, Value)> {
    let mut resolved_info: Metadata = Vec::new();
    let mut to_check: Vec<String> = initial_ids.to_vec();
    let mut processed: HashSet<String> = HashSet::new();

    let mut api_cache: Metadata = bulk(&to_check);

    while !to_check.is_empty() {
        let unresolved: Vec<String> = to_check
            .iter()
            .filter(|mid| {
                !api_cache.iter().any(|(k, _)| k == *mid) && !processed.contains(*mid)
            })
            .cloned()
            .collect();
        if !unresolved.is_empty() {
            for (id, meta) in bulk(&unresolved) {
                dict_set(&mut api_cache, &id, meta);
            }
        }

        let mid = to_check.remove(0);
        if processed.contains(&mid) || IGNORED_APP_IDS.contains(&mid.as_str()) {
            continue;
        }

        let mut meta = api_cache
            .iter()
            .find(|(k, _)| k == &mid)
            .map(|(_, v)| v.clone())
            .unwrap_or_else(|| default_metadata(&mid));
        let found_deps = scrape(&mid);

        let mut dependencies: Vec<Value> = Vec::new();
        for fid in &found_deps {
            if !all_acknowledged_ids.contains(fid)
                && !processed.contains(fid)
                && !to_check.contains(fid)
            {
                to_check.push(fid.clone());
            }
            dependencies.push(Value::obj(vec![
                ("id", Value::s(fid)),
                ("name", Value::s(&format!("Mod {fid}"))),
            ]));
        }
        meta.obj_set("dependencies", Value::arr(dependencies));

        dict_set(&mut resolved_info, &mid, meta);
        processed.insert(mid);
    }

    // Fill in the dependency names now that every mod's own name is known.
    let filled: Metadata = resolved_info
        .iter()
        .map(|(mid, info)| {
            let deps = match info.get("dependencies") {
                Some(Value::Array(items)) => items.clone(),
                _ => Vec::new(),
            };
            let mut updated = Vec::new();
            for dep in deps {
                let id = dep.get("id").and_then(|v| v.as_str().map(String::from))
                    .unwrap_or_default();
                let name = resolved_info
                    .iter()
                    .find(|(k, _)| *k == id)
                    .and_then(|(_, v)| {
                v.get("name")
                    .and_then(|n| n.as_str().map(String::from))
            })
                    .or_else(|| {
                        api_cache
                            .iter()
                            .find(|(k, _)| *k == id)
                            .and_then(|(_, v)| {
                                v.get("name")
                                    .and_then(|n| n.as_str().map(String::from))
                            })
                    });
                let mut dep = dep.clone();
                if let Some(name) = name {
                    dep.obj_set("name", Value::s(&name));
                }
                updated.push(dep);
            }
            let mut info = info.clone();
            info.obj_set("dependencies", Value::arr(updated));
            (mid.clone(), info)
        })
        .collect();

    filled
}

/// The metadata a mod that could not be looked up falls back to.
fn default_metadata(mid: &str) -> Value {
    Value::obj(vec![
        ("name", Value::s(&format!("Mod {mid}"))),
        ("updated", Value::s("0")),
        ("size", Value::i(0)),
        ("dependencies", Value::arr(vec![])),
    ])
}

/// The module has no command of its own: importing it does nothing.
pub fn run(_argv: &[String]) -> i32 {
    0
}
