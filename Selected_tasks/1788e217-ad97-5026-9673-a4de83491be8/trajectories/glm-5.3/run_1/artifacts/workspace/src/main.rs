// SPDX-License-Identifier: MIT
// Copyright (c) 2017-present, Jon Schlinkert.

// The command runs on a thread with a large stack. The patterns it matches
// can nest groups as deeply as their length allows (the library's `maxLength`
// option bounds patterns by length, not by nesting), and the regular
// expression engine recurses once per nesting level when it parses and
// compiles them. A thread's stack is reserved as virtual memory and committed
// page by page, so the size costs only what the requests actually use.
fn main() {
    const STACK: usize = 512 << 20;
    let spawned = std::thread::Builder::new()
        .stack_size(STACK)
        .spawn(picomatch::cli::main);
    let code = match spawned {
        Ok(child) => child.join().unwrap_or(1),
        // Without the thread there is still the main thread's stack.
        Err(_) => picomatch::cli::main(),
    };
    std::process::exit(code);
}
