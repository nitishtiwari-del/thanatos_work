//! Tests for the remote manager, ported from `tools/tests/test_remote_manager.py`.

mod common;

use common::Scratch;
use uksft_tools::py::json::{loads, Json};
use uksft_tools::tools::remote::{add_to_inventory_at, managed_key_command};

/// The host names recorded in an inventory file.
fn hosts(path: &std::path::Path) -> Vec<(String, Json)> {
    let text = std::fs::read_to_string(path).expect("inventory readable");
    loads(&text)
        .expect("inventory is valid JSON")
        .get("production_nodes")
        .and_then(|nodes| nodes.get("hosts"))
        .and_then(|hosts| hosts.as_object())
        .cloned()
        .expect("inventory has hosts")
}

#[test]
fn add_to_inventory_records_a_new_node() {
    let scratch = Scratch::new("inventory-add");
    let inventory = scratch.path().join("test_nodes.json");

    add_to_inventory_at(&inventory, "test-node", "1.2.3.4", false).expect("node added");

    assert!(inventory.exists());
    let hosts = hosts(&inventory);
    let node = hosts
        .iter()
        .find(|(name, _)| name == "test-node")
        .map(|(_, entry)| entry)
        .expect("the new node is recorded");
    assert_eq!(
        node.get("ansible_host").and_then(|v| v.as_str()),
        Some("1.2.3.4")
    );
}

#[test]
fn add_to_inventory_renames_an_existing_host() {
    let scratch = Scratch::new("inventory-rename");
    let inventory = scratch.write(
        "test_nodes.json",
        r#"{"production_nodes": {"hosts": {"old-name": {"ansible_host": "1.2.3.4", "ansible_user": "root"}}}}"#,
    );

    add_to_inventory_at(&inventory, "new-name", "1.2.3.4", false).expect("node renamed");

    let hosts = hosts(&inventory);
    assert!(hosts.iter().any(|(name, _)| name == "new-name"));
    assert!(!hosts.iter().any(|(name, _)| name == "old-name"));
}

#[test]
fn add_to_inventory_dry_run_writes_nothing() {
    let scratch = Scratch::new("inventory-dry-run");
    let inventory = scratch.path().join("test_nodes.json");

    add_to_inventory_at(&inventory, "test-node", "1.2.3.4", true).expect("dry run succeeds");

    assert!(
        !inventory.exists(),
        "a dry run must not touch the inventory file"
    );
}

#[test]
fn generate_managed_key_uses_ssh_keygen() {
    let scratch = Scratch::new("managed-key");
    let words = managed_key_command(&scratch.path().join("uksfta_vps"));

    assert_eq!(words.first().map(String::as_str), Some("ssh-keygen"));
    assert!(words.contains(&"ed25519".to_string()));
    assert!(words
        .iter()
        .any(|word| word.ends_with("uksfta_vps")));
}
