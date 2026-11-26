//! `uksft-tools`: the UKSF Taskforce Alpha DevOps toolbox as one binary.
//!
//! `uksft-tools <tool> <arguments>` runs the port of `tools/<tool>.py` with
//! the same command line, messages and exit statuses.

fn main() {
    let argv: Vec<String> = std::env::args().skip(1).collect();
    std::process::exit(uksft_tools::run(&argv));
}
