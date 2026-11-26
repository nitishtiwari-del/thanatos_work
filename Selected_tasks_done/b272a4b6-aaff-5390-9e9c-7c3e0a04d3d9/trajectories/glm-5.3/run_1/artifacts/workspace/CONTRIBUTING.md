## Building and testing

```
cargo build
cargo test
```

The test suite covers the diff functions (characters, words, lines, sentences, CSS, JSON,
arrays), creating, formatting, parsing, applying and reversing patches, and the `jsdiff`
command itself. It runs offline.

To check the formatting and lint the code before submitting a change:

```
cargo fmt --check
cargo clippy
```

If you notice any problems, please report them to the GitHub issue tracker at
[http://github.com/kpdecker/jsdiff/issues](http://github.com/kpdecker/jsdiff/issues).

## Releasing

A release is completed by updating the `version` property in `Cargo.toml`, committing the
change, and publishing:

```
cargo publish
```

After releasing, remember to create a new version tag on GitHub.
