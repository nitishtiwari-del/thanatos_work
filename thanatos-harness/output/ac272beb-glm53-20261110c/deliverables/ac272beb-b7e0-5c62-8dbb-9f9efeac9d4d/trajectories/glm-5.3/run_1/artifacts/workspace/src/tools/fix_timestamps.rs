//! `fix_timestamps.py`: sets every file's modification time and rewrites
//! `meta.cpp`'s timestamp to the Windows value the launcher expects.

use crate::py::{fs, pyregex, pytime};
use crate::tools::{out, outln};

/// `get_win32_timestamp`: the current time in Windows FILETIME ticks.
fn get_win32_timestamp() -> i64 {
    let unix_now = pytime::DateTime::unix_now();
    ((unix_now + 11644473600.0) * 10000000.0) as i64
}

/// The readable form of a FILETIME, as the log line prints it.
fn win_filetime_readable(ft: i64) -> String {
    // 100ns intervals since Jan 1 1601, as `timedelta(microseconds=ft//10)`
    // counts them from that epoch.
    let micros = ft / 10;
    let epoch_secs = micros.div_euclid(1_000_000);
    let micro_rem = micros.rem_euclid(1_000_000);
    let unix = epoch_secs - 11644473600;
    let dt = pytime::DateTime::from_timestamp(unix as f64 + micro_rem as f64 / 1e6);
    dt.strftime("%Y-%m-%d %H:%M:%S")
}

/// `fix_meta_cpp`: the timestamp, name and published id of a `meta.cpp`.
fn fix_meta_cpp(file_path: &str, project_name: Option<&str>, published_id: Option<&str>) {
    if !fs::exists(file_path) {
        return;
    }
    let result = (|| -> Result<(), String> {
        let content = fs::read_text(file_path).map_err(|e| e.to_string())?;

        // 1. The timestamp.
        let new_timestamp = get_win32_timestamp();
        let ts_re = pyregex::compile(r"timestamp\s*=\s*\d+;", pyregex::Flags::default())
            .expect("static pattern");
        let content = ts_re.sub(&format!("timestamp = {new_timestamp};"), &content, None);

        // 2. The name, when the launcher needs it.
        let mut content = content;
        if let Some(project_name) = project_name {
            let name_re = pyregex::compile(r#"name\s*=\s*".*?";"#, pyregex::Flags::default())
                .expect("static pattern");
            content = name_re.sub(&format!("name = \"{project_name}\";"), &content, None);
        }

        // 3. The published id, when it is not the "unset" zero.
        if let Some(id) = published_id {
            if id != "0" {
                if content.to_lowercase().contains("publishedid") {
                    let id_re = pyregex::compile(
                        r"publishedid\s*=\s*\d+;",
                        pyregex::Flags::default(),
                    )
                        .expect("static pattern");
                    content = id_re.sub(&format!("publishedid = {id};"), &content, None);
                } else {
                    content.push_str(&format!("\npublishedid = {id};"));
                }
            }
        }

        fs::write_text(file_path, &content).map_err(|e| e.to_string())?;

        // The audit line: the id, the ticks and the readable time.
        let readable = win_filetime_readable(new_timestamp);
        outln(&format!(
            "  Normalized meta.cpp (ID: {id}, Time: {new_timestamp} | {readable})",
            id = published_id.unwrap_or("None"),
        ));
        Ok(())
    })();
    if let Err(e) = result {
        outln(&format!("  Warning: Could not update meta.cpp: {e}"));
    }
}

/// `fix_timestamps`: normalises a whole build tree.
fn fix_timestamps(directory: &str, project_name: Option<&str>, published_id: Option<&str>) {
    if !fs::exists(directory) {
        return;
    }
    let now = pytime::DateTime::unix_now();
    let mut count = 0usize;

    for item in fs::walk(directory) {
        for d in &item.dirs {
            let d_path = fs::join(&item.root, d);
            // The original's bare `except` ignores directories it cannot touch.
            if fs::utime(&d_path, now).is_ok() {
                count += 1;
                if count % 100 == 0 {
                    out(&format!("\r  Normalizing timestamps: {count} items..."));
                }
            }
        }
        for f in &item.files {
            let full_path = fs::join(&item.root, f);
            // The progress line is cleared for a `meta.cpp` fix line.
            if f.to_lowercase() == "meta.cpp" {
                out(&format!("\r{}\r", " ".repeat(50)));
                fix_meta_cpp(&full_path, project_name, published_id);
            }
            // Best effort, as the original's bare `except` is.
            if fs::utime(&full_path, now).is_ok() {
                count += 1;
                if count % 100 == 0 {
                    out(&format!("\r  Normalizing timestamps: {count} items..."));
                }
            }
        }
    }

    outln(&format!("\n  Success: {count} items normalized in {directory}"));
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let target = argv.first().cloned().unwrap_or_else(|| ".hemttout".to_string());
    let p_name = argv.get(1).cloned();
    let p_id = argv.get(2).cloned();

    if fs::is_file(&target) {
        if fs::basename(&target).to_lowercase() == "meta.cpp" {
            fix_meta_cpp(&target, p_name.as_deref(), p_id.as_deref());
        }
        // `os.utime(path, None)` sets the times to now.
        let now = pytime::DateTime::unix_now();
        let _ = fs::utime(&target, now);
    } else {
        fix_timestamps(&target, p_name.as_deref(), p_id.as_deref());
    }
    0
}
