// The library of `pastel`, ported from `src/lib.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.
//
// Like the original's library root, this module collects the public interface:
// the `Color` type and its color spaces, the name table, the parser, the
// distance metrics, the distinct-color optimizer and the random generators. The
// `helper` and `types` modules stay internal.

export * from './color.js';
export * as ansi from './ansi.js';
export * as deltaE from './delta-e.js';
export * as distinct from './distinct.js';
export * as named from './named.js';
export * as parser from './parser.js';
export * as random from './random.js';
