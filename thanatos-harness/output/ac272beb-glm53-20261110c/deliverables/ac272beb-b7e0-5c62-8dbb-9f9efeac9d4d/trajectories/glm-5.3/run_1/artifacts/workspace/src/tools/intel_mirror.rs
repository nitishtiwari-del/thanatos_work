//! `intel_mirror.py`: archives the community map tiles the site serves.

use crate::py::{fs, json, proc};
use crate::tools::{outln, crash};

/// `download_tile`: one tile, written when it arrives.
fn download_tile(url: &str, dest: &str) -> bool {
    if fs::exists(dest) {
        return false;
    }
    // Without an HTTP client of our own the request goes out through `curl`,
    // as the port allows, with the original's timeout.
    let cmd = vec![
        "curl".to_string(),
        "-s".to_string(),
        "--max-time".to_string(),
        "5".to_string(),
        url.to_string(),
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_capture(&refs, None, None, true) {
        Ok(o) if o.status == 0 && !o.stdout.is_empty() => {
            let dest_path = fs::PyPath::new(dest);
            if let Err(_) = fs::makedirs(dest_path.parent().as_str()) {
                return false;
            }
            // A tile the server did not send is not archived.
            fs::write_text(dest, &o.stdout).is_ok()
        }
        _ => false,
    }
}

/// `mirror_theatre`: every tile of one theatre, as far as the sources reach.
fn mirror_theatre(theatre_name: &str, web_root: &str) -> bool {
    outln(&format!("📡 [Intel Mirror] Archiving: {theatre_name}"));
    let base_urls = [
        format!("https://tiles.plan-ops.fr/tiles/{theatre_name}"),
        format!("https://jetelain.github.io/Arma3Map/tiles/{theatre_name}"),
    ];
    let local_dir = fs::PyPath::new(web_root).join("static").join("theatre").join(theatre_name);
    let max_zoom = 5;

    for base_url in &base_urls {
        // The original mirrors the tiles in parallel; the archive it leaves
        // is the same however the work is ordered.
        let mut found_any = false;
        for z in 0..=max_zoom {
            let grid_size = 1u32 << z;
            for x in 0..grid_size {
                for y in 0..grid_size {
                    let url = format!("{base_url}/{z}/{x}/{y}.png");
                    let dest = local_dir
                        .join(&z.to_string())
                        .join(&x.to_string())
                        .join(&format!("{y}.png"));
                    if download_tile(&url, dest.as_str()) {
                        found_any = true;
                    }
                }
            }
        }
        if found_any {
            outln(&format!("  ✅ Source found for {theatre_name}"));
            return true;
        }
    }
    false
}

/// `mirror_all`: every theatre the registry knows.
fn mirror_all(web_root: &str) {
    let registry_path = fs::PyPath::new(web_root)
        .join("static")
        .join("community")
        .join("maps")
        .join("all.json");
    if !registry_path.exists() {
        outln("❌ Error: Map registry (all.json) not found. Run intel_sync first.");
        return;
    }
    let Ok(content) = fs::read_text(registry_path.as_str()) else {
        crash("Expecting value: line 1 column 1 (char 0)");
    };
    let Ok(maps) = json::loads(&content) else {
        crash("Expecting value: line 1 column 1 (char 0)");
    };
    let Some(entries) = maps.as_object() else {
        crash("Expecting value: line 1 column 1 (char 0)");
    };

    let total = entries.len();
    outln(&format!("🌍 [Mass Archive] Preparing to mirror {total} terrains..."));
    for (i, (world_name, _)) in entries.iter().enumerate() {
        outln(&format!("[{}/{}] Processing {world_name}...", i + 1, total));
        mirror_theatre(&world_name.to_lowercase(), web_root);
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut web_dir = "web".to_string();
    if !fs::exists(&web_dir) && fs::exists("../web") {
        web_dir = "../web".to_string();
    }

    if argv.is_empty() {
        outln("Usage: intel_mirror.py <theatre_name|--all>");
        return 1;
    }

    if argv[0] == "--all" {
        mirror_all(&web_dir);
    } else {
        mirror_theatre(&argv[0], &web_dir);
    }
    0
}
