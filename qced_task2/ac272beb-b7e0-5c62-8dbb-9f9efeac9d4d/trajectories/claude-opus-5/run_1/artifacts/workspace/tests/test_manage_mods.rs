//! Tests for the Workshop mod manager, ported from `tools/tests/test_manage_mods.py`.

mod common;

use std::collections::BTreeSet;

use common::{in_directory, Scratch};
use uksft_tools::tools::mod_manager::{
    ignored_ids_from, mod_ids_from, resolve_transitive_dependencies_with, sync_mods, ModMeta,
    WorkshopSource,
};

/// A canned Workshop that answers from a fixed script, like the Python mocks.
struct FakeWorkshop {
    metadata: Vec<(String, ModMeta)>,
    dependencies: Vec<(String, Vec<String>)>,
}

impl WorkshopSource for FakeWorkshop {
    fn bulk_metadata(&self, published_ids: &[String]) -> Vec<(String, ModMeta)> {
        self.metadata
            .iter()
            .filter(|(id, _)| published_ids.contains(id))
            .cloned()
            .collect()
    }

    fn required_items(&self, published_id: &str) -> BTreeSet<String> {
        self.dependencies
            .iter()
            .find(|(id, _)| id == published_id)
            .map(|(_, deps)| deps.iter().cloned().collect())
            .unwrap_or_default()
    }
}

fn meta(name: &str) -> ModMeta {
    ModMeta {
        name: name.to_string(),
        updated: "1".to_string(),
        size: 0,
        dependencies: Vec::new(),
    }
}

#[test]
fn get_mod_ids_from_file() {
    let scratch = Scratch::new("mod-ids");
    let sources = scratch.write(
        "mod_sources.txt",
        "        https://steamcommunity.com/sharedfiles/filedetails/?id=12345678\n\
         87654321\n\
         # Some comment\n\
         id=11223344\n\
         @ignore 99999999\n",
    );

    let ids = mod_ids_from(&sources);
    let names: Vec<&str> = ids.iter().map(|(id, _)| id.as_str()).collect();
    assert!(names.contains(&"12345678"));
    assert!(names.contains(&"87654321"));
    assert!(names.contains(&"11223344"));
    assert!(!names.contains(&"99999999"));
}

#[test]
fn get_ignored_ids_from_file() {
    let scratch = Scratch::new("ignored-ids");
    let sources = scratch.write(
        "mod_sources.txt",
        "# Sources\n12345678\n@ignore 99999999 88888888\nignore=77777777\n",
    );

    let ignored = ignored_ids_from(&sources);
    assert!(ignored.contains("99999999"));
    assert!(ignored.contains("88888888"));
    assert!(ignored.contains("77777777"));
    assert!(!ignored.contains("12345678"));
}

#[test]
fn resolve_dependencies_with_ignore() {
    // 123 depends on 456, and 456 depends on 789, which is acknowledged.
    let workshop = FakeWorkshop {
        metadata: vec![
            ("123".to_string(), meta("Mod 123")),
            ("456".to_string(), meta("Mod 456")),
        ],
        dependencies: vec![
            ("123".to_string(), vec!["456".to_string()]),
            ("456".to_string(), vec!["789".to_string()]),
        ],
    };
    let acknowledged: BTreeSet<String> =
        ["123".to_string(), "789".to_string()].into_iter().collect();

    let resolved = resolve_transitive_dependencies_with(
        &workshop,
        &["123".to_string()],
        &acknowledged,
    );
    let ids: Vec<&str> = resolved.iter().map(|(id, _)| id.as_str()).collect();

    assert!(ids.contains(&"123"));
    assert!(ids.contains(&"456"));
    assert!(!ids.contains(&"789"));
}

#[test]
fn sync_mods_cleans_up_removed_mods() {
    // Mod 999 was installed but is no longer part of the resolved set.
    let scratch = Scratch::new("sync-cleanup");
    scratch.write("addons/old_mod.pbo", "stale");
    scratch.write(
        "mods.lock",
        r#"{"mods": {"999": {"files": ["addons/old_mod.pbo"], "name": "Old Mod", "dependencies": []}}}"#,
    );

    let impact = in_directory(scratch.path(), || {
        sync_mods(&[], &[], false).expect("sync succeeds")
    });

    assert_eq!(impact.removed, vec!["Old Mod".to_string()]);
    assert!(
        !scratch.path().join("addons/old_mod.pbo").exists(),
        "the stale PBO of the removed mod should be deleted"
    );
}
