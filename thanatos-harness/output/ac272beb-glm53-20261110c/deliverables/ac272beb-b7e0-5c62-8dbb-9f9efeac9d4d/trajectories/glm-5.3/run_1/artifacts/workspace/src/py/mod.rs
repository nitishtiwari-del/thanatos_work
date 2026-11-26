//! Python 3.12 behaviour shared by the ported tools.
//!
//! The original toolbox was a set of Python scripts, and its observable
//! behaviour (messages, file layout, sorting, formatting) is defined by the
//! standard library it used.  This module provides the pieces of that
//! behaviour that several tools depend on, so the tool modules stay close to
//! the scripts they replace: text handling, `re`, `json`, `xml.etree`,
//! `argparse`, path and directory traversal, child processes and time
//! handling.

pub mod arg;
pub mod fs;
pub mod http;
pub mod json;
pub mod pynum;
pub mod proc;
pub mod pyregex;
pub mod pytime;
pub mod text;
pub mod xml;
