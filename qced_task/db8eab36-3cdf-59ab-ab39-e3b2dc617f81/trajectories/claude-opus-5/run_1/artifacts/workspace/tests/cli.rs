//! The command line.
//!
//! The original has no tests for `markdown.__main__`, so these pin the parts
//! of its behaviour the port has to reproduce: the `optparse` help and usage
//! errors, the codecs `--encoding` accepts and how extension names resolve.

use markdown::cli::{parse_options, Outcome};
use markdown::codecs::{self, Codec};

fn args(items: &[&str]) -> Vec<String> {
    items.iter().map(|a| (*a).to_string()).collect()
}

fn message(items: &[&str]) -> (String, i32) {
    match parse_options(&args(items)) {
        Outcome::Message(text, status) => (text, status),
        Outcome::Usage(text, status) => (text, status),
        Outcome::Run(_) => panic!("{items:?} should not run a conversion"),
    }
}

const USAGE: &str = "Usage: __main__.py [options] [INPUTFILE]\n       \
                     (STDIN is assumed if no INPUTFILE is given)\n\n";

#[test]
fn version_names_the_module_that_was_run() {
    assert_eq!(message(&["--version"]), ("__main__.py 3.11.2\n".into(), 0));
}

#[test]
fn help_lists_every_option() {
    let (text, status) = message(&["--help"]);
    assert_eq!(status, 0);
    assert!(text.starts_with(USAGE), "{text}");
    for expected in [
        "  --version             show program's version number and exit\n",
        "  -h, --help            show this help message and exit\n",
        "  -f OUTPUT_FILE, --file=OUTPUT_FILE\n",
        "  -e ENCODING, --encoding=ENCODING\n",
        "  -o OUTPUT_FORMAT, --output_format=OUTPUT_FORMAT\n",
        "  -n, --no_lazy_ol      Observe number of first item of ordered lists.\n",
        "  -x EXTENSION, --extension=EXTENSION\n",
        "  -c CONFIG_FILE, --extension_configs=CONFIG_FILE\n",
        "  -q, --quiet           Suppress all warnings.\n",
        "  -v, --verbose         Print all warnings.\n",
        "  --noisy               Print debug messages.\n",
    ] {
        assert!(text.contains(expected), "missing {expected:?} in\n{text}");
    }
    // The description and the epilog are wrapped to 78 columns.
    assert!(text.contains(
        "A Python implementation of John Gruber's Markdown. https://python-\nmarkdown.github.io/\n"
    ));
    assert!(text.ends_with("see <https://python-markdown.github.io/sanitization/>.\n"));
}

#[test]
fn usage_errors_exit_with_two() {
    for (given, expected) in [
        (vec!["--bogus"], "no such option: --bogus"),
        (vec!["-z"], "no such option: -z"),
        (vec!["-f"], "-f option requires 1 argument"),
        (vec!["--file"], "--file option requires 1 argument"),
        (
            vec!["--ext"],
            "ambiguous option: --ext (--extension, --extension_configs?)",
        ),
        (vec!["--help=x"], "--help option does not take a value"),
    ] {
        let (text, status) = message(&given);
        assert_eq!(status, 2, "{given:?}");
        assert_eq!(text, format!("{USAGE}__main__.py: error: {expected}\n"));
    }
}

#[test]
fn options_are_collected() {
    let Outcome::Run(run) = parse_options(&args(&[
        "-x", "toc", "-x", "extra", "-o", "html", "-e", "latin-1", "-f", "out.html", "in.md",
    ])) else {
        panic!("the options are valid");
    };
    assert_eq!(run.options.extensions, vec!["toc", "extra"]);
    assert_eq!(run.options.output_format.as_deref(), Some("html"));
    assert_eq!(run.encoding.as_deref(), Some("latin-1"));
    assert_eq!(run.output.as_deref(), Some("out.html"));
    assert_eq!(run.input.as_deref(), Some("in.md"));
}

#[test]
fn a_double_dash_ends_option_processing() {
    let Outcome::Run(run) = parse_options(&args(&["--", "-x"])) else {
        panic!("the options are valid");
    };
    assert_eq!(run.input.as_deref(), Some("-x"));
    assert!(run.options.extensions.is_empty());
}

#[test]
fn short_options_may_be_bundled_with_their_value() {
    let Outcome::Run(run) = parse_options(&args(&["-xtoc"])) else {
        panic!("the options are valid");
    };
    assert_eq!(run.options.extensions, vec!["toc"]);
}

#[test]
fn the_codecs_of_the_encoding_option() {
    for (name, codec) in [
        ("utf-8", Codec::Utf8),
        ("U8", Codec::Utf8),
        ("utf_8_sig", Codec::Utf8Sig),
        ("latin-1", Codec::Latin1),
        ("iso8859-1", Codec::Latin1),
        ("ASCII", Codec::Ascii),
        ("646", Codec::Ascii),
        ("cp1252", Codec::Cp1252),
        ("windows-1252", Codec::Cp1252),
        ("utf-16", Codec::Utf16),
        ("utf 16 le", Codec::Utf16Le),
        ("UTF-16BE", Codec::Utf16Be),
        ("utf-32", Codec::Utf32),
        ("utf-32-le", Codec::Utf32Le),
        ("utf_32_be", Codec::Utf32Be),
    ] {
        assert_eq!(codecs::lookup(name), Ok(codec), "{name}");
    }
    let err = codecs::lookup("no-such-thing").unwrap_err();
    assert_eq!(err.kind, "LookupError");
    assert_eq!(err.message, "unknown encoding: no-such-thing");
}

#[test]
fn extension_names_resolve_like_the_original() {
    use markdown::core::Options;

    // An entry point name, a module path and a `module:Class` form all work.
    for name in [
        "toc",
        "markdown.extensions.toc",
        "markdown.extensions.toc:TocExtension",
    ] {
        let options = Options {
            extensions: vec![name.to_string()],
            ..Options::default()
        };
        let html =
            markdown::markdown("# Header", &options).unwrap_or_else(|e| panic!("{name}: {e}"));
        assert_eq!(html, "<h1 id=\"header\">Header</h1>", "{name}");
    }

    // A module of the package which defines no `makeExtension` fails with the
    // `AttributeError` Python reports, suggestion and all.
    let options = Options {
        extensions: vec!["markdown.core".to_string()],
        ..Options::default()
    };
    let err = markdown::markdown("x", &options).unwrap_err();
    assert_eq!(err.kind, "AttributeError");
    assert_eq!(
        err.message,
        "Failed to initiate extension 'markdown.core': module 'markdown.core' \
         has no attribute 'makeExtension'. Did you mean: 'Extension'?"
    );

    // A name which is neither an entry point nor an importable module fails
    // like an import.
    let options = Options {
        extensions: vec!["nope".to_string()],
        ..Options::default()
    };
    let err = markdown::markdown("x", &options).unwrap_err();
    assert_eq!(err.kind, "ModuleNotFoundError");
    assert_eq!(err.message, "No module named 'nope'");
}

#[test]
fn an_unknown_output_format_is_rejected() {
    use markdown::core::Options;

    let options = Options {
        output_format: Some("bogus".to_string()),
        ..Options::default()
    };
    let err = markdown::markdown("x", &options).unwrap_err();
    assert_eq!(err.kind, "KeyError");
    assert_eq!(
        err.message,
        "'Invalid Output Format: \"bogus\". Use one of \"html\", \"xhtml\".'"
    );
}

#[test]
fn output_formats_ignore_a_trailing_version_number() {
    use markdown::core::Options;

    for (format, expected) in [
        ("html", "<p>a<br>\nb</p>"),
        ("HTML5", "<p>a<br>\nb</p>"),
        ("xhtml", "<p>a<br />\nb</p>"),
        ("xhtml1", "<p>a<br />\nb</p>"),
    ] {
        let options = Options {
            output_format: Some(format.to_string()),
            ..Options::default()
        };
        assert_eq!(
            markdown::markdown("a  \nb", &options).unwrap(),
            expected,
            "{format}"
        );
    }
}
