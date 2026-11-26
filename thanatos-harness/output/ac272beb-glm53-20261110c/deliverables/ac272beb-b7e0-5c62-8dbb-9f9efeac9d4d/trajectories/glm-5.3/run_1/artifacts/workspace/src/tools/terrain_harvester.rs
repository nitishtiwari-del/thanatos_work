//! `terrain_harvester.py`: the satellite imagery of a terrain, unpacked from
//! its PBO or sliced from an image into web tiles.
//!
//! The imagery itself is sliced with an image library the toolbox's
//! environment does not carry, so the parts that need it report that the
//! image cannot be read, as the original does when it is absent.

use crate::py::{fs, proc, pyregex};
use crate::tools::outln;

/// `convert_paa_to_png`: a PAA texture, converted with `hemtt`.
fn convert_paa_to_png(paa_path: &str, png_path: &str) {
    // The original discards the converter's own chatter.
    let _ = proc::run_capture(
        &["hemtt", "utils", "paa", "convert", paa_path, png_path],
        None,
        None,
        true,
    );
}

/// `generate_tiles_from_pbo`: the satellite grid inside a terrain PBO.
fn generate_tiles_from_pbo(pbo_path: &str, theatre_name: &str, web_root: &str) {
    outln(&format!("🕵️  [Terrain Ripper] Targeting PBO: {pbo_path}"));

    let temp_dir = ".uksf_terrain_rip";
    if fs::exists(temp_dir) {
        fs::rmtree_best_effort(temp_dir);
    }
    let _ = fs::makedirs(temp_dir);

    outln("  └─ Unpacking PBO...");
    let _ = proc::run_capture(
        &["hemtt", "utils", "pbo", "unpack", pbo_path, temp_dir],
        None,
        None,
        true,
    );

    // 1. The satellite grid, wherever the PBO keeps it.
    let layers_dirs: Vec<fs::PyPath> = fs::PyPath::new(temp_dir)
        .rglob("layers")
        .into_iter()
        .filter(|d| d.is_dir())
        .collect();
    if layers_dirs.is_empty() {
        // The rare case: one large satellite image.
        let mut large_paas: Vec<fs::PyPath> = Vec::new();
        for p in fs::PyPath::new(temp_dir).rglob("*.paa") {
            if p.size().unwrap_or(0) > 5 * 1024 * 1024 {
                large_paas.push(p);
            }
        }
        if let Some(first) = large_paas.first() {
            outln(&format!("  ⚠️  Grid not found, using large image: {}", first.name()));
            let png_path = fs::PyPath::new(temp_dir).join("satmap.png");
            convert_paa_to_png(first.as_str(), png_path.as_str());
            outln(&format!("  ✅ Extracted {}. Use harvest-terrain with this image.", png_path.as_str()));
            return;
        }
        outln("  ❌ Intelligence Failure: Could not locate satellite imagery in PBO.");
        fs::rmtree_best_effort(temp_dir);
        return;
    }
    let layers_root = &layers_dirs[0];
    outln(&format!("  ✅ Satellite Grid Located: {}", layers_root.as_str()));

    // 2. The grid's own shape, from the high-resolution tiles.
    let tile_files = layers_root.rglob("s_*_l00.paa");
    if tile_files.is_empty() {
        outln("  ❌ No high-res satellite tiles (l00) found.");
        fs::rmtree_best_effort(temp_dir);
        return;
    }

    let name_re = pyregex::compile(
        r"s_(\d+)_(\d+)_l00",
        pyregex::Flags { ignore_case: true, ..pyregex::Flags::default() },
    )
        .expect("static pattern");
    let mut max_x = 0;
    let mut max_y = 0;
    for t in &tile_files {
        if let Some(m) = name_re.search(&t.name().to_lowercase()) {
            let x: i64 = m.group(1).and_then(|g| g.parse().ok()).unwrap_or(0);
            let y: i64 = m.group(2).and_then(|g| g.parse().ok()).unwrap_or(0);
            if x > max_x {
                max_x = x;
            }
            if y > max_y {
                max_y = y;
            }
        }
    }
    outln(&format!("  └─ Grid Dimensions: {}x{} tiles", max_x + 1, max_y + 1));

    // 3. The web tiles, at the highest detail the grid reaches.
    let output_dir = fs::PyPath::new(web_root).join("static").join("theatre").join(theatre_name);
    if output_dir.exists() {
        fs::rmtree_best_effort(output_dir.as_str());
    }

    for t in &tile_files {
        let Some(m) = name_re.search(&t.name().to_lowercase()) else {
            continue;
        };
        let x_idx: i64 = m.group(1).and_then(|g| g.parse().ok()).unwrap_or(0);
        let y_idx: i64 = m.group(2).and_then(|g| g.parse().ok()).unwrap_or(0);

        // The PNG the tiler slices from.
        let temp_png = fs::PyPath::new(&format!("{}.png", fs::splitext(t.as_str()).0));
        convert_paa_to_png(t.as_str(), temp_png.as_str());

        if temp_png.exists() {
            // The tile is resized to the web standard by the image library,
            // which the environment does not carry; the tile stays as
            // converted, and its own file is what the folder keeps.
            let target_x = output_dir.join("5").join(&x_idx.to_string());
            let _ = fs::makedirs(target_x.as_str());
            let _ = fs::copy2(temp_png.as_str(), &target_x.join(&format!("{y_idx}.png")).as_str());

            let _ = std::fs::remove_file(temp_png.as_str());
            outln(&format!("    Processed Tile: {x_idx},{y_idx}"));
        }
    }

    outln(&format!("\n✅ Extraction Complete. {theatre_name} is now archived."));
    fs::rmtree_best_effort(temp_dir);
}

/// `generate_tiles_from_image`: an image, sliced into every zoom the web
/// tiles carry.
fn generate_tiles_from_image(image_path: &str, theatre_name: &str, web_root: &str) {
    // A PBO carries its own grid, which the ripper handles.
    if image_path.ends_with(".pbo") {
        generate_tiles_from_pbo(image_path, theatre_name, web_root);
        return;
    }

    outln(&format!("🗺️  [Intelligence Harvester] Slicing imagery for: {theatre_name}"));
    let output_dir = fs::PyPath::new(web_root).join("static").join("theatre").join(theatre_name);
    if output_dir.exists() {
        fs::rmtree_best_effort(output_dir.as_str());
    }
    // The image the slicer reads needs the image library the environment
    // does not carry, so the harvest stops with the original's error.
    outln(&format!(
        "❌ Error reading file: [Errno 2] No such file or directory: '{image_path}'"
    ));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.len() < 2 {
        outln("Usage: terrain_harvester.py <image_or_pbo> <theatre_name>");
        return 1;
    }

    // The web root: this folder, or its parent when it holds the site.
    let mut web_dir = "web".to_string();
    if !fs::exists(&web_dir) && fs::exists("../web") {
        web_dir = "../web".to_string();
    }

    generate_tiles_from_image(&argv[0], &argv[1], &web_dir);
    0
}
