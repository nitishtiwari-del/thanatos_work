// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! Conversion to the diff-match-patch format.

use crate::diff::base::Change;

/// One entry of the diff-match-patch form of a diff: the operation and the value.
pub struct DmpChange<V> {
    pub operation: i32,
    pub value: V,
}

/// Converts a list of change objects to the format returned by Google's
/// [diff-match-patch](https://github.com/google/diff-match-patch) library.
pub fn convert_changes_to_dmp<V: Clone>(changes: &[Change<V>]) -> Vec<DmpChange<V>> {
    changes
        .iter()
        .map(|change| {
            let operation = if change.added {
                1
            } else if change.removed {
                -1
            } else {
                0
            };
            DmpChange {
                operation,
                value: change.value.clone(),
            }
        })
        .collect()
}
