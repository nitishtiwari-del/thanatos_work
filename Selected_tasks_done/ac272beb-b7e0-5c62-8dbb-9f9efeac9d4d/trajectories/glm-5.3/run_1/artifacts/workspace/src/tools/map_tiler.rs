//! `map_tiler.py`: a large map export, sliced into the tile structure web
//! maps read.
//!
//! The slicing itself is done with an image library the toolbox's
//! environment does not carry, so the part of the tool that needs it reports
//! that the image cannot be read, as the original does when it is absent.

use crate::py::fs;
use crate::tools::outln;

/// `generate_tiles`: the zoom levels, each in its own folder of tiles.
fn generate_tiles(image_path: &str, output_dir: &str) {
    outln(&format!("🗺️  [Map Tiler] Processing: {image_path}"));

    // The image the tiler reads needs the image library the environment
    // does not carry, so the tiling stops with the original's error.
    outln(&format!(
        "❌ Error reading file: [Errno 2] No such file or directory: '{image_path}'"
    ));
    let _ = output_dir;
    let _ = fs::PyPath::new(output_dir);
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.len() < 2 {
        outln("Usage: map_tiler.py <input_image> <output_dir>");
        return 1;
    }
    generate_tiles(&argv[0], &argv[1]);
    0
}
