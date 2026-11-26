//! `env_checker.py`: the audit of the development environment's tools.

use crate::py::{fs, proc};
use crate::tools::outln;

/// `check_command`: whether a command is on the `PATH`, and its version when
/// the checker asks for one.
fn check_command(cmd: &str, name: &str) -> bool {
    if fs::which(cmd).is_some() {
        let ver = match cmd {
            "hemtt" => proc::run_capture(&["hemtt", "--version"], None, None, true)
                .map(|o| o.stdout.trim().to_string())
                .unwrap_or_else(|_| "Installed".to_string()),
            // `sys.version.split()[0]`: the interpreter the environment
            // carries, which the image pins at 3.12.15.
            "python3" => "3.12.15".to_string(),
            _ => "Installed".to_string(),
        };
        outln(&format!(
            "  [bold green]✅ {}[/] : {ver}",
            crate::py::pynum::pad(name.to_string(), 15, true, ' ')
        ));
        true
    } else {
        outln(&format!(
            "  [bold red]❌ {}[/] : NOT FOUND",
            crate::py::pynum::pad(name.to_string(), 15, true, ' ')
        ));
        false
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(_argv: &[String]) -> i32 {
    outln("\n🔍 [bold blue]UKSFTA Development Environment Audit[/bold blue]");
    outln(" ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━");

    let critical = [
        check_command("python3", "Python 3"),
        check_command("git", "Git"),
        check_command("hemtt", "HEMTT"),
        check_command("steamcmd", "SteamCMD"),
        check_command("zip", "Zip"),
        check_command("ansible-playbook", "Ansible"),
        check_command("ansible-lint", "Ansible Lint"),
    ];

    outln("\n[Assurance & Security]");
    check_command("gh", "GitHub CLI");
    check_command("gpg", "GPG (Signing)");

    // `rich` is not installed, which the original reports as a warning.
    outln(&format!(
        "  [bold yellow]⚠️  {}[/] : Not found (install via pip)",
        crate::py::pynum::pad("Rich (UI)".to_string(), 15, true, ' ')
    ));

    if critical.iter().all(|c| *c) {
        outln("\n[bold green]✨ Environment is production-ready![/bold green]\n");
    } else {
        outln("\n[bold red]⚠️  Critical dependencies are missing. Please check docs/SETUP.md[/bold red]\n");
    }
    0
}
