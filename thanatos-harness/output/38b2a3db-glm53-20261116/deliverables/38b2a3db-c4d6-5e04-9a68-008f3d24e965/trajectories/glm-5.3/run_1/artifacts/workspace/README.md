# Change Case Monorepo

> Transform a string between `camelCase`, `PascalCase`, `Capital Case`, `snake_case`, `param-case`, `CONSTANT_CASE` and others.

## Packages

- [change-case](https://github.com/blakeembrey/change-case/tree/master/packages/change-case)
- [sponge-case](https://github.com/blakeembrey/change-case/tree/master/packages/sponge-case)
- [swap-case](https://github.com/blakeembrey/change-case/tree/master/packages/swap-case)
- [title-case](https://github.com/blakeembrey/change-case/tree/master/packages/title-case)

## Rust workspace

The packages are built as a [Cargo workspace](https://doc.rust-lang.org/book/ch14-03-cargo-workspaces.html) with one library crate per published package, plus the private `js-compat` crate that holds the ECMAScript-shaped helpers they share. Every crate is edition 2021 and targets Rust 1.88.

```sh
cargo test --locked --offline --no-fail-fast
```

## Related

- [Meteor](https://github.com/Konecty/change-case)
- [Atom](https://github.com/robhurring/atom-change-case)
- [VSCode](https://github.com/wmaurer/vscode-change-case)

## License

MIT
