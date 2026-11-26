//! The nesting limit of the block parser.
//!
//! `tests/test_syntax/blocks/test_blockquotes.py` lowers Python's recursion
//! limit to check that block quotes stop nesting before the parser runs out of
//! stack. There is no recursion limit to lower here, so the test instead
//! pins the behaviour at the default budget, which is what the command line
//! shows.

use markdown::core::Options;

#[test]
fn block_quotes_nest_to_the_depth_of_the_markers() {
    let html = markdown::markdown(">>>>>>>>>>", &Options::default()).unwrap();
    assert_eq!(html.matches("<blockquote>").count(), 10);
    assert_eq!(html.matches("</blockquote>").count(), 10);
}

#[test]
fn deep_nesting_stops_rather_than_overflowing() {
    let source = ">".repeat(400);
    let html = markdown::markdown(&source, &Options::default()).unwrap();
    assert_eq!(html.matches("<blockquote>").count(), 297);
}
