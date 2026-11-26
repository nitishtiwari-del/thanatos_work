//! `security_auditor.py`: looks for `.env` files outside `.gitignore` and for
//! hardcoded secrets in the sources.

use crate::py::{fs, pyregex};
use crate::tools::outln;

/// The secret patterns, in the order the original reports them.
const PATTERNS: [(&str, &str); 4] = [
    ("Discord Webhook", r"https://discord\.com/api/webhooks/\d+/[A-Za-z0-9_-]+"),
    ("GitHub Token", r"gh[p|o|u|s|r]_[A-Za-z0-9_]{36,255}"),
    ("Private Key", r"-----BEGIN [A-Z ]+ PRIVATE KEY-----"),
    (
        "Generic Token",
        r#"(?i)(api[_-]key|secret|password|token)\s*[:=]\s*['"][A-Za-z0-9_-]{16,}['"]"#,
    ),
];

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        outln("Usage: security_auditor.py <project_path>");
        return 1;
    }
    audit_security(&argv[0]);
    0
}

/// Scans the project, reporting what it finds.
fn audit_security(project_path: &str) {
    outln(&format!(
        "[SECURITY] Guardian Scan: {}",
        fs::basename(project_path)
    ));
    let mut leaks: Vec<String> = Vec::new();

    // 1. An `.env` file that `.gitignore` does not cover.
    let env_file = fs::PyPath::new(project_path).join(".env");
    if env_file.exists() {
        let gitignore = fs::PyPath::new(project_path).join(".gitignore");
        let mut is_ignored = false;
        if gitignore.exists() {
            if let Ok(text) = fs::read_text(gitignore.as_str()) {
                if text.contains(".env") {
                    is_ignored = true;
                }
            }
        }
        if !is_ignored {
            leaks.push("CRITICAL: .env file found and NOT ignored in .gitignore".to_string());
        }
    }

    // 2. Secrets hardcoded in the sources.
    let code_exts = [".cpp", ".hpp", ".sqf", ".py", ".sh", ".yml", ".json", ".xml"];
    for item in fs::walk(project_path) {
        if item.root.contains(".git") || item.root.contains(".hemttout") {
            continue;
        }
        for f in &item.files {
            let file_path = fs::PyPath::new(&fs::join(&item.root, f));
            if !code_exts.contains(&file_path.suffix().to_lowercase().as_str()) {
                continue;
            }
            // `read_text(errors='ignore')` failures are skipped.
            let Ok(content) = fs::read_text_ignore(file_path.as_str()) else {
                continue;
            };
            for (label, pattern) in PATTERNS {
                let flags = pyregex::Flags::default();
                let re = pyregex::compile(pattern, flags).expect("static pattern");
                    if re.search(&content).is_some() {
                    let relative = file_path
                        .relative_to(&fs::PyPath::new(project_path))
                        .unwrap_or_else(|_| fs::PyPath::new(file_path.as_str()));
                    leaks.push(format!("LEAK: {label} detected in {}", relative.as_str()));
                }
            }
        }
    }

    if !leaks.is_empty() {
        outln("  [!] Security risks identified!");
        for l in &leaks {
            outln(&format!("     - {l}"));
        }
    } else {
        outln("  [OK] No secrets detected. Repository is clean.");
    }
}
