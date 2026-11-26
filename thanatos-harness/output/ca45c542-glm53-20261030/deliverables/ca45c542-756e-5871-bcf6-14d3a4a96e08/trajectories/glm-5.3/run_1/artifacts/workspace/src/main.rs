//! The sqlfmt command line program.

use std::io::Write;

fn main() {
    // The original program stops with an uncaught exception where this port
    // would panic; the exit status is what matters, and it is 1 for both.
    std::panic::set_hook(Box::new(|_| {
        let _ = std::io::stdout().flush();
        let _ = std::io::stderr().flush();
        std::process::exit(1);
    }));

    let args: Vec<String> = std::env::args().skip(1).collect();
    std::process::exit(sqlfmt::cli::sqlfmt(args));
}
