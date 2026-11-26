// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see ./LICENSE.
//
//! The diff engine: Myers's O(ND) algorithm with the original's choice of which path
//! to extend, tie-breaking and pruning of diagonals, which decides which tokens are
//! kept, added and removed, and how runs of them are grouped into change objects.

use super::{Change, Options};
use crate::js::{js_max, js_min, to_number, JsError};

/// The behaviour of one kind of diff: how tokens are compared and joined.
pub trait DiffKind {
    type Token;
    type Value;

    /// `equals(left, right, options)`.
    fn equals(
        &self,
        left: &Self::Token,
        right: &Self::Token,
        options: &Options,
    ) -> Result<bool, JsError>;

    /// `useLongestToken`: whether common tokens take the longer of the two texts.
    fn use_longest_token(&self) -> bool {
        false
    }

    /// The length of a token, for the `useLongestToken` comparison.
    fn token_len(&self, token: &Self::Token) -> usize;

    /// `join(tokens)`: the value a run of consecutive tokens forms.
    fn join(&self, tokens: &[Self::Token]) -> Result<Self::Value, JsError>;

    /// `postProcess(changes, options)`.
    fn post_process(
        &self,
        changes: Vec<Change<Self::Value>>,
        _options: &Options,
    ) -> Result<Vec<Change<Self::Value>>, JsError> {
        Ok(changes)
    }
}

/// One component of the diff, while it is still being built: a run of tokens that was
/// kept, added or removed, linked to the one before it.
struct Node {
    count: usize,
    added: bool,
    removed: bool,
    previous: Option<u32>,
}

/// A path through the edit graph: how far it got in the old string, and the last
/// component of the diff it has built.
#[derive(Clone)]
struct Path {
    old_pos: isize,
    last: Option<u32>,
}

/// `diff(old, new, options)` once the input is tokenized: the search over edit
/// lengths, and the change objects it ends with. `None` is the `undefined` the
/// original returns when `maxEditLength` gives up first.
pub fn diff_tokens<T, V, K>(
    kind: &K,
    old_tokens: Vec<T>,
    new_tokens: Vec<T>,
    options: &Options,
) -> Result<Option<Vec<Change<V>>>, JsError>
where
    K: DiffKind<Token = T, Value = V>,
    T: Clone,
{
    let engine = Engine {
        kind,
        old_tokens: &old_tokens,
        new_tokens: &new_tokens,
        options,
        nodes: Vec::new(),
        slots: Vec::new(),
        offset: 0,
    };
    engine.run()
}

struct Engine<'a, K: DiffKind> {
    kind: &'a K,
    old_tokens: &'a [<K as DiffKind>::Token],
    new_tokens: &'a [<K as DiffKind>::Token],
    options: &'a Options<'a>,
    nodes: Vec<Node>,
    /// The furthest path per diagonal, indexed by `diagonal + offset`; the original
    /// keeps these in a JavaScript array, whose out-of-range slots read as undefined.
    slots: Vec<Option<Path>>,
    offset: i64,
}

impl<'a, K: DiffKind> Engine<'a, K>
where
    <K as DiffKind>::Token: Clone,
{
    fn run(mut self) -> Result<Option<Vec<Change<K::Value>>>, JsError> {
        let old_len = self.old_tokens.len();
        let new_len = self.new_tokens.len();
        let mut edit_length = 1.0f64;
        let mut max_edit_length = (old_len + new_len) as f64;
        if let Some(value) = self.options.get("maxEditLength") {
            if !value.is_nullish() {
                max_edit_length = js_min(max_edit_length, to_number(value));
            }
        }
        // The diagonals the search visits stay within the edit lengths it reaches,
        // which are bounded by maxEditLength (Math.min already capped it at the
        // number of tokens).
        self.offset = if max_edit_length.is_finite() && max_edit_length > 0.0 {
            max_edit_length as i64 + 1
        } else {
            1
        };
        self.slots = vec![None; (2 * self.offset + 1) as usize];

        // Seed editLength = 0: the content starts with the same values.
        let mut path = Path {
            old_pos: -1,
            last: None,
        };
        let new_pos = self.extract_common(&mut path, 0.0)?;
        if path.old_pos + 1 >= old_len as isize && new_pos + 1 >= new_len as isize {
            // Identity per the equality and tokenizer.
            let components = self.components(path.last)?;
            return Ok(Some(self.post_process(components)?));
        }
        self.set_path(0.0, path);

        // Once we hit the right edge of the edit graph on some diagonal k, we can
        // definitely reach the end of the edit graph in no more than k edits, so
        // there is no point in considering any moves to diagonal k + 1 any more.
        // Similarly, once we have reached the bottom of the edit graph, there is no
        // point considering moves to lower diagonals.
        let mut min_diagonal = f64::NEG_INFINITY;
        let mut max_diagonal = f64::INFINITY;

        while edit_length <= max_edit_length {
            let mut found: Option<Vec<Change<K::Value>>> = None;
            let mut diagonal = js_max(min_diagonal, -edit_length);
            let end = js_min(max_diagonal, edit_length);
            while diagonal <= end {
                match self.extend(diagonal)? {
                    Extension::Done(components) => {
                        found = Some(self.post_process(components)?);
                        break;
                    }
                    Extension::Advanced {
                        hit_old_end,
                        consumed_new,
                    } => {
                        if hit_old_end {
                            max_diagonal = js_min(max_diagonal, diagonal - 1.0);
                        }
                        if consumed_new {
                            min_diagonal = js_max(min_diagonal, diagonal + 1.0);
                        }
                    }
                    Extension::Neither => {}
                }
                diagonal += 2.0;
            }
            if let Some(changes) = found {
                return Ok(Some(changes));
            }
            edit_length += 1.0;
        }
        Ok(None)
    }

    fn post_process(
        &self,
        changes: Vec<Change<K::Value>>,
    ) -> Result<Vec<Change<K::Value>>, JsError> {
        self.kind.post_process(changes, self.options)
    }

    fn path(&self, diagonal: f64) -> Option<&Path> {
        let index = diagonal as i64 + self.offset;
        if index < 0 || index >= self.slots.len() as i64 {
            return None;
        }
        self.slots[index as usize].as_ref()
    }

    fn set_path(&mut self, diagonal: f64, path: Path) {
        let index = diagonal as i64 + self.offset;
        if index >= 0 && (index as usize) < self.slots.len() {
            self.slots[index as usize] = Some(path);
        }
    }

    fn clear_path(&mut self, diagonal: f64) {
        let index = diagonal as i64 + self.offset;
        if index >= 0 && (index as usize) < self.slots.len() {
            self.slots[index as usize] = None;
        }
    }

    /// One step of the search: extends the paths around `diagonal` by one edit.
    fn extend(&mut self, diagonal: f64) -> Result<Extension<K::Value>, JsError> {
        let old_len = self.old_tokens.len();
        let new_len = self.new_tokens.len();
        let remove_path = self.path(diagonal - 1.0).cloned();
        let add_path = self.path(diagonal + 1.0).cloned();
        // No one else is going to attempt to use this value, clear it.
        if remove_path.is_some() {
            self.clear_path(diagonal - 1.0);
        }

        let can_add = match &add_path {
            Some(path) => {
                // What newPos will be after an insertion.
                let new_pos = path.old_pos - diagonal as isize;
                (0..new_len as isize).contains(&new_pos)
            }
            None => false,
        };
        let can_remove = match &remove_path {
            Some(path) => path.old_pos + 1 < old_len as isize,
            None => false,
        };
        if !can_add && !can_remove {
            // If this path is a terminal then prune.
            self.clear_path(diagonal);
            return Ok(Extension::Neither);
        }

        // Select the diagonal that we want to branch from. We select the prior path
        // whose position in the old string is the farthest from the origin and does
        // not pass the bounds of the diff graph.
        let source = if !can_remove
            || (can_add && {
                let remove = remove_path.as_ref().expect("canRemove implies a path");
                let add = add_path.as_ref().expect("canAdd implies a path");
                remove.old_pos < add.old_pos
            }) {
            let add = add_path.as_ref().expect("canAdd implies a path");
            (true, false, 0, add.old_pos, add.last)
        } else {
            let remove = remove_path.as_ref().expect("canRemove implies a path");
            (false, true, 1, remove.old_pos, remove.last)
        };
        let (added, removed, old_pos_inc, source_old_pos, source_last) = source;
        let mut path = self.extend_path(added, removed, old_pos_inc, source_old_pos, source_last);
        let new_pos = self.extract_common(&mut path, diagonal)?;

        let old_pos = path.old_pos;
        if old_pos + 1 >= old_len as isize && new_pos + 1 >= new_len as isize {
            // We have hit the end of both strings, so we are done.
            let components = self.components(path.last)?;
            return Ok(Extension::Done(components));
        }
        self.set_path(diagonal, path);
        Ok(Extension::Advanced {
            hit_old_end: old_pos + 1 >= old_len as isize,
            consumed_new: new_pos + 1 >= new_len as isize,
        })
    }

    /// `addToPath`: extends the path one token further, merging with the previous
    /// component when it has the same kind and runs are being grouped.
    fn extend_path(
        &mut self,
        added: bool,
        removed: bool,
        old_pos_inc: isize,
        source_old_pos: isize,
        last: Option<u32>,
    ) -> Path {
        let one_change_per_token = self.options.truthy("oneChangePerToken");
        let merged = match last {
            Some(index) if !one_change_per_token => {
                let node = &self.nodes[index as usize];
                node.added == added && node.removed == removed
            }
            _ => false,
        };
        let node = if merged {
            let previous = self.nodes[last.expect("a component") as usize].previous;
            Node {
                count: self.nodes[last.expect("a component") as usize].count + 1,
                added,
                removed,
                previous,
            }
        } else {
            Node {
                count: 1,
                added,
                removed,
                previous: last,
            }
        };
        let index = self.nodes.len() as u32;
        self.nodes.push(node);
        Path {
            old_pos: source_old_pos + old_pos_inc,
            last: Some(index),
        }
    }

    /// `extractCommon`: consumes the tokens the two strings have in common from where
    /// the path is, and returns the new position in the new string.
    fn extract_common(&mut self, path: &mut Path, diagonal: f64) -> Result<isize, JsError> {
        let old_len = self.old_tokens.len();
        let new_len = self.new_tokens.len();
        let one_change_per_token = self.options.truthy("oneChangePerToken");
        let mut old_pos = path.old_pos;
        let mut new_pos = old_pos - diagonal as isize;
        let mut common_count = 0usize;
        while new_pos + 1 < new_len as isize
            && old_pos + 1 < old_len as isize
            && self.kind.equals(
                &self.old_tokens[(old_pos + 1) as usize],
                &self.new_tokens[(new_pos + 1) as usize],
                self.options,
            )?
        {
            new_pos += 1;
            old_pos += 1;
            common_count += 1;
            if one_change_per_token {
                let index = self.nodes.len() as u32;
                self.nodes.push(Node {
                    count: 1,
                    added: false,
                    removed: false,
                    previous: path.last,
                });
                path.last = Some(index);
            }
        }
        if common_count > 0 && !one_change_per_token {
            let index = self.nodes.len() as u32;
            self.nodes.push(Node {
                count: common_count,
                added: false,
                removed: false,
                previous: path.last,
            });
            path.last = Some(index);
        }
        path.old_pos = old_pos;
        Ok(new_pos)
    }

    /// `buildValues`: turns the linked list of components into change objects.
    fn components(&self, last: Option<u32>) -> Result<Vec<Change<K::Value>>, JsError> {
        // The components are linked back to front; collect and reverse them.
        let mut order: Vec<u32> = Vec::new();
        let mut current = last;
        while let Some(index) = current {
            order.push(index);
            current = self.nodes[index as usize].previous;
        }
        order.reverse();

        let mut changes = Vec::with_capacity(order.len());
        let mut new_pos = 0usize;
        let mut old_pos = 0usize;
        for index in order {
            let node = &self.nodes[index as usize];
            let value = if !node.removed {
                if !node.added && self.kind.use_longest_token() {
                    // A common run may differ between the texts; keep the longer of
                    // the two tokens at each position. The slice of the new tokens
                    // clamps to what is left, as `slice` does.
                    let end = (new_pos + node.count).min(self.new_tokens.len());
                    let mut tokens: Vec<K::Token> = Vec::with_capacity(end - new_pos);
                    for i in 0..(end - new_pos) {
                        let new_token = &self.new_tokens[new_pos + i];
                        match self.old_tokens.get(old_pos + i) {
                            Some(old_token) => {
                                let take_old =
                                    self.kind.token_len(old_token) > self.kind.token_len(new_token);
                                tokens.push(if take_old {
                                    old_token.clone()
                                } else {
                                    new_token.clone()
                                });
                            }
                            None => {
                                // `oldTokens[oldPos + i]` is undefined, and reading its
                                // length is a TypeError.
                                return Err(JsError::cannot_read_properties("undefined", "length"));
                            }
                        }
                    }
                    self.kind.join(&tokens)?
                } else {
                    let end = (new_pos + node.count).min(self.new_tokens.len());
                    self.kind.join(&self.new_tokens[new_pos..end])?
                }
            } else {
                let end = (old_pos + node.count).min(self.old_tokens.len());
                self.kind.join(&self.old_tokens[old_pos..end])?
            };
            if !node.removed {
                new_pos += node.count;
                if !node.added {
                    old_pos += node.count;
                }
            } else {
                old_pos += node.count;
            }
            changes.push(Change {
                count: node.count,
                added: node.added,
                removed: node.removed,
                value,
            });
        }
        Ok(changes)
    }
}

/// What extending one diagonal did.
enum Extension<V> {
    Done(Vec<Change<V>>),
    /// The path advanced; it may have reached the end of the old string (no higher
    /// diagonal is worth considering) and it may have consumed the new string (no
    /// lower diagonal is worth considering).
    Advanced {
        hit_old_end: bool,
        consumed_new: bool,
    },
    Neither,
}
