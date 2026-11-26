//! Character data generated from the Python standard library.
//!
//! These tables are the parts of CPython's behaviour that cannot be derived
//! from Rust's own libraries: the HTML character reference tables, the
//! compatibility decompositions `toc::slugify` relies on, the `cp1252` code
//! page, the names under which the codec registry resolves the supported
//! codecs, and the shape of the `markdown` package that its import errors
//! describe.

pub mod charrefs;
pub mod codec_names;
pub mod cp1252;
pub mod entities;
pub mod modules;
pub mod nfkd_ascii;
pub mod titlecase;
