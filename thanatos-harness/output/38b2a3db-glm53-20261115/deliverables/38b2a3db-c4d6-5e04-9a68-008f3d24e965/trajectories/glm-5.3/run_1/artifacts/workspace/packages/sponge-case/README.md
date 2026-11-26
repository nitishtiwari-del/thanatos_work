# Sponge Case

> Transform into a string with random capitalization applied.

## Installation

Add the crate to your `Cargo.toml`:

```toml
sponge-case = "2.0.3"
```

## Usage

```rust
use sponge_case::sponge_case;

assert_eq!(sponge_case("string", None).len(), 6);
assert_eq!(sponge_case("dot.case", None).len(), 8);
assert_eq!(sponge_case("PascalCase", None).len(), 10);
```

Every character is upper or lower cased at random, so the examples above only
show the length of the result. The second argument is an optional locale, e.g.
`Some(&Locale::from("tr"))`.

## License

MIT
