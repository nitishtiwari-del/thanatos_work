//! `asset_optimizer.py`: the textures that exceed the limits their type
//! allows, reported or downscaled through `hemtt` and `magick`.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, proc, pyregex};
use crate::tools::outln;

/// The resolution limit each texture type carries, in the order the
/// original's mapping keeps.
const LIMITS: &[(&str, i64)] = &[
    ("default", 2048),
    ("_nohq", 2048),
    ("_smdi", 1024),
    ("_ca", 1024),
    ("_co", 2048),
];

/// `optimize_texture`: whether one texture needs the treatment.
fn optimize_texture(paa_path: &str, apply: bool) -> bool {
    let path = fs::PyPath::new(paa_path);
    let stem = fs::splitext(&path.name()).0.to_lowercase();
    let limit = LIMITS
        .iter()
        .find(|(s, _)| stem.ends_with(s))
        .map(|(_, l)| *l)
        .unwrap_or(2048);

    // 1. The texture's own dimensions, from `hemtt`, or `magick` when it
    //    cannot answer.
    let mut width: Option<i64> = None;
    if let Ok(res) = proc::run_capture(
        &["hemtt", "utils", "paa", "inspect", path.as_str()],
        None,
        None,
        true,
    ) {
        let re = pyregex::compile(r"Dimensions: (\d+)x(\d+)", pyregex::Flags::default())
            .expect("static pattern");
        if let Some(m) = re.search(&res.stdout) {
            width = m.group(1).and_then(|g| g.parse().ok());
        }
    }
    if width.is_none() {
        if let Ok(res) = proc::run_capture(
            &["magick", "identify", "-format", "%w", path.as_str()],
            None,
            None,
            true,
        ) {
            width = res.stdout.trim().parse().ok();
        }
    }
    let Some(width) = width else {
        return false;
    };

    if width > limit {
        outln(&format!("  ⚡ Detected: {} ({width}px -> {limit}px)", path.name()));
        if !apply {
            // Just reporting, as the original returns here.
            return true;
        }

        // The temporary folder the conversion works in.
        let tmpdir = format!("/tmp/uksfta_opt_{}", std::process::id());
        let tmp_png = fs::PyPath::new(&tmpdir).join("temp.png");
        let _ = fs::makedirs(&tmpdir);
        // A step of the conversion, `check=True` in the original.
        let step = |cmd: &[&str]| -> Result<(), String> {
            match proc::run_capture(cmd, None, None, true) {
                Ok(o) if o.status == 0 => Ok(()),
                Ok(o) => Err(proc::called_process_message(cmd, o.status)),
                // A program the environment does not carry.
                Err(e) => Err(e.to_string()),
            }
        };
        // A. PAA -> PNG, B. the resize, C. PNG -> PAA over the original.
        let converted = step(&["hemtt", "utils", "paa", "convert", path.as_str(), tmp_png.as_str()])
        .and_then(|()| {
            let resize = format!("{limit}x{limit}");
            step(&["magick", tmp_png.as_str(), "-resize", &resize, tmp_png.as_str()])
        })
        .and_then(|()| {
            step(&["hemtt", "utils", "paa", "convert", tmp_png.as_str(), path.as_str()])
        });

        return match converted {
            Ok(()) => {
                outln(&format!("    ✅ Successfully optimized and overwrote: {}", path.name()));
                fs::rmtree_best_effort(&tmpdir);
                true
            }
            Err(e) => {
                outln(&format!("    ❌ Optimization failed for {}: {e}", path.name()));
                fs::rmtree_best_effort(&tmpdir);
                false
            }
        };
    }
    false
}

/// `run_optimizer`: the project's textures, one cycle each.
fn run_optimizer(project_path: &str, apply: bool) {
    let project = fs::PyPath::new(project_path);
    outln(&format!("\n🚀 [Asset Optimizer] Scanning: {}", project.name()));
    if apply {
        outln("🔥 APPLY MODE ENABLED: Overwriting textures with optimized versions.");
    }
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut count = 0usize;
    for item in fs::walk(project.as_str()) {
        // The build's own folders are not the mod's assets; the original
        // checks for them as substrings of the root's path.
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            if f.to_lowercase().ends_with(".paa") {
                if optimize_texture(&fs::join(&item.root, f), apply) {
                    count += 1;
                }
            }
        }
    }

    outln(&format!("\n✨ Optimization cycle complete. Processed {count} assets."));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("asset_optimizer.py", Some("UKSFTA Active Asset Optimizer"), true);
    parser.add_positional(
        "path",
        crate::py::arg::Nargs::One,
        None,
        None,
        Some("Project or mod directory to scan"),
    );
    parser.add_store_true(&["--apply"], Some("Apply optimization (overwrite files)"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };
    run_optimizer(args.str("path").unwrap_or(""), args.flag("apply"));
    0
}
