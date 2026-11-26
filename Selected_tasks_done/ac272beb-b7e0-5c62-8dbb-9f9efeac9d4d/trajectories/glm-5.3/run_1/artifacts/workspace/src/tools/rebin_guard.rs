//! `rebin_guard.py`: whether a P3D is ready to binarize, checked with the
//! toolbox's debinarizer.

use crate::py::{fs, proc, pyregex};
use crate::tools::{outln, tools_root};

/// The toolbox's debinarizer, as the original locates it.
fn debinarizer() -> fs::PyPath {
    fs::PyPath::new(&tools_root())
        .join("bin")
        .join("linux-x64")
        .join("debinarizer")
}

/// `check_geometry_health`: whether the asset survives binarization.
///
/// The missing binary is reported as a truthy answer, exactly as the
/// original's string return does, so the run still ends in success.
enum Health {
    /// The binary the audit needs is absent.
    Missing,
    /// The audit found a failure.
    Fail,
    /// The asset is ready.
    Pass,
}

fn check_geometry_health(p3d_path: &str) -> Health {
    if !debinarizer().exists() {
        outln("❌ Binary Missing");
        return Health::Missing;
    }

    outln(&format!("\n[*] Checking Binarization Readiness: {}", fs::basename(p3d_path)));

    // 1. The critical LODs.
    let cmd = vec![
        debinarizer().as_str().to_string(),
        p3d_path.to_string(),
        "-audit-lods".to_string(),
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    // The original's `except` accepts any failure to run the binary.
    if let Ok(o) = proc::run_capture(&refs, None, Some(10.0), true) {
        if o.stdout.contains("MISSING GEOMETRY") {
            outln("  ❌ FAIL: Missing Geometry LOD (Server crash risk).");
            return Health::Fail;
        }
        if o.stdout.contains("MISSING SHADOW") {
            outln("  ⚠️  WARN: Missing Shadow Volume (Client visual artifact).");
        }
    }

    // 2. The path normalisation.
    let cmd_info = vec![
        debinarizer().as_str().to_string(),
        p3d_path.to_string(),
        "-info".to_string(),
    ];
    let refs: Vec<&str> = cmd_info.iter().map(String::as_str).collect();
    if let Ok(o) = proc::run_capture(&refs, None, Some(10.0), true) {
        let re = pyregex::compile(
            r"[a-z]:\\",
            pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() },
        )
        .expect("static pattern");
        if let Some(m) = re.search(&o.stdout) {
            outln(&format!("  ❌ FAIL: Non-normalized path detected: {}", m.group0()));
            return Health::Fail;
        }
    }

    outln("  ✅ PASS: Asset is ready for binarization.");
    Health::Pass
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: rebin_guard.py <file.p3d>");
        return 1;
    }

    // Only the audit's own failure fails the run; the missing binary, like
    // the original's truthy string, does not.
    if matches!(check_geometry_health(&argv[0]), Health::Fail) {
        return 1;
    }
    0
}
