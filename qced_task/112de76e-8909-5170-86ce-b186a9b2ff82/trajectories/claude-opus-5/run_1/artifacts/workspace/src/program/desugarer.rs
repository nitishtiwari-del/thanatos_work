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

use std::rc::Rc;

use crate::ast::*;
use crate::errors::StaticError;
use crate::parser::string_unescape;

fn desugared_bop(op: BinaryOp) -> Option<&'static str> {
    match op {
        BinaryOp::Percent => Some("mod"),
        BinaryOp::In => Some("objectHasAll"),
        _ => None,
    }
}

fn make_str(s: &str) -> ExprRef {
    Rc::new(Expr::LiteralString(LiteralString {
        base: NodeBase::default(),
        value: s.to_string(),
        kind: LiteralStringKind::Double,
        block_indent: String::new(),
        block_term_indent: String::new(),
    }))
}

fn build_simple_index(obj: ExprRef, member: &str) -> ExprRef {
    Rc::new(Expr::Index(Index {
        base: NodeBase::default(),
        target: obj,
        index: Some(make_str(member)),
        right_bracket_fodder: Fodder::new(),
        left_bracket_fodder: Fodder::new(),
        id: None,
    }))
}

fn build_std_call(builtin_name: &str, loc: LocationRange, args: Vec<ExprRef>) -> ExprRef {
    let std = Rc::new(Expr::Var(Var {
        base: NodeBase::default(),
        id: Rc::from("$std"),
    }));
    let builtin = build_simple_index(std, builtin_name);
    let positional = args
        .into_iter()
        .map(|expr| CommaSeparatedExpr {
            expr,
            comma_fodder: Fodder::new(),
        })
        .collect();
    Rc::new(Expr::Apply(Apply {
        base: NodeBase::with_loc(loc),
        target: builtin,
        fodder_left: Fodder::new(),
        arguments: Arguments {
            positional,
            named: Vec::new(),
        },
        fodder_right: Fodder::new(),
        tail_strict_fodder: Fodder::new(),
        trailing_comma: false,
        tail_strict: false,
    }))
}

fn simple_lambda(body: ExprRef, param_name: Identifier) -> ExprRef {
    Rc::new(Expr::Function(Function {
        base: NodeBase::default(),
        paren_left_fodder: Fodder::new(),
        paren_right_fodder: Fodder::new(),
        body,
        parameters: vec![Parameter {
            name_fodder: Fodder::new(),
            name: param_name,
            comma_fodder: Fodder::new(),
            eq_fodder: Fodder::new(),
            default_arg: None,
            loc: LocationRange::default(),
        }],
        trailing_comma: false,
    }))
}

fn build_and(left: ExprRef, right: ExprRef) -> ExprRef {
    Rc::new(Expr::Binary(Binary {
        base: NodeBase::default(),
        op: BinaryOp::And,
        left,
        right,
        op_fodder: Fodder::new(),
    }))
}

fn null_literal() -> ExprRef {
    Rc::new(Expr::LiteralNull(LiteralNull {
        base: NodeBase::default(),
    }))
}

fn array_literal(elements: Vec<ExprRef>) -> ExprRef {
    Rc::new(Expr::Array(Array {
        base: NodeBase::default(),
        elements: elements
            .into_iter()
            .map(|expr| CommaSeparatedExpr {
                expr,
                comma_fodder: Fodder::new(),
            })
            .collect(),
        close_fodder: Fodder::new(),
        trailing_comma: false,
    }))
}

/// Turns the method of an object field, or the function sugar of a local bind,
/// into the function that becomes its body.
fn sugar_to_function(sugar: FunctionSugar, body: ExprRef) -> ExprRef {
    Rc::new(Expr::Function(Function {
        base: NodeBase {
            fodder: Fodder::new(),
            ctx: sugar.ctx,
            free_vars: Vec::new(),
            loc: sugar.loc,
        },
        paren_left_fodder: sugar.paren_left_fodder,
        paren_right_fodder: sugar.paren_right_fodder,
        body,
        parameters: sugar.parameters,
        trailing_comma: sugar.trailing_comma,
    }))
}

fn desugar_fields(
    base: NodeBase,
    fields: &mut [ObjectField],
    obj_level: usize,
) -> Result<DesugaredObject, StaticError> {
    for field in fields.iter_mut() {
        if let Some(method) = field.method.take() {
            let body = field.expr2.take().expect("method without a body");
            field.expr2 = Some(sugar_to_function(method, body));
            // Body of the function already desugared through expr2.
        }
    }

    let mut asserts: Vec<ExprRef> = Vec::new();
    let mut locals: Vec<LocalBind> = Vec::new();
    let mut desugared_fields: Vec<DesugaredObjectField> = Vec::new();

    for field in fields.iter_mut() {
        match field.kind {
            ObjectFieldKind::Assert => {
                let msg = match field.expr3.take() {
                    Some(msg) => msg,
                    None => make_str("Object assertion failed."),
                };
                let on_failure = Rc::new(Expr::Error(ErrorExpr {
                    base: NodeBase::with_loc(field.loc.clone()),
                    expr: msg,
                }));
                asserts.push(Rc::new(Expr::Conditional(Conditional {
                    base: NodeBase::with_loc(field.loc.clone()),
                    cond: field.expr2.take().expect("assert without a condition"),
                    // Ignored anyway.
                    branch_true: Rc::new(Expr::LiteralBoolean(LiteralBoolean {
                        base: NodeBase::default(),
                        value: true,
                    })),
                    branch_false: Some(on_failure),
                    then_fodder: Fodder::new(),
                    else_fodder: Fodder::new(),
                })));
            }
            ObjectFieldKind::FieldId => {
                desugared_fields.push(DesugaredObjectField {
                    hide: field.hide,
                    name: make_str(field.id.as_ref().expect("field without an id")),
                    body: field.expr2.take().expect("field without a body"),
                    plus_super: field.super_sugar,
                    loc: field.loc.clone(),
                });
            }

            ObjectFieldKind::FieldExpr | ObjectFieldKind::FieldStr => {
                desugared_fields.push(DesugaredObjectField {
                    hide: field.hide,
                    name: field.expr1.take().expect("field without a name"),
                    body: field.expr2.take().expect("field without a body"),
                    plus_super: field.super_sugar,
                    loc: field.loc.clone(),
                });
            }

            ObjectFieldKind::Local => {
                locals.push(LocalBind {
                    var_fodder: Fodder::new(),
                    variable: field.id.clone().expect("local without a name"),
                    // The body is shared with the field it came from; it gets
                    // copied if and when it is modified.
                    body: field.expr2.clone().expect("local without a body"),
                    eq_fodder: Fodder::new(),
                    close_fodder: Fodder::new(),
                    fun: None,
                    loc: field.loc.clone(),
                });
            }
        }
    }

    // Hidden variable to allow $ binding.
    if obj_level == 0 {
        locals.push(LocalBind {
            var_fodder: Fodder::new(),
            variable: Rc::from("$"),
            body: Rc::new(Expr::SelfExpr(SelfExpr {
                base: NodeBase::default(),
            })),
            eq_fodder: Fodder::new(),
            close_fodder: Fodder::new(),
            fun: None,
            loc: LocationRange::default(),
        });
    }

    // Desugar stuff inside.
    for assert in asserts.iter_mut() {
        desugar(assert, obj_level + 1)?;
    }
    desugar_local_binds(&mut locals, obj_level + 1)?;
    for field in desugared_fields.iter_mut() {
        desugar(&mut field.name, obj_level)?;
        desugar(&mut field.body, obj_level + 1)?;
    }

    Ok(DesugaredObject {
        base,
        asserts,
        locals,
        fields: desugared_fields,
    })
}

/// `inside` is assumed to be already desugared (and cannot be desugared
/// again).
fn desugar_for_spec(
    inside: ExprRef,
    loc: &LocationRange,
    for_spec: &mut ForSpec,
    obj_level: usize,
) -> Result<ExprRef, StaticError> {
    let body = if !for_spec.conditions.is_empty() {
        let mut cond = for_spec.conditions[0].expr.clone();
        for condition in for_spec.conditions[1..].iter() {
            cond = build_and(cond, condition.expr.clone());
        }
        desugar(&mut cond, obj_level)?;
        Rc::new(Expr::Conditional(Conditional {
            base: NodeBase::default(),
            cond,
            branch_true: inside,
            branch_false: Some(array_literal(Vec::new())),
            then_fodder: Fodder::new(),
            else_fodder: Fodder::new(),
        }))
    } else {
        inside
    };
    let function = simple_lambda(body, for_spec.var_name.clone());
    desugar(&mut for_spec.expr, obj_level)?;
    let current = build_std_call(
        "$flatMapArray",
        loc.clone(),
        vec![function, for_spec.expr.clone()],
    );
    match &mut for_spec.outer {
        None => Ok(current),
        Some(outer) => desugar_for_spec(current, loc, outer, obj_level),
    }
}

fn desugar_array_comp(comp: &mut ArrayComp, obj_level: usize) -> Result<ExprRef, StaticError> {
    desugar(&mut comp.body, obj_level)?;
    let loc = comp.base.loc.clone();
    desugar_for_spec(
        array_literal(vec![comp.body.clone()]),
        &loc,
        &mut comp.spec,
        obj_level,
    )
}

fn desugar_object_comp(comp: &mut ObjectComp, obj_level: usize) -> Result<ExprRef, StaticError> {
    let mut obj = desugar_fields(comp.base.clone(), &mut comp.fields, obj_level)?;

    // Magic merging which follows doesn't support object locals, so we need to
    // desugar them completely, i.e. put them inside the fields.  The locals can
    // be different for each field in a comprehension (unlike locals in
    // "normal" objects which have a fixed value), so it's not even too
    // wasteful.
    if !obj.locals.is_empty() {
        let locals = std::mem::take(&mut obj.locals);
        let field = &mut obj.fields[0];
        field.body = Rc::new(Expr::Local(Local {
            base: NodeBase::default(),
            body: field.body.clone(),
            binds: locals,
        }));
    }

    assert_eq!(
        obj.fields.len(),
        1,
        "wrong number of fields in object comprehension, it should have been caught during parsing"
    );

    let loc = comp.base.loc.clone();
    let desugared_array_comp = desugar_for_spec(
        array_literal(vec![Rc::new(Expr::DesugaredObject(obj))]),
        &loc,
        &mut comp.spec,
        obj_level,
    )?;

    Ok(build_std_call(
        "$objectFlatMerge",
        loc,
        vec![desugared_array_comp],
    ))
}

fn desugar_local_binds(binds: &mut [LocalBind], obj_level: usize) -> Result<(), StaticError> {
    for bind in binds.iter_mut() {
        if let Some(fun) = bind.fun.take() {
            *bind = LocalBind {
                var_fodder: Fodder::new(),
                variable: bind.variable.clone(),
                body: sugar_to_function(fun, bind.body.clone()),
                eq_fodder: Fodder::new(),
                close_fodder: Fodder::new(),
                fun: None,
                loc: LocationRange::default(),
            };
        }
        desugar(&mut bind.body, obj_level)?;
    }
    Ok(())
}

fn desugar_literal_string(lit: &mut LiteralString) -> Result<(), StaticError> {
    if lit.kind.fully_escaped() {
        lit.value = string_unescape(&lit.base.loc, &lit.value)?;
    }
    lit.kind = LiteralStringKind::Double;
    lit.block_indent = String::new();
    Ok(())
}

/// A node that replaces the one being desugared, and whether it has to be
/// desugared itself.
type Replacement = Option<(ExprRef, bool)>;

fn desugar(node: &mut ExprRef, obj_level: usize) -> Result<(), StaticError> {
    let mut replacement: Replacement = None;
    match Rc::make_mut(node) {
        Expr::Apply(node) => {
            desugar(&mut node.target, obj_level)?;
            for arg in node.arguments.positional.iter_mut() {
                desugar(&mut arg.expr, obj_level)?;
            }
            for arg in node.arguments.named.iter_mut() {
                desugar(&mut arg.arg, obj_level)?;
            }
        }

        Expr::ApplyBrace(node) => {
            desugar(&mut node.left, obj_level)?;
            desugar(&mut node.right, obj_level)?;
            replacement = Some((
                Rc::new(Expr::Binary(Binary {
                    base: node.base.clone(),
                    left: node.left.clone(),
                    op: BinaryOp::Plus,
                    right: node.right.clone(),
                    op_fodder: Fodder::new(),
                })),
                false,
            ));
        }

        Expr::Array(node) => {
            for element in node.elements.iter_mut() {
                desugar(&mut element.expr, obj_level)?;
            }
        }

        Expr::ArrayComp(node) => {
            replacement = Some((desugar_array_comp(node, obj_level)?, false));
        }

        Expr::Assert(node) => {
            let message = match node.message.take() {
                Some(message) => message,
                None => make_str("Assertion failed"),
            };
            replacement = Some((
                Rc::new(Expr::Conditional(Conditional {
                    base: NodeBase::default(),
                    cond: node.cond.clone(),
                    branch_true: node.rest.clone(),
                    branch_false: Some(Rc::new(Expr::Error(ErrorExpr {
                        base: NodeBase::with_loc(node.base.loc.clone()),
                        expr: message,
                    }))),
                    then_fodder: Fodder::new(),
                    else_fodder: Fodder::new(),
                })),
                true,
            ));
        }

        Expr::Binary(node) => {
            // Some operators get replaced by stdlib functions.
            if let Some(funcname) = desugared_bop(node.op) {
                let args = if node.op == BinaryOp::In {
                    // Reversed order of arguments.
                    vec![node.right.clone(), node.left.clone()]
                } else {
                    vec![node.left.clone(), node.right.clone()]
                };
                replacement = Some((build_std_call(funcname, node.base.loc.clone(), args), true));
            } else {
                desugar(&mut node.left, obj_level)?;
                desugar(&mut node.right, obj_level)?;
            }
        }

        Expr::Conditional(node) => {
            desugar(&mut node.cond, obj_level)?;
            desugar(&mut node.branch_true, obj_level)?;
            let mut branch_false = match node.branch_false.take() {
                Some(branch_false) => branch_false,
                None => null_literal(),
            };
            desugar(&mut branch_false, obj_level)?;
            node.branch_false = Some(branch_false);
        }

        Expr::Dollar(node) => {
            if obj_level == 0 {
                return Err(StaticError::new(
                    "No top-level object found.",
                    node.base.loc.clone(),
                ));
            }
            replacement = Some((
                Rc::new(Expr::Var(Var {
                    base: node.base.clone(),
                    id: Rc::from("$"),
                })),
                false,
            ));
        }

        Expr::Error(node) => {
            desugar(&mut node.expr, obj_level)?;
        }

        Expr::Function(node) => {
            for param in node.parameters.iter_mut() {
                if let Some(default_arg) = &mut param.default_arg {
                    desugar(default_arg, obj_level)?;
                }
            }
            desugar(&mut node.body, obj_level)?;
        }

        Expr::Import(node) => desugar_literal_string(&mut node.file)?,
        Expr::ImportStr(node) => desugar_literal_string(&mut node.file)?,
        Expr::ImportBin(node) => desugar_literal_string(&mut node.file)?,

        Expr::Index(node) => {
            desugar(&mut node.target, obj_level)?;
            if let Some(id) = node.id.take() {
                assert!(node.index.is_none(), "node with both id and index");
                node.index = Some(make_str(&id));
            }
            let mut index = node.index.take().expect("index without an index");
            desugar(&mut index, obj_level)?;
            node.index = Some(index);
        }

        Expr::Slice(node) => {
            let args = vec![
                node.target.clone(),
                node.begin_index.clone().unwrap_or_else(null_literal),
                node.end_index.clone().unwrap_or_else(null_literal),
                node.step.clone().unwrap_or_else(null_literal),
            ];
            replacement = Some((build_std_call("slice", node.base.loc.clone(), args), true));
        }

        Expr::Local(node) => {
            desugar_local_binds(&mut node.binds, obj_level)?;
            desugar(&mut node.body, obj_level)?;
        }

        // Nothing to do.
        Expr::LiteralBoolean(_) | Expr::LiteralNull(_) | Expr::LiteralNumber(_) => {}

        Expr::LiteralString(node) => desugar_literal_string(node)?,

        Expr::Object(node) => {
            let base = node.base.clone();
            replacement = Some((
                Rc::new(Expr::DesugaredObject(desugar_fields(
                    base,
                    &mut node.fields,
                    obj_level,
                )?)),
                false,
            ));
        }

        // Desugaring something multiple times is a bad idea.
        // All functions here should desugar nodes in one go.
        Expr::DesugaredObject(_) => unreachable!("desugaring desugared object"),

        Expr::ObjectComp(node) => {
            replacement = Some((desugar_object_comp(node, obj_level)?, false));
        }

        Expr::Parens(node) => {
            replacement = Some((node.inner.clone(), true));
        }

        // Nothing to do.
        Expr::SelfExpr(_) => {}

        Expr::SuperIndex(node) => {
            if let Some(id) = node.id.take() {
                node.index = Some(Rc::new(Expr::LiteralString(LiteralString {
                    base: NodeBase::default(),
                    value: id.to_string(),
                    kind: LiteralStringKind::Single,
                    block_indent: String::new(),
                    block_term_indent: String::new(),
                })));
            }
            let mut index = node.index.take().expect("super index without an index");
            desugar(&mut index, obj_level)?;
            node.index = Some(index);
        }

        Expr::InSuper(node) => {
            desugar(&mut node.index, obj_level)?;
        }

        Expr::Unary(node) => {
            desugar(&mut node.expr, obj_level)?;
        }

        // Nothing to do.
        Expr::Var(_) => {}

        Expr::MakeArrayElement(_) => unreachable!("desugaring a runtime-only node"),
    }

    if let Some((replacement, desugar_again)) = replacement {
        *node = replacement;
        if desugar_again {
            desugar(node, obj_level)?;
        }
    }

    Ok(())
}

/// Desugars Jsonnet expressions to reduce the number of constructs the rest of
/// the implementation needs to understand.
///
/// Note that despite the name, desugaring is not idempotent.  String literals
/// have their escape codes translated to low-level characters during
/// desugaring.
///
/// Desugaring should happen immediately after parsing, i.e. before static
/// analysis and execution.  Temporary variables introduced here are prefixed
/// with `$` to ensure they do not clash with variables used in user code.
pub fn desugar_ast(node: &mut ExprRef) -> Result<(), StaticError> {
    desugar(node, 0)
}
