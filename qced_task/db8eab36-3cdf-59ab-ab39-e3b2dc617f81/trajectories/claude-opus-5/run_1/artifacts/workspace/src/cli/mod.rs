// Python Markdown
//
// A Rust implementation of John Gruber's Markdown, ported from Python-Markdown.
//
// Copyright 2007-2023 The Python Markdown Project (v. 1.7 and later)
//
// License: BSD (see LICENSE.md for details).

//! The command line.
//!
//! Mirrors `markdown.__main__`, including the `optparse` option parsing and
//! help formatting it relies on. The program name the original reports is
//! `__main__.py`, because that is what `python -m markdown` puts in
//! `sys.argv[0]`.

mod optparse;
mod textwrap;

use std::collections::HashMap;
use std::io::{Read, Write};

use crate::codecs::{self, Codec};
use crate::core::{self, Error, Md, Options};
use crate::extensions::Config;
use crate::json;
use crate::VERSION;

use optparse::{Action, OptionParser, OptionSpec, ParseOutcome};

/// Logging levels, as `logging` defines them.
const DEBUG: i32 = 10;
const WARNING: i32 = 30;
const CRITICAL: i32 = 50;

/// What the program should do after parsing its arguments.
pub enum Outcome {
    /// Write the text to standard output and exit with the status.
    Message(String, i32),
    /// Write the text to standard error and exit with the status.
    Usage(String, i32),
    /// Run the conversion.
    Run(Run),
}

/// A parsed command line.
pub struct Run {
    pub input: Option<String>,
    pub output: Option<String>,
    pub encoding: Option<String>,
    pub options: Options,
    pub verbose: i32,
}

fn parser() -> OptionParser {
    let usage = "%prog [options] [INPUTFILE]\n       \
                 (STDIN is assumed if no INPUTFILE is given)";
    let desc = "A Python implementation of John Gruber's Markdown. \
                https://python-markdown.github.io/";
    let epilog = "WARNING: The Python-Markdown library does NOT sanitize its HTML output. If \
                  you are processing Markdown input from an untrusted source, it is your \
                  responsibility to ensure that it is properly sanitized. For more \
                  information see <https://python-markdown.github.io/sanitization/>.";
    let mut parser = OptionParser::new(usage, desc, epilog, VERSION);
    parser.add(OptionSpec::value(
        &["-f", "--file"],
        "filename",
        "OUTPUT_FILE",
        "Write output to OUTPUT_FILE. Defaults to STDOUT.",
    ));
    parser.add(OptionSpec::value(
        &["-e", "--encoding"],
        "encoding",
        "ENCODING",
        "Encoding for input and output files.",
    ));
    parser.add(OptionSpec::value(
        &["-o", "--output_format"],
        "output_format",
        "OUTPUT_FORMAT",
        "Use output format 'xhtml' (default) or 'html'.",
    ));
    parser.add(OptionSpec::flag(
        &["-n", "--no_lazy_ol"],
        "lazy_ol",
        Action::StoreFalse,
        "Observe number of first item of ordered lists.",
    ));
    parser.add(OptionSpec::append(
        &["-x", "--extension"],
        "extensions",
        "EXTENSION",
        "Load extension EXTENSION.",
    ));
    parser.add(OptionSpec::value(
        &["-c", "--extension_configs"],
        "configfile",
        "CONFIG_FILE",
        "Read extension configurations from CONFIG_FILE. CONFIG_FILE must be of JSON or \
         YAML format. YAML format requires that a python YAML library be installed. The \
         parsed JSON or YAML must result in a python dictionary which would be accepted by \
         the 'extension_configs' keyword on the markdown.Markdown class. The extensions \
         must also be loaded with the `--extension` option.",
    ));
    parser.add(OptionSpec::flag(
        &["-q", "--quiet"],
        "verbose",
        Action::StoreConst(CRITICAL + 10),
        "Suppress all warnings.",
    ));
    parser.add(OptionSpec::flag(
        &["-v", "--verbose"],
        "verbose",
        Action::StoreConst(WARNING),
        "Print all warnings.",
    ));
    parser.add(OptionSpec::flag(
        &["--noisy"],
        "verbose",
        Action::StoreConst(DEBUG),
        "Print debug messages.",
    ));
    parser
}

/// Parse the command line.
pub fn parse_options(args: &[String]) -> Outcome {
    let parser = parser();
    let values = match parser.parse(args) {
        ParseOutcome::Help(text) => return Outcome::Message(text, 0),
        ParseOutcome::Version(text) => return Outcome::Message(text, 0),
        ParseOutcome::Error(text) => return Outcome::Usage(text, 2),
        ParseOutcome::Values(values) => values,
    };

    let encoding = values.get("encoding");
    let mut extension_configs = HashMap::new();
    if let Some(path) = values.get("configfile") {
        match read_config(&path, encoding.as_deref()) {
            Ok(configs) => extension_configs = configs,
            Err(e) => return Outcome::Usage(format!("{e}\n"), 1),
        }
    }

    Outcome::Run(Run {
        input: values.positional.first().cloned(),
        output: values.get("filename"),
        encoding,
        options: Options {
            extensions: values.get_list("extensions"),
            extension_configs,
            output_format: Some(
                values
                    .get("output_format")
                    .unwrap_or_else(|| "xhtml".to_string()),
            ),
            tab_length: None,
        },
        verbose: values.get_int("verbose").unwrap_or(CRITICAL),
    })
}

/// Read and parse the extension configuration file.
fn read_config(path: &str, encoding: Option<&str>) -> Result<HashMap<String, Config>, Error> {
    let codec = match encoding {
        Some(name) => codecs::lookup(name)?,
        None => Codec::Utf8,
    };
    let bytes = std::fs::read(path).map_err(|e| file_error(e, path))?;
    let text = codecs::decode(codec, &bytes)?;
    // The original replaces the message of whatever the parser raised with the
    // name of the file, which for JSON is a `JSONDecodeError`.
    let value = json::parse(&text).map_err(|_| {
        Error::new(
            "json.decoder.JSONDecodeError",
            format!("Failed parsing extension config file: {path}"),
        )
    })?;
    value.to_map().ok_or_else(|| {
        Error::new(
            "AttributeError",
            format!("'{}' object has no attribute 'get'", value.type_name()),
        )
    })
}

/// The error Python's `open` raises for a path it cannot read.
fn file_error(e: std::io::Error, path: &str) -> Error {
    let (kind, errno, message) = match e.kind() {
        std::io::ErrorKind::NotFound => ("FileNotFoundError", 2, "No such file or directory"),
        std::io::ErrorKind::PermissionDenied => ("PermissionError", 13, "Permission denied"),
        _ if is_directory(path) => ("IsADirectoryError", 21, "Is a directory"),
        _ => ("OSError", e.raw_os_error().unwrap_or(0), "Unknown error"),
    };
    Error::new(kind, format!("[Errno {errno}] {message}: '{path}'"))
}

fn is_directory(path: &str) -> bool {
    std::fs::metadata(path).map(|m| m.is_dir()).unwrap_or(false)
}

/// Read Markdown from a file or standard input and write the HTML out.
pub fn convert_file(run: &Run, md: &mut Md) -> Result<(), Error> {
    let codec = match &run.encoding {
        Some(name) => codecs::lookup(name)?,
        None => Codec::Utf8,
    };

    let (text, escapes) = match &run.input {
        Some(path) => {
            let bytes = std::fs::read(path).map_err(|e| file_error(e, path))?;
            (codecs::decode(codec, &bytes)?, false)
        }
        None => {
            let mut bytes = Vec::new();
            std::io::stdin()
                .read_to_end(&mut bytes)
                .map_err(|e| file_error(e, "<stdin>"))?;
            // Standard input is decoded with the locale encoding, which is
            // UTF-8 for the environment the program runs in, and with the
            // `surrogateescape` handler the interpreter installs on it.
            codecs::decode_stdin(&bytes)
        }
    };
    // Remove the byte-order mark.
    let text = text.trim_start_matches('\u{feff}');

    let html = md.convert(text)?;

    match &run.output {
        Some(path) => {
            let bytes = codecs::encode(codec, &html, escapes);
            std::fs::write(path, bytes).map_err(|e| file_error(e, path))?;
        }
        None => {
            // Encode manually and write bytes to standard output.
            let bytes = codecs::encode(codec, &html, escapes);
            let mut stdout = std::io::stdout();
            stdout
                .write_all(&bytes)
                .and_then(|()| stdout.flush())
                .map_err(|e| file_error(e, "<stdout>"))?;
        }
    }
    Ok(())
}

/// Run Markdown from the command line, returning the exit status.
pub fn run(args: &[String]) -> i32 {
    let outcome = parse_options(args);
    let run = match outcome {
        Outcome::Message(text, status) => {
            print!("{text}");
            let _ = std::io::stdout().flush();
            return status;
        }
        Outcome::Usage(text, status) => {
            eprint!("{text}");
            return status;
        }
        Outcome::Run(run) => run,
    };

    let mut md = match core::build(&run.options) {
        Ok(md) => md,
        Err(e) => {
            eprintln!("{e}");
            return 1;
        }
    };
    if run.verbose <= DEBUG {
        for line in &md.debug_log {
            eprintln!("{line}");
        }
    }

    match convert_file(&run, &mut md) {
        Ok(()) => 0,
        Err(e) => {
            eprintln!("{e}");
            1
        }
    }
}
