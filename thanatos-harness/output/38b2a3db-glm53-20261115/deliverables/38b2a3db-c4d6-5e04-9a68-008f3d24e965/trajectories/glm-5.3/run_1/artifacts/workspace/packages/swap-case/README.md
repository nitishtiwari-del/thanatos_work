# Swap Case

> Transform a string by swapping every character from upper to lower case, or lower to upper case.

## Installation

Add the crate to your `Cargo.toml`:

```toml
swap-case = "3.0.3"
```

## Usage

```rust
use swap_case::swap_case;

assert_eq!(swap_case("string", None), "STRING");
assert_eq!(swap_case("dot.case", None), "DOT.CASE");
assert_eq!(swap_case("PascalCase", None), "pASCALcASE");
```

The second argument is an optional locale, e.g. `Some(&Locale::from("tr"))`,
which is used for the case conversion of every character.

## License

MIT
