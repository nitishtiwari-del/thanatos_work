//! Ports of the pieces of the Python standard library whose exact output the
//! original program depends on: `textwrap`, `difflib.get_close_matches` and
//! `repr()` of strings.

pub mod difflib;
pub mod repr;
pub mod textwrap;

pub use difflib::get_close_matches;
pub use repr::py_repr;
