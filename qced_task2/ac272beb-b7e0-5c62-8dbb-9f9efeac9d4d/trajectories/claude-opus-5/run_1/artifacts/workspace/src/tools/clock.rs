//! Clock-dependent tools: the Discord notifier, the timestamp normaliser and
//! the changelog generator.

use std::fs as stdfs;
use std::io::Write;
use std::path::Path;
use std::process::Command;
use std::time::{SystemTime, UNIX_EPOCH};

use crate::py::argparse::{Nargs, Parser, Value};
use crate::py::json::Json;
use crate::py::{fs, net, text};
use crate::{Error, Result};

use super::reporters::format_size;
use super::scanners::civil_from_unix;

/// The current wall-clock time in seconds since the epoch.
fn now_seconds() -> f64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs_f64())
        .unwrap_or(0.0)
}

/// Renders an aware UTC timestamp the way `datetime.isoformat()` does.
fn isoformat_utc(seconds: f64, with_offset: bool) -> String {
    let whole = seconds.floor() as i64;
    let micros = ((seconds - whole as f64) * 1_000_000.0).round() as i64;
    let (year, month, day, hour, minute, second) = civil_from_unix(whole);
    let base = format!("{year:04}-{month:02}-{day:02}T{hour:02}:{minute:02}:{second:02}");
    let fraction = if micros == 0 {
        String::new()
    } else {
        format!(".{micros:06}")
    };
    if with_offset {
        format!("{base}{fraction}+00:00")
    } else {
        format!("{base}{fraction}")
    }
}

/// Sends a Discord payload, or previews it in dry-run mode.
fn send_discord_notification(webhook_url: Option<&str>, payload: &Json, dry_run: bool) {
    if dry_run {
        println!("\n--- 🕵️ DISCORD DRY-RUN PREVIEW ---");
        println!("{}", payload.dumps_indent(2));
        println!("---------------------------------\n");
        return;
    }
    let Some(url) = webhook_url else {
        return;
    };
    if let Err(message) = net::connect(url, None) {
        println!("Failed: {message}");
    }
}

/// `notify_discord.py`: announces modpack and release events.
pub fn notify_discord(args: &[String]) -> Result<i32> {
    let parser = Parser::new("notify_discord.py")
        .description("UKSFTA Discord Notifier")
        .option(&["--message"], None)
        .option(&["--type"], None)
        .choices(&["update", "release", "alert"])
        .default(Value::Str("update".to_string()))
        .option(&["--title"], None)
        .option(&["--impact"], Some("JSON string of modpack impact report"))
        .flag(&["--dry-run"], Some("Preview notification without sending"));
    let parsed = parser.parse(args)?;
    let dry_run = parsed.flag("dry_run");

    let webhook = std::env::var("DISCORD_WEBHOOK").ok().filter(|v| !v.is_empty());
    if webhook.is_none() && !dry_run {
        println!("Skipping: DISCORD_WEBHOOK not set.");
        return Ok(0);
    }

    if let Some(raw) = parsed.str("impact") {
        let impact = crate::py::json::loads(&raw)
            .map_err(|err| Error::Other(format!("--impact is not valid JSON: {err}")))?;
        let project_name = fs::basename(&fs::path_str(&std::env::current_dir()?));

        let mut fields: Vec<Json> = Vec::new();
        let added = impact.get("added").and_then(|v| v.as_list()).cloned();
        let Some(added) = added else {
            return Err(Error::Other("--impact has no 'added' list".to_string()));
        };
        if !added.is_empty() {
            let mut rendered = String::new();
            for entry in &added {
                let name = entry.get("name").and_then(|v| v.as_str()).unwrap_or("");
                let mut name_text = format!("**{name}**");
                if matches!(entry.get("is_dependency"), Some(Json::Bool(true))) {
                    name_text.push_str(" [italic](Dependency)[/italic]");
                }
                let size = match entry.get("size") {
                    Some(Json::Int(size)) => *size as u64,
                    Some(Json::Float(size)) => *size as u64,
                    _ => 0,
                };
                rendered.push_str(&format!(" • {name_text} ({})\n", format_size(size)));
                let deps: Vec<String> = entry
                    .get("deps")
                    .and_then(|v| v.as_list())
                    .map(|items| {
                        items
                            .iter()
                            .map(|i| i.as_str().unwrap_or("").to_string())
                            .collect()
                    })
                    .unwrap_or_default();
                if !deps.is_empty() {
                    let shown = deps
                        .iter()
                        .take(5)
                        .cloned()
                        .collect::<Vec<_>>()
                        .join(", ");
                    let suffix = if deps.len() > 5 { "..." } else { "" };
                    rendered.push_str(&format!("   [dim]Deps: {shown}{suffix}[/dim]\n"));
                }
            }
            fields.push(Json::Object(vec![
                ("name".to_string(), Json::Str("🆕 Added Content".to_string())),
                ("value".to_string(), Json::Str(rendered)),
                ("inline".to_string(), Json::Bool(false)),
            ]));
        }

        let removed: Vec<String> = impact
            .get("removed")
            .and_then(|v| v.as_list())
            .map(|items| {
                items
                    .iter()
                    .map(|i| i.as_str().unwrap_or("").to_string())
                    .collect()
            })
            .unwrap_or_default();
        if !removed.is_empty() {
            fields.push(Json::Object(vec![
                (
                    "name".to_string(),
                    Json::Str("🗑️ Removed Content".to_string()),
                ),
                ("value".to_string(), Json::Str(removed.join(", "))),
                ("inline".to_string(), Json::Bool(false)),
            ]));
        }

        let added_size = match impact.get("added_size") {
            Some(Json::Int(size)) => *size as u64,
            _ => 0,
        };
        let total_size = match impact.get("total_size") {
            Some(Json::Int(size)) => *size as u64,
            _ => 0,
        };
        let stats = format!(
            "**New Data:** {}\n**Total Modset Size:** {}",
            format_size(added_size),
            format_size(total_size)
        );
        fields.push(Json::Object(vec![
            (
                "name".to_string(),
                Json::Str("📊 Resource Impact".to_string()),
            ),
            ("value".to_string(), Json::Str(stats)),
            ("inline".to_string(), Json::Bool(true)),
        ]));

        let embed = Json::Object(vec![
            (
                "title".to_string(),
                Json::Str(format!("📦 Modpack Expansion: {project_name}")),
            ),
            (
                "description".to_string(),
                Json::Str(format!(
                    "New content has been integrated into the **{project_name}** repository."
                )),
            ),
            ("color".to_string(), Json::Int(0x3498db)),
            ("fields".to_string(), Json::List(fields)),
            (
                "footer".to_string(),
                Json::Object(vec![(
                    "text".to_string(),
                    Json::Str("UKSFTA DevOps | Modset Intelligence".to_string()),
                )]),
            ),
            (
                "timestamp".to_string(),
                Json::Str(isoformat_utc(now_seconds(), true)),
            ),
        ]);
        let payload = Json::Object(vec![("embeds".to_string(), Json::List(vec![embed]))]);
        send_discord_notification(webhook.as_deref(), &payload, dry_run);
        if !dry_run {
            println!("✅ Impact notification sent.");
        }
        return Ok(0);
    }

    let message = parsed.str("message");
    let explicit_title = parsed.str("title");
    if message.is_none() && explicit_title.is_none() {
        return Ok(0);
    }

    let kind = parsed.str_or_empty("type");
    let title = explicit_title
        .unwrap_or_else(|| format!("UKSFTA Development {}", text::capitalize(&kind)));
    let color = match kind.as_str() {
        "release" => 0x2ecc71,
        "alert" => 0xe74c3c,
        _ => 0x3498db,
    };
    let embed = Json::Object(vec![
        ("title".to_string(), Json::Str(title)),
        (
            "description".to_string(),
            Json::Str(message.unwrap_or_else(|| "Update in progress.".to_string())),
        ),
        ("color".to_string(), Json::Int(color)),
        (
            "footer".to_string(),
            Json::Object(vec![(
                "text".to_string(),
                Json::Str("UKSFTA DevOps".to_string()),
            )]),
        ),
        (
            "timestamp".to_string(),
            Json::Str(isoformat_utc(now_seconds(), false)),
        ),
    ]);
    let payload = Json::Object(vec![("embeds".to_string(), Json::List(vec![embed]))]);
    send_discord_notification(webhook.as_deref(), &payload, dry_run);
    if !dry_run {
        println!("✅ Manual notification sent.");
    }
    Ok(0)
}

/// The current time as a Windows FILETIME value.
fn win32_timestamp() -> i64 {
    ((now_seconds() + 11_644_473_600.0) * 10_000_000.0) as i64
}

/// Renders a Windows FILETIME as the log line the tool prints.
fn filetime_readable(filetime: i64) -> String {
    let micros = filetime / 10;
    let seconds_since_1601 = micros.div_euclid(1_000_000);
    let unix = seconds_since_1601 - 11_644_473_600;
    let (year, month, day, hour, minute, second) = civil_from_unix(unix);
    format!("{year:04}-{month:02}-{day:02} {hour:02}:{minute:02}:{second:02}")
}

/// Normalises the metadata block of a `meta.cpp`.
fn fix_meta_cpp(path: &Path, project_name: Option<&str>, published_id: Option<&str>) {
    if !fs::exists(path) {
        return;
    }
    let outcome = (|| -> Result<(i64, ())> {
        let mut content = fs::read_text(path)?;
        let timestamp = win32_timestamp();
        content = crate::py::re::sub_literal(
            &crate::py::re::compile(r"timestamp\s*=\s*\d+;"),
            &content,
            &format!("timestamp = {timestamp};"),
        );
        if let Some(name) = project_name {
            content = crate::py::re::sub_literal(
                &crate::py::re::compile(r#"(?s)name\s*=\s*".*?";"#),
                &content,
                &format!("name = \"{name}\";"),
            );
        }
        if let Some(id) = published_id {
            if id != "0" {
                if content.to_lowercase().contains("publishedid") {
                    content = crate::py::re::sub_literal(
                        &crate::py::re::compile(r"publishedid\s*=\s*\d+;"),
                        &content,
                        &format!("publishedid = {id};"),
                    );
                } else {
                    content.push_str(&format!("\npublishedid = {id};"));
                }
            }
        }
        stdfs::write(path, content)?;
        Ok((timestamp, ()))
    })();
    match outcome {
        Ok((timestamp, ())) => println!(
            "  Normalized meta.cpp (ID: {}, Time: {timestamp} | {})",
            published_id.unwrap_or("None"),
            filetime_readable(timestamp)
        ),
        Err(err) => println!("  Warning: Could not update meta.cpp: {err}"),
    }
}

/// Sets the access and modification time of a path to `when`.
fn set_times(path: &Path, when: SystemTime) -> std::io::Result<()> {
    let file = stdfs::OpenOptions::new().write(true).open(path);
    match file {
        Ok(file) => file.set_times(stdfs::FileTimes::new().set_accessed(when).set_modified(when)),
        Err(_) => {
            // Directories cannot be opened for writing; reopen read-only.
            let handle = stdfs::File::open(path)?;
            handle.set_times(stdfs::FileTimes::new().set_accessed(when).set_modified(when))
        }
    }
}

/// `fix_timestamps.py`: normalises modification times and `meta.cpp`.
pub fn fix_timestamps(args: &[String]) -> Result<i32> {
    let target = args
        .first()
        .cloned()
        .unwrap_or_else(|| ".hemttout".to_string());
    let project_name = args.get(1).cloned();
    let published_id = args.get(2).cloned();
    let path = Path::new(&target);

    if fs::is_file(path) {
        if fs::basename(&target).to_lowercase() == "meta.cpp" {
            fix_meta_cpp(path, project_name.as_deref(), published_id.as_deref());
        }
        let _ = set_times(path, SystemTime::now());
        return Ok(0);
    }

    if !fs::exists(path) {
        return Ok(0);
    }

    let now = SystemTime::now();
    let mut count = 0u64;
    let mut out = std::io::stdout();
    for item in fs::walk(path) {
        for name in &item.dirs {
            let child = fs::join(&fs::path_str(&item.root), name);
            if set_times(Path::new(&child), now).is_ok() {
                count += 1;
                if count % 100 == 0 {
                    write!(out, "\r  Normalizing timestamps: {count} items...")?;
                    out.flush()?;
                }
            }
        }
        for name in &item.files {
            let child = fs::join(&fs::path_str(&item.root), name);
            if name.to_lowercase() == "meta.cpp" {
                write!(out, "\r{}\r", " ".repeat(50))?;
                out.flush()?;
                fix_meta_cpp(
                    Path::new(&child),
                    project_name.as_deref(),
                    published_id.as_deref(),
                );
            }
            if set_times(Path::new(&child), now).is_ok() {
                count += 1;
                if count % 100 == 0 {
                    write!(out, "\r  Normalizing timestamps: {count} items...")?;
                    out.flush()?;
                }
            }
        }
    }
    println!("\n  Success: {count} items normalized in {target}");
    Ok(0)
}

/// The conventional-commit categories the changelog groups by.
const CATEGORIES: &[(&str, &str)] = &[
    ("feat", "🚀 Features"),
    ("fix", "🐛 Bug Fixes"),
    ("docs", "📖 Documentation"),
    ("chore", "📦 Maintenance"),
    ("refactor", "🏗️ Refactoring"),
    ("perf", "⚡ Performance"),
];

/// Builds the changelog of one git repository.
fn generate_project_changelog(root: &Path, dry_run: bool) -> Result<()> {
    if !fs::exists(&fs::py_join(root, ".git")) {
        return Ok(());
    }

    let describe = Command::new("git")
        .args(["describe", "--tags", "--abbrev=0"])
        .current_dir(root)
        .output();
    let log_args: Vec<String> = match &describe {
        Ok(output) if output.status.success() => {
            let tag = text::strip(&String::from_utf8_lossy(&output.stdout)).to_string();
            vec![
                "log".to_string(),
                format!("{tag}..HEAD"),
                "--pretty=format:%s".to_string(),
            ]
        }
        _ => vec!["log".to_string(), "--pretty=format:%s".to_string()],
    };

    let log = Command::new("git")
        .args(&log_args)
        .current_dir(root)
        .output();
    let stdout = match log {
        Ok(output) => String::from_utf8_lossy(&output.stdout).into_owned(),
        Err(err) => {
            println!("  ❌ Error processing {}: {err}", fs::path_name(root));
            return Ok(());
        }
    };

    let mut grouped: Vec<(&str, Vec<String>)> =
        CATEGORIES.iter().map(|(key, _)| (*key, Vec::new())).collect();
    let mut other: Vec<String> = Vec::new();
    for line in text::strip(&stdout).split('\n') {
        if line.is_empty() {
            continue;
        }
        let lowered = line.to_lowercase();
        match CATEGORIES
            .iter()
            .position(|(key, _)| lowered.starts_with(key))
        {
            Some(index) => {
                let clean = match line.split_once(':') {
                    Some((_, rest)) => text::strip(rest).to_string(),
                    None => line.to_string(),
                };
                grouped[index].1.push(clean);
            }
            None => other.push(line.to_string()),
        }
    }

    let mut version = "Unknown".to_string();
    let version_file = fs::py_join(root, "VERSION");
    if fs::exists(&version_file) {
        version = text::strip(&fs::read_text(&version_file)?).to_string();
    }

    let mut markdown = format!("# Changelog: {}\n\n", fs::path_name(root));
    markdown.push_str(&format!(
        "## [{version}] - {}\n\n",
        super::scanners::today()
    ));
    for (index, (_, label)) in CATEGORIES.iter().enumerate() {
        if grouped[index].1.is_empty() {
            continue;
        }
        markdown.push_str(&format!("### {label}\n"));
        let mut items = grouped[index].1.clone();
        items.sort();
        for item in items {
            markdown.push_str(&format!("- {item}\n"));
        }
        markdown.push('\n');
    }
    if !other.is_empty() {
        markdown.push_str("### 📦 Other Changes\n");
        other.sort();
        for item in &other {
            markdown.push_str(&format!("- {item}\n"));
        }
        markdown.push('\n');
    }

    if dry_run {
        println!("\n--- [DRY-RUN] Changelog for {} ---", fs::path_name(root));
        println!("{markdown}");
        println!("------------------------------------------");
    } else {
        stdfs::write(fs::py_join(root, "CHANGELOG.md"), &markdown)?;
        println!("  ✅ Generated: {}/CHANGELOG.md", fs::path_name(root));
    }
    Ok(())
}

/// `changelog_generator.py`: renders release notes from git history.
pub fn changelog_generator(args: &[String]) -> Result<i32> {
    let parser = Parser::new("changelog_generator.py")
        .description("UKSFTA Changelog Generator")
        .positional("target", Nargs::Optional, Some("Project or unit root"))
        .default(Value::Str(".".to_string()))
        .flag(&["--dry-run"], Some("Preview changelog in console"));
    let parsed = parser.parse(args)?;
    let dry_run = parsed.flag("dry_run");
    let root = fs::py_path(&parsed.str_or_empty("target"));

    if fs::exists(&fs::py_join(&root, ".git")) {
        generate_project_changelog(&root, dry_run)?;
    } else {
        for entry in fs::scandir(&root)? {
            if entry.is_dir() && fs::exists(&entry.path.join(".git")) {
                generate_project_changelog(&entry.path, dry_run)?;
            }
        }
    }
    Ok(0)
}
