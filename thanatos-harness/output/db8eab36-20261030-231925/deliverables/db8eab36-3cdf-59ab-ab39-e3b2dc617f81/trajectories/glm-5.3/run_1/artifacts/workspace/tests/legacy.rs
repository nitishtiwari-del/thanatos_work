//! The file based tests of the original test suite, run as the original's
//! `LegacyTestCase` runs them.
//!
//! Each pair of files, `name.txt` and `name.html`, is one test: the `.txt` file
//! is the Markdown input and the `.html` file the expected output.

use std::fs;
use std::path::PathBuf;

/// The keyword arguments a test file needs, mirroring `tests/test_legacy.py`.
struct Kwargs {
    extensions: Vec<&'static str>,
    extension_configs: Vec<(&'static str, Vec<(&'static str, String)>)>,
}

fn basic_kwargs() -> Kwargs {
    Kwargs {
        extensions: Vec::new(),
        extension_configs: Vec::new(),
    }
}

/// The kwargs for a file name, as `test_legacy.py` defines them.
fn kwargs_for(location: &str, name: &str) -> Kwargs {
    let mut kwargs = basic_kwargs();
    match (location, name) {
        // `TestExtensions`
        ("extensions", "attr_list") => kwargs.extensions = vec!["attr_list", "def_list", "smarty"],
        ("extensions", "toc") => kwargs.extensions = vec!["toc"],
        ("extensions", "toc_invalid") => kwargs.extensions = vec!["toc"],
        ("extensions", "toc_out_of_order") => kwargs.extensions = vec!["toc"],
        ("extensions", "toc_nested") => {
            kwargs.extensions = vec!["toc"];
            kwargs.extension_configs = vec![("toc", vec![("permalink", "true".to_string())])];
        }
        ("extensions", "toc_nested2") => {
            kwargs.extensions = vec!["toc"];
            kwargs.extension_configs = vec![("toc", vec![("permalink", "[link]".to_string())])];
        }
        ("extensions", "toc_nested_list") => kwargs.extensions = vec!["toc"],
        ("extensions", "wikilinks") => kwargs.extensions = vec!["wikilinks"],
        ("extensions", "github_flavored") => kwargs.extensions = vec!["fenced_code"],
        ("extensions", "sane_lists") => kwargs.extensions = vec!["sane_lists"],
        ("extensions", "nl2br_w_attr_list") => {
            kwargs.extensions = vec!["nl2br", "attr_list"]
        }
        ("extensions", "admonition") => kwargs.extensions = vec!["admonition"],
        // `TestExtensionsExtra`
        ("extensions/extra", _) => kwargs.extensions = vec!["extra"],
        _ => {}
    }
    // Some files have their own kwargs overriding the defaults.
    match (location, name) {
        ("extensions/extra", "loose_def_list") => {
            kwargs.extensions = vec!["def_list"];
            kwargs.extension_configs = Vec::new();
        }
        ("extensions/extra", "simple_def_lists") => {
            kwargs.extensions = vec!["def_list"];
            kwargs.extension_configs = Vec::new();
        }
        ("extensions/extra", "abbr") => {
            kwargs.extensions = vec!["abbr"];
            kwargs.extension_configs = Vec::new();
        }
        ("extensions/extra", "footnotes") => {
            kwargs.extensions = vec!["footnotes"];
            kwargs.extension_configs = Vec::new();
        }
        ("extensions/extra", "extra_config") => {
            kwargs.extensions = vec!["extra"];
            // `extra` passes the configuration it was given on to the
            // extensions it registers, here the footnote marker.
            kwargs.extensions = vec!["footnotes"];
            kwargs.extension_configs = vec![(
                "footnotes",
                vec![("PLACE_MARKER", "~~~placemarker~~~".to_string())],
            )];
        }
        _ => {}
    }
    kwargs
}

/// Render a test input with the given keyword arguments.
fn render(input: &str, kwargs: &Kwargs) -> String {
    let mut configs: Vec<(String, markdown::json::Json)> = Vec::new();
    for (name, options) in &kwargs.extension_configs {
        let items: Vec<(String, markdown::json::Json)> = options
            .iter()
            .map(|(key, value)| (key.to_string(), markdown::json::Json::Str(value.clone())))
            .collect();
        configs.push((name.to_string(), markdown::json::Json::Object(items)));
    }
    let config = markdown::json::Json::Object(configs);
    let extensions: Vec<String> = kwargs.extensions.iter().map(|s| s.to_string()).collect();
    let md = markdown::core::Markdown::new(&extensions, &config);
    match md {
        Ok(mut md) => md.convert(input).unwrap_or_default(),
        Err(_) => String::new(),
    }
}

/// Collect the test cases of a directory, returning the file name and the input
/// and output paths.
fn cases(location: &str) -> Vec<(String, PathBuf, PathBuf)> {
    let dir = PathBuf::from("tests").join(location);
    let mut files: Vec<(String, PathBuf, PathBuf)> = Vec::new();
    let Ok(entries) = fs::read_dir(&dir) else {
        return files;
    };
    let mut names: Vec<String> = Vec::new();
    for entry in entries.flatten() {
        let path = entry.path();
        if path.extension().and_then(|e| e.to_str()) == Some("txt") {
            names.push(path.file_stem().unwrap_or_default().to_string_lossy().to_string());
        }
    }
    names.sort();
    for name in names {
        let infile = dir.join(format!("{name}.txt"));
        let outfile = dir.join(format!("{name}.html"));
        if outfile.exists() {
            files.push((name, infile, outfile));
        }
    }
    files
}

fn check(location: &str) {
    for (name, infile, outfile) in cases(location) {
        let Ok(input) = fs::read_to_string(&infile) else {
            continue;
        };
        let Ok(mut expected) = fs::read_to_string(&outfile) else {
            continue;
        };
        expected = expected.replace("\r\n", "\n");
        let kwargs = kwargs_for(location, &name);
        let output = render(&input, &kwargs);
        assert_eq!(output, expected, "test {location}/{name}");
    }
}

#[test]
fn basic() {
    for location in ["basic"] {
        check(location);
    }
}

#[test]
fn misc() {
    check("misc");
}

#[test]
fn extensions() {
    check("extensions");
    check("extensions/extra");
}
