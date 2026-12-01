## Building and testing

```bash
cargo build            # the library and the `jsdiff` command
cargo test             # the test suite
cargo fmt --all        # format
cargo clippy --all-targets   # lint
```

The crate has no dependencies, so everything works offline. The same four commands run in CI; see
[.github/workflows/ci.yml](.github/workflows/ci.yml).

## Working on the port

This crate is a translation of the JavaScript
[jsdiff](https://github.com/kpdecker/jsdiff), and its behaviour - including the way it chooses
between equally short edit scripts, the wording of its errors and the JavaScript semantics
described in the README - is part of its contract. Keep the structure of the original where it
helps: the diff engine and each diff function, creating, parsing, applying and reversing patches,
the converters and the command each live in their own module, mirroring the original's files.

When you change behaviour, add a test for it in `tests/` next to the ones for the neighbouring
behaviour, and keep the tests offline and free of fixtures that need to be regenerated.

If you notice any problems, please report them to the GitHub issue tracker at
[http://github.com/kpdecker/jsdiff/issues](http://github.com/kpdecker/jsdiff/issues).

## Releasing

A release is cut by updating the `version` in `Cargo.toml`, noting the changes in
`release-notes.md`, and then:

```bash
cargo publish --dry-run
cargo publish
```

After releasing, remember to commit the `Cargo.toml` change, push it to GitHub and create a new
version tag there.
