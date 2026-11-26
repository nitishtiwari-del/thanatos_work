//! Ported from `tests/test_syntax/blocks/test_blockquotes.py`.

use super::super::support::{check, Case};

mod test_blockquote_blocks {
    use super::{check, Case};

    #[test]
    fn nesting_limit() {
        check(Case {
            source: ">>>>>>>>>>",
            expected: "<blockquote>\n<blockquote>\n<blockquote>\n<blockquote>\n<blockquote>\n<p>&gt;&gt;&gt;&gt;&gt;</p>\n</blockquote>\n</blockquote>\n</blockquote>\n</blockquote>\n</blockquote>",
            ..Case::new()
        });
    }
}
