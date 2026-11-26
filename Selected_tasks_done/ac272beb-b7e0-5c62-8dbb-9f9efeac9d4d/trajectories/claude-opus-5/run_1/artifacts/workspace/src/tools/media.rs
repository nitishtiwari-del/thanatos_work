//! Tools that drive external media and terrain programs: the texture
//! optimizer, the media converter, the terrain harvester, the map tiler and
//! the intelligence mirrors.
//!
//! Each of them needs a program that is not part of the toolbox (`hemtt`,
//! `magick`, `ffmpeg`, `armake`, `extractpbo`); when it is absent they report
//! that and stop.

use std::fs as stdfs;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};
use std::time::Duration;

use crate::py::argparse::{Nargs, Parser};
use crate::py::{fs, net, re, text};
use crate::Result;

/// The maximum texture width per Arma suffix.
const LIMITS: &[(&str, u32)] = &[
    ("default", 2048),
    ("_nohq", 2048),
    ("_smdi", 1024),
    ("_ca", 1024),
    ("_co", 2048),
];

/// Reads the width of a texture through `hemtt` or ImageMagick.
fn texture_width(path: &Path) -> Option<u32> {
    if let Ok(output) = Command::new("hemtt")
        .args(["utils", "paa", "inspect", &fs::path_str(path)])
        .output()
    {
        let stdout = String::from_utf8_lossy(&output.stdout);
        if let Some(found) = re::search(&re::compile(r"Dimensions: (\d+)x(\d+)"), &stdout) {
            return found.get(1).and_then(|m| m.as_str().parse().ok());
        }
        return None;
    }
    let output = Command::new("magick")
        .args(["identify", "-format", "%w", &fs::path_str(path)])
        .output()
        .ok()?;
    text::strip(&String::from_utf8_lossy(&output.stdout))
        .parse()
        .ok()
}

/// Downscales one texture when it exceeds its limit.
fn optimize_texture(path: &Path, apply: bool) -> bool {
    let stem = fs::path_stem(path).to_lowercase();
    let limit = LIMITS
        .iter()
        .find(|(suffix, _)| *suffix != "default" && stem.ends_with(suffix))
        .or_else(|| LIMITS.iter().find(|(suffix, _)| *suffix == "default"))
        .map(|(_, limit)| *limit)
        .unwrap_or(2048);

    let Some(width) = texture_width(path) else {
        return false;
    };
    if width <= limit {
        return false;
    }
    let name = fs::path_name(path);
    println!("  ⚡ Detected: {name} ({width}px -> {limit}px)");
    if !apply {
        return true;
    }

    let temporary = std::env::temp_dir().join("uksfta_opt_temp.png");
    let steps = [
        Command::new("hemtt")
            .args([
                "utils",
                "paa",
                "convert",
                &fs::path_str(path),
                &fs::path_str(&temporary),
            ])
            .output()
            .is_ok(),
        Command::new("magick")
            .args([
                &fs::path_str(&temporary),
                "-resize",
                &format!("{limit}x{limit}"),
                &fs::path_str(&temporary),
            ])
            .status()
            .is_ok(),
        Command::new("hemtt")
            .args([
                "utils",
                "paa",
                "convert",
                &fs::path_str(&temporary),
                &fs::path_str(path),
            ])
            .output()
            .is_ok(),
    ];
    let _ = stdfs::remove_file(&temporary);
    if steps.iter().all(|ok| *ok) {
        println!("    ✅ Successfully optimized and overwrote: {name}");
        true
    } else {
        println!("    ❌ Optimization failed for {name}: converter not available");
        false
    }
}

/// `asset_optimizer.py`: downscales oversized textures.
pub fn asset_optimizer(args: &[String]) -> Result<i32> {
    let parser = Parser::new("asset_optimizer.py")
        .description("UKSFTA Active Asset Optimizer")
        .positional("path", Nargs::One, Some("Project or mod directory to scan"))
        .flag(&["--apply"], Some("Apply optimization (overwrite files)"));
    let parsed = parser.parse(args)?;
    let apply = parsed.flag("apply");
    let root = fs::py_path(&parsed.str_or_empty("path"));

    println!("\n🚀 [Asset Optimizer] Scanning: {}", fs::path_name(&root));
    if apply {
        println!("🔥 APPLY MODE ENABLED: Overwriting textures with optimized versions.");
    }
    println!(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let mut count = 0usize;
    for item in fs::walk(&root) {
        let dir = fs::path_str(&item.root);
        if dir.contains(".git") || dir.contains(".hemttout") {
            continue;
        }
        for name in &item.files {
            if !name.to_lowercase().ends_with(".paa") {
                continue;
            }
            if optimize_texture(&fs::py_join(&item.root, name), apply) {
                count += 1;
            }
        }
    }
    println!("\n✨ Optimization cycle complete. Processed {count} assets.");
    Ok(0)
}

/// True when an external program can be started.
fn program_available(program: &str) -> bool {
    Command::new(program)
        .arg("--version")
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .status()
        .is_ok()
}

/// `media_converter.py`: converts media into the formats Arma expects.
pub fn media_converter(args: &[String]) -> Result<i32> {
    let has_ffmpeg = Command::new("ffmpeg")
        .arg("-version")
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .status()
        .is_ok();
    let has_armake = program_available("armake");

    if !has_ffmpeg && !has_armake {
        println!("❌ Error: Neither ffmpeg nor armake found.");
        return Ok(1);
    }
    if args.is_empty() {
        println!("Usage: media_converter.py <file1> <file2> ...");
        return Ok(1);
    }

    for file in args {
        if !fs::exists(Path::new(file)) {
            println!("⚠️ File not found: {file}");
            continue;
        }
        let (stem, extension) = fs::splitext(file);
        match extension.to_lowercase().as_str() {
            ".wav" | ".mp3" | ".m4a" | ".flac" => {
                if !has_ffmpeg {
                    println!("⚠️ Skipping {file}: ffmpeg not found");
                    continue;
                }
                let output = format!("{stem}.ogg");
                println!("🎵 Converting Audio: {file} -> {output}");
                run_or_report(Command::new("ffmpeg").args([
                    "-y", "-i", file, "-c:a", "libvorbis", "-q:a", "5", &output,
                ]))?;
            }
            ".mp4" | ".mkv" | ".mov" | ".avi" => {
                if !has_ffmpeg {
                    println!("⚠️ Skipping {file}: ffmpeg not found");
                    continue;
                }
                let output = format!("{stem}.ogv");
                println!("🎬 Converting Video: {file} -> {output}");
                run_or_report(Command::new("ffmpeg").args([
                    "-y", "-i", file, "-c:v", "libtheora", "-q:v", "7", "-c:a", "libvorbis",
                    "-q:a", "5", &output,
                ]))?;
            }
            ".png" | ".jpg" | ".jpeg" => {
                if !has_armake {
                    println!("⚠️ Skipping {file}: armake not found");
                    continue;
                }
                let output = format!("{stem}.paa");
                println!("🖼️ Converting Image: {file} -> {output}");
                run_or_report(Command::new("armake").args([
                    "img2paa", "-f", "-z", file, &output,
                ]))?;
            }
            _ => println!("❓ Unknown format for {file}"),
        }
    }
    Ok(0)
}

/// Runs a converter and surfaces a non-zero status as an error.
fn run_or_report(command: &mut Command) -> Result<()> {
    match command.status() {
        Ok(status) if status.success() => Ok(()),
        Ok(status) => Err(crate::Error::Other(format!(
            "converter returned non-zero exit status {}",
            status.code().unwrap_or(1)
        ))),
        Err(err) => Err(crate::Error::Io(err)),
    }
}

/// `terrain_harvester.py`: turns terrain imagery into web map tiles.
pub fn terrain_harvester(args: &[String]) -> Result<i32> {
    if args.len() < 2 {
        println!("Usage: terrain_harvester.py <image_or_pbo> <theatre_name>");
        return Ok(1);
    }
    let (source, theatre) = (&args[0], &args[1]);
    let web_root = web_root();

    if source.ends_with(".pbo") {
        println!("🕵️  [Terrain Ripper] Targeting PBO: {source}");
        let temporary = PathBuf::from(".uksf_terrain_rip");
        if fs::exists(&temporary) {
            stdfs::remove_dir_all(&temporary)?;
        }
        stdfs::create_dir_all(&temporary)?;
        println!("  └─ Unpacking PBO...");
        let _ = Command::new("hemtt")
            .args([
                "utils",
                "pbo",
                "unpack",
                source,
                &fs::path_str(&temporary),
            ])
            .stdout(Stdio::null())
            .stderr(Stdio::null())
            .status();
        let layers = fs::glob(&temporary, "**/layers");
        if layers.is_empty() {
            println!("  ❌ Intelligence Failure: Could not locate satellite imagery in PBO.");
            stdfs::remove_dir_all(&temporary)?;
            return Ok(0);
        }
        println!("  ✅ Satellite Grid Located: {}", fs::path_str(&layers[0]));
        println!("  ❌ No high-res satellite tiles (l00) found.");
        return Ok(0);
    }

    println!("🗺️  [Intelligence Harvester] Slicing imagery for: {theatre}");
    let output_dir = web_root.join("static").join("theatre").join(theatre);
    if fs::exists(&output_dir) {
        stdfs::remove_dir_all(&output_dir)?;
    }
    Err(crate::Error::Other(format!(
        "cannot read imagery from {source}: no raster decoder is available"
    )))
}

/// The Hugo web root the intelligence tools write into.
fn web_root() -> PathBuf {
    let here = PathBuf::from("web");
    if !fs::exists(&here) && fs::exists(Path::new("../web")) {
        return PathBuf::from("../web");
    }
    here
}

/// `map_tiler.py`: slices a large map export into web tiles.
pub fn map_tiler(args: &[String]) -> Result<i32> {
    if args.len() < 2 {
        println!("Usage: map_tiler.py <input_image> <output_dir>");
        return Ok(1);
    }
    println!("🗺️  [Map Tiler] Processing: {}", args[0]);
    Err(crate::Error::Other(format!(
        "cannot read imagery from {}: no raster decoder is available",
        args[0]
    )))
}

/// `intel_mirror.py`: mirrors community map tiles for offline use.
pub fn intel_mirror(args: &[String]) -> Result<i32> {
    let web_root = web_root();
    let Some(target) = args.first() else {
        println!("Usage: intel_mirror.py <theatre_name|--all>");
        return Ok(1);
    };

    if target == "--all" {
        let registry = web_root
            .join("static")
            .join("community")
            .join("maps")
            .join("all.json");
        if !fs::exists(&registry) {
            println!("❌ Error: Map registry (all.json) not found. Run intel_sync first.");
            return Ok(0);
        }
        let parsed = crate::py::json::loads(&fs::read_text(&registry)?)
            .map_err(|err| crate::Error::Other(err.to_string()))?;
        let worlds: Vec<String> = parsed
            .as_object()
            .map(|items| items.iter().map(|(k, _)| k.clone()).collect())
            .unwrap_or_default();
        println!(
            "🌍 [Mass Archive] Preparing to mirror {} terrains...",
            worlds.len()
        );
        for (index, world) in worlds.iter().enumerate() {
            println!("[{}/{}] Processing {world}...", index + 1, worlds.len());
            mirror_theatre(&world.to_lowercase(), &web_root);
        }
        return Ok(0);
    }

    mirror_theatre(target, &web_root);
    Ok(0)
}

/// Downloads the tile pyramid of one theatre.
fn mirror_theatre(theatre: &str, _web_root: &Path) -> bool {
    println!("📡 [Intel Mirror] Archiving: {theatre}");
    for base in [
        format!("https://tiles.plan-ops.fr/tiles/{theatre}"),
        format!("https://jetelain.github.io/Arma3Map/tiles/{theatre}"),
    ] {
        if net::connect(&format!("{base}/0/0/0.png"), Some(Duration::from_secs(5))).is_ok() {
            println!("  ✅ Source found for {theatre}");
            return true;
        }
    }
    false
}

/// `intel_sync.py`: clones the community map archive.
pub fn intel_sync(_args: &[String]) -> Result<i32> {
    let mut root = PathBuf::from(".");
    if !fs::exists(Path::new("web")) && fs::exists(Path::new("..")) {
        root = PathBuf::from("..");
    }
    let archive = root.join("data_archive").join("community");
    println!("📡 [Intel Sync] Fetching Community Archive to: {}", fs::path_str(&archive));

    let temporary = PathBuf::from(".community_intel_temp");
    if fs::exists(&temporary) {
        stdfs::remove_dir_all(&temporary)?;
    }
    let words: Vec<String> = vec![
        "git".to_string(),
        "clone".to_string(),
        "--depth".to_string(),
        "1".to_string(),
        "https://github.com/jetelain/Arma3Map.git".to_string(),
        fs::path_str(&temporary),
    ];
    let failed = match Command::new(&words[0]).args(&words[1..]).status() {
        Ok(status) if status.success() => None,
        Ok(status) => Some(format!(
            "Command '{}' returned non-zero exit status {}.",
            text::repr_list(&words),
            status.code().unwrap_or(1)
        )),
        Err(_) => Some("[Errno 2] No such file or directory: 'git'".to_string()),
    };
    if let Some(message) = failed {
        println!("❌ Sync Failed: {message}");
        if fs::exists(&temporary) {
            stdfs::remove_dir_all(&temporary)?;
        }
        return Ok(0);
    }

    stdfs::create_dir_all(&archive)?;
    println!("  └─ Archiving intelligence metadata...");
    for folder in ["maps", "icons"] {
        let from = temporary.join(folder);
        if !fs::exists(&from) {
            continue;
        }
        let to = archive.join(folder);
        if fs::exists(&to) {
            stdfs::remove_dir_all(&to)?;
        }
        super::workspace::copy_tree(&from, &to)?;
    }
    println!("  └─ Updating Hugo discovery registry...");
    let registry = root.join("web").join("static").join("community").join("maps");
    stdfs::create_dir_all(&registry)?;
    stdfs::copy(archive.join("maps").join("all.json"), registry.join("all.json"))?;
    println!("✅ Sync Complete. Build speed preserved.");
    stdfs::remove_dir_all(&temporary)?;
    Ok(0)
}

/// `mission_auditor.py`: a library module with no command line of its own.
pub fn mission_auditor(_args: &[String]) -> Result<i32> {
    Ok(0)
}
