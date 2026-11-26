//! The file based tests.
//!
//! Ported from `tests/test_legacy.py`: every `.txt` file in a directory is
//! converted and compared against the `.html` file beside it, with the options
//! that file was given.
//!
//! The `php` and `pl` suites of the original are not ported: they compare
//! output normalised by `tidylib`, which the Python suite skipped whenever that
//! library was unavailable, so they never actually ran.

use std::collections::HashMap;
use std::path::Path;

use markdown::core::Options;
use markdown::json;

/// Options for one input file, as a list of extensions and a JSON
/// configuration object.
struct Kwargs {
    extensions: &'static [&'static str],
    configs: &'static str,
}

const DEFAULT: Kwargs = Kwargs {
    extensions: &[],
    configs: "",
};

/// `TestBasic` and `TestMisc` pass no options at all.
fn basic_and_misc() -> HashMap<&'static str, Kwargs> {
    HashMap::new()
}

/// The per-file options of `TestExtensions`.
fn extensions() -> HashMap<&'static str, Kwargs> {
    HashMap::from([
        (
            "attr_list",
            Kwargs {
                extensions: &["attr_list", "def_list", "smarty"],
                configs: "",
            },
        ),
        (
            "toc",
            Kwargs {
                extensions: &["toc"],
                configs: "",
            },
        ),
        (
            "toc_invalid",
            Kwargs {
                extensions: &["toc"],
                configs: "",
            },
        ),
        (
            "toc_out_of_order",
            Kwargs {
                extensions: &["toc"],
                configs: "",
            },
        ),
        (
            "toc_nested",
            Kwargs {
                extensions: &["toc"],
                configs: r#"{"toc": {"permalink": true}}"#,
            },
        ),
        (
            "toc_nested2",
            Kwargs {
                extensions: &["toc"],
                configs: r#"{"toc": {"permalink": "[link]"}}"#,
            },
        ),
        (
            "toc_nested_list",
            Kwargs {
                extensions: &["toc"],
                configs: "",
            },
        ),
        (
            "wikilinks",
            Kwargs {
                extensions: &["wikilinks"],
                configs: "",
            },
        ),
        (
            "github_flavored",
            Kwargs {
                extensions: &["fenced_code"],
                configs: "",
            },
        ),
        (
            "sane_lists",
            Kwargs {
                extensions: &["sane_lists"],
                configs: "",
            },
        ),
        (
            "nl2br_w_attr_list",
            Kwargs {
                extensions: &["nl2br", "attr_list"],
                configs: "",
            },
        ),
        (
            "admonition",
            Kwargs {
                extensions: &["admonition"],
                configs: "",
            },
        ),
    ])
}

/// The per-file options of `TestExtensionsExtra`, whose default is `extra`.
fn extensions_extra() -> HashMap<&'static str, Kwargs> {
    HashMap::from([
        (
            "loose_def_list",
            Kwargs {
                extensions: &["def_list"],
                configs: "",
            },
        ),
        (
            "simple_def_lists",
            Kwargs {
                extensions: &["def_list"],
                configs: "",
            },
        ),
        (
            "abbr",
            Kwargs {
                extensions: &["abbr"],
                configs: "",
            },
        ),
        (
            "footnotes",
            Kwargs {
                extensions: &["footnotes"],
                configs: "",
            },
        ),
        (
            "extra_config",
            Kwargs {
                extensions: &["extra"],
                configs: r#"{"extra": {"footnotes": {"PLACE_MARKER": "~~~placemarker~~~"}}}"#,
            },
        ),
    ])
}

/// Convert every `.txt` file of a directory and compare the output.
fn run_directory(
    dir: &str,
    default: &Kwargs,
    per_file: &HashMap<&'static str, Kwargs>,
    exclude: &[&str],
) {
    let root = Path::new(env!("CARGO_MANIFEST_DIR")).join(dir);
    let mut entries: Vec<_> = std::fs::read_dir(&root)
        .unwrap_or_else(|e| panic!("cannot read {}: {e}", root.display()))
        .map(|e| e.expect("a readable directory entry").path())
        .filter(|p| p.extension().is_some_and(|e| e == "txt"))
        .collect();
    entries.sort();
    assert!(!entries.is_empty(), "no input files in {dir}");

    for input in entries {
        // Python's test names replace spaces and dashes with underscores.
        let name = input
            .file_stem()
            .expect("a file name")
            .to_string_lossy()
            .replace([' ', '-'], "_");
        if exclude.contains(&name.as_str()) {
            continue;
        }
        let expected_path = input.with_extension("html");
        let source = std::fs::read_to_string(&input).expect("a readable input file");
        // On Windows git may have altered the line endings of the expectation.
        let expected = std::fs::read_to_string(&expected_path)
            .expect("a readable expectation file")
            .replace("\r\n", "\n");

        let kwargs = per_file.get(name.as_str()).unwrap_or(default);
        let mut options = Options {
            extensions: kwargs.extensions.iter().map(|e| (*e).to_string()).collect(),
            ..Options::default()
        };
        if !kwargs.configs.is_empty() {
            options.extension_configs = json::parse(kwargs.configs)
                .expect("the configuration is valid JSON")
                .to_map()
                .expect("the configuration is an object");
        }
        let output = markdown::markdown(&source, &options)
            .unwrap_or_else(|e| panic!("{}: {e}", input.display()));
        assert_eq!(output, expected, "{}", input.display());
    }
}

#[test]
fn basic() {
    run_directory("tests/basic", &DEFAULT, &basic_and_misc(), &[]);
}

#[test]
fn misc() {
    run_directory("tests/misc", &DEFAULT, &basic_and_misc(), &[]);
}

#[test]
fn extension_files() {
    // `codehilite` needs Pygments and is not part of this port.
    run_directory("tests/extensions", &DEFAULT, &extensions(), &["codehilite"]);
}

#[test]
fn extra_files() {
    let default = Kwargs {
        extensions: &["extra"],
        configs: "",
    };
    run_directory("tests/extensions/extra", &default, &extensions_extra(), &[]);
}
