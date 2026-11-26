/*
Copyright 2019 Google Inc. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

use std::collections::HashSet;
use std::rc::Rc;

use crate::ast::*;

struct ImportElem {
    adjacent_fodder: Fodder,
    key: String,
    bind: LocalBind,
}

fn sort_group(imports: &mut [ImportElem]) {
    if !duplicated_variables(imports) {
        imports.sort_by(|a, b| a.key.cmp(&b.key));
    }
}

/// Checks if a `local` expression is used for importing.
fn is_good_local(local: &Local) -> bool {
    for bind in local.binds.iter() {
        if bind.fun.is_some() {
            return false;
        }
        if !matches!(&*bind.body, Expr::Import(_)) {
            return false;
        }
    }
    true
}

fn good_local_or_none(node: &ExprRef) -> Option<&Local> {
    match &**node {
        Expr::Local(local) if is_good_local(local) => Some(local),
        _ => None,
    }
}

/// Splits fodder after the first new line / paragraph fodder, leaving blank
/// lines after the newline in the second half.
///
/// The two returned fodders can be concatenated to get the original fodder.
///
/// It's a heuristic that given two consecutive tokens `prev_token`,
/// `next_token` with some fodder between them, decides which part of the
/// fodder logically belongs to `prev_token` and which part belongs to the
/// `next_token`.
///
/// Example:
///
/// ```text
/// prev_token // prev_token is awesome!
///
/// // blah blah
/// next_token
/// ```
///
/// In such case "// prev_token is awesome!\n" part of the fodder belongs to
/// the `prev_token` and "\n//blah blah\n" to the `next_token`.
fn split_fodder(fodder: &Fodder) -> (Fodder, Fodder) {
    let mut after_prev = Fodder::new();
    let mut before_next = Fodder::new();
    let mut in_second_part = false;
    for fodder_elem in fodder.iter() {
        if in_second_part {
            fodder_append(&mut before_next, fodder_elem.clone());
        } else {
            after_prev.push(fodder_elem.clone());
        }
        if fodder_elem.kind != FodderKind::Interstitial && !in_second_part {
            in_second_part = true;
            if fodder_elem.blanks > 0 {
                // If there are any blank lines at the end of after_prev, move
                // them to before_next.
                let last = after_prev.len() - 1;
                after_prev[last].blanks = 0;
                assert!(before_next.is_empty(), "before_next should still be empty");
                before_next.push(FodderElement::new(
                    FodderKind::LineEnd,
                    fodder_elem.blanks,
                    fodder_elem.indent,
                    Vec::new(),
                ));
            }
        }
    }
    (after_prev, before_next)
}

fn extract_import_elems(binds: &[LocalBind], after: Fodder) -> Vec<ImportElem> {
    let mut result = Vec::new();
    let mut before = binds[0].var_fodder.clone();
    for (i, bind) in binds.iter().enumerate() {
        let last = i == binds.len() - 1;
        let (mut adjacent, before_next) = if !last {
            let next = &binds[i + 1];
            split_fodder(&next.var_fodder)
        } else {
            (after.clone(), Fodder::new())
        };
        fodder_ensure_clean_newline(&mut adjacent);
        let mut new_bind = bind.clone();
        new_bind.var_fodder = before;
        let the_import = match &*bind.body {
            Expr::Import(the_import) => the_import,
            _ => unreachable!("import group bind is not an import"),
        };
        result.push(ImportElem {
            key: the_import.file.value.clone(),
            adjacent_fodder: adjacent,
            bind: new_bind,
        });
        before = before_next;
    }
    result
}

fn build_group_ast(imports: &[ImportElem], body: ExprRef, group_open_fodder: Fodder) -> ExprRef {
    let mut body = body;
    for i in (0..imports.len()).rev() {
        let the_import = &imports[i];
        let fodder = if i == 0 {
            group_open_fodder.clone()
        } else {
            imports[i - 1].adjacent_fodder.clone()
        };
        body = Rc::new(Expr::Local(Local {
            base: NodeBase {
                fodder,
                ctx: None,
                free_vars: Vec::new(),
                loc: LocationRange::default(),
            },
            binds: vec![the_import.bind.clone()],
            body,
        }));
    }
    body
}

fn duplicated_variables(elems: &[ImportElem]) -> bool {
    let idents: HashSet<&str> = elems
        .iter()
        .map(|elem| elem.bind.variable.as_ref())
        .collect();
    idents.len() < elems.len()
}

fn group_ends_after(local: &Local) -> bool {
    let next = match good_local_or_none(&local.body) {
        Some(next) => next,
        None => return true,
    };
    let mut newline_reached = false;
    // A local is not left-recursive, so its fodder is its own.
    for fodder_elem in next.base.fodder.iter() {
        if newline_reached || fodder_elem.blanks > 0 {
            return true;
        }
        if fodder_elem.kind != FodderKind::Interstitial {
            newline_reached = true;
        }
    }
    false
}

fn top_level_import(
    local: &Local,
    imports: &mut Vec<ImportElem>,
    group_open_fodder: Fodder,
) -> ExprRef {
    assert!(
        is_good_local(local),
        "top_level_import called with bad local"
    );
    let (mut adjacent_comment_fodder, mut before_next_fodder) =
        split_fodder(open_fodder(&local.body));
    fodder_ensure_clean_newline(&mut adjacent_comment_fodder);
    let new_imports = extract_import_elems(&local.binds, adjacent_comment_fodder);
    imports.extend(new_imports);

    if group_ends_after(local) {
        sort_group(imports);
        let after_group = imports[imports.len() - 1].adjacent_fodder.clone();
        fodder_ensure_clean_newline(&mut before_next_fodder);
        let next_open_fodder = fodder_concat(after_group, before_next_fodder);
        // Process the code after the current group.
        let body_after_group = match good_local_or_none(&local.body) {
            Some(next) => {
                // Another group of imports.
                let mut next_imports = Vec::new();
                top_level_import(next, &mut next_imports, next_open_fodder)
            }
            None => {
                // Something else.
                let mut body_after_group = local.body.clone();
                *open_fodder_mut(Rc::make_mut(&mut body_after_group)) = next_open_fodder;
                body_after_group
            }
        };

        return build_group_ast(imports, body_after_group, group_open_fodder);
    }

    assert!(
        before_next_fodder.is_empty(),
        "expected before_next_fodder to be empty"
    );
    let next = good_local_or_none(&local.body).expect("group continues with a local");
    top_level_import(next, imports, group_open_fodder)
}

/// Sorts imports at the top of the file into alphabetical order by path.
///
/// Top-level imports are `local x = import 'xxx.jsonnet'` expressions that go
/// before anything else in the file (more precisely all such imports that are
/// either the root of the AST or a direct child (body) of a top-level import.
/// Top-level imports are therefore more top-level than top-level functions.
///
/// Grouping of imports is preserved.  Groups of imports are separated by blank
/// lines or lines containing comments.
pub fn sort_imports(file: &mut ExprRef) {
    let mut imports = Vec::new();
    let local = match good_local_or_none(file) {
        Some(local) => local.clone(),
        None => return,
    };
    let group_open_fodder = open_fodder(file).clone();
    *file = top_level_import(&local, &mut imports, group_open_fodder);
}
