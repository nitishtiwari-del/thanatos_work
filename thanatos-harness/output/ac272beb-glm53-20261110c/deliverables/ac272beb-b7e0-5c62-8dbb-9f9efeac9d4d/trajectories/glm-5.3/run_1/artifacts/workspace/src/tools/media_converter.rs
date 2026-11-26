//! `media_converter.py`: media files turned into the formats Arma 3 reads,
//! through `ffmpeg` and `armake`.

use crate::py::{fs, proc};
use crate::tools::outln;

/// Whether a program the conversion needs answers at all.
fn has_program(program: &str) -> bool {
    proc::run_capture(&[program, "-version"], None, None, true).is_ok()
}

/// `convert_audio`: an Arma-optimised Ogg Vorbis file.
fn convert_audio(input_path: &str) {
    let output_path = format!("{}.ogg", fs::splitext(input_path).0);
    outln(&format!("🎵 Converting Audio: {input_path} -> {output_path}"));
    // `check=True`: the conversion's own failure is the failure.
    let cmd = vec![
        "ffmpeg".to_string(),
        "-y".to_string(),
        "-i".to_string(),
        input_path.to_string(),
        "-c:a".to_string(),
        "libvorbis".to_string(),
        "-q:a".to_string(),
        "5".to_string(),
        output_path,
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_inherit(&refs, None, true) {
        Ok(0) => {}
        Ok(status) => {
            crate::tools::crash(&proc::called_process_message(&refs, status));
        }
        Err(e) => crate::tools::crash(&e.to_string()),
    }
}

/// `convert_video`: an Arma-optimised Ogg Theora file.
fn convert_video(input_path: &str) {
    let output_path = format!("{}.ogv", fs::splitext(input_path).0);
    outln(&format!("🎬 Converting Video: {input_path} -> {output_path}"));
    let cmd = vec![
        "ffmpeg".to_string(),
        "-y".to_string(),
        "-i".to_string(),
        input_path.to_string(),
        "-c:v".to_string(),
        "libtheora".to_string(),
        "-q:v".to_string(),
        "7".to_string(),
        "-c:a".to_string(),
        "libvorbis".to_string(),
        "-q:a".to_string(),
        "5".to_string(),
        output_path,
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_inherit(&refs, None, true) {
        Ok(0) => {}
        Ok(status) => {
            crate::tools::crash(&proc::called_process_message(&refs, status));
        }
        Err(e) => crate::tools::crash(&e.to_string()),
    }
}

/// `convert_image`: an Arma-native PAA texture.
fn convert_image(input_path: &str) {
    let output_path = format!("{}.paa", fs::splitext(input_path).0);
    outln(&format!("🖼️ Converting Image: {input_path} -> {output_path}"));
    let cmd = vec![
        "armake".to_string(),
        "img2paa".to_string(),
        "-f".to_string(),
        "-z".to_string(),
        input_path.to_string(),
        output_path,
    ];
    let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
    match proc::run_inherit(&refs, None, true) {
        Ok(0) => {}
        Ok(status) => {
            crate::tools::crash(&proc::called_process_message(&refs, status));
        }
        Err(e) => crate::tools::crash(&e.to_string()),
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    // The programs the conversion paths need, as the original probes them.
    let has_ffmpeg = has_program("ffmpeg");
    let has_armake = match proc::run_capture(&["armake", "--version"], None, None, true) {
        Ok(_) => true,
        Err(_) => false,
    };

    if !has_ffmpeg && !has_armake {
        outln("❌ Error: Neither ffmpeg nor armake found.");
        return 1;
    }

    if argv.is_empty() {
        outln("Usage: media_converter.py <file1> <file2> ...");
        return 1;
    }

    for file_path in argv {
        if !fs::exists(file_path) {
            outln(&format!("⚠️ File not found: {file_path}"));
            continue;
        }

        let ext = fs::splitext(file_path).1.to_lowercase();
        if [".wav", ".mp3", ".m4a", ".flac"].contains(&ext.as_str()) {
            if has_ffmpeg {
                convert_audio(file_path);
            } else {
                outln(&format!("⚠️ Skipping {file_path}: ffmpeg not found"));
            }
        } else if [".mp4", ".mkv", ".mov", ".avi"].contains(&ext.as_str()) {
            if has_ffmpeg {
                convert_video(file_path);
            } else {
                outln(&format!("⚠️ Skipping {file_path}: ffmpeg not found"));
            }
        } else if [".png", ".jpg", ".jpeg"].contains(&ext.as_str()) {
            if has_armake {
                convert_image(file_path);
            } else {
                outln(&format!("⚠️ Skipping {file_path}: armake not found"));
            }
        } else {
            outln(&format!("❓ Unknown format for {file_path}"));
        }
    }
    0
}
