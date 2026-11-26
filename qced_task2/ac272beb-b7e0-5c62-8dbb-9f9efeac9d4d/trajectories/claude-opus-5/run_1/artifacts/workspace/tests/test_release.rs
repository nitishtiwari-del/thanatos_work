//! Tests for the release tool, ported from `tools/tests/test_release.py`.

mod common;

use common::Scratch;
use uksft_tools::tools::release::{bump_version, create_vdf, current_version, Layout};

#[test]
fn get_current_version() {
    let scratch = Scratch::new("version");
    let version_file = scratch.write(
        "script_version.hpp",
        "#define MAJOR 1\n#define MINOR 2\n#define PATCHLVL 3",
    );

    let (text, parts) = current_version(Some(&version_file));
    assert_eq!(text, "1.2.3");
    assert_eq!(parts, (1, 2, 3));
}

#[test]
fn bump_patch_version() {
    let scratch = Scratch::new("bump");
    let version_file = scratch.write(
        "script_version.hpp",
        "#define MAJOR 1\n#define MINOR 2\n#define PATCHLVL 3",
    );

    let bumped = bump_version(Some(&version_file), "patch").expect("version bumped");
    assert_eq!(bumped, "1.2.4");

    let rewritten = std::fs::read_to_string(&version_file).expect("version file readable");
    assert!(rewritten.contains("#define PATCHLVL 4"));
}

#[test]
fn create_vdf_writes_upload_descriptor() {
    let scratch = Scratch::new("vdf");
    scratch.write(".hemttout/release/addons/main.pbo", "\0pbo");
    scratch.write(
        "workshop_description.txt",
        "[h1]UKSFTA[/h1]\n{{INCLUDED_CONTENT}}\n{{MOD_DEPENDENCIES}}\n",
    );

    let layout = Layout::for_root(scratch.path().to_path_buf());
    let (vdf_path, description_path) = create_vdf(
        &layout,
        "107410",
        "9999",
        "/tmp/content",
        "Changelog",
    )
    .expect("descriptor written");

    assert!(vdf_path.to_string_lossy().contains("upload.vdf"));
    assert!(description_path
        .to_string_lossy()
        .contains("workshop_description_final.txt"));

    let vdf = std::fs::read_to_string(&vdf_path).expect("descriptor readable");
    assert!(vdf.contains("\"publishedfileid\" \"9999\""));
    assert!(vdf.contains("\"contentfolder\" \"/tmp/content\""));
    assert!(vdf.contains("\"changenote\" \"Changelog\""));

    let description = std::fs::read_to_string(&description_path).expect("description readable");
    assert!(description.contains(" [*] main.pbo"));
    assert!(description.contains("None. (All core requirements handled by unit launcher)"));
}
