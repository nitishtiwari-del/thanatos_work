//! The port of `tools/tests/test_release.py`: the version file's reading and
//! bumping, and the Workshop upload description it renders.

use uksft_tools::py::fs;
use uksft_tools::tools::release::{bump_version, create_vdf, get_current_version};

/// A private folder to work in, removed when the test is done.
struct TempDir(String);

impl TempDir {
    fn new(tag: &str) -> Self {
        let dir = format!("/tmp/uksft_test_{tag}_{}", std::process::id());
        let _ = fs::rmtree(&dir);
        fs::makedirs(&dir).expect("temp dir");
        TempDir(dir)
    }

    fn path(&self) -> &str {
        &self.0
    }

    /// Writes a file into the folder, and the folders above it.
    fn write(&self, name: &str, content: &str) {
        let path = format!("{}/{}", self.0, name);
        if let Some(parent) = path.rsplit_once('/') {
            let _ = fs::makedirs(parent.0);
        }
        fs::write_text(&path, content).expect("write");
    }
}

impl Drop for TempDir {
    fn drop(&mut self) {
        let _ = fs::rmtree(&self.0);
    }
}

/// The working directory is the process's own, so the tests that borrow it
/// take turns.
static CWD: std::sync::Mutex<()> = std::sync::Mutex::new(());

/// Runs the test body with the private folder as the working directory, so
/// the tool reads the files the test wrote there.
fn in_dir<T>(dir: &str, body: impl FnOnce() -> T) -> T {
    let _held = CWD.lock().unwrap_or_else(|e| e.into_inner());
    let previous = std::env::current_dir().expect("cwd");
    std::env::set_current_dir(dir).expect("chdir");
    let result = body();
    std::env::set_current_dir(previous).expect("chdir");
    result
}

/// `test_get_current_version`: the three defines the version is read from.
#[test]
fn test_get_current_version() {
    let dir = TempDir::new("version");
    dir.write("version.hpp", "#define MAJOR 1\n#define MINOR 2\n#define PATCHLVL 3\n");

    let (v_str, v_tuple) = get_current_version(Some(&format!("{}/version.hpp", dir.path()).as_str()));
    assert_eq!(v_str, "1.2.3");
    assert_eq!(v_tuple, (1, 2, 3));

    // A version file that is not there leaves the version at zero.
    let (v_str, v_tuple) = get_current_version(None);
    assert_eq!(v_str, "0.0.0");
    assert_eq!(v_tuple, (0, 0, 0));
}

/// `test_bump_version`: the patch bump, written back to the file it read.
#[test]
fn test_bump_version() {
    let dir = TempDir::new("bump");
    let hpp = format!("{}/version.hpp", dir.path());
    dir.write("version.hpp", "#define MAJOR 1\n#define MINOR 2\n#define PATCHLVL 3\n");

    assert_eq!(bump_version(Some(&hpp), "patch"), "1.2.4");
    // The file itself carries the new patch level.
    let (v_str, _) = get_current_version(Some(&hpp));
    assert_eq!(v_str, "1.2.4");
}

/// `test_create_vdf`: the upload description, rendered from the template
/// and the components that were staged.
#[test]
fn test_create_vdf() {
    let dir = TempDir::new("vdf");
    dir.write("workshop_description.txt", "A mod.\n{{INCLUDED_CONTENT}}\n{{MOD_DEPENDENCIES}}\n");
    dir.write("mod_sources.txt", "");
    dir.write(".hemttout/release/addons/main.pbo", "pbo");
    dir.write(".hemttout/release/addons/ui.pbo", "pbo");

    in_dir(dir.path(), || {
        let root = dir.path().to_string();
        let hemtt_out = format!("{}/.hemttout", dir.path());
        let staging_dir = format!("{}/release", hemtt_out);
        // The description file is written as the tool does, outside pytest.
        std::env::remove_var("PYTEST_CURRENT_TEST");

        let (vdf_path, desc_path) = create_vdf(
            &root,
            &hemtt_out,
            &staging_dir,
            "107410",
            "9999",
            &format!("{staging_dir}/addons"),
            "Changelog",
        );

        assert!(vdf_path.contains("upload.vdf"), "{vdf_path}");
        assert!(desc_path.contains("workshop_description_final.txt"), "{desc_path}");

        // The VDF names the app, the item and the content folder.
        let vdf = fs::read_text(&vdf_path).expect("vdf");
        assert!(vdf.contains("\"appid\" \"107410\""), "{vdf}");
        assert!(vdf.contains("\"publishedfileid\" \"9999\""), "{vdf}");
        assert!(vdf.contains("\"changenote\" \"Changelog\""), "{vdf}");

        // The description carries the staged components, in name order.
        let desc = fs::read_text(&desc_path).expect("description");
        assert!(desc.contains("[b]Included Components:[/b]"), "{desc}");
        assert!(desc.contains(" [*] main.pbo"), "{desc}");
        assert!(desc.contains(" [*] ui.pbo"), "{desc}");
        // With no transitive requirements, the dependencies line says so.
        assert!(desc.contains("None. (All core requirements handled by unit launcher)"), "{desc}");
    });
}
