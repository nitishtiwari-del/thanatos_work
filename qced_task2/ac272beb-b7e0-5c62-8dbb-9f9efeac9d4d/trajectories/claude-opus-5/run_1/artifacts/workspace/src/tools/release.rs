//! Release staging: the version file, the Workshop metadata and the Steam
//! upload descriptor.

use std::collections::BTreeSet;
use std::fs as stdfs;
use std::io::Write;
use std::path::{Path, PathBuf};
use std::process::Command;

use crate::py::argparse::Parser;
use crate::py::{fs, re, text};
use crate::{Error, Result};

/// The project the release is staged from.
fn project_root() -> PathBuf {
    let current = std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."));
    if fs::exists(&current.join(".hemtt").join("project.toml"))
        || fs::exists(&current.join("mod_sources.txt"))
    {
        return current;
    }
    crate::tools_root()
}

/// The paths the release tool works with.
pub struct Layout {
    pub project_root: PathBuf,
    pub hemtt_out: PathBuf,
    pub staging_dir: PathBuf,
    pub project_toml: PathBuf,
}

impl Layout {
    /// The layout of the project the working directory belongs to.
    pub fn discover() -> Layout {
        Layout::for_root(project_root())
    }

    /// The layout of a specific project directory.
    pub fn for_root(project_root: PathBuf) -> Layout {
        let hemtt_out = project_root.join(".hemttout");
        Layout {
            staging_dir: hemtt_out.join("release"),
            project_toml: project_root.join(".hemtt").join("project.toml"),
            hemtt_out,
            project_root,
        }
    }
}

/// Finds the first `script_version.hpp` below `addons/`.
pub fn find_version_file(layout: &Layout) -> Option<PathBuf> {
    let addons = layout.project_root.join("addons");
    if !fs::exists(&addons) {
        return None;
    }
    for item in fs::walk(&addons) {
        if item.files.iter().any(|f| f == "script_version.hpp") {
            return Some(item.root.join("script_version.hpp"));
        }
    }
    None
}

/// Reads the project version from the version header.
pub fn current_version(version_file: Option<&Path>) -> (String, (u64, u64, u64)) {
    let Some(path) = version_file else {
        return ("0.0.0".to_string(), (0, 0, 0));
    };
    if !fs::exists(path) {
        return ("0.0.0".to_string(), (0, 0, 0));
    }
    let Ok(content) = fs::read_text(path) else {
        return ("0.0.0".to_string(), (0, 0, 0));
    };
    let field = |name: &str| -> Option<u64> {
        re::search(&re::compile(&format!(r"#define\s+{name}\s+(\d+)")), &content)
            .and_then(|c| c.get(1).map(|m| m.as_str().to_string()))
            .and_then(|t| t.parse().ok())
    };
    match (field("MAJOR"), field("MINOR"), field("PATCHLVL")) {
        (Some(major), Some(minor), Some(patch)) => {
            (format!("{major}.{minor}.{patch}"), (major, minor, patch))
        }
        _ => ("0.0.0".to_string(), (0, 0, 0)),
    }
}

/// Raises the version in the header file and returns the new value.
pub fn bump_version(version_file: Option<&Path>, part: &str) -> Result<String> {
    let (_, (mut major, mut minor, mut patch)) = current_version(version_file);
    match part {
        "major" => {
            major += 1;
            minor = 0;
            patch = 0;
        }
        "minor" => {
            minor += 1;
            patch = 0;
        }
        _ => patch += 1,
    }
    let Some(path) = version_file else {
        return Err(Error::Other(
            "no addons/**/script_version.hpp to bump".to_string(),
        ));
    };
    let mut content = fs::read_text(path)?;
    content = re::sub_literal(
        &re::compile(r"#define\s+MAJOR\s+\d+"),
        &content,
        &format!("#define MAJOR {major}"),
    );
    content = re::sub_literal(
        &re::compile(r"#define\s+MINOR\s+\d+"),
        &content,
        &format!("#define MINOR {minor}"),
    );
    content = re::sub_literal(
        &re::compile(r"#define\s+PATCHLVL\s+\d+"),
        &content,
        &format!("#define PATCHLVL {patch}"),
    );
    stdfs::write(path, content)?;
    Ok(format!("{major}.{minor}.{patch}"))
}

/// The Workshop tags derived from the project directory name.
fn automatic_tags(layout: &Layout) -> BTreeSet<String> {
    let mut tags: BTreeSet<String> = ["Mod", "Addon", "Multiplayer", "Coop", "Realism", "Modern"]
        .iter()
        .map(|t| t.to_string())
        .collect();
    let name = fs::path_name(&layout.project_root).to_lowercase();
    if name.contains("map") || name.contains("terrain") {
        tags.insert("Map".to_string());
    }
    if name.contains("script") {
        tags.insert("Tools".to_string());
    }
    if name.contains("temp") || name.contains("mods") {
        tags.insert("Other".to_string());
    }
    tags
}

/// The Workshop identifier and tags configured for the project.
fn workshop_config(layout: &Layout) -> (String, BTreeSet<String>) {
    let mut id = "0".to_string();
    let mut tags = automatic_tags(layout);
    if fs::exists(&layout.project_toml) {
        if let Ok(content) = fs::read_text(&layout.project_toml) {
            if let Some(found) = re::search(&re::compile(r#"workshop_id = "(.*)""#), &content) {
                id = found.get(1).map(|m| m.as_str()).unwrap_or("").to_string();
            }
            if let Some(found) =
                re::search(&re::compile(r#"workshop_tags = \[(.*?)\]"#), &content)
            {
                let body = found.get(1).map(|m| m.as_str()).unwrap_or("");
                for raw in body.split(',') {
                    if text::strip(raw).is_empty() {
                        continue;
                    }
                    tags.insert(
                        text::strip(raw)
                            .trim_matches('"')
                            .trim_matches('\'')
                            .to_string(),
                    );
                }
            }
        }
    }
    (id, tags)
}

/// Writes `upload.vdf` and the rendered Workshop description.
pub fn create_vdf(
    layout: &Layout,
    app_id: &str,
    workshop_id: &str,
    content_path: &str,
    changelog: &str,
) -> Result<(PathBuf, PathBuf)> {
    let mut description = String::new();
    let template = layout.project_root.join("workshop_description.txt");
    if fs::exists(&template) {
        description = fs::read_text(&template)?;
    }

    let included = crate::tools::mod_manager::mod_ids_from_file();
    if !included.is_empty() {
        // The original indexed dictionary keys as if they were records, which
        // fails for any non-empty source list.
        return Err(Error::Other(
            "string indices must be integers, not 'str'".to_string(),
        ));
    }

    let pbos = fs::glob(&layout.staging_dir, "addons/*.pbo");
    let mut content_list;
    if pbos.is_empty() {
        content_list = " [*] No components found.".to_string();
    } else {
        content_list = "\n[b]Included Components:[/b]\n[list]\n".to_string();
        let mut sorted: Vec<String> = pbos.iter().map(|p| fs::path_str(p)).collect();
        sorted.sort();
        for path in sorted {
            content_list.push_str(&format!(" [*] {}\n", fs::basename(&path)));
        }
        content_list.push_str("[/list]\n");
    }
    description = description.replace("{{INCLUDED_CONTENT}}", &content_list);
    description = description.replace(
        "{{MOD_DEPENDENCIES}}",
        "None. (All core requirements handled by unit launcher)",
    );

    let (_, tags) = workshop_config(layout);
    let mut tags_vdf = String::new();
    for (index, tag) in tags.iter().enumerate() {
        tags_vdf.push_str(&format!("        \"{index}\" \"{tag}\"\n"));
    }

    let vdf = format!(
        "\"workshopitem\"\n{{\n    \"appid\" \"{app_id}\"\n    \"publishedfileid\" \"{workshop_id}\"\n    \"contentfolder\" \"{content_path}\"\n    \"changenote\" \"{changelog}\"\n    \"description\" \"{description}\"\n    \"tags\"\n    {{\n{tags_vdf}    }}\n}}"
    );

    let vdf_path = layout.hemtt_out.join("upload.vdf");
    if let Some(parent) = vdf_path.parent() {
        stdfs::create_dir_all(parent)?;
    }
    stdfs::write(&vdf_path, text::strip(&vdf))?;
    let description_path = layout.project_root.join("workshop_description_final.txt");
    stdfs::write(&description_path, &description)?;
    Ok((vdf_path, description_path))
}

/// Reads one line from standard input, like Python's `input(prompt)`.
fn prompt(message: &str) -> Result<String> {
    print!("{message}");
    std::io::stdout().flush()?;
    let mut line = String::new();
    let read = std::io::stdin().read_line(&mut line)?;
    if read == 0 {
        return Err(Error::Other("EOF when reading a line".to_string()));
    }
    Ok(line.trim_end_matches('\n').to_string())
}

/// `release.py`: stages and publishes a Workshop release.
pub fn release(args: &[String]) -> Result<i32> {
    let parser = Parser::new("release.py")
        .description("UKSFTA Release Tool")
        .flag(&["-p", "--patch"], Some("Bump patch"))
        .flag(&["-m", "--minor"], Some("Bump minor"))
        .flag(&["-M", "--major"], Some("Bump major"))
        .flag(&["-n", "--none"], Some("No bump"))
        .flag(&["-y", "--yes"], Some("Auto-yes"))
        .option(
            &["-t", "--threads"],
            Some("Number of threads for HEMTT (default: cpu_count - 2)"),
        )
        .int_type()
        .flag(
            &["--skip-build"],
            Some("Skip the build process and use existing artifacts in .hemttout/release"),
        )
        .flag(&["--dry-run"], Some("Simulate release"))
        .flag(&["--offline"], Some("Offline mode"));
    let parsed = parser.parse(args)?;

    let layout = Layout::discover();
    let version_file = find_version_file(&layout);
    let (version, _) = current_version(version_file.as_deref());
    println!("Current version: {version}");

    let dry_run = parsed.flag("dry_run");
    let offline = parsed.flag("offline");
    let mut choice = "n".to_string();
    if parsed.flag("patch") {
        choice = "p".to_string();
    } else if parsed.flag("minor") {
        choice = "m".to_string();
    } else if parsed.flag("major") {
        choice = "major".to_string();
    } else if parsed.flag("none") {
        choice = "n".to_string();
    } else if !parsed.flag("yes") {
        choice = prompt("Bump version? [p]atch/[m]inor/[M]ajor/[n]one: ")?.to_lowercase();
    }

    let bumped = matches!(choice.as_str(), "p" | "m" | "major");
    let mut new_version = version.clone();
    if bumped {
        let part = match choice.as_str() {
            "m" => "minor",
            "major" => "major",
            _ => "patch",
        };
        new_version = bump_version(version_file.as_deref(), part)?;
        if !dry_run {
            let path = version_file
                .as_ref()
                .map(|p| fs::path_str(p))
                .unwrap_or_default();
            run_checked(Command::new("git").args(["add", &path]))?;
            run_checked(Command::new("git").args([
                "commit",
                "-S",
                "-m",
                &format!("chore: bump version to {new_version}"),
            ]))?;
        }
    }

    if parsed.flag("skip_build") {
        println!("⏩ Skipping build as requested. Using existing artifacts in .hemttout/release...");
        let empty = !fs::exists(&layout.staging_dir)
            || fs::listdir(&layout.staging_dir)
                .map(|items| items.is_empty())
                .unwrap_or(true);
        if empty {
            println!(
                "❌ Error: Release directory {} is empty or does not exist. Cannot skip build.",
                fs::path_str(&layout.staging_dir)
            );
            return Ok(1);
        }
        if bumped {
            println!("⚠️  Warning: Version was bumped, but build was skipped. Uploaded PBOs will still have the old version!");
        }
    } else {
        println!("Running Build (v{new_version})...");
        let build_temp = layout.project_root.join(".hemtt_temp");
        stdfs::create_dir_all(&build_temp)?;
        let threads = match parsed.int("threads") {
            Some(count) => count.to_string(),
            None => std::thread::available_parallelism()
                .map(|n| n.get().saturating_sub(2).max(1))
                .unwrap_or(1)
                .to_string(),
        };
        let temp = fs::path_str(&build_temp);
        run_checked(
            Command::new("bash")
                .args(["build.sh", "release", "--threads", &threads])
                .env("HEMTT_TEMP", &temp)
                .env("TMPDIR", &temp)
                .env("TEMP", &temp)
                .env("TMP", &temp),
        )?;
    }

    let (configured_id, _) = workshop_config(&layout);
    let mut workshop_id = configured_id;
    if (workshop_id.is_empty() || workshop_id == "0") && !dry_run && !offline {
        workshop_id = text::strip(&prompt("Enter Workshop ID: ")?).to_string();
    }

    let project_id = fs::path_name(&layout.project_root);
    let content_staging = layout.hemtt_out.join("zip_staging");
    let potential_root = content_staging.join(format!("@{project_id}"));
    let content_path = if fs::exists(&potential_root.join("addons")) {
        fs::path_str(&potential_root)
    } else if fs::exists(&layout.staging_dir.join("addons")) {
        fs::path_str(&layout.staging_dir)
    } else {
        println!("❌ CRITICAL ERROR: 'addons' folder not found in any staging directory.");
        println!(
            "Searched: {} and {}",
            fs::path_str(&potential_root),
            fs::path_str(&layout.staging_dir)
        );
        return Ok(1);
    };

    let (vdf_path, description_path) = create_vdf(
        &layout,
        "107410",
        &workshop_id,
        &content_path,
        &format!("Release v{new_version}"),
    )?;

    if offline {
        println!("\n[OFFLINE] Diamond Tier Staging Complete.");
        println!("[OFFLINE] Description: {}", fs::path_str(&description_path));
        println!(
            "[OFFLINE] VDF: {} (Points to: {content_path})",
            fs::path_str(&vdf_path)
        );
        if workshop_id == "0" {
            println!("⚠️  Warning: Workshop ID is '0'. This VDF will create a NEW item if used.");
        }
        return Ok(0);
    }
    if dry_run {
        println!("\n[DRY-RUN] VDF: {}", fs::path_str(&vdf_path));
        return Ok(0);
    }

    let mut username = std::env::var("STEAM_USERNAME").unwrap_or_default();
    let password = std::env::var("STEAM_PASSWORD").unwrap_or_default();
    if username.is_empty() {
        username = text::strip(&prompt("Steam Username: ")?).to_string();
    }

    println!("\n--- Steam Workshop Upload (with validation) ---");
    let mut command = Command::new("steamcmd");
    command.arg("+login").arg(&username);
    if !password.is_empty() {
        command.arg(&password);
    }
    command
        .arg("+workshop_build_item")
        .arg(fs::path_str(&vdf_path))
        .arg("validate")
        .arg("+quit");

    let words = command_words(&command);
    match command.status() {
        Ok(status) if status.success() => {
            println!("\n✅ Mod updated and validated on Workshop.");
            run_checked(Command::new("git").args([
                "tag",
                "-s",
                &format!("v{new_version}"),
                "-m",
                &format!("Release {new_version}"),
            ]))?;
            let _ = Command::new("git")
                .args(["push", "origin", "main", "--tags", "-f"])
                .status();
            Ok(0)
        }
        Ok(status) => {
            println!(
                "\n❌ Error: Command '{}' returned non-zero exit status {}.",
                text::repr_list(&words),
                status.code().unwrap_or(1)
            );
            Ok(1)
        }
        Err(_) => {
            println!("\n❌ Error: [Errno 2] No such file or directory: 'steamcmd'");
            Ok(1)
        }
    }
}

/// Runs a command and fails when it does, like `subprocess.run(check=True)`.
fn run_checked(command: &mut Command) -> Result<()> {
    match command.status() {
        Ok(status) if status.success() => Ok(()),
        Ok(status) => Err(Error::Other(format!(
            "Command '{}' returned non-zero exit status {}.",
            text::repr_list(&command_words(command)),
            status.code().unwrap_or(1)
        ))),
        Err(_) => Err(Error::Other(format!(
            "[Errno 2] No such file or directory: '{}'",
            command.get_program().to_string_lossy()
        ))),
    }
}

/// The program and arguments of a command, as Python would have spelt them.
fn command_words(command: &Command) -> Vec<String> {
    let mut words = vec![command.get_program().to_string_lossy().into_owned()];
    words.extend(
        command
            .get_args()
            .map(|arg| arg.to_string_lossy().into_owned()),
    );
    words
}
