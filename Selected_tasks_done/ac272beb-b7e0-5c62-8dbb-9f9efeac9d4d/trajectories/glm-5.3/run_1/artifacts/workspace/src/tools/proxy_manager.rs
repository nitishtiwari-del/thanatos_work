//! `proxy_manager.py`: the proxies inside a P3D, listed through the forensic
//! binary's report.

use crate::py::arg::{Outcome, Parser};
use crate::py::{fs, proc, pyregex};
use crate::tools::{outln, tools_root};

/// The toolbox's debinarizer, as the original locates it.
fn debinarizer() -> fs::PyPath {
    fs::PyPath::new(&tools_root())
        .join("bin")
        .join("linux-x64")
        .join("debinarizer")
}

/// `manage_proxies`: the action the report supports today.
fn manage_proxies(p3d_path: &str, action: &str, proxy_name: Option<&str>, position: Option<&str>) {
    if !debinarizer().exists() {
        outln("❌ Error: Forensic binary missing.");
        return;
    }

    if action == "list" {
        let cmd = vec![
            debinarizer().as_str().to_string(),
            p3d_path.to_string(),
            "-info".to_string(),
        ];
        let refs: Vec<&str> = cmd.iter().map(String::as_str).collect();
        // The original's `except` reports a listing that cannot be read.
        match proc::run_capture(&refs, None, Some(15.0), true) {
            Ok(res) => {
                // The `[Proxies]` section, as the report lays it out.
                let header = "[Proxies]";
                let pattern = format!("{}{}", pyregex::escape(header), r"(.*?)(?=\n\s*\[|$)");
                let re = pyregex::compile(
                    &pattern,
                    pyregex::Flags { dot_all: true, ..pyregex::Flags::default() },
                )
                    .expect("static pattern");
                match re.search(&res.stdout) {
                    Some(m) if m.group(1).is_some() => {
                        outln(&format!("\n[*] Proxies in {}:", fs::basename(p3d_path)));
                        let group = m.group(1).unwrap_or("");
                        for line in group.trim().split('\n') {
                            let line = line.trim();
                            if line.starts_with('-') {
                                outln(&format!("  {line}"));
                            }
                        }
                    }
                    _ => outln(&format!("\n[*] No proxies found in {}.", fs::basename(p3d_path))),
                }
            }
            Err(e) => outln(&format!("❌ Error listing proxies: {e}")),
        }
    } else if action == "sanitize" {
        outln(&format!("[*] Sanitizing orphaned proxies in {}...", fs::basename(p3d_path)));
        outln("  ⚠️  Sanitization requires full P3D write support (Planned).");
    } else if action == "inject" {
        outln(&format!(
            "[*] Injecting proxy '{}' at {} in {}...",
            proxy_name.unwrap_or("None"),
            position.unwrap_or("None"),
            fs::basename(p3d_path)
        ));
        outln("  ⚠️  Injection requires full P3D write support (Planned).");
    }
}

/// The tool's entry point; returns the process exit status.
pub fn run(argv: &[String]) -> i32 {
    let mut parser = Parser::new("proxy_manager.py", Some("UKSFTA Proxy Manager"), true);
    parser.add_positional("file", crate::py::arg::Nargs::One, None, None, Some("Path to P3D file"));
    parser.add_positional(
        "action",
        crate::py::arg::Nargs::One,
        Some(vec!["list".to_string(), "sanitize".to_string(), "inject".to_string()]),
        None,
        Some("Action to perform"),
    );
    parser.add_option(&["--proxy"], None, None, Some("Proxy model name (for injection)"), false);
    parser.add_option(&["--pos"], None, None, Some("Position [x,y,z] (for injection)"), false);
    let args = match parser.parse(argv) {
        Outcome::Parsed(a) => a,
        Outcome::Exit(code) => return code,
    };

    let action = args.str("action").unwrap_or("").to_string();
    let proxy = args.str("proxy").map(str::to_string);
    let pos = args.str("pos").map(str::to_string);

    if action == "inject" && (proxy.is_none() || pos.is_none()) {
        outln("❌ Error: --proxy and --pos required for injection.");
        return 1;
    }

    manage_proxies(args.str("file").unwrap_or(""), &action, proxy.as_deref(), pos.as_deref());
    0
}
