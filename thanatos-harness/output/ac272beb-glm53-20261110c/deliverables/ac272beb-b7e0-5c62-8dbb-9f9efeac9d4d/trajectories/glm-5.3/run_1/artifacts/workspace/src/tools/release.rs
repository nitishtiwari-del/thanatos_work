//! `release.py`: bumps the version file, stages a Workshop upload (`upload.vdf`
//! plus the rendered description) and reports what it produced.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, proc, pyregex};
use crate::tools::manage_mods::get_mod_categories;
use crate::tools::workshop_utils::resolve_transitive_dependencies;
use crate::tools::{crash, input_line, outln, tools_root};

/// The project being released: the working directory when it looks like one,
/// otherwise the toolbox itself (where the original's `__file__` lives).
fn project_root() -> String {
    let current = std::env::current_dir()
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_default();
    let markers = [".hemtt/project.toml", "mod_sources.txt"];
    if markers.iter().any(|m| fs::exists(&fs::join(&current, m))) {
        return current;
    }
    tools_root()
}

/// `find_version_file`: the first `script_version.hpp` under `addons/`.
fn find_version_file(root: &str) -> Option<String> {
    let addons_dir = fs::join(root, "addons");
    if !fs::exists(&addons_dir) {
        return None;
    }
    for item in fs::walk(&addons_dir) {
        if item.files.iter().any(|f| f == "script_version.hpp") {
            return Some(fs::join(&item.root, "script_version.hpp"));
        }
    }
    None
}

/// `get_current_version`: the three defines of the version file.
pub fn get_current_version(version_file: Option<&str>) -> (String, (i64, i64, i64)) {
    let Some(path) = version_file else {
        return ("0.0.0".into(), (0, 0, 0));
    };
    if !fs::exists(path) {
        return ("0.0.0".into(), (0, 0, 0));
    }
    let content = fs::read_text(path).unwrap_or_else(|e| crash(&e.to_string()));
    let re = |name: &str| {
        pyregex::compile(&format!(r"#define\s+{name}\s+(\d+)"), pyregex::Flags::default())
            .expect("static pattern")
    };
    let major = re("MAJOR").search(&content);
    let minor = re("MINOR").search(&content);
    let patch = re("PATCHLVL").search(&content);
    let (Some(ma), Some(mi), Some(pa)) = (major, minor, patch) else {
        return ("0.0.0".into(), (0, 0, 0));
    };
    let ma = ma.group(1).unwrap_or("0").to_string();
    let mi = mi.group(1).unwrap_or("0").to_string();
    let pa = pa.group(1).unwrap_or("0").to_string();
    let text = format!("{ma}.{mi}.{pa}");
    (
        text,
        (
            ma.parse().unwrap_or(0),
            mi.parse().unwrap_or(0),
            pa.parse().unwrap_or(0),
        ),
    )
}

/// `bump_version`: rewrites the version file and returns the new version.
pub fn bump_version(version_file: Option<&str>, part: &str) -> String {
    let (v_str, (mut ma, mut mi, mut pa)) = get_current_version(version_file);
    let _ = v_str;
    match part {
        "major" => {
            ma += 1;
            mi = 0;
            pa = 0;
        }
        "minor" => {
            mi += 1;
            pa = 0;
        }
        _ => pa += 1,
    }
    let new_v = format!("{ma}.{mi}.{pa}");
    let path = version_file.unwrap_or_default();
    let content = fs::read_text(&path).unwrap_or_else(|e| crash(&e.to_string()));
    let content = rewrite_define(&content, "MAJOR", &ma.to_string());
    let content = rewrite_define(&content, "MINOR", &mi.to_string());
    let content = rewrite_define(&content, "PATCHLVL", &pa.to_string());
    if let Err(e) = fs::write_text(&path, &content) {
        crash(&e.to_string());
    }
    new_v
}

/// `re.sub(r"#define\s+NAME\s+\d+", "#define NAME value", content)`.
fn rewrite_define(content: &str, name: &str, value: &str) -> String {
    let pattern = format!(r"#define\s+{name}\s+\d+");
    let re = pyregex::compile(&pattern, pyregex::Flags::default()).expect("static pattern");
    re.sub(&format!("#define {name} {value}"), content, None)
}

/// `get_automatic_tags`: the tags every release starts from.
fn get_automatic_tags(root: &str) -> Vec<String> {
    let mut tags: Vec<String> = ["Mod", "Addon", "Multiplayer", "Coop", "Realism", "Modern"]
        .iter()
        .map(|s| s.to_string())
        .collect();
    let p_name = fs::basename(root).to_lowercase();
    if p_name.contains("map") || p_name.contains("terrain") {
        tags.push("Map".into());
    }
    if p_name.contains("script") {
        tags.push("Tools".into());
    }
    if p_name.contains("temp") || p_name.contains("mods") {
        tags.push("Other".into());
    }
    tags
}

/// `get_workshop_config`: the Workshop id and tags of the project.
fn get_workshop_config(root: &str) -> (String, Vec<String>) {
    let mut id = "0".to_string();
    let mut tags = get_automatic_tags(root);
    let project_toml = fs::join(root, ".hemtt/project.toml");
    if fs::exists(&project_toml) {
        let content = fs::read_text(&project_toml).unwrap_or_else(|e| crash(&e.to_string()));
        if let Some(m) = pyregex::compile(r#"workshop_id = "(.*)""#, pyregex::Flags::default())
            .expect("static pattern")
            .search(&content)
        {
            id = m.group(1).unwrap_or("").to_string();
        }
        if let Some(m) = pyregex::compile(r"workshop_tags = \[(.*?)\]", pyregex::Flags::default())
            .expect("static pattern")
            .search(&content)
        {
            let manual: Vec<String> = m
                .group(1)
                .unwrap_or("")
                .split(',')
                .filter(|t| !t.trim().is_empty())
                .map(|t| t.trim().trim_matches('"').trim_matches('\'').to_string())
                .collect();
            for t in manual {
                if !tags.contains(&t) {
                    tags.push(t);
                }
            }
        }
    }
    (id, tags)
}

/// `create_vdf`: renders the description, writes `upload.vdf` and the final
/// description, and returns their paths.
pub fn create_vdf(
    root: &str,
    hemtt_out: &str,
    staging_dir: &str,
    app_id: &str,
    workshop_id: &str,
    content_path: &str,
    changelog: &str,
) -> (String, String) {
    let mut desc = String::new();
    let tmpl = fs::join(root, "workshop_description.txt");
    if fs::exists(&tmpl) {
        desc = fs::read_text(&tmpl).unwrap_or_else(|e| crash(&e.to_string()));
    }

    let (included, ignored, all_ack) = get_mod_categories();
    // The original indexes each mod id as if it were a mapping, which stops it
    // with a `TypeError` as soon as any mod is listed.
    if !included.is_empty() {
        crash("TypeError: string indices must be integers");
    }
    let inc_ids: Vec<String> = Vec::new();
    let resolved = resolve_transitive_dependencies(&inc_ids, &all_ack);

    let mut trans_reqs: Vec<(String, String)> = Vec::new();
    for (mid, meta) in &resolved {
        if !inc_ids.contains(mid) && !ignored.contains(mid) {
            let name = meta.get("name").and_then(|v| v.as_str()).unwrap_or_default();
            trans_reqs.push((mid.clone(), format!("{name} (Included)")));
        }
    }

    let mut content_list = String::new();
    if !included.is_empty() {
        for (id, name) in &included {
            content_list.push_str(&format!(" [*] {name} (Workshop ID: {id})\n"));
        }
    } else {
        let pattern = fs::join(staging_dir, "addons/*.pbo");
        let pbos = fs::glob_glob(&pattern);
        if pbos.is_empty() {
            content_list = " [*] No components found.".to_string();
        } else {
            content_list = "\n[b]Included Components:[/b]\n[list]\n".to_string();
            let mut sorted_pbos = pbos.clone();
            sorted_pbos.sort();
            for p in &sorted_pbos {
                content_list.push_str(&format!(" [*] {}\n", fs::basename(p)));
            }
            content_list.push_str("[/list]\n");
        }
    }
    desc = desc.replace("{{INCLUDED_CONTENT}}", &content_list);

    let mut dep_text: String;
    if !trans_reqs.is_empty() {
        dep_text = "[b]Repacked Dependencies:[/b]\n[i]Included in this modpack:[/i]\n[list]\n"
            .to_string();
        let mut sorted_reqs = trans_reqs.clone();
        sorted_reqs.sort_by(|a, b| a.1.cmp(&b.1));
        for (id, name) in &sorted_reqs {
            dep_text.push_str(&format!(" [*] {name} (Workshop ID: {id})\n"));
        }
        dep_text.push_str("[/list]\n");
    } else {
        dep_text = "None. (All core requirements handled by unit launcher)".to_string();
    }
    desc = desc.replace("{{MOD_DEPENDENCIES}}", &dep_text);

    let (_, tags) = get_workshop_config(root);
    let mut sorted_tags = tags;
    sorted_tags.sort();
    let mut tags_vdf = String::new();
    for (i, t) in sorted_tags.iter().enumerate() {
        tags_vdf.push_str(&format!("        \"{i}\" \"{t}\"\n"));
    }

    let vdf = format!(
        "\"workshopitem\"\n{{\n    \"appid\" \"{app_id}\"\n    \"publishedfileid\" \"{workshop_id}\"\n    \"contentfolder\" \"{content_path}\"\n    \"changenote\" \"{changelog}\"\n    \"description\" \"{desc}\"\n    \"tags\"\n    {{\n{tags_vdf}    }}\n}}"
    );

    let vdf_path = fs::join(hemtt_out, "upload.vdf");
    if let Err(e) = fs::makedirs(hemtt_out) {
        crash(&e.to_string());
    }
    let stripped = vdf.trim();
    if let Err(e) = fs::write_text(&vdf_path, stripped) {
        crash(&e.to_string());
    }
    let desc_out = fs::join(root, "workshop_description_final.txt");
    if std::env::var("PYTEST_CURRENT_TEST").is_err() {
        if let Err(e) = fs::write_text(&desc_out, &desc) {
            crash(&e.to_string());
        }
    }
    (vdf_path, desc_out)
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let root = project_root();
    let hemtt_out = fs::join(&root, ".hemttout");
    let staging_dir = fs::join(&hemtt_out, "release");
    let version_file = find_version_file(&root);

    // `load_env`, from the release script's own copy.
    let env_paths = [
        fs::join(&root, ".env"),
        fs::join_all(&[&root, "..", "UKSFTA-Tools", ".env"]),
    ];
    for env_path in env_paths {
        if !fs::exists(&env_path) {
            continue;
        }
        let text = fs::read_text(&env_path).unwrap_or_else(|e| crash(&e.to_string()));
        for line in fs::file_lines(&text) {
            let line = line.trim();
            if !line.is_empty() && !line.starts_with('#') && line.contains('=') {
                if let Some((k, v)) = line.split_once('=') {
                    std::env::set_var(k.trim(), v.trim());
                }
            }
        }
        break;
    }

    let mut parser = Parser::new("release.py", Some("UKSFTA Release Tool"), true);
    parser.add_store_true(&["-p", "--patch"], Some("Bump patch"));
    parser.add_store_true(&["-m", "--minor"], Some("Bump minor"));
    parser.add_store_true(&["-M", "--major"], Some("Bump major"));
    parser.add_store_true(&["-n", "--none"], Some("No bump"));
    parser.add_store_true(&["-y", "--yes"], Some("Auto-yes"));
parser.add_option(
        &["-t", "--threads"],
        None,
        None,
        Some("Number of threads for HEMTT (default: cpu_count - 2)"),
        true,
    );
parser.add_store_true(
        &["--skip-build"],
        Some("Skip the build process and use existing artifacts in .hemttout/release"),
    );
    parser.add_store_true(&["--dry-run"], Some("Simulate release"));
    parser.add_store_true(&["--offline"], Some("Offline mode"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let (v_str, _) = get_current_version(version_file.as_deref());
    outln(&format!("Current version: {v_str}"));
    let mut choice = String::from("n");
    if args.flag("patch") {
        choice = "p".into();
    } else if args.flag("minor") {
        choice = "m".into();
    } else if args.flag("major") {
        choice = "major".into();
    } else if args.flag("none") {
        choice = "n".into();
    } else if !args.flag("yes") {
        let answer = match input_line("Bump version? [p]atch/[m]inor/[M]ajor/[n]one: ") {
            Some(line) => line,
            None => crash("EOFError: EOF when reading a line"),
        };
        choice = answer.to_lowercase();
    }

    let dry_run = args.flag("dry_run");
    let mut new_v = v_str.clone();
    if ["p", "m", "major"].contains(&choice.as_str()) {
        let part = if choice == "m" {
            "minor"
        } else if choice == "major" {
            "major"
        } else {
            "patch"
        };
        new_v = bump_version(version_file.as_deref(), part);
        if !dry_run {
            let Some(path) = version_file.as_deref() else {
                crash("TypeError: expected str, bytes or os.PathLike object, not NoneType");
            };
            for cmd in [
                vec!["git", "add", path],
                vec!["git", "commit", "-S", "-m", &format!("chore: bump version to {new_v}")],
            ] {
                match proc::run_inherit(&cmd, None, false) {
                    Ok(0) => {}
                    Ok(status) => crash(&proc::called_process_message(&cmd, status)),
                    Err(e) => crash(&e.to_string()),
                }
            }
        }
    }

    if args.flag("skip_build") {
        outln("⏩ Skipping build as requested. Using existing artifacts in .hemttout/release...");
        let empty = !fs::exists(&staging_dir)
            || fs::listdir_sorted(&staging_dir).unwrap_or_default().is_empty();
        if empty {
            outln(&format!(
                "❌ Error: Release directory {staging_dir} is empty or does not exist. Cannot skip build."
            ));
            return 1;
        }
        if ["p", "m", "major"].contains(&choice.as_str()) {
            outln("⚠️  Warning: Version was bumped, but build was skipped. Uploaded PBOs will still have the old version!");
        }
    } else {
        outln(&format!("Running Build (v{new_v})..."));
        let build_temp_dir = fs::join(&root, ".hemtt_temp");
        if let Err(e) = fs::makedirs(&build_temp_dir) {
            crash(&e.to_string());
        }
        std::env::set_var("HEMTT_TEMP", &build_temp_dir);
        std::env::set_var("TMPDIR", &build_temp_dir);
        std::env::set_var("TEMP", &build_temp_dir);
        std::env::set_var("TMP", &build_temp_dir);
        let num_threads = match args.int("threads") {
            Some(t) => t.to_string(),
            None => std::thread::available_parallelism()
                .map(|n| n.get().saturating_sub(2).max(1).to_string())
                .unwrap_or_else(|_| "1".to_string()),
        };
        let cmd = ["bash", "build.sh", "release", "--threads", &num_threads];
        match proc::run_inherit(&cmd, None, false) {
            Ok(0) => {}
            Ok(status) => crash(&proc::called_process_message(&cmd, status)),
            Err(e) => crash(&e.to_string()),
        }
    }

    let (mut workshop_id, _) = get_workshop_config(&root);
    let offline = args.flag("offline");
    if (workshop_id.is_empty() || workshop_id == "0") && !dry_run && !offline {
        workshop_id = match input_line("Enter Workshop ID: ") {
            Some(line) => line.trim().to_string(),
            None => crash("EOFError: EOF when reading a line"),
        };
    }

    let project_id = fs::basename(&root);
    let content_staging = fs::join(&hemtt_out, "zip_staging");
    let potential_root = fs::join(&content_staging, &format!("@{project_id}"));
    let vdf_content_path = if fs::exists(&fs::join(&potential_root, "addons")) {
        potential_root.clone()
    } else if fs::exists(&fs::join(&staging_dir, "addons")) {
        staging_dir.clone()
    } else {
        outln("❌ CRITICAL ERROR: 'addons' folder not found in any staging directory.");
        outln(&format!("Searched: {potential_root} and {staging_dir}"));
        return 1;
    };

    let (vdf_p, desc_p) = create_vdf(
        &root,
        &hemtt_out,
        &staging_dir,
        "107410",
        &workshop_id,
        &vdf_content_path,
        &format!("Release v{new_v}"),
    );

    if offline {
        outln("\n[OFFLINE] Diamond Tier Staging Complete.");
        outln(&format!("[OFFLINE] Description: {desc_p}"));
        outln(&format!("[OFFLINE] VDF: {vdf_p} (Points to: {vdf_content_path})"));
        if workshop_id == "0" {
            outln("⚠️  Warning: Workshop ID is '0'. This VDF will create a NEW item if used.");
        }
        return 0;
    }
    if dry_run {
        outln(&format!("\n[DRY-RUN] VDF: {vdf_p}"));
        return 0;
    }

    let mut username = std::env::var("STEAM_USERNAME").ok();
    let password = std::env::var("STEAM_PASSWORD").ok();
    if username.is_none() {
        username = Some(match input_line("Steam Username: ") {
            Some(line) => line.trim().to_string(),
            None => crash("EOFError: EOF when reading a line"),
        });
    }

    outln("\n--- Steam Workshop Upload (with validation) ---");
    let mut cmd = vec!["steamcmd", "+login"];
    let login = username.unwrap_or_default();
    cmd.push(login.as_str());
    if let Some(pw) = &password {
        cmd.push(pw.as_str());
    }
    cmd.extend(["+workshop_build_item", vdf_p.as_str(), "validate", "+quit"]);

    match proc::run_timeout_inherit(&cmd, 900.0) {
        Ok(0) => {
            outln("\n✅ Mod updated and validated on Workshop.");
            let tag_name = format!("v{new_v}");
            let tag_cmd = [
        "git",
        "tag",
        "-s",
        tag_name.as_str(),
        "-m",
        &format!("Release {new_v}"),
    ];
            match proc::run_inherit(&tag_cmd, None, false) {
                Ok(0) => {}
                Ok(status) => crash(&proc::called_process_message(&tag_cmd, status)),
                Err(e) => crash(&e.to_string()),
            }
            // The push is best effort, exactly as the original leaves it.
            let push_cmd = ["git", "push", "origin", "main", "--tags", "-f"];
            if let Ok(status) = proc::run_inherit(&push_cmd, None, false) {
                let _ = status;
            }
            0
        }
        Err(proc::RunError::Timeout(_)) => {
            outln("\n❌ Error: SteamCMD timed out after 15 minutes. The upload might still be processing, please check the Workshop.");
            1
        }
        Ok(status) => {
            outln(&format!("\n❌ Error: {}", proc::called_process_message(&cmd, status)));
            1
        }
        Err(e) => {
            outln(&format!("\n❌ Error: {e}"));
            1
        }
    }
}
