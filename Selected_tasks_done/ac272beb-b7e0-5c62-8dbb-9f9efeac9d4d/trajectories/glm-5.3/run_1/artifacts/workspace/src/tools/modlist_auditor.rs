//! `modlist_auditor.py`: audits the mods of a launcher preset against the
//! local Steam Workshop, down to the P3D lods the debinarizer checks.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, proc, pyregex};
use crate::tools::{outln, tools_root};

/// Where the Steam Workshop keeps Arma 3's content.
const WORKSHOP_ROOT: &str = "/ext/SteamLibrary/steamapps/workshop/content/107410";

/// The toolbox's debinarizer, as the original locates it.
fn debinarizer() -> fs::PyPath {
    fs::PyPath::new(&tools_root())
        .join("bin")
        .join("linux-x64")
        .join("debinarizer")
}

/// `get_ids_from_preset`: the Workshop ids an Arma 3 Launcher preset names.
fn get_ids_from_preset(html_path: &str) -> Vec<String> {
    // The original opens with `errors='ignore'`, which drops broken bytes.
    let Ok(content) = fs::read_text_ignore(html_path) else {
        return Vec::new();
    };
    let id_re = pyregex::compile(r"id=(\d+)", pyregex::Flags::default()).expect("static pattern");
    id_re
        .find_iter(&content)
        .into_iter()
        .filter_map(|m| m.group(1).map(str::to_string))
        .collect()
}

/// `audit_p3d_file`: whether a P3D's lods fail the debinarizer's audit.
fn audit_p3d_file(p3d_path: &str) -> (bool, String) {
    if !debinarizer().exists() {
        return (false, "Forensic binary missing".to_string());
    }
    let cmd = vec![
        debinarizer().as_str().to_string(),
        p3d_path.to_string(),
        "-audit-lods".to_string(),
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    // The original's `except` quietly accepts any failure to run.
    if let Ok(output) = proc::run_capture(&refs, None, Some(15.0), true) {
        if output.stdout.contains("FAIL") || output.stdout.contains("MISSING") {
            return (true, output.stdout.trim().to_string());
        }
    }
    (false, String::new())
}

/// `audit_modlist`: the preset's mods, one forensic pass each.
fn audit_modlist(html_path: &str, workshop_path: Option<&str>, deep_scan: bool) {
    let workshop = workshop_path.unwrap_or(WORKSHOP_ROOT);
    if !fs::exists(workshop) {
        outln(&format!("❌ Error: Steam Workshop directory not found at {workshop}"));
        return;
    }

    // The original collects the ids in a set; the audit order it implies is
    // the first occurrence of each id.
    let mut mod_ids: Vec<String> = Vec::new();
    for id in get_ids_from_preset(html_path) {
        if !mod_ids.contains(&id) {
            mod_ids.push(id);
        }
    }
    outln(&format!("\n🕵️  [Modlist Auditor] Analyzing {} mods...", mod_ids.len()));
    if deep_scan {
        outln("🔍 DEEP SCAN ENABLED: Unpacking PBOs for forensic inspection.");
    }
    outln(&format!("[*] Target Workshop: {workshop}"));
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut total_issues = 0usize;

    for mid in &mod_ids {
        let mod_dir = fs::PyPath::new(workshop).join(mid);
        if !mod_dir.exists() {
            outln(&format!("  [!] Mod {mid} is NOT downloaded locally. Skipping."));
            continue;
        }

        outln(&format!("\n[*] Auditing Mod: {mid}"));

        // 1. Loose P3Ds.
        let p3ds = mod_dir.rglob("*.p3d");
        let mut mod_issues = 0usize;
        for p in &p3ds {
            let (has_issue, detail) = audit_p3d_file(p.as_str());
            if has_issue {
                outln(&format!("    ❌ {}: {detail}", p.name()));
                mod_issues += 1;
            }
        }

        // 2. Packed PBOs, unpacked only when a deep scan is asked for.
        if deep_scan {
            let pbos = mod_dir.rglob("*.pbo");
            if !pbos.is_empty() {
                outln(&format!("    📦 Cracking {} PBOs...", pbos.len()));
                // `TemporaryDirectory` names a fresh folder under /tmp; the
                // name reaches no output, so the process's own id names it.
                let tmpdir = format!("/tmp/uksfta_audit_{}", std::process::id());
                for pbo in &pbos {
                    let cmd = vec![
                        "hemtt".to_string(),
                        "utils".to_string(),
                        "pbo".to_string(),
                        "unpack".to_string(),
                        pbo.as_str().to_string(),
                        tmpdir.to_string(),
                    ];
                    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
                    // `check=True`: a PBO that will not unpack is reported,
                    // as the original's `except` does.
                    match proc::run_capture(&refs, None, None, true) {
                        Ok(o) if o.status == 0 => {
                            let extracted = fs::PyPath::new(&tmpdir).rglob("*.p3d");
                            for ep in &extracted {
                                let (has_issue, detail) = audit_p3d_file(ep.as_str());
                                if has_issue {
                                    let rel = ep.relative_to(&fs::PyPath::new(&tmpdir));
                                    let rel_ep = match rel {
                                        Ok(p) => p.as_str().to_string(),
                                        // The file sits outside, which cannot
                                        // happen for a path rglob built.
                                        Err(_) => ep.as_str().to_string(),
                                    };
                                    outln(&format!("    ❌ {} > {rel_ep}: {detail}", pbo.name()));
                                    mod_issues += 1;
                                }
                            }
                            // The directory is cleared for the next PBO.
                            if let Ok(entries) = fs::PyPath::new(&tmpdir).iterdir() {
                                for item in entries {
                                    if item.is_dir() {
                                        fs::rmtree_best_effort(item.as_str());
                                    } else {
                                        let _ = std::fs::remove_file(item.as_str());
                                    }
                                }
                            }
                        }
                        Ok(o) => {
                            let msg = proc::called_process_message(&refs, o.status);
                            outln(&format!("    ⚠️  Failed to extract {}: {msg}", pbo.name()));
                        }
                        // A program the original could not start.
                        Err(e) => {
                            outln(&format!("    ⚠️  Failed to extract {}: {e}", pbo.name()));
                        }
                    }
                }
                // `TemporaryDirectory` removes itself when the block ends.
                fs::rmtree_best_effort(&tmpdir);
            }
        }

        if mod_issues == 0 {
            outln("    ✅ Integrity: PASS");
        } else {
            total_issues += mod_issues;
        }
    }

    outln("\n ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");
    outln(&format!("✨ Audit Complete. Total Asset Deficits Found: {total_issues}"));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("modlist_auditor.py", Some("UKSFTA Modlist Auditor"), true);
parser.add_positional(
        "file",
        crate::py::arg::Nargs::One,
        None,
        None,
        Some("Launcher preset HTML"),
    );
    parser.add_option(&["--workshop"], None, None, Some("Steam Workshop path override"), false);
    parser.add_store_true(&["--deep"], Some("Extract PBOs for forensic audit"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let file = args.str("file").unwrap_or("").to_string();
    let workshop = args.str("workshop").map(str::to_string);
    audit_modlist(&file, workshop.as_deref(), args.flag("deep"));
    0
}
