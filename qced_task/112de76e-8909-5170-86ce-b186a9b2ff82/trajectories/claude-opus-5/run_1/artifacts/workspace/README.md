# go-jsonnet

This is an implementation of [Jsonnet](http://jsonnet.org/) in pure Rust. It is
a feature complete, production-ready implementation, with the same command line
tools, the same standard library and the same output as the Go implementation
it was ported from.

This code is known to work on Rust 1.90 and above. We recommend always using
the newest stable release of Rust.

Jsonnet can be used on the command line to evaluate Jsonnet input files and
produce JSON, YAML, or other outputs, or it can be used as a library.

**Security note:** If you are running a system that evaluates untrusted Jsonnet
code, extra care should be used to defend against data exfiltration risks. By
default, the `import`, `importstr` and `importbin` language constructs can read
from any path accessible to the Jsonnet process. The Jsonnet library allows you
to provide your own logic for processing imports, which is one way to restrict
imports to known safe sources. You could also consider running Jsonnet inside a
carefully configured gVisor or Firecracker container or other secure container
system to provide more general isolation if evaluating untrusted code.

## Installing the command line tools

```shell
cargo install --git https://github.com/google/go-jsonnet
```

## Installing tools for working with Jsonnet code (formatter)

`jsonnetfmt` is also available as a
[pre-commit](https://github.com/pre-commit/pre-commit) hook.  Example
`.pre-commit-config.yaml`:

```yaml
- repo: https://github.com/google/go-jsonnet
  rev: # ref you want to point at, e.g. v0.22.0
  hooks:
    - id: jsonnet-format
```

## Using the library

It can also be embedded in your own Rust programs as a library:

```rust
fn main() {
    let mut vm = jsonnet::Vm::new();

    let snippet = r#"{
        person1: {
            name: "Alice",
            welcome: "Hello " + self.name + "!",
        },
        person2: self.person1 { name: "Bob" },
    }"#;

    match vm.evaluate_anonymous_snippet("example1.jsonnet", snippet) {
        Ok(json) => print!("{}", json),
        Err(err) => eprint!("{}", err),
    }
    /*
       {
          "person1": {
             "name": "Alice",
             "welcome": "Hello Alice!"
          },
          "person2": {
             "name": "Bob",
             "welcome": "Hello Bob!"
          }
       }
    */
}
```

The library can evaluate files and snippets, and be configured with external
variables (`ext_var`, `ext_code`), top-level arguments (`tla_var`, `tla_code`),
library search paths (through a `FileImporter`) and native functions
(`native_function`).

## Build instructions (Rust 1.90+)

```bash
git clone git@github.com:google/go-jsonnet.git
cd go-jsonnet
cargo build --release
```

The `jsonnet` and `jsonnetfmt` programs are then available in
`target/release/`.

Cargo also accommodates cross-compiling the programs.  To build them for
another platform, install the target with `rustup target add <target>` and pass
it to Cargo:

```bash
cargo build --release --target x86_64-unknown-linux-musl
```

## Running tests

```bash
cargo test
```

The test suite evaluates every program in `testdata` and every program in
`formatter/testdata` and compares the result with the golden file next to it.

## Checking the code

```bash
cargo fmt --all --check
cargo clippy --all-targets
```

## Updating and modifying the standard library

The parts of the standard library that are written in Jsonnet live in
`src/std.jsonnet`, which is shared with the [Jsonnet C++
implementation](https://github.com/google/jsonnet).  It is embedded into the
interpreter at compile time and parsed on first use.  The rest of the standard
library is implemented natively in `src/builtins`.
