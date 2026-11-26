# Sponge Case

> Transform into a string with random capitalization applied.

## Installation

```
cargo add sponge-case
```

## Usage

```rust
use sponge_case::sponge_case;

sponge_case("string", None); //=> "sTrinG"
sponge_case("dot.case", None); //=> "dOt.caSE"
sponge_case("PascalCase", None); //=> "pASCaLCasE"
sponge_case("version 1.2.10", None); //=> "VErSIoN 1.2.10"
```

The second argument is the [`Locale`](../js-compat/src/lib.rs) used for the case conversion, which defaults to the host locale. The number of characters of the input is always preserved.

## License

MIT
