//! `mission_auditor.py`: the addons a mission PBO requires, sorted into the
//! project's own, the well-known externals, and the missing.

use crate::py::{fs, proc, pyregex};
use std::collections::BTreeSet;

/// The externals a unit mission may rely on without a local patch.
const KNOWN_EXTERNALS: &[&str] = &[
    "A3_", "cba_", "ace_", "task_force_radio", "acre_", "rhsusf_", "rhs_", "cup_", "uk3cb_",
];

/// `get_mission_addons`: the addons named in a mission PBO's `mission.sqm`.
fn get_mission_addons(pbo_path: &str, temp_dir: &str) -> Option<Vec<String>> {
    let pbo_path = fs::abspath(pbo_path);
    let temp_dir = fs::abspath(temp_dir);

    // The temp folder starts empty, as the original rmtree's it first.
    if fs::exists(&temp_dir) {
        let _ = fs::rmtree(&temp_dir);
    }
    if fs::makedirs(&temp_dir).is_err() {
        return None;
    }

    // `extractpbo`'s stdout is discarded; only its failure matters.
    let extract = |sqm: &str| {
        let cmd = vec![
            "extractpbo".to_string(),
            "-P".to_string(),
            format!("-F={sqm}"),
            pbo_path.clone(),
            temp_dir.clone(),
        ];
        let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
        proc::run_capture(&refs, None, None, true)
    };
    match extract("mission.sqm") {
        Ok(o) if o.status == 0 => {}
        Ok(_) => {
            // The case-sensitive spelling, tried once more.
            match extract("Mission.sqm") {
                Ok(o) if o.status == 0 => {}
                _ => return None,
            }
        }
        // A program the environment does not carry stops the audit, as the
        // original's uncaught `FileNotFoundError` does.
        Err(e) => crate::tools::crash(&e.to_string()),
    }

    // The extracted file, which may sit nested in the temp tree.
    let mut sqm_path: Option<String> = None;
    for item in fs::walk(&temp_dir) {
        for f in &item.files {
            if f.to_lowercase() == "mission.sqm" {
                sqm_path = Some(fs::join(&item.root, f));
                break;
            }
        }
        if sqm_path.is_some() {
            break;
        }
    }
    let sqm_path = sqm_path?;
    if !fs::exists(&sqm_path) {
        return None;
    }

    // A binary `mission.sqm` is derapified first, best effort.
    let cmd = vec!["derap".to_string(), sqm_path.clone()];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    let _ = proc::run_capture(&refs, None, None, true);

    // The addons the two `addons` blocks name, as a sorted set.
    let content = fs::read_text_ignore(&sqm_path).unwrap_or_default();
    let re = pyregex::compile(
        r"addons(?:Auto)?\[\]\s*=\s*\{([^}]*)\}",
        pyregex::Flags {
            multiline: true,
            dot_all: true,
            ..pyregex::Flags::default()
        },
    )
    .expect("static pattern");
    let mut addons = BTreeSet::new();
    for m in re.find_iter(&content) {
        if let Some(group) = m.group(1) {
            for item in group.split(',') {
                let item = item
                    .trim()
                    .replace('"', "")
                    .replace('\'', "");
                if !item.is_empty() {
                    addons.insert(item);
                }
            }
        }
    }
    Some(addons.into_iter().collect())
}

/// `audit_mission`: the addons, resolved against what the unit ships.
pub fn audit_mission(
    pbo_path: &str,
    local_patches: &[String],
) -> Option<Vec<(String, Vec<String>)>> {
    crate::tools::outln(&format!("🔮 Auditing Mission: {}", fs::basename(pbo_path)));

    let temp_dir = "/tmp/uksfta_audit";
    let required = get_mission_addons(pbo_path, temp_dir)?;

    let mut missing = Vec::new();
    let mut resolved_local = Vec::new();
    let mut resolved_external = Vec::new();
    for req in &required {
        if local_patches.contains(req) {
            resolved_local.push(req.clone());
        } else if KNOWN_EXTERNALS
            .iter()
            .any(|ext| req.to_lowercase().starts_with(&ext.to_lowercase()))
        {
            resolved_external.push(req.clone());
        } else {
            missing.push(req.clone());
        }
    }

    Some(vec![
        ("required".to_string(), required),
        ("local".to_string(), resolved_local),
        ("external".to_string(), resolved_external),
        ("missing".to_string(), missing),
    ])
}

/// The tool's entry point; the original defines no command line of its own.
pub fn run(_argv: &[String]) -> i32 {
    0
}
