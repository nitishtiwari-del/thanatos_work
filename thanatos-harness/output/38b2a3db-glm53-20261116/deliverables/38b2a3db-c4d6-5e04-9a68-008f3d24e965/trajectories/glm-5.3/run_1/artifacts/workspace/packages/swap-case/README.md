# Swap Case

> Transform a string by swapping every character from upper to lower case, or lower to upper case.

## Installation

```
cargo add swap-case
```

## Usage

```rust
use swap_case::swap_case;

swap_case("string", None); //=> "STRING"
swap_case("dot.case", None); //=> "DOT.CASE"
swap_case("PascalCase", None); //=> "pASCALcASE"
```

The second argument is the [`Locale`](../js-compat/src/lib.rs) used for the case conversion, which defaults to the host locale.

## License

MIT
