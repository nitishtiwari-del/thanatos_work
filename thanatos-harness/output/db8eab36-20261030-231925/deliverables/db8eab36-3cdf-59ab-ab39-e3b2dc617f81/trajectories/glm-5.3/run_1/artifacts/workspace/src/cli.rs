//! The command line interface, matching `python -m markdown`.

use crate::core::Markdown;
use crate::codecs::{self, Encoding};
use crate::json::{self, Json};

/// The version of Python-Markdown this crate implements.
pub const VERSION: &str = "3.11.2";

/// The logging levels, as the original's `--quiet`, `--verbose` and `--noisy`
/// select them.
const CRITICAL: u8 = 50;
const WARNING: u8 = 30;
const DEBUG: u8 = 10;

/// The options which were parsed from the command line.
struct Options {
    input: Option<String>,
    output: Option<String>,
    extensions: Vec<String>,
    extension_configs: Json,
    encoding: Option<String>,
    output_format: String,
    lazy_ol: bool,
}

/// The entry point: run Markdown from the command line.
pub fn run() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    let (options, logging_level) = match parse_options(&args) {
        Ok(parsed) => parsed,
        Err(exit) => exit.exit(),
    };
    let _ = logging_level;
    match run_markdown(&options, logging_level) {
        Ok(()) => {}
        Err(error) => {
            eprintln!("{}", error.message);
            std::process::exit(1);
        }
    }
}

/// The result of parsing the command line: either the options, or a failure
/// which must be reported before exiting.
enum ParseResult {
    /// The help or version was requested: print it and exit with status 0.
    Print(String),
    /// A usage error: print it to standard error and exit with status 2.
    Usage(String),
    /// An error which Python reports as a traceback: print the last line and
    /// exit with status 1.
    Error(String),
}

impl ParseResult {
    fn exit(&self) -> ! {
        match self {
            ParseResult::Print(text) => {
                print!("{text}");
                std::process::exit(0);
            }
            ParseResult::Usage(text) => {
                eprint!("{text}");
                std::process::exit(2);
            }
            ParseResult::Error(text) => {
                eprint!("{text}");
                std::process::exit(1);
            }
        }
    }
}

/// `parse_options`: define and parse the options for command-line usage.
#[allow(clippy::too_many_lines)]
fn parse_options(args: &[String]) -> Result<(Options, u8), ParseResult> {
    // The program name the original reports: it runs as a module, so the
    // module's file name is what `os.path.basename(sys.argv[0])` gives.
    let prog = "__main__.py";

    let mut options = Options {
        input: None,
        output: None,
        extensions: Vec::new(),
        extension_configs: Json::Object(Vec::new()),
        encoding: None,
        output_format: "xhtml".to_string(),
        lazy_ol: true,
    };
    let mut logging_level = CRITICAL;
    let mut input_args: Vec<String> = Vec::new();
    let mut i = 0usize;

    while i < args.len() {
        let arg = &args[i];
        let mut value: Option<String> = None;
        let name = if let Some(long) = arg.strip_prefix("--") {
            long.to_string()
        } else if let Some(short) = arg.strip_prefix('-') {
            if short.chars().count() > 1 && !short.starts_with('-') {
                // The original's optparse does not support clustered short
                // options, so this is a usage error.
                return Err(ParseResult::Usage(usage_error(
                    prog,
                    &format!("no such option: -{short}"),
                )));
            }
            short.to_string()
        } else {
            input_args.push(arg.clone());
            i += 1;
            continue;
        };
        // Options which take a value accept both `--opt value` and `--opt=value`.
        let (name, inline_value) = match name.split_once('=') {
            Some((n, v)) => (n.to_string(), Some(v.to_string())),
            None => (name, None),
        };
        let needs_value = matches!(
            name.as_str(),
            "f" | "file" | "e" | "encoding" | "o" | "output_format" | "x" | "extension" | "c"
                | "extension_configs"
        );
        if needs_value {
            value = match inline_value {
                Some(v) => Some(v),
                None => {
                    if i + 1 >= args.len() {
                        let option = if arg.starts_with("--") {
                            format!("--{name}")
                        } else {
                            format!("-{name}")
                        };
                        return Err(ParseResult::Usage(usage_error(
                            prog,
                            &format!("{option} option requires an argument"),
                        )));
                    }
                    i += 1;
                    Some(args[i].clone())
                }
            };
        }
        let option_display = if arg.starts_with("--") {
            format!("--{name}")
        } else {
            format!("-{name}")
        };
        match name.as_str() {
            "h" | "help" => return Err(ParseResult::Print(help_text(prog))),
            "version" => return Err(ParseResult::Print(format!("{prog} {VERSION}\n"))),
            "f" | "file" => options.output = value,
            "e" | "encoding" => options.encoding = value,
            "o" | "output_format" => options.output_format = value.unwrap_or_default(),
            "n" | "no_lazy_ol" => options.lazy_ol = false,
            "x" | "extension" => options.extensions.push(value.unwrap_or_default()),
            "c" | "extension_configs" => {
                let path = value.unwrap_or_default();
                let encoding = options.encoding.clone().unwrap_or_else(|| "utf-8".to_string());
                let Some(encoding) = codecs::encoding_for(&encoding) else {
                    return Err(ParseResult::Error(format!(
                        "LookupError: unknown encoding: {encoding}"
                    )));
                };
                let bytes = match std::fs::read(&path) {
                    Ok(bytes) => bytes,
                    Err(_) => {
                        return Err(ParseResult::Error(format!(
                            "FileNotFoundError: [Errno 2] No such file or directory: '{path}'"
                        )))
                    }
                };
                let text = match codecs::decode(encoding, &bytes) {
                    Ok(text) => text,
                    Err(error) => {
                        return Err(ParseResult::Error(format!(
                            "UnicodeDecodeError: {}",
                            error.message
                        )))
                    }
                };
                options.extension_configs = match json::load(&text) {
                    Ok(json) => json,
                    Err(error) => {
                        return Err(ParseResult::Error(format!(
                            "json.decoder.JSONDecodeError: {}",
                            error.message
                        )))
                    }
                };
            }
            "q" | "quiet" => logging_level = CRITICAL + 10,
            "v" | "verbose" => logging_level = WARNING,
            "noisy" => logging_level = DEBUG,
            _ => {
                return Err(ParseResult::Usage(usage_error(
                    prog,
                    &format!("no such option: {option_display}"),
                )))
            }
        }
        i += 1;
    }

    if input_args.len() > 1 {
        // The original uses the first argument and fails when opening it.
        options.input = Some(input_args[0].clone());
    } else {
        options.input = input_args.first().cloned();
    }
    Ok((options, logging_level))
}

/// `markdownFromFile`: read Markdown from a file or stdin and write HTML.
fn run_markdown(options: &Options, logging_level: u8) -> Result<(), crate::core::MarkdownError> {
    // Adjust the output format, which is validated before anything is read.
    let mut md = Markdown::new(&options.extensions, &options.extension_configs)?;
    md.set_output_format(&options.output_format)?;

    // The debug messages the original logs at the DEBUG level.
    if logging_level <= DEBUG {
        for message in &md.debug {
            eprintln!("{message}");
        }
    }

    let encoding = options.encoding.clone().unwrap_or_else(|| "utf-8".to_string());

    // Read the source.
    let text = match &options.input {
        Some(input) => {
            let Some(encoding) = codecs::encoding_for(&encoding) else {
                return Err(crate::core::MarkdownError::new(format!(
                    "LookupError: unknown encoding: {encoding}"
                )));
            };
            let bytes = match std::fs::read(input) {
                Ok(bytes) => bytes,
                Err(_) => {
                    return Err(crate::core::MarkdownError::new(format!(
                        "FileNotFoundError: [Errno 2] No such file or directory: '{input}'"
                    )))
                }
            };
            match codecs::decode(encoding, &bytes) {
                Ok(text) => text,
                Err(error) => {
                    return Err(crate::core::MarkdownError::new(format!(
                        "UnicodeDecodeError: {}",
                        error.message
                    )))
                }
            }
        }
        None => {
            // Standard input is read with the `surrogateescape` error handler.
            read_stdin_surrogateescape()
        }
    };

    // Remove the byte-order mark.
    let text = text.trim_start_matches('\u{feff}').to_string();

    // Convert.
    let html = md.convert(&text)?;

    // Write to the file or to stdout.
    match &options.output {
        Some(output) => {
            let Some(encoding) = codecs::encoding_for(&encoding) else {
                return Err(crate::core::MarkdownError::new(format!(
                    "LookupError: unknown encoding: {encoding}"
                )));
            };
            let bytes = codecs::encode(encoding, &html);
            if let Err(_) = std::fs::write(output, bytes) {
                return Err(crate::core::MarkdownError::new(format!(
                    "FileNotFoundError: [Errno 2] No such file or directory: '{output}'"
                )));
            }
        }
        None => {
            let Some(encoding) = codecs::encoding_for(&encoding) else {
                return Err(crate::core::MarkdownError::new(format!(
                    "LookupError: unknown encoding: {encoding}"
                )));
            };
            // Encode manually and write the bytes to stdout.
            let bytes = codecs::encode(encoding, &restore_surrogates(&html));
            use std::io::Write;
            let stdout = std::io::stdout();
            let mut lock = stdout.lock();
            let _ = lock.write_all(&bytes);
        }
    }
    Ok(())
}

/// Read standard input as Python does: UTF-8 with the `surrogateescape` error
/// handler and universal newlines.
///
/// Rust strings cannot hold lone surrogates, so each byte which
/// `surrogateescape` would turn into one is mapped to the corresponding
/// character in the private use plane and mapped back on output.
fn read_stdin_surrogateescape() -> String {
    use std::io::Read;
    let mut bytes: Vec<u8> = Vec::new();
    let _ = std::io::stdin().read_to_end(&mut bytes);
    let text = decode_utf8_surrogateescape(&bytes);
    text.replace("\r\n", "\n").replace('\r', "\n")
}

fn decode_utf8_surrogateescape(bytes: &[u8]) -> String {
    let mut out = String::with_capacity(bytes.len());
    let mut i = 0usize;
    while i < bytes.len() {
        match std::str::from_utf8(&bytes[i..]) {
            Ok(valid) => {
                out.push_str(valid);
                break;
            }
            Err(error) => {
                let valid = error.valid_up_to();
                let valid_text = std::str::from_utf8(&bytes[i..i + valid]).unwrap_or_default();
                out.push_str(valid_text);
                i += valid;
                // Map the invalid byte to a private use character.
                out.push(surrogate_placeholder(bytes[i]));
                i += 1;
            }
        }
    }
    out
}

/// The private use character standing in for the byte `byte`.
fn surrogate_placeholder(byte: u8) -> char {
    char::from_u32(0xF0000 + byte as u32).unwrap_or('\u{fffd}')
}

/// Turn the private use characters back into the characters Python's
/// `surrogateescape` produced, for the `xmlcharrefreplace` output handler.
fn restore_surrogates(text: &str) -> String {
    if !text.chars().any(|c| (c as u32) >= 0xF0000 && (c as u32) <= 0xF00FF) {
        return text.to_string();
    }
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        let code = c as u32;
        if (0xF0000..=0xF00FF).contains(&code) {
            // The surrogate code point the byte decodes to.
            out.push(char::from_u32(0xDC00 + code - 0xF0000).unwrap_or('\u{fffd}'));
        } else {
            out.push(c);
        }
    }
    out
}

/// The usage error the original prints.
fn usage_error(prog: &str, error: &str) -> String {
    format!(
        "{}\n\n{prog}: error: {error}\n",
        usage_and_description(prog)
    )
}

/// The usage, description and epilog lines the original prints before a usage
/// error.
fn usage_and_description(prog: &str) -> String {
    format!(
        "Usage: {prog} [options] [INPUTFILE]\n       (STDIN is assumed if no INPUTFILE is given)\n\n{}\n\nOptions:\n  --version             show program's version number and exit\n  -h, --help            show this help message and exit\n  -f OUTPUT_FILE, --file=OUTPUT_FILE\n                        Write output to OUTPUT_FILE. Defaults to STDOUT.\n  -e ENCODING, --encoding=ENCODING\n                        Encoding for input and output files.\n  -o OUTPUT_FORMAT, --output_format=OUTPUT_FORMAT\n                        Use output format 'xhtml' (default) or 'html'.\n  -n, --no_lazy_ol      Observe number of first item of ordered lists.\n  -x EXTENSION, --extension=EXTENSION\n                        Load extension EXTENSION.\n  -c CONFIG_FILE, --extension_configs=CONFIG_FILE\n                        Read extension configurations from CONFIG_FILE.\n                        CONFIG_FILE must be of JSON or YAML format. YAML\n                        format requires that a python YAML library be\n                        installed. The parsed JSON or YAML must result in a\n                        python dictionary which would be accepted by the\n                        'extension_configs' keyword on the markdown.Markdown\n                        class. The extensions must also be loaded with the\n                        `--extension` option.\n  -q, --quiet           Suppress all warnings.\n  -v, --verbose         Print all warnings.\n  --noisy               Print debug messages.\n\nWARNING: The Python-Markdown library does NOT sanitize its HTML output. If\nyou are processing Markdown input from an untrusted source, it is your\nresponsibility to ensure that it is properly sanitized. For more\ninformation see <https://python-markdown.github.io/sanitization/>.\n",
        "A Python implementation of John Gruber's Markdown. https://python-markdown.github.io/"
    )
}

/// The help text the original prints.
fn help_text(prog: &str) -> String {
    usage_and_description(prog)
}
