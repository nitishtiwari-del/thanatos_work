/*
Copyright 2017 Google Inc. All rights reserved.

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

use std::rc::Rc;

use crate::ast::{Expr, ExprRef, ForSpec, ObjectField};

pub const ANONYMOUS: &str = "anonymous";

fn function_context(func_name: &str) -> Rc<str> {
    Rc::from(format!("function <{}>", func_name))
}

fn object_context(obj_name: &str) -> Rc<str> {
    Rc::from(format!("object <{}>", obj_name))
}

/// Adds context to the fields of an object that are evaluated inside of it.
fn add_context_in_object_field(field: &mut ObjectField, obj_context: &Rc<str>) {
    match &mut field.method {
        Some(method) => {
            // The method is a function node, which is evaluated in the object
            // while its body is evaluated in the function.
            method.ctx = Some(obj_context.clone());
            let fun_context = function_context(ANONYMOUS);
            if let Some(expr) = &mut field.expr2 {
                add_context(expr, &fun_context, ANONYMOUS);
            }
            for param in method.parameters.iter_mut() {
                if let Some(default_arg) = &mut param.default_arg {
                    add_context(default_arg, &fun_context, ANONYMOUS);
                }
            }
        }
        None => {
            if let Some(expr) = &mut field.expr2 {
                add_context(expr, obj_context, ANONYMOUS);
            }
            if let Some(expr) = &mut field.expr3 {
                add_context(expr, obj_context, ANONYMOUS);
            }
        }
    }
}

/// Adds context to the expressions of a comprehension specification, which are
/// evaluated outside of the comprehension body.
fn add_context_spec(spec: &mut ForSpec, context: &Rc<str>) {
    add_context(&mut spec.expr, context, ANONYMOUS);
    for cond in spec.conditions.iter_mut() {
        add_context(&mut cond.expr, context, ANONYMOUS);
    }
    if let Some(outer) = &mut spec.outer {
        add_context_spec(outer, context);
    }
}

/// Adds context to a node and its whole subtree.
///
/// `context` is the surrounding context of a node (e.g. a function it's in).
///
/// `bind` is a name that the node is bound to, i.e. if node is a local bind
/// body then bind is its name.  For nodes that are not bound to variables
/// `anonymous` should be passed.  For example in `local x = 2 + 2; x` the bind
/// for the binary node `2 + 2` is "x" and for every other node, including its
/// children, it is anonymous.
pub fn add_context(node: &mut ExprRef, context: &Rc<str>, bind: &str) {
    let node = Rc::make_mut(node);
    node.base_mut().ctx = Some(context.clone());

    match node {
        Expr::Function(func) => {
            let fun_context = function_context(bind);
            add_context(&mut func.body, &fun_context, ANONYMOUS);
            for param in func.parameters.iter_mut() {
                if let Some(default_arg) = &mut param.default_arg {
                    // Default arguments have the same context as the function
                    // body.
                    add_context(default_arg, &fun_context, ANONYMOUS);
                }
            }
        }

        Expr::Object(obj) => {
            for field in obj.fields.iter_mut() {
                if let Some(expr1) = &mut field.expr1 {
                    // This actually is evaluated outside of the object.
                    add_context(expr1, context, ANONYMOUS);
                }
            }
            let obj_context = object_context(bind);
            for field in obj.fields.iter_mut() {
                add_context_in_object_field(field, &obj_context);
            }
        }

        Expr::ObjectComp(obj) => {
            for field in obj.fields.iter_mut() {
                if let Some(expr1) = &mut field.expr1 {
                    add_context(expr1, context, ANONYMOUS);
                }
            }
            add_context_spec(&mut obj.spec, context);
            let obj_context = object_context(bind);
            for field in obj.fields.iter_mut() {
                add_context_in_object_field(field, &obj_context);
            }
        }

        Expr::Local(local) => {
            for local_bind in local.binds.iter_mut() {
                let variable = local_bind.variable.clone();
                let named_thunk_context: Rc<str> =
                    Rc::from(format!("thunk <{}> from <{}>", variable, context));
                match &mut local_bind.fun {
                    Some(fun) => {
                        // The function node itself is the thunk, its body is
                        // evaluated in the function.
                        fun.ctx = Some(named_thunk_context);
                        let fun_context = function_context(&variable);
                        add_context(&mut local_bind.body, &fun_context, ANONYMOUS);
                        for param in local_bind.fun.as_mut().unwrap().parameters.iter_mut() {
                            if let Some(default_arg) = &mut param.default_arg {
                                add_context(default_arg, &fun_context, ANONYMOUS);
                            }
                        }
                    }
                    None => {
                        add_context(&mut local_bind.body, &named_thunk_context, &variable);
                    }
                }
            }
            add_context(&mut local.body, context, bind);
        }

        other => {
            let thunk_context: Rc<str> = Rc::from(format!("thunk from <{}>", context));
            // Direct children are evaluated in the same context and
            // environment as their parent, thunked children capture the
            // environment from the parent.
            match other {
                Expr::Apply(node) => {
                    add_context(&mut node.target, context, ANONYMOUS);
                    for arg in node.arguments.positional.iter_mut() {
                        add_context(&mut arg.expr, &thunk_context, ANONYMOUS);
                    }
                    for arg in node.arguments.named.iter_mut() {
                        add_context(&mut arg.arg, &thunk_context, ANONYMOUS);
                    }
                }
                Expr::ApplyBrace(node) => {
                    add_context(&mut node.left, context, ANONYMOUS);
                    add_context(&mut node.right, context, ANONYMOUS);
                }
                Expr::Array(node) => {
                    for elem in node.elements.iter_mut() {
                        add_context(&mut elem.expr, &thunk_context, ANONYMOUS);
                    }
                }
                Expr::ArrayComp(node) => {
                    add_context_spec(&mut node.spec, context);
                    add_context(&mut node.body, &thunk_context, ANONYMOUS);
                }
                Expr::Assert(node) => {
                    add_context(&mut node.cond, context, ANONYMOUS);
                    if let Some(message) = &mut node.message {
                        add_context(message, context, ANONYMOUS);
                    }
                    add_context(&mut node.rest, context, ANONYMOUS);
                }
                Expr::Binary(node) => {
                    add_context(&mut node.left, context, ANONYMOUS);
                    add_context(&mut node.right, context, ANONYMOUS);
                }
                Expr::Conditional(node) => {
                    add_context(&mut node.cond, context, ANONYMOUS);
                    add_context(&mut node.branch_true, context, ANONYMOUS);
                    if let Some(branch_false) = &mut node.branch_false {
                        add_context(branch_false, context, ANONYMOUS);
                    }
                }
                Expr::Error(node) => {
                    add_context(&mut node.expr, context, ANONYMOUS);
                }
                Expr::Index(node) => {
                    if node.id.is_none() {
                        add_context(&mut node.target, context, ANONYMOUS);
                        if let Some(index) = &mut node.index {
                            add_context(index, context, ANONYMOUS);
                        }
                    }
                }
                Expr::InSuper(node) => {
                    add_context(&mut node.index, context, ANONYMOUS);
                }
                Expr::Parens(node) => {
                    add_context(&mut node.inner, context, ANONYMOUS);
                }
                Expr::Slice(node) => {
                    add_context(&mut node.target, context, ANONYMOUS);
                    if let Some(begin_index) = &mut node.begin_index {
                        add_context(begin_index, context, ANONYMOUS);
                    }
                    if let Some(end_index) = &mut node.end_index {
                        add_context(end_index, context, ANONYMOUS);
                    }
                }
                Expr::SuperIndex(node) => {
                    if node.id.is_none() {
                        if let Some(index) = &mut node.index {
                            add_context(index, context, ANONYMOUS);
                        }
                    }
                }
                Expr::Unary(node) => {
                    add_context(&mut node.expr, context, ANONYMOUS);
                }
                _ => {
                    // The remaining nodes have no children to descend into.
                }
            }
        }
    }
}
