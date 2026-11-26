//! The port of `tools/tests/test_remote_manager.py`: the fleet inventory's
//! node records, the managed key's path and the dry-run onboarding.

use uksft_tools::py::{fs, json};
use uksft_tools::tools::remote_manager::{add_to_inventory, generate_managed_key, setup_node};

/// The toolbox's data files are found through `UKSFTA_TOOLS_ROOT`, which is
/// the process's own, so the tests take turns holding it.
static ROOT: std::sync::Mutex<()> = std::sync::Mutex::new(());

/// A private folder to work in, removed when the test is done.
struct TempRoot(String);

impl TempRoot {
    fn new(tag: &str) -> Self {
        let dir = format!("/tmp/uksft_test_{tag}_{}", std::process::id());
        let _ = fs::rmtree(&dir);
        fs::makedirs(&dir).expect("temp dir");
        TempRoot(dir)
    }

    fn path(&self) -> &str {
        &self.0
    }

    /// Points the toolbox at this folder for the duration of the body.
    fn with_tools_root<T>(&self, body: impl FnOnce(&str) -> T) -> T {
        let _held = ROOT.lock().unwrap_or_else(|e| e.into_inner());
        std::env::set_var("UKSFTA_TOOLS_ROOT", self.0.as_str());
        let result = body(&self.0);
        std::env::remove_var("UKSFTA_TOOLS_ROOT");
        result
    }

    /// Writes a file into the folder, and the folders above it.
    fn write(&self, name: &str, content: &str) {
        let path = format!("{}/{}", self.0, name);
        if let Some(parent) = path.rsplit_once('/') {
            let _ = fs::makedirs(parent.0);
        }
        fs::write_text(&path, content).expect("write");
    }

    fn inventory(&self) -> String {
        format!("{}/remote/inventory/nodes.json", self.0)
    }
}

impl Drop for TempRoot {
    fn drop(&mut self) {
        let _ = fs::rmtree(&self.0);
    }
}

/// The hosts the inventory records.
fn hosts_of(data: &json::Value) -> Vec<(String, String)> {
    data.get("production_nodes")
        .and_then(|n| n.get("hosts"))
        .and_then(|h| h.as_object())
        .map(|h| {
            h.iter()
                .map(|(name, d)| {
                    (
                        name.clone(),
                        d.get("ansible_host").and_then(|v| v.as_str()).unwrap_or("").to_string(),
                    )
                })
                .collect()
        })
        .unwrap_or_default()
}

/// `test_add_to_inventory`: a new node lands in the inventory with its
/// address and its managed user.
#[test]
fn test_add_to_inventory() {
    let root = TempRoot::new("inventory");
    // The fleet's inventory folder, which the setup keeps in place.
    let _ = fs::makedirs(&format!("{}/remote/inventory", root.path()));
    root.with_tools_root(|_| {
        add_to_inventory("test-node", "1.2.3.4", false);

        assert!(fs::exists(&root.inventory()), "the inventory was not written");
        let data = json::loads(&fs::read_text(&root.inventory()).expect("inventory")).expect("json");
        let hosts = hosts_of(&data);
        assert!(
            hosts.contains(&("test-node".to_string(), "1.2.3.4".to_string())),
            "{hosts:?}"
        );
    });
}

/// `test_add_to_inventory_rename`: a node that changes its name takes the old
/// record's place.
#[test]
fn test_add_to_inventory_rename() {
    let root = TempRoot::new("rename");
    root.write(
        "remote/inventory/nodes.json",
        r#"{"production_nodes": {"hosts": {"old-name": {"ansible_host": "1.2.3.4", "ansible_user": "root"}}}}"#,
    );

    root.with_tools_root(|_| {
        add_to_inventory("new-name", "1.2.3.4", false);

        let data = json::loads(&fs::read_text(&root.inventory()).expect("inventory")).expect("json");
        let hosts = hosts_of(&data);
        assert!(
            hosts.contains(&("new-name".to_string(), "1.2.3.4".to_string())),
            "{hosts:?}"
        );
        assert!(
            !hosts.iter().any(|(name, _)| name == "old-name"),
            "{hosts:?}"
        );
    });
}

/// `test_generate_managed_key`: the managed key the toolbox keeps, which is
/// the one the fleet's nodes are given.
#[test]
fn test_generate_managed_key() {
    let root = TempRoot::new("key");
    root.write("remote/keys/uksfta_vps", "existing key");

    root.with_tools_root(|_| {
        // The key the toolbox already has is the key that is used.
        let key_path = generate_managed_key();
        assert!(key_path.as_str().contains("remote/keys/uksfta_vps"), "{}", key_path.as_str());
        assert!(key_path.exists());
    });
}

/// `test_setup_node_dry_run`: a dry-run onboarding reports what it would do,
/// and starts neither the key copy nor the provisioning itself.
#[test]
fn test_setup_node_dry_run() {
    let root = TempRoot::new("setup");
    // The managed key is already in place, so the onboarding needs no
    // `ssh-keygen` of its own.
    root.write("remote/keys/uksfta_vps", "existing key");

    root.with_tools_root(|_| {
        // Nothing of the fleet listens on the loopback, so the state audit
        // finds the node unprovisioned and reports the phases it would run.
        setup_node("root@127.0.0.1", Some("test"), true);

        // A dry run reports the node it would add and writes nothing.
        assert!(!fs::exists(&root.inventory()), "the inventory was written");
    });
}
