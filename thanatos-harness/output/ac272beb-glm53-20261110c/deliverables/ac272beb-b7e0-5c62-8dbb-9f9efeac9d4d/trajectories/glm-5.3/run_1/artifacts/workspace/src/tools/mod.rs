//! The ported tools: one module per script, plus the pieces they share.
//!
//! Every module here replaces a `tools/<name>.py` script and keeps its command
//! line, its messages and its exit statuses.  [`run`] is the dispatch the
//! binary uses: it finds the module for a tool name and runs it with the
//! arguments that followed it.

use std::cell::RefCell;

pub mod ace_arsenal_helper;
pub mod agent_architect;
pub mod agent_sentinel;
pub mod asset_auditor;
pub mod asset_classifier;
pub mod asset_optimizer;
pub mod catalog_generator;
pub mod changelog_generator;
pub mod config_style_checker;
pub mod dependency_graph;
pub mod doc_generator;
pub mod env_checker;
pub mod fix_timestamps;
pub mod git_hook_installer;
pub mod import_wizard;
pub mod intel_mirror;
pub mod intel_sync;
pub mod key_auditor;
pub mod manage_mods;
pub mod manifest_generator;
pub mod map_tiler;
pub mod media_converter;
pub mod mission_auditor;
pub mod mission_scaffolder;
pub mod mod_classifier;
pub mod mod_integrity_checker;
pub mod model_diff;
pub mod modlist_auditor;
pub mod modlist_classifier;
pub mod modlist_size;
pub mod notify_discord;
pub mod p3d_debinarizer;
pub mod path_refactor;
pub mod performance_auditor;
pub mod platinum_score;
pub mod preset_generator;
pub mod proxy_manager;
pub mod rebin_guard;
pub mod release;
pub mod remote_manager;
pub mod report_generator;
pub mod return_checker;
pub mod search_unused_privates;
pub mod security_auditor;
pub mod setup;
pub mod size_reporter;
pub mod sqf_validator;
pub mod string_auditor;
pub mod string_cleaner;
pub mod stringtable_validator;
pub mod syntax_fixer;
pub mod terrain_harvester;
pub mod trend_analyzer;
pub mod unit_compliance_auditor;
pub mod vfs_sanitizer;
pub mod vscode_task_generator;
pub mod weight_reporter;
pub mod workshop_inspector;
pub mod workshop_utils;
pub mod workspace_manager;
/// Python's stdout buffer, in bytes: a pipe is block-buffered, so output the
/// script prints before starting a child process is written after the child's.
const STDOUT_BUFFER: usize = 8192;

thread_local! {
    static STDOUT: RefCell<Vec<u8>> = RefCell::new(Vec::new());
}

/// Writes to standard output, buffered the way `print` is.
pub fn out(s: &str) {
    STDOUT.with(|buf| {
        let mut buf = buf.borrow_mut();
        buf.extend_from_slice(s.as_bytes());
        // Python flushes once the buffer would overflow.
        if buf.len() >= STDOUT_BUFFER {
            write_all(&buf);
            buf.clear();
        }
    });
}

/// `print(...)` for one line.
pub fn outln(s: &str) {
    out(s);
    out("\n");
}

/// Writes buffered output to the file descriptor.
fn write_all(data: &[u8]) {
    use std::io::Write;
    let mut stdout = std::io::stdout();
    // A closed pipe is not the tool's business, matching the original's
    // silence about its own final flush.
    let _ = stdout.write_all(data);
    let _ = stdout.flush();
}

/// Flushes Python's stdout buffer, as the interpreter does on exit.
pub fn flush() {
    STDOUT.with(|buf| {
        let mut buf = buf.borrow_mut();
        write_all(&buf);
        buf.clear();
    });
}

/// Reports a failure the original let escape as a traceback.
///
/// Those runs are not compared, so the message only needs to be honest about
/// what failed; the exit status matches an unhandled exception.
pub fn crash(message: &str) -> ! {
    flush();
    eprintln!("{message}");
    std::process::exit(1);
}

/// The toolbox's own folder: where `VERSION`, `templates/` and the other data
/// files live.  `UKSFTA_TOOLS_ROOT` names it; without it the folder is looked
/// for above the working directory, since that is where it sits in a checkout.
pub fn tools_root() -> String {
    if let Ok(root) = std::env::var("UKSFTA_TOOLS_ROOT") {
        return root;
    }
    let mut dir = std::env::current_dir()
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_else(|_| ".".to_string());
    loop {
        let marker = crate::py::fs::join(&dir, "tools/README.md");
        if crate::py::fs::exists(&marker) {
            return dir;
        }
        match crate::py::fs::dirname(&dir) {
            parent if parent == dir => break,
            parent => dir = parent,
        }
    }
    std::env::current_dir()
        .map(|p| p.to_string_lossy().into_owned())
        .unwrap_or_else(|_| ".".to_string())
}

thread_local! {
    /// Standard input, read the first time a tool asks for a line.
    static STDIN: RefCell<Option<Vec<u8>>> = RefCell::new(None);
}

/// `input(prompt)`: writes the prompt (flushing, as Python does) and reads the
/// next line of standard input, without its newline.
///
/// Returns `None` at end of input, which the caller reports as the original's
/// `EOFError` traceback.
pub fn input_line(prompt: &str) -> Option<String> {
    out(prompt);
    flush();
    STDIN.with(|buffer| {
        if buffer.borrow().is_none() {
            use std::io::Read;
            let mut data = Vec::new();
            let _ = std::io::stdin().read_to_end(&mut data);
            *buffer.borrow_mut() = Some(data);
        }
        let mut buf = buffer.borrow_mut();
        let data = buf.as_mut().expect("stdin buffered above");
        match data.iter().position(|&b| b == b'\n') {
            Some(i) => {
                let mut line: Vec<u8> = data.drain(..=i).collect();
                line.pop();
                Some(decode_stdin_line(&line))
            }
            None if data.is_empty() => None,
            None => {
                let line = std::mem::take(data);
                Some(decode_stdin_line(&line))
            }
        }
    })
}

/// Decodes a line of standard input the way `sys.stdin` would.
fn decode_stdin_line(bytes: &[u8]) -> String {
    match String::from_utf8(bytes.to_vec()) {
        Ok(s) => s,
        Err(_) => crash("'utf-8' codec can't decode byte: invalid start byte"),
    }
}

/// Runs `tools/<name>.py <args>`; `None` when no such script exists.
pub fn run(name: &str, args: &[String]) -> Option<i32> {
    // The original dispatches by script file name, without the `.py`.
    let code = match name {
        "asset_auditor" => asset_auditor::run(args),
        "asset_classifier" => asset_classifier::run(args),
        "catalog_generator" => catalog_generator::run(args),
        "changelog_generator" => changelog_generator::run(args),
        "config_style_checker" => config_style_checker::run(args),
        "dependency_graph" => dependency_graph::run(args),
        "doc_generator" => doc_generator::run(args),
        "fix_timestamps" => fix_timestamps::run(args),
        "git_hook_installer" => git_hook_installer::run(args),
        "import_wizard" => import_wizard::run(args),
        "key_auditor" => key_auditor::run(args),
        "manage_mods" => manage_mods::run(args),
        "manifest_generator" => manifest_generator::run(args),
        "mission_scaffolder" => mission_scaffolder::run(args),
        "mod_integrity_checker" => mod_integrity_checker::run(args),
        "notify_discord" => notify_discord::run(args),
        "p3d_debinarizer" => p3d_debinarizer::run(args),
        "path_refactor" => path_refactor::run(args),
        "performance_auditor" => performance_auditor::run(args),
        "preset_generator" => preset_generator::run(args),
        "release" => release::run(args),
        "remote_manager" => remote_manager::run(args),
        "return_checker" => return_checker::run(args),
        "search_unused_privates" => search_unused_privates::run(args),
        "security_auditor" => security_auditor::run(args),
        "size_reporter" => size_reporter::run(args),
        "sqf_validator" => sqf_validator::run(args),
        "string_auditor" => string_auditor::run(args),
        "string_cleaner" => string_cleaner::run(args),
        "stringtable_validator" => stringtable_validator::run(args),
        "syntax_fixer" => syntax_fixer::run(args),
        "unit_compliance_auditor" => unit_compliance_auditor::run(args),
        "vfs_sanitizer" => vfs_sanitizer::run(args),
        "vscode_task_generator" => vscode_task_generator::run(args),
        "weight_reporter" => weight_reporter::run(args),
        "workshop_utils" => workshop_utils::run(args),
        "mod_classifier" => mod_classifier::run(args),
        "modlist_auditor" => modlist_auditor::run(args),
        "modlist_classifier" => modlist_classifier::run(args),
        "workspace_manager" => workspace_manager::run(args),
        "env_checker" => env_checker::run(args),
        "mission_auditor" => mission_auditor::run(args),
        "report_generator" => report_generator::run(args),
        "workshop_inspector" => workshop_inspector::run(args),
        "intel_sync" => intel_sync::run(args),
        "intel_mirror" => intel_mirror::run(args),
        "modlist_size" => modlist_size::run(args),
        "platinum_score" => platinum_score::run(args),
        "trend_analyzer" => trend_analyzer::run(args),
        "terrain_harvester" => terrain_harvester::run(args),
        "map_tiler" => map_tiler::run(args),
        "asset_optimizer" => asset_optimizer::run(args),
        "media_converter" => media_converter::run(args),
        "rebin_guard" => rebin_guard::run(args),
        "model_diff" => model_diff::run(args),
        "agent_architect" => agent_architect::run(args),
        "agent_sentinel" => agent_sentinel::run(args),
        "proxy_manager" => proxy_manager::run(args),
        "ace_arsenal_helper" => ace_arsenal_helper::run(args),
        "setup" => setup::run(args),
        _ => return None,
    };
    Some(code)
}
