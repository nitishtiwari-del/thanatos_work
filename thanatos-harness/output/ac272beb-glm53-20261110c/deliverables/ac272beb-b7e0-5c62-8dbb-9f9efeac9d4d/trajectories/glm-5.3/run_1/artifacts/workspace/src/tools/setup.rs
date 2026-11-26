//! `setup.py`: installs the toolbox into a project: the tools folder, the
//! HEMTT hooks and scripts, the GitHub workflows, the build scripts, the
//! metadata docs and the unit key.

use crate::py::fs;
use crate::tools::{outln, tools_root};

/// `shutil.copytree`, with a failed copy reported rather than raised, since
/// the original's traceback names no message of its own.
fn copytree(src: &str, dest: &str) -> bool {
    match fs::copytree(src, dest, true) {
        Ok(()) => true,
        Err(e) => {
            outln(&format!("❌ Could not copy {src}: {e}"));
            false
        }
    }
}

/// The scripts the project builds with, refreshed on every setup.
const ENTRY_POINTS: &[&str] = &["build.sh", "release.sh", "bootstrap.sh", "install_mikero.sh"];

/// The metadata docs every project of the unit carries.
const DOC_FILES: &[(&str, &str)] = &[
    ("CODE_OF_CONDUCT.md", "CODE_OF_CONDUCT.md"),
    ("SECURITY.md", "SECURITY.md"),
    ("CONTRIBUTORS", "CONTRIBUTORS"),
    (".gitignore_template", ".gitignore"),
];

/// `setup_project`: the toolbox's pieces, laid out in the project.
fn setup_project(tools_src: &str, project_root: &str) {
    outln(&format!(
        "Setting up UKSFTA Tools in: {}",
        fs::resolve(project_root)
    ));

    // 1. The tools folder, as real files, which the CI reads.
    let tools_dest = fs::join(project_root, "tools");
    if fs::exists(&tools_dest) {
        if fs::PyPath::new(&tools_dest).is_symlink() {
            let _ = std::fs::remove_file(&tools_dest);
        } else {
            let _ = fs::rmtree(&tools_dest);
        }
    }
    if copytree(&fs::join(tools_src, "tools"), &tools_dest) {
        outln("  ✅ Copied: tools/ directory (Real files for CI)");
    }

    // 2. The HEMTT hooks and scripts, overwritten.
    for folder in ["hooks", "scripts"] {
        let src = fs::join(&fs::join(tools_src, "hemtt"), folder);
        let dest = fs::join(&fs::join(project_root, ".hemtt"), folder);
        if fs::exists(&src) {
            if fs::exists(&dest) {
                let _ = fs::rmtree(&dest);
            }
            let _ = fs::makedirs(&fs::dirname(&dest));
            if copytree(&src, &dest) {
                outln(&format!("  ✅ Refreshed: .hemtt/{folder}"));
            }
        }
    }

    // 3. The GitHub workflows.
    let github_src = fs::join(&fs::join(tools_src, ".github"), "workflows");
    let github_dest = fs::join(&fs::join(project_root, ".github"), "workflows");
    if fs::exists(&github_src) {
        let _ = fs::makedirs(&fs::join(project_root, ".github"));
        if fs::exists(&github_dest) {
            let _ = fs::rmtree(&github_dest);
        }
        if copytree(&github_src, &github_dest) {
            outln("  ✅ Refreshed: .github/workflows");
        }
    }

    // 4. The entry points the project builds with.
    for script in ENTRY_POINTS {
        let src = fs::join(tools_src, script);
        let dest = fs::join(project_root, script);
        if fs::exists(&src) {
            if fs::exists(&dest) {
                let _ = std::fs::remove_file(&dest);
            }
            if fs::copy2(&src, &dest).is_ok() {
                let _ = fs::chmod(&dest, 0o755);
                outln(&format!("  ✅ Force Updated: {script}"));
            }
        }
    }

    // 5. The metadata docs.
    for (src_name, dest_name) in DOC_FILES {
        let src = fs::join(tools_src, src_name);
        let dest = fs::join(project_root, dest_name);
        if fs::exists(&src) && fs::copy2(&src, &dest).is_ok() {
            outln(&format!("  ✅ Updated: {dest_name}"));
        }
    }

    // 6. The unit's public key.
    let key_src = fs::join(&fs::join(tools_src, "keys"), "uksfta.bikey");
    let key_dest = fs::join(&fs::join(project_root, "keys"), "uksfta.bikey");
    if fs::exists(&key_src) {
        let _ = fs::makedirs(&fs::join(project_root, "keys"));
        if fs::copy2(&key_src, &key_dest).is_ok() {
            outln("  ✅ Synced Key: uksfta.bikey");
        }
    }

    outln("\nSetup complete! Project is now production-ready.");
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    // The project root: the one holding the tools submodule, or the parent of
    // the toolbox itself, exactly as the original detects it.
    let (project_root, tools_src) = if fs::exists(".uksf_tools") {
        (".".to_string(), ".uksf_tools".to_string())
    } else {
        ("..".to_string(), tools_root())
    };
    setup_project(&tools_src, &project_root);
    0
}
