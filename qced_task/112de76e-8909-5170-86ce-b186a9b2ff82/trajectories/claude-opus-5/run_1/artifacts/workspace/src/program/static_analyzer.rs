/*
Copyright 2016 Google Inc. All rights reserved.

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

use crate::ast::{Expr, ExprRef, Identifier, LocalBind};
use crate::errors::StaticError;

type IdentifierSet = HashSet<Identifier>;

fn visit_next(
    node: &mut ExprRef,
    in_object: bool,
    vars: &IdentifierSet,
    free_vars: &mut IdentifierSet,
) -> Result<(), StaticError> {
    analyze_visit(node, in_object, vars)?;
    free_vars.extend(node.free_variables().iter().cloned());
    Ok(())
}

fn enter_local(
    binds: &mut [LocalBind],
    vars: &IdentifierSet,
    in_object: bool,
    free_vars: &mut IdentifierSet,
) -> Result<IdentifierSet, StaticError> {
    let mut new_vars = vars.clone();
    for bind in binds.iter() {
        new_vars.insert(bind.variable.clone());
    }
    // Binds in local can be mutually or even self recursive.
    for bind in binds.iter_mut() {
        visit_next(&mut bind.body, in_object, &new_vars, free_vars)?;
    }
    Ok(new_vars)
}

fn analyze_visit(
    node: &mut ExprRef,
    in_object: bool,
    vars: &IdentifierSet,
) -> Result<(), StaticError> {
    let mut free_vars = IdentifierSet::new();
    let node = Rc::make_mut(node);

    match node {
        Expr::Apply(node) => {
            visit_next(&mut node.target, in_object, vars, &mut free_vars)?;
            for arg in node.arguments.positional.iter_mut() {
                visit_next(&mut arg.expr, in_object, vars, &mut free_vars)?;
            }
            for arg in node.arguments.named.iter_mut() {
                visit_next(&mut arg.arg, in_object, vars, &mut free_vars)?;
            }
        }
        Expr::Array(node) => {
            for elem in node.elements.iter_mut() {
                visit_next(&mut elem.expr, in_object, vars, &mut free_vars)?;
            }
        }
        Expr::Binary(node) => {
            visit_next(&mut node.left, in_object, vars, &mut free_vars)?;
            visit_next(&mut node.right, in_object, vars, &mut free_vars)?;
        }
        Expr::Conditional(node) => {
            visit_next(&mut node.cond, in_object, vars, &mut free_vars)?;
            visit_next(&mut node.branch_true, in_object, vars, &mut free_vars)?;
            let branch_false = node
                .branch_false
                .as_mut()
                .expect("conditional without a false branch after desugaring");
            visit_next(branch_false, in_object, vars, &mut free_vars)?;
        }
        Expr::Error(node) => {
            visit_next(&mut node.expr, in_object, vars, &mut free_vars)?;
        }
        Expr::Function(node) => {
            let mut new_vars = vars.clone();
            for param in node.parameters.iter() {
                new_vars.insert(param.name.clone());
            }
            for param in node.parameters.iter_mut() {
                if let Some(default_arg) = &mut param.default_arg {
                    visit_next(default_arg, in_object, &new_vars, &mut free_vars)?;
                }
            }
            visit_next(&mut node.body, in_object, &new_vars, &mut free_vars)?;
            // Parameters are free inside the body, but not visible here or
            // outside.
            for param in node.parameters.iter() {
                free_vars.remove(&param.name);
            }
        }
        // Nothing to do here.
        Expr::Import(_) | Expr::ImportStr(_) | Expr::ImportBin(_) => {}
        Expr::InSuper(node) => {
            if !in_object {
                return Err(StaticError::new(
                    "Can't use super outside of an object.",
                    node.base.loc.clone(),
                ));
            }
            visit_next(&mut node.index, in_object, vars, &mut free_vars)?;
        }
        Expr::SuperIndex(node) => {
            if !in_object {
                return Err(StaticError::new(
                    "Can't use super outside of an object.",
                    node.base.loc.clone(),
                ));
            }
            let index = node
                .index
                .as_mut()
                .expect("super index without an index after desugaring");
            visit_next(index, in_object, vars, &mut free_vars)?;
        }
        Expr::Index(node) => {
            visit_next(&mut node.target, in_object, vars, &mut free_vars)?;
            let index = node
                .index
                .as_mut()
                .expect("index without an index after desugaring");
            visit_next(index, in_object, vars, &mut free_vars)?;
        }
        Expr::Local(node) => {
            let new_vars = enter_local(&mut node.binds, vars, in_object, &mut free_vars)?;
            visit_next(&mut node.body, in_object, &new_vars, &mut free_vars)?;

            // Any usage of newly created variables inside are considered free
            // but they are not here or outside.
            for bind in node.binds.iter() {
                free_vars.remove(&bind.variable);
            }
        }
        // Nothing to do here.
        Expr::LiteralBoolean(_)
        | Expr::LiteralNull(_)
        | Expr::LiteralNumber(_)
        | Expr::LiteralString(_) => {}
        Expr::DesugaredObject(node) => {
            let new_vars = enter_local(&mut node.locals, vars, true, &mut free_vars)?;
            for field in node.fields.iter_mut() {
                visit_next(&mut field.body, true, &new_vars, &mut free_vars)?;
            }
            for assert in node.asserts.iter_mut() {
                visit_next(assert, true, &new_vars, &mut free_vars)?;
            }

            // Object local vars are not free outside of the object.
            for bind in node.locals.iter() {
                free_vars.remove(&bind.variable);
            }

            // Field names are calculated *outside* of the object.
            for field in node.fields.iter_mut() {
                visit_next(&mut field.name, in_object, vars, &mut free_vars)?;
            }
        }
        Expr::SelfExpr(node) => {
            if !in_object {
                return Err(StaticError::new(
                    "Can't use self outside of an object.",
                    node.base.loc.clone(),
                ));
            }
        }
        Expr::Unary(node) => {
            visit_next(&mut node.expr, in_object, vars, &mut free_vars)?;
        }
        Expr::Var(node) => {
            if !vars.contains(&node.id) {
                return Err(StaticError::new(
                    format!("Unknown variable: {}", node.id),
                    node.base.loc.clone(),
                ));
            }
            free_vars.insert(node.id.clone());
        }
        other => unreachable!("unexpected node in static analysis: {:?}", other),
    }

    let mut ordered: Vec<Identifier> = free_vars.into_iter().collect();
    ordered.sort();
    node.base_mut().free_vars = ordered;
    Ok(())
}

/// Checks variable references (these could be checked statically in Jsonnet).
///
/// It enriches the AST with additional information about free variables in
/// every node, so it is necessary to always run it before executing the AST.
pub fn analyze(node: &mut ExprRef) -> Result<(), StaticError> {
    let mut vars = IdentifierSet::new();
    vars.insert(Rc::from("std"));
    vars.insert(Rc::from("$std"));
    analyze_visit(node, false, &vars)
}
