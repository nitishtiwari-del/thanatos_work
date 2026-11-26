//! Building blocks that reproduce the CPython behaviour the toolbox depends on.
//!
//! The original tools were Python scripts, and their observable output is
//! shaped by details of the standard library: directory traversal order,
//! `argparse` formatting, `json` escaping, float repr and XML serialisation.
//! These modules keep those details in one place so the ported tools can read
//! like ordinary Rust.

pub mod argparse;
pub mod fs;
pub mod json;
pub mod num;
pub mod net;
pub mod re;
pub mod text;
pub mod xml;
