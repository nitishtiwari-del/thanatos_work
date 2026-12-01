// Copyright (c) 2009-2015, Kevin Decker <kpdecker@gmail.com>
// All rights reserved. BSD-3-Clause; see LICENSE.

//! The diff engine, based on "An O(ND) Difference Algorithm and its Variations" (Myers, 1986).
//!
//! Which of the equally short edit scripts the engine finds depends on the order in which it
//! extends paths, on how it breaks ties between extending an insertion and extending a deletion,
//! and on its pruning of diagonals, so this is a close translation of the original.

use std::collections::VecDeque;

use crate::js::error::JsResult;
use crate::js::number::{math_max, math_min, to_number};
use crate::options::Options;

/// One change object: a run of tokens that was added, removed or kept.
#[derive(Debug, Clone)]
pub struct Change<V> {
    pub count: f64,
    pub added: bool,
    pub removed: bool,
    pub value: V,
}

/// A diff: a tokenizer, an equality and a way of joining tokens back together.
pub trait DiffAlgorithm {
    /// What the text or array is split into.
    type Token: Clone;
    /// What a run of tokens joins back into: a string, or an array of items.
    type Value: Clone;

    fn tokenize(&self, value: &Self::Value, options: &Options) -> JsResult<Vec<Self::Token>>;

    fn equals(&self, left: &Self::Token, right: &Self::Token, options: &Options) -> JsResult<bool>;

    /// `removeEmpty`: drops the tokens that are falsy, i.e. the empty strings.
    fn remove_empty(&self, tokens: Vec<Self::Token>) -> Vec<Self::Token>;

    fn join(&self, tokens: &[Self::Token]) -> Self::Value;

    fn post_process(
        &self,
        changes: Vec<Change<Self::Value>>,
        _options: &Options,
    ) -> JsResult<Vec<Change<Self::Value>>> {
        Ok(changes)
    }

    /// Whether a kept run takes the longer of the old and new tokens, as `diffJson` does.
    fn use_longest_token(&self) -> bool {
        false
    }

    /// The token a kept run keeps when [`DiffAlgorithm::use_longest_token`] is set.
    fn longest_token(&self, _old_token: &Self::Token, new_token: &Self::Token) -> Self::Token {
        new_token.clone()
    }
}

/// Tokenizes both inputs and diffs them; `None` is the `undefined` a diff abandoned after
/// `maxEditLength` returns.
pub fn diff<D: DiffAlgorithm>(
    algorithm: &D,
    old_value: &D::Value,
    new_value: &D::Value,
    options: &Options,
) -> JsResult<Option<Vec<Change<D::Value>>>> {
    let old_tokens = algorithm.remove_empty(algorithm.tokenize(old_value, options)?);
    let new_tokens = algorithm.remove_empty(algorithm.tokenize(new_value, options)?);
    diff_tokens(algorithm, &old_tokens, &new_tokens, options)
}

/// A draft change object: a node of the linked list the algorithm builds its paths from.
#[derive(Debug, Clone, Copy)]
struct Component {
    count: f64,
    added: bool,
    removed: bool,
    previous: Option<usize>,
}

#[derive(Debug, Clone, Copy)]
struct Path {
    old_pos: i64,
    last_component: Option<usize>,
}

/// The components of every path under consideration. The original links them with object
/// references; here they live in one list and link by position, which keeps the lists shared in
/// the same way without recursion.
struct Components(Vec<Component>);

impl Components {
    fn push(&mut self, component: Component) -> usize {
        self.0.push(component);
        self.0.len() - 1
    }

    fn get(&self, index: usize) -> Component {
        self.0[index]
    }
}

/// The best path on each diagonal, i.e. the original's `bestPath` array indexed by diagonal.
struct BestPath {
    paths: VecDeque<Option<Path>>,
    first: i64,
}

impl BestPath {
    fn new() -> Self {
        BestPath {
            paths: VecDeque::new(),
            first: 0,
        }
    }

    fn get(&self, diagonal: i64) -> Option<Path> {
        if diagonal < self.first {
            return None;
        }
        let index = (diagonal - self.first) as usize;
        self.paths.get(index).copied().flatten()
    }

    fn set(&mut self, diagonal: i64, path: Option<Path>) {
        if self.paths.is_empty() {
            self.first = diagonal;
        }
        while diagonal < self.first {
            self.paths.push_front(None);
            self.first -= 1;
        }
        while diagonal - self.first >= self.paths.len() as i64 {
            self.paths.push_back(None);
        }
        self.paths[(diagonal - self.first) as usize] = path;
    }
}

/// Diffs two token lists.
pub fn diff_tokens<D: DiffAlgorithm>(
    algorithm: &D,
    old_tokens: &[D::Token],
    new_tokens: &[D::Token],
    options: &Options,
) -> JsResult<Option<Vec<Change<D::Value>>>> {
    let new_len = new_tokens.len() as i64;
    let old_len = old_tokens.len() as i64;
    let mut edit_length: i64 = 1;
    let mut max_edit_length = (new_len + old_len) as f64;
    let requested_max = options.get("maxEditLength");
    if !requested_max.is_nullish() {
        max_edit_length = math_min(max_edit_length, to_number(requested_max)?);
    }

    let mut components = Components(Vec::new());
    let mut best_path = BestPath::new();
    let mut seed = Path {
        old_pos: -1,
        last_component: None,
    };

    // Seed editLength = 0, i.e. the content starts with the same values
    let mut new_pos = extract_common(
        algorithm,
        &mut components,
        &mut seed,
        new_tokens,
        old_tokens,
        0,
        options,
    )?;
    if seed.old_pos + 1 >= old_len && new_pos + 1 >= new_len {
        // Identity per the equality and tokenizer
        let changes = build_values(
            algorithm,
            &components,
            seed.last_component,
            new_tokens,
            old_tokens,
        );
        return Ok(Some(algorithm.post_process(changes, options)?));
    }
    best_path.set(0, Some(seed));

    // Once we hit the right edge of the edit graph on some diagonal k, we can definitely reach the
    // end of the edit graph in no more than k edits, so there's no point in considering any moves
    // to diagonal k+1 any more (from which we're guaranteed to need at least k+1 more edits).
    // Similarly, once we've reached the bottom of the edit graph, there's no point considering
    // moves to lower diagonals.
    let mut min_diagonal = f64::NEG_INFINITY;
    let mut max_diagonal = f64::INFINITY;

    while edit_length as f64 <= max_edit_length {
        let mut diagonal = math_max(min_diagonal, -(edit_length as f64)) as i64;
        while (diagonal as f64) <= math_min(max_diagonal, edit_length as f64) {
            let remove_path = best_path.get(diagonal - 1);
            let add_path = best_path.get(diagonal + 1);
            if remove_path.is_some() {
                // No one else is going to attempt to use this value, clear it
                best_path.set(diagonal - 1, None);
            }

            let mut can_add = false;
            if let Some(add_path) = add_path {
                // what newPos will be after we do an insertion:
                let add_path_new_pos = add_path.old_pos - diagonal;
                can_add = 0 <= add_path_new_pos && add_path_new_pos < new_len;
            }

            let can_remove = remove_path.is_some_and(|path| path.old_pos + 1 < old_len);
            if !can_add && !can_remove {
                // If this path is a terminal then prune
                best_path.set(diagonal, None);
                diagonal += 2;
                continue;
            }

            // Select the diagonal that we want to branch from. We select the prior path whose
            // position in the old string is the farthest from the origin and does not pass the
            // bounds of the diff graph
            let branch_from_add = !can_remove
                || match (can_add, remove_path, add_path) {
                    (true, Some(remove_path), Some(add_path)) => {
                        remove_path.old_pos < add_path.old_pos
                    }
                    _ => false,
                };
            let (source, added, removed, increment) = if branch_from_add {
                (add_path, true, false, 0)
            } else {
                (remove_path, false, true, 1)
            };
            // `canAdd` and `canRemove` guarantee that the path branched from is there.
            let Some(source) = source else {
                best_path.set(diagonal, None);
                diagonal += 2;
                continue;
            };
            let mut base_path =
                add_to_path(&mut components, &source, added, removed, increment, options);

            new_pos = extract_common(
                algorithm,
                &mut components,
                &mut base_path,
                new_tokens,
                old_tokens,
                diagonal,
                options,
            )?;

            if base_path.old_pos + 1 >= old_len && new_pos + 1 >= new_len {
                // If we have hit the end of both strings, then we are done
                let changes = build_values(
                    algorithm,
                    &components,
                    base_path.last_component,
                    new_tokens,
                    old_tokens,
                );
                return Ok(Some(algorithm.post_process(changes, options)?));
            }
            best_path.set(diagonal, Some(base_path));
            if base_path.old_pos + 1 >= old_len {
                max_diagonal = math_min(max_diagonal, (diagonal - 1) as f64);
            }
            if new_pos + 1 >= new_len {
                min_diagonal = math_max(min_diagonal, (diagonal + 1) as f64);
            }
            diagonal += 2;
        }
        edit_length += 1;
    }

    Ok(None)
}

fn add_to_path(
    components: &mut Components,
    path: &Path,
    added: bool,
    removed: bool,
    old_pos_increment: i64,
    options: &Options,
) -> Path {
    let last = path
        .last_component
        .map(|index| (index, components.get(index)));
    match last {
        Some((_, last))
            if !options.truthy("oneChangePerToken")
                && last.added == added
                && last.removed == removed =>
        {
            let component = components.push(Component {
                count: last.count + 1.0,
                added,
                removed,
                previous: last.previous,
            });
            Path {
                old_pos: path.old_pos + old_pos_increment,
                last_component: Some(component),
            }
        }
        _ => {
            let component = components.push(Component {
                count: 1.0,
                added,
                removed,
                previous: path.last_component,
            });
            Path {
                old_pos: path.old_pos + old_pos_increment,
                last_component: Some(component),
            }
        }
    }
}

fn extract_common<D: DiffAlgorithm>(
    algorithm: &D,
    components: &mut Components,
    base_path: &mut Path,
    new_tokens: &[D::Token],
    old_tokens: &[D::Token],
    diagonal: i64,
    options: &Options,
) -> JsResult<i64> {
    let new_len = new_tokens.len() as i64;
    let old_len = old_tokens.len() as i64;
    let mut old_pos = base_path.old_pos;
    let mut new_pos = old_pos - diagonal;
    let mut common_count = 0i64;
    let one_change_per_token = options.truthy("oneChangePerToken");

    while new_pos + 1 < new_len && old_pos + 1 < old_len {
        let old_token = match usize::try_from(old_pos + 1)
            .ok()
            .and_then(|i| old_tokens.get(i))
        {
            Some(token) => token,
            None => break,
        };
        let new_token = match usize::try_from(new_pos + 1)
            .ok()
            .and_then(|i| new_tokens.get(i))
        {
            Some(token) => token,
            None => break,
        };
        if !algorithm.equals(old_token, new_token, options)? {
            break;
        }
        new_pos += 1;
        old_pos += 1;
        common_count += 1;
        if one_change_per_token {
            base_path.last_component = Some(components.push(Component {
                count: 1.0,
                added: false,
                removed: false,
                previous: base_path.last_component,
            }));
        }
    }

    if common_count != 0 && !one_change_per_token {
        base_path.last_component = Some(components.push(Component {
            count: common_count as f64,
            added: false,
            removed: false,
            previous: base_path.last_component,
        }));
    }

    base_path.old_pos = old_pos;
    Ok(new_pos)
}

/// `tokens.slice(start, start + count)`.
fn slice<T>(tokens: &[T], start: usize, count: usize) -> &[T] {
    let start = start.min(tokens.len());
    let end = (start + count).min(tokens.len());
    &tokens[start..end]
}

fn build_values<D: DiffAlgorithm>(
    algorithm: &D,
    components: &Components,
    last_component: Option<usize>,
    new_tokens: &[D::Token],
    old_tokens: &[D::Token],
) -> Vec<Change<D::Value>> {
    // First we convert our linked list of components in reverse order to an array in the right
    // order:
    let mut drafts = Vec::new();
    let mut next = last_component;
    while let Some(index) = next {
        let component = components.get(index);
        drafts.push(component);
        next = component.previous;
    }
    drafts.reverse();

    let mut changes = Vec::with_capacity(drafts.len());
    let mut new_pos = 0usize;
    let mut old_pos = 0usize;
    for component in drafts {
        let count = component.count.max(0.0) as usize;
        let value = if !component.removed {
            let value = if !component.added && algorithm.use_longest_token() {
                let tokens: Vec<D::Token> = (0..count)
                    .filter_map(|offset| {
                        let new_token = new_tokens.get(new_pos + offset)?;
                        Some(match old_tokens.get(old_pos + offset) {
                            Some(old_token) => algorithm.longest_token(old_token, new_token),
                            None => new_token.clone(),
                        })
                    })
                    .collect();
                algorithm.join(&tokens)
            } else {
                algorithm.join(slice(new_tokens, new_pos, count))
            };
            new_pos += count;
            if !component.added {
                old_pos += count;
            }
            value
        } else {
            let value = algorithm.join(slice(old_tokens, old_pos, count));
            old_pos += count;
            value
        };
        changes.push(Change {
            count: component.count,
            added: component.added,
            removed: component.removed,
            value,
        });
    }

    changes
}
