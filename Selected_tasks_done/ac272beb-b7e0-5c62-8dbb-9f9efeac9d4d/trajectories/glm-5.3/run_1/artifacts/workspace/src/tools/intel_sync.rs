//! `intel_sync.py`: pulls the community's map definitions into the site's
//! data archive.

use crate::py::{fs, proc};
use crate::tools::outln;

/// The repository the community's map definitions live in.
const REPO_URL: &str = "https://github.com/jetelain/Arma3Map.git";

/// `sync_community_intel`: the clone, the archive and the registry copy.
fn sync_community_intel(project_root: &str) {
    let temp_dir = ".community_intel_temp";
    let archive_dir = fs::PyPath::new(project_root).join("data_archive").join("community");

    outln(&format!("📡 [Intel Sync] Fetching Community Archive to: {}", archive_dir.as_str()));

    if fs::exists(temp_dir) {
        fs::rmtree_best_effort(temp_dir);
    }

    // `check=True`: a failed clone is reported, and nothing is archived.
    let clone_ok = match proc::run_inherit(
        &["git", "clone", "--depth", "1", REPO_URL, temp_dir],
        None,
        true,
    ) {
        Ok(0) => true,
        Ok(status) => {
            let cmd = vec!["git", "clone", "--depth", "1", REPO_URL, temp_dir];
            outln(&format!("❌ Sync Failed: {}", proc::called_process_message(&cmd, status)));
            false
        }
        // A `git` the environment does not carry fails the same way the
        // original's `except` reports it.
        Err(e) => {
            outln(&format!("❌ Sync Failed: {e}"));
            false
        }
    };
    if !clone_ok {
        if fs::exists(temp_dir) {
            fs::rmtree_best_effort(temp_dir);
        }
        return;
    }
    if let Err(e) = fs::makedirs(&archive_dir.join("maps").as_str()) {
        outln(&format!("❌ Sync Failed: {e}"));
        return;
    }

    outln("  └─ Archiving intelligence metadata...");
    if fs::exists(&archive_dir.join("maps").as_str()) {
        fs::rmtree_best_effort(&archive_dir.join("maps").as_str());
    }
    if let Err(e) = fs::copytree(
        &fs::PyPath::new(temp_dir).join("maps").as_str(),
        &archive_dir.join("maps").as_str(),
        true,
    ) {
        outln(&format!("❌ Sync Failed: {e}"));
        return;
    }

    if fs::exists(&fs::PyPath::new(temp_dir).join("icons").as_str()) {
        if fs::exists(&archive_dir.join("icons").as_str()) {
            fs::rmtree_best_effort(&archive_dir.join("icons").as_str());
        }
        if let Err(e) = fs::copytree(
            &fs::PyPath::new(temp_dir).join("icons").as_str(),
            &archive_dir.join("icons").as_str(),
            true,
        ) {
            outln(&format!("❌ Sync Failed: {e}"));
            return;
        }
    }

    // Only the master registry reaches the site's static folder.
    outln("  └─ Updating Hugo discovery registry...");
    let hugo_registry = fs::PyPath::new(project_root)
        .join("web")
        .join("static")
        .join("community")
        .join("maps");
    if let Err(e) = fs::makedirs(hugo_registry.as_str()) {
        outln(&format!("❌ Sync Failed: {e}"));
        return;
    }
    if let Err(e) = fs::copy2(
        &archive_dir.join("maps").join("all.json").as_str(),
        &hugo_registry.join("all.json").as_str(),
    ) {
        outln(&format!("❌ Sync Failed: {e}"));
        return;
    }

    outln("✅ Sync Complete. Build speed preserved.");
    // The temporary clone leaves with the sync, as `finally` sees to.
    if fs::exists(temp_dir) {
        fs::rmtree_best_effort(temp_dir);
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    // The project root: this folder, or its parent when it holds no site.
    let mut root = ".".to_string();
    if !fs::exists("./web") && fs::exists("..") {
        root = "..".to_string();
    }
    sync_community_intel(&root);
    0
}
