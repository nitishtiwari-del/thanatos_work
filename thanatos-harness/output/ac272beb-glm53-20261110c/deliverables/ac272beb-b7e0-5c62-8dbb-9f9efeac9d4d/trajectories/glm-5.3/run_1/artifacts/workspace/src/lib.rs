//! `uksft-tools`: the UKSF Taskforce Alpha DevOps toolbox as one library.
//!
//! The toolbox's tools live in [`tools`], one module per script they replace,
//! on the Python behaviours [`py`] models.  The binary calls [`run`]; the
//! tests call the tools' own functions.

pub mod py;
pub mod tools;

/// Runs the tool named in `argv` and returns the exit status it earns.
///
/// The arguments are the process's own: the tool's name first, then its
/// arguments.
pub fn run(argv: &[String]) -> i32 {
    if argv.is_empty() {
        eprintln!("usage: uksft-tools <tool> [arguments]");
        return 2;
    }
    let name = argv[0].as_str();
    let args = &argv[1..];
    let code = match tools::run(name, args) {
        Some(code) => code,
        None => {
            eprintln!("uksft-tools: no such tool: '{name}'");
            2
        }
    };
    tools::flush();
    code
}
