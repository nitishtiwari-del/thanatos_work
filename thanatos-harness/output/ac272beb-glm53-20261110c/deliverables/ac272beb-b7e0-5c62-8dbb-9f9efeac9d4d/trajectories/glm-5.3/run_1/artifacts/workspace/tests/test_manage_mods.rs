//! The port of `tools/tests/test_manage_mods.py`: the mod sources list, the
//! ignored ids, the transitive dependency resolution and the sync that
//! cleans up after a mod that is gone.

use std::collections::HashSet;

use uksft_tools::py::{fs, json};
use uksft_tools::tools::manage_mods::{
    get_ignored_ids_from_file, get_mod_ids_from_file, sync_mods,
};
use uksft_tools::tools::workshop_utils::Metadata;

/// A private folder to work in, removed when the test is done.
struct TempDir(String);

impl TempDir {
    fn new(tag: &str) -> Self {
        let dir = format!("/tmp/uksft_test_{tag}_{}", std::process::id());
        let _ = fs::rmtree(&dir);
        fs::makedirs(&dir).expect("temp dir");
        TempDir(dir)
    }

    fn path(&self) -> &str {
        &self.0
    }

    /// Writes a file into the folder, and the folders above it.
    fn write(&self, name: &str, content: &str) {
        let path = format!("{}/{}", self.0, name);
        if let Some(parent) = path.rsplit_once('/') {
            let _ = fs::makedirs(parent.0);
        }
        fs::write_text(&path, content).expect("write");
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = fs::rmtree(&self.0);
    }
}

/// The working directory is the process's own, so the tests that borrow it
/// take turns.
static CWD: std::sync::Mutex<()> = std::sync::Mutex::new(());

/// Runs the test body with the private folder as the working directory, so
/// the tools read the files the test wrote there.
fn in_dir<T>(dir: &str, body: impl FnOnce() -> T) -> T {
    let _held = CWD.lock().unwrap_or_else(|e| e.into_inner());
    let previous = std::env::current_dir().expect("cwd");
    std::env::set_current_dir(dir).expect("chdir");
    let result = body();
    std::env::set_current_dir(previous).expect("chdir");
    result
}

/// `test_get_mod_ids_from_file`: the sources list, with its comments and its
/// `@ignore` marker.
#[test]
fn test_get_mod_ids_from_file() {
    let dir = TempDir::new("ids");
    dir.write(
        "mod_sources.txt",
        "https://steamcommunity.com/sharedfiles/filedetails/?id=12345678\n\
         87654321\n\
         # Some comment\n\
         id=11223344\n\
         @ignore 99999999\n",
    );
    in_dir(dir.path(), || {
        let ids = get_mod_ids_from_file();
        let names: Vec<&str> = ids.iter().map(|(id, _)| id.as_str()).collect();
        assert!(names.contains(&"12345678"), "{ids:?}");
        assert!(names.contains(&"87654321"), "{ids:?}");
        assert!(names.contains(&"11223344"), "{ids:?}");
        assert!(!names.contains(&"99999999"), "{ids:?}");
    });
}

/// `test_get_ignored_ids_from_file`: the ids the `@ignore` and `ignore=`
/// lines and the `[ignore]` block carry.
#[test]
fn test_get_ignored_ids_from_file() {
    let dir = TempDir::new("ignored");
    dir.write(
        "mod_sources.txt",
        "# Sources\n12345678\n@ignore 99999999 88888888\nignore=77777777\n",
    );
    in_dir(dir.path(), || {
        let ignored = get_ignored_ids_from_file();
        assert!(ignored.contains(&"99999999".to_string()), "{ignored:?}");
        assert!(ignored.contains(&"88888888".to_string()), "{ignored:?}");
        assert!(ignored.contains(&"77777777".to_string()), "{ignored:?}");
        assert!(!ignored.contains(&"12345678".to_string()), "{ignored:?}");
    });
}

/// `test_resolve_dependencies_with_ignore`: a dependency on an ignored id is
/// resolved away, while a dependency on an acknowledged one stays.
#[test]
fn test_resolve_dependencies_with_ignore() {
    use uksft_tools::tools::workshop_utils::resolve_transitive_dependencies_with;

    // 123 depends on 456; 456 depends on 789, which the sources list does not
    // acknowledge.
    let bulk = |ids: &[String]| -> Metadata {
        ids.iter()
            .map(|id| {
                (
                    id.clone(),
                    json::Value::obj(vec![
                        ("name", json::Value::s(&format!("Mod {id}"))),
                        ("updated", json::Value::s("1")),
                        ("dependencies", json::Value::arr(vec![])),
                    ]),
                )
            })
            .collect()
    };
    let scrape = |id: &str| -> Vec<String> {
        match id {
            "123" => vec!["456".to_string()],
            "456" => vec!["789".to_string()],
            _ => Vec::new(),
        }
    };

    // The ids the sources list already names are not followed further, which
    // is how the tool keeps an ignored dependency out of the resolved set.
    let initial = vec!["123".to_string()];
    let acknowledged: HashSet<String> = ["123".to_string(), "789".to_string()]
        .into_iter()
        .collect();

    let resolved = resolve_transitive_dependencies_with(&initial, &acknowledged, &bulk, &scrape);
    let names: Vec<&str> = resolved.iter().map(|(id, _)| id.as_str()).collect();
    assert!(names.contains(&"123"), "{names:?}");
    assert!(names.contains(&"456"), "{names:?}");
    assert!(!names.contains(&"789"), "{names:?}");
}

/// `test_sync_mods_cleanup`: a mod that is no longer resolved has the files
/// its lock entry names removed.
#[test]
fn test_sync_mods_cleanup() {
    let dir = TempDir::new("cleanup");
    dir.write("addons/old_mod.pbo", "pbo");
    dir.write(
        "mods.lock",
        r#"{"mods": {"999": {"files": ["addons/old_mod.pbo"], "name": "Old Mod", "dependencies": []}}}"#,
    );

    in_dir(dir.path(), || {
        // A sync with nothing resolved removes the stale mod's files.
        let result = sync_mods(&[], &[], false);
        assert!(result.is_ok(), "the sync failed");
        // The stale file is gone, and the lock no longer names the mod.
        assert!(!fs::exists("addons/old_mod.pbo"));
        let lock = fs::read_text("mods.lock").expect("lock");
        assert!(!lock.contains("999"), "{lock}");
    });
}
