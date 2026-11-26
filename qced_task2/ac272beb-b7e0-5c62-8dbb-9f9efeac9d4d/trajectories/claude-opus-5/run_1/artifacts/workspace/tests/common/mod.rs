//! Shared helpers for the toolbox's integration tests.

use std::path::{Path, PathBuf};
use std::sync::{Mutex, OnceLock};

/// A scratch directory that removes itself when the test finishes.
pub struct Scratch {
    path: PathBuf,
}

impl Scratch {
    /// Creates a uniquely named scratch directory.
    pub fn new(label: &str) -> Scratch {
        static COUNTER: OnceLock<Mutex<u32>> = OnceLock::new();
        let mut counter = COUNTER
            .get_or_init(|| Mutex::new(0))
            .lock()
            .expect("scratch counter");
        *counter += 1;
        let path = std::env::temp_dir().join(format!(
            "uksft-tools-test-{label}-{}-{}",
            std::process::id(),
            *counter
        ));
        let _ = std::fs::remove_dir_all(&path);
        std::fs::create_dir_all(&path).expect("create scratch directory");
        Scratch { path }
    }

    /// The scratch directory itself.
    pub fn path(&self) -> &Path {
        &self.path
    }

    /// Writes a file below the scratch directory, creating parents.
    pub fn write(&self, relative: &str, contents: &str) -> PathBuf {
        let target = self.path.join(relative);
        if let Some(parent) = target.parent() {
            std::fs::create_dir_all(parent).expect("create parent directory");
        }
        std::fs::write(&target, contents).expect("write scratch file");
        target
    }
}

impl Drop for Scratch {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.path);
    }
}

/// Runs `body` with the process working directory set to `path`.
///
/// The working directory is process-wide, so the lock keeps concurrent tests
/// from seeing each other's directory.
pub fn in_directory<T>(path: &Path, body: impl FnOnce() -> T) -> T {
    static LOCK: OnceLock<Mutex<()>> = OnceLock::new();
    let guard = LOCK.get_or_init(|| Mutex::new(())).lock();
    let _guard = match guard {
        Ok(guard) => guard,
        Err(poisoned) => poisoned.into_inner(),
    };
    let previous = std::env::current_dir().expect("current directory");
    std::env::set_current_dir(path).expect("enter scratch directory");
    let outcome = body();
    std::env::set_current_dir(previous).expect("restore working directory");
    outcome
}
