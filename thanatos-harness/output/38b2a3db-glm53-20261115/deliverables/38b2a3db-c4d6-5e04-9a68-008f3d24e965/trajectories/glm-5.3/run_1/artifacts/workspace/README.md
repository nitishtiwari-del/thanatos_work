# Change Case Monorepo

> Transform a string between `camelCase`, `PascalCase`, `Capital Case`, `snake_case`, `param-case`, `CONSTANT_CASE` and others.

## Packages

- [change-case](https://github.com/blakeembrey/change-case/tree/master/packages/change-case)
- [sponge-case](https://github.com/blakeembrey/change-case/tree/master/packages/sponge-case)
- [swap-case](https://github.com/blakeembrey/change-case/tree/master/packages/swap-case)
- [title-case](https://github.com/blakeembrey/change-case/tree/master/packages/title-case)

### Rust workspace

Every package is a library crate of the Cargo workspace rooted at this
repository. The workspace pins a single toolchain (`rust-version = "1.88"`)
and shares its dependency versions in the root `Cargo.toml`, so each crate
inherits them with `<crate>.workspace = true`.

Run the test suite of every crate with:

```
cargo test --locked --offline
```

The `js-compat` crate is an internal, unpublished helper shared by the four
library crates.

## Related

- [Meteor](https://github.com/Konecty/change-case)
- [Atom](https://github.com/robhurring/atom-change-case)
- [VSCode](https://github.com/wmaurer/vscode-change-case)

## License

MIT
