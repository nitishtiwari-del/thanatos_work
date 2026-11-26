//! Ported from `tests/test_syntax/inline/test_entities.py`.

use super::super::support::{check, Case};

// TestEntities

#[test]
fn decimal_entities() {
    check(Case {
        source: "&#38;",
        expected: "<p>&#38;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&#178;",
        expected: "<p>&#178;</p>",
        ..Case::new()
    });
}

#[test]
fn false_entities() {
    check(Case {
        source: "&not an entity;",
        expected: "<p>&amp;not an entity;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&#B2;",
        expected: "<p>&amp;#B2;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&#xnothex;",
        expected: "<p>&amp;#xnothex;</p>",
        ..Case::new()
    });
}

#[test]
fn hexadecimal_entities() {
    check(Case {
        source: "&#x00026;",
        expected: "<p>&#x00026;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&#xB2;",
        expected: "<p>&#xB2;</p>",
        ..Case::new()
    });
}

#[test]
fn named_entities() {
    check(Case {
        source: "&amp;",
        expected: "<p>&amp;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&sup2;",
        expected: "<p>&sup2;</p>",
        ..Case::new()
    });
    check(Case {
        source: "&Aacute;",
        expected: "<p>&Aacute;</p>",
        ..Case::new()
    });
}
