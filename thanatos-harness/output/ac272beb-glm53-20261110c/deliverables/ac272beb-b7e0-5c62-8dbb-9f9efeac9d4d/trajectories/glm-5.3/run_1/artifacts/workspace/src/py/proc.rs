//! Child processes the way `subprocess` starts them.
//!
//! The original tools shell out to `git`, `steamcmd`, `hemtt`, `curl` and the
//! rest; this module starts them the same way and renders their failures the
//! way Python does, including `CalledProcessError` and `TimeoutExpired` texts.

use std::io::Read;
use std::process::{Command, Stdio};

/// The result of a captured run: `subprocess.CompletedProcess`.
#[derive(Debug, Clone)]
pub struct Output {
    /// The exit status, or 128+signal style negative numbering for signals.
    pub status: i32,
    /// Standard output, decoded as `text=True` does (UTF-8 here).
    pub stdout: String,
    /// Standard error, decoded the same way.
    pub stderr: String,
}

/// Why a run failed to happen at all.
#[derive(Debug)]
pub enum RunError {
    /// The program could not be started (`OSError`).
    Os(String),
    /// `subprocess.TimeoutExpired`.
    Timeout(String),
    /// `subprocess.CalledProcessError`.
    CalledProcess(String),
}

impl std::fmt::Display for RunError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            RunError::Os(m) => write!(f, "{m}"),
            RunError::Timeout(m) => write!(f, "{m}"),
            RunError::CalledProcess(m) => write!(f, "{m}"),
        }
    }
}

/// Renders a missing program the way `FileNotFoundError` does.
fn os_error(argv: &[&str], err: &std::io::Error) -> RunError {
    // Python passes the failing filename through, which is argv[0].
    let name = argv.first().copied().unwrap_or("");
    let _ = name;
    let path = if name.is_empty() { String::new() } else { format!(": '{name}'") };
    let msg = match err.raw_os_error() {
        Some(2) => format!("[Errno 2] No such file or directory{path}"),
        Some(13) => format!("[Errno 13] Permission denied{path}"),
        Some(21) => format!("[Errno 21] Is a directory{path}"),
        // Rust appends its own " (os error N)" to the message Python's
        // `strerror` already carries.
        _ => {
            let text = err.to_string();
            let text = match text.find(" (os error") {
                Some(i) => text[..i].to_string(),
                None => text,
            };
            format!("[Errno {}] {}{path}", err.raw_os_error().unwrap_or(0), text)
        }
    };
    RunError::Os(msg)
}

/// `subprocess.run(cmd, capture_output=True, text=True)`.
///
/// `stdin_null` maps to `stdin=subprocess.DEVNULL`, which the original uses to
/// keep tools from waiting on a terminal.
pub fn run_capture(
    argv: &[&str],
    cwd: Option<&str>,
    timeout: Option<f64>,
    stdin_null: bool,
) -> Result<Output, RunError> {
    let mut cmd = Command::new(argv[0]);
    cmd.args(&argv[1..]);
    if let Some(dir) = cwd {
        cmd.current_dir(dir);
    }
    cmd.stdout(Stdio::piped());
    cmd.stderr(Stdio::piped());
    if stdin_null {
        cmd.stdin(Stdio::null());
    }
    let mut child = cmd.spawn().map_err(|e| os_error(argv, &e))?;
    let mut out = String::new();
    let mut err = String::new();
    if let Some(mut s) = child.stdout.take() {
        s.read_to_string(&mut out).ok();
    }
    if let Some(mut s) = child.stderr.take() {
        s.read_to_string(&mut err).ok();
    }
    let status = wait_with_timeout(&mut child, argv, timeout)?;
    Ok(Output { status, stdout: out, stderr: err })
}

/// Runs with output inherited (and optionally discarded), returning the status.
pub fn run_inherit(
    argv: &[&str],
    cwd: Option<&str>,
    devnull: bool,
) -> Result<i32, RunError> {
    let mut cmd = Command::new(argv[0]);
    cmd.args(&argv[1..]);
    if let Some(dir) = cwd {
        cmd.current_dir(dir);
    }
    if devnull {
        cmd.stdout(Stdio::null());
        cmd.stderr(Stdio::null());
    }
    let status = cmd.status().map_err(|e| os_error(argv, &e))?;
    Ok(exit_code(status))
}

/// Runs with output inherited and a timeout, like
/// `subprocess.run(cmd, timeout=...)`.
pub fn run_timeout_inherit(argv: &[&str], timeout: f64) -> Result<i32, RunError> {
    let mut cmd = Command::new(argv[0]);
    cmd.args(&argv[1..]);
    let mut child = cmd.spawn().map_err(|e| os_error(argv, &e))?;
    let deadline = std::time::Instant::now()
        + std::time::Duration::from_secs_f64(timeout.max(0.0));
    loop {
        match child.try_wait() {
            Ok(Some(status)) => return Ok(exit_code(status)),
            Ok(None) => {
                if std::time::Instant::now() >= deadline {
                    let secs = timeout as i64;
                    let rendered = format!("['{}']", argv.join("', '"));
                    let _ = child.kill();
                    let _ = child.wait();
                    return Err(RunError::Timeout(format!(
                        "Command '{rendered}' timed out after {secs} seconds"
                    )));
                }
                std::thread::sleep(std::time::Duration::from_millis(20));
            }
            Err(e) => return Err(os_error(argv, &e)),
        }
    }
}

/// Waits for a child, enforcing `timeout` and raising `TimeoutExpired` with
/// Python's message (the timeout is reported as an integer number of seconds).
fn wait_with_timeout(
    child: &mut std::process::Child,
    argv: &[&str],
    timeout: Option<f64>,
) -> Result<i32, RunError> {
    let deadline = timeout
        .map(|t| std::time::Instant::now() + std::time::Duration::from_secs_f64(t));
    loop {
        match child.try_wait() {
            Ok(Some(status)) => return Ok(exit_code(status)),
            Ok(None) => {
                if let Some(d) = deadline {
                    if std::time::Instant::now() >= d {
                        let secs = timeout.unwrap_or(0.0) as i64;
                        let cmd = format!("['{}']", argv.join("', '"));
                        return Err(RunError::Timeout(format!(
                            "Command '{cmd}' timed out after {secs} seconds"
                        )));
                    }
                    std::thread::sleep(std::time::Duration::from_millis(5));
                } else {
                    // No timeout: block until the child exits.
                    let status = child.wait().map_err(|e| os_error(argv, &e))?;
                    return Ok(exit_code(status));
                }
            }
            Err(e) => return Err(os_error(argv, &e)),
        }
    }
}

/// Maps an exit status onto Python's `returncode` numbering.
/// The exit status of a child, with signals mapped as `os.wait` does.
pub fn exit_code(status: std::process::ExitStatus) -> i32 {
    use std::os::unix::process::ExitStatusExt;
    if let Some(code) = status.code() {
        code
    } else if let Some(sig) = status.signal() {
        -sig
    } else {
        -1
    }
}

/// `CalledProcessError`'s message for `check=True`.
pub fn called_process_message(argv: &[&str], status: i32) -> String {
    let cmd = format!("['{}']", argv.join("', '"));
    if status < 0 {
        let sig = -status;
        let name = signal_name(sig);
        format!("Command '{cmd}' died with {name}.")
    } else {
        format!("Command '{cmd}' returned non-zero exit status {status}.")
    }
}

/// Signal names as `subprocess` renders them.
fn signal_name(sig: i32) -> String {
    match sig {
        1 => "SIGHUP".to_string(),
        2 => "SIGINT".to_string(),
        3 => "SIGQUIT".to_string(),
        6 => "SIGABRT".to_string(),
        9 => "SIGKILL".to_string(),
        11 => "SIGSEGV".to_string(),
        13 => "SIGPIPE".to_string(),
        15 => "SIGTERM".to_string(),
        _ => format!("SIG {sig}"),
    }
}
