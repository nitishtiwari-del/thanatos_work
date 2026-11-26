//! `changelog_generator.py`: turns a project's git log into Markdown release
//! notes, grouped by conventional-commit type.

use crate::py::arg::{Nargs, Outcome, Parser};
use crate::py::{fs, proc, pytime};
use crate::tools::{outln};

/// The commit types the notes group, in the order the original lists them.
fn categories() -> Vec<(&'static str, &'static str)> {
    vec![
        ("feat", "🚀 Features"),
        ("fix", "🐛 Bug Fixes"),
        ("docs", "📖 Documentation"),
        ("chore", "📦 Maintenance"),
        ("refactor", "🏗️ Refactoring"),
        ("perf", "⚡ Performance"),
    ]
}

/// `generate_project_changelog`: one repository's notes.
fn generate_project_changelog(project_path: &fs::PyPath, dry_run: bool) {
    let root = project_path;
    if !root.join(".git").exists() {
        return;
    }

    let result = (|| -> Result<(), String> {
        // 1. The commits since the last tag.
        let describe = proc::run_capture(
            &["git", "describe", "--tags", "--abbrev=0"],
            Some(root.as_str()),
            None,
            true,
        )
            .map_err(|e| e.to_string())?;
        // The commits since the last tag, or the whole history without one.
        let last_tag = describe.stdout.trim().to_string();
        let cmd: Vec<String> = if describe.status == 0 {
            vec![
                "git".to_string(),
                "log".to_string(),
                format!("{last_tag}..HEAD"),
                "--pretty=format:%s".to_string(),
            ]
        } else {
            vec!["git".to_string(), "log".to_string(), "--pretty=format:%s".to_string()]
        };
        let cmd_refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
        let res = proc::run_capture(&cmd_refs, Some(root.as_str()), None, true)
        .map_err(|e| e.to_string())?;
        let lines: Vec<String> = crate::py::text::splitlines(res.stdout.trim());

        let cats = categories();
        let mut output: Vec<(String, Vec<String>)> =
            cats.iter().map(|(k, _)| (k.to_string(), Vec::new())).collect();
        let mut other: Vec<String> = Vec::new();

        for line in lines {
            if line.is_empty() {
                continue;
            }
            let mut matched = false;
            for (i, (prefix, _)) in cats.iter().enumerate() {
                if line.to_lowercase().starts_with(prefix) {
                    let clean = match line.split_once(':') {
                        Some((_, rest)) => rest.trim().to_string(),
                        None => line.clone(),
                    };
                    output[i].1.push(clean);
                    matched = true;
                    break;
                }
            }
            if !matched {
                other.push(line);
            }
        }

        // 2. The Markdown.
        let mut version = "Unknown".to_string();
        let v_file = root.join("VERSION");
        if v_file.exists() {
            version = fs::read_text(v_file.as_str()).unwrap_or_default().trim().to_string();
        }

        let mut md = format!("# Changelog: {}\n\n", root.name());
        md.push_str(&format!(
            "## [{version}] - {}\n\n",
            pytime::DateTime::now().strftime("%Y-%m-%d")
        ));

        for (i, (_, label)) in cats.iter().enumerate() {
            if output[i].1.is_empty() {
                continue;
            }
            md.push_str(&format!("### {label}\n"));
            let mut items = output[i].1.clone();
            items.sort();
            for item in &items {
                md.push_str(&format!("- {item}\n"));
            }
            md.push('\n');
        }

        if !other.is_empty() {
            md.push_str("### 📦 Other Changes\n");
            let mut items = other.clone();
            items.sort();
            for item in &items {
                md.push_str(&format!("- {item}\n"));
            }
            md.push('\n');
        }

        if dry_run {
            outln(&format!("\n--- [DRY-RUN] Changelog for {} ---", root.name()));
            outln(&md);
            outln("------------------------------------------");
        } else {
            let log_path = root.join("CHANGELOG.md");
            fs::write_text(log_path.as_str(), &md).map_err(|e| e.to_string())?;
            outln(&format!("  ✅ Generated: {}/CHANGELOG.md", root.name()));
        }
        Ok(())
    })();
    if let Err(e) = result {
        outln(&format!("  ❌ Error processing {}: {e}", root.name()));
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new(
        "changelog_generator.py",
        Some("UKSFTA Changelog Generator"),
        true,
    );
    parser.add_positional(
        "target",
        Nargs::Optional,
        None,
        Some("."),
        Some("Project or unit root"),
    );
    parser.add_store_true(&["--dry-run"], Some("Preview changelog in console"));
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let target = args.str("target").unwrap_or(".").to_string();
    let dry_run = args.flag("dry_run");
    let root = fs::PyPath::new(&target);
    if root.join(".git").exists() {
        generate_project_changelog(&root, dry_run);
    } else {
        // A workspace root: every repository below it gets its own notes.
        if let Ok(entries) = root.iterdir() {
            for d in entries {
                if d.is_dir() && d.join(".git").exists() {
                    generate_project_changelog(&d, dry_run);
                }
            }
        }
    }
    0
}
