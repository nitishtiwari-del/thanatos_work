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

//! A visitor framework for source code analysis and transformation.

use std::rc::Rc;

use crate::ast::*;

/// Context provided when visiting child expressions.
///
/// It describes what the parent of the visited node is, which is needed to
/// decide whether parentheses have to be introduced when an implicit plus is
/// made explicit.
#[derive(Clone, Copy, Debug, Default)]
pub struct Context {
    /// Whether an object addition in this position needs parentheses.
    pub plus_needs_parens: bool,
}

impl Context {
    pub fn plus_needs_parens(plus_needs_parens: bool) -> Context {
        Context { plus_needs_parens }
    }
}

/// A pass that transforms the AST in some way.
///
/// The default implementations traverse the tree, so that other passes can
/// extend them.
pub trait AstPass {
    /// Fodder elements cannot be descended into any further.
    fn fodder_element(&mut self, _element: &mut FodderElement, _ctx: Context) {}

    fn fodder(&mut self, fodder: &mut Fodder, ctx: Context) {
        base_fodder(self, fodder, ctx)
    }

    fn for_spec(&mut self, for_spec: &mut ForSpec, ctx: Context) {
        base_for_spec(self, for_spec, ctx)
    }

    fn parameters(
        &mut self,
        left: &mut Fodder,
        params: &mut [Parameter],
        right: &mut Fodder,
        ctx: Context,
    ) {
        base_parameters(self, left, params, right, ctx)
    }

    fn arguments(
        &mut self,
        left: &mut Fodder,
        args: &mut Arguments,
        right: &mut Fodder,
        ctx: Context,
    ) {
        base_arguments(self, left, args, right, ctx)
    }

    fn field_params(&mut self, field: &mut ObjectField, ctx: Context) {
        base_field_params(self, field, ctx)
    }

    fn object_field(&mut self, field: &mut ObjectField, ctx: Context) {
        base_object_field(self, field, ctx)
    }

    fn object_fields(&mut self, fields: &mut [ObjectField], ctx: Context) {
        base_object_fields(self, fields, ctx)
    }

    fn apply(&mut self, node: &mut Apply, ctx: Context) {
        base_apply(self, node, ctx)
    }

    fn apply_brace(&mut self, node: &mut ApplyBrace, ctx: Context) {
        base_apply_brace(self, node, ctx)
    }

    fn array(&mut self, node: &mut Array, ctx: Context) {
        base_array(self, node, ctx)
    }

    fn array_comp(&mut self, node: &mut ArrayComp, ctx: Context) {
        base_array_comp(self, node, ctx)
    }

    fn assert(&mut self, node: &mut Assert, ctx: Context) {
        base_assert(self, node, ctx)
    }

    fn binary(&mut self, node: &mut Binary, ctx: Context) {
        base_binary(self, node, ctx)
    }

    fn conditional(&mut self, node: &mut Conditional, ctx: Context) {
        base_conditional(self, node, ctx)
    }

    /// The dollar node cannot be descended into any further.
    fn dollar(&mut self, _node: &mut Dollar, _ctx: Context) {}

    fn error(&mut self, node: &mut ErrorExpr, ctx: Context) {
        base_error(self, node, ctx)
    }

    fn function(&mut self, node: &mut Function, ctx: Context) {
        base_function(self, node, ctx)
    }

    fn import(&mut self, node: &mut Import, ctx: Context) {
        base_import_file(self, &mut node.file, ctx)
    }

    fn import_str(&mut self, node: &mut ImportStr, ctx: Context) {
        base_import_file(self, &mut node.file, ctx)
    }

    fn import_bin(&mut self, node: &mut ImportBin, ctx: Context) {
        base_import_file(self, &mut node.file, ctx)
    }

    fn index(&mut self, node: &mut Index, ctx: Context) {
        base_index(self, node, ctx)
    }

    fn slice(&mut self, node: &mut Slice, ctx: Context) {
        base_slice(self, node, ctx)
    }

    fn local(&mut self, node: &mut Local, ctx: Context) {
        base_local(self, node, ctx)
    }

    /// Literal booleans cannot be descended into any further.
    fn literal_boolean(&mut self, _node: &mut LiteralBoolean, _ctx: Context) {}

    /// Literal nulls cannot be descended into any further.
    fn literal_null(&mut self, _node: &mut LiteralNull, _ctx: Context) {}

    /// Literal numbers cannot be descended into any further.
    fn literal_number(&mut self, _node: &mut LiteralNumber, _ctx: Context) {}

    /// Literal strings cannot be descended into any further.
    fn literal_string(&mut self, _node: &mut LiteralString, _ctx: Context) {}

    fn object(&mut self, node: &mut Object, ctx: Context) {
        base_object(self, node, ctx)
    }

    fn object_comp(&mut self, node: &mut ObjectComp, ctx: Context) {
        base_object_comp(self, node, ctx)
    }

    fn parens(&mut self, node: &mut Parens, ctx: Context) {
        base_parens(self, node, ctx)
    }

    /// The self node cannot be descended into any further.
    fn self_expr(&mut self, _node: &mut SelfExpr, _ctx: Context) {}

    fn super_index(&mut self, node: &mut SuperIndex, ctx: Context) {
        base_super_index(self, node, ctx)
    }

    fn in_super(&mut self, node: &mut InSuper, ctx: Context) {
        base_in_super(self, node, ctx)
    }

    fn unary(&mut self, node: &mut Unary, ctx: Context) {
        base_unary(self, node, ctx)
    }

    /// Variables cannot be descended into any further.
    fn var(&mut self, _node: &mut Var, _ctx: Context) {}

    fn visit(&mut self, node: &mut ExprRef, ctx: Context) {
        base_visit(self, node, ctx)
    }

    /// Processes a whole Jsonnet file.
    fn file(&mut self, node: &mut ExprRef, final_fodder: &mut Fodder) {
        base_file(self, node, final_fodder)
    }
}

/// Traverses fodder.
pub fn base_fodder<P: AstPass + ?Sized>(p: &mut P, fodder: &mut Fodder, ctx: Context) {
    for element in fodder.iter_mut() {
        p.fodder_element(element, ctx);
    }
}

/// Traverses a for specification.
pub fn base_for_spec<P: AstPass + ?Sized>(p: &mut P, for_spec: &mut ForSpec, ctx: Context) {
    if let Some(outer) = &mut for_spec.outer {
        p.for_spec(outer, ctx);
    }
    p.fodder(&mut for_spec.for_fodder, ctx);
    p.fodder(&mut for_spec.var_fodder, ctx);
    p.fodder(&mut for_spec.in_fodder, ctx);
    p.visit(&mut for_spec.expr, ctx);
    for cond in for_spec.conditions.iter_mut() {
        p.fodder(&mut cond.if_fodder, ctx);
        p.visit(&mut cond.expr, ctx);
    }
}

/// Traverses the list of parameters.
pub fn base_parameters<P: AstPass + ?Sized>(
    p: &mut P,
    left: &mut Fodder,
    params: &mut [Parameter],
    right: &mut Fodder,
    ctx: Context,
) {
    p.fodder(left, ctx);
    for param in params.iter_mut() {
        p.fodder(&mut param.name_fodder, ctx);
        if let Some(default_arg) = &mut param.default_arg {
            p.fodder(&mut param.eq_fodder, ctx);
            p.visit(default_arg, ctx);
        }
        p.fodder(&mut param.comma_fodder, ctx);
    }
    p.fodder(right, ctx);
}

/// Traverses the list of arguments.
pub fn base_arguments<P: AstPass + ?Sized>(
    p: &mut P,
    left: &mut Fodder,
    args: &mut Arguments,
    right: &mut Fodder,
    ctx: Context,
) {
    p.fodder(left, ctx);
    for arg in args.positional.iter_mut() {
        p.visit(&mut arg.expr, ctx);
        p.fodder(&mut arg.comma_fodder, ctx);
    }
    for arg in args.named.iter_mut() {
        p.fodder(&mut arg.name_fodder, ctx);
        p.fodder(&mut arg.eq_fodder, ctx);
        p.visit(&mut arg.arg, ctx);
        p.fodder(&mut arg.comma_fodder, ctx);
    }
    p.fodder(right, ctx);
}

/// Factored out of `object_field`.
pub fn base_field_params<P: AstPass + ?Sized>(p: &mut P, field: &mut ObjectField, ctx: Context) {
    if let Some(method) = &mut field.method {
        p.parameters(
            &mut method.paren_left_fodder,
            &mut method.parameters,
            &mut method.paren_right_fodder,
            ctx,
        );
    }
}

/// Traverses a single field.
pub fn base_object_field<P: AstPass + ?Sized>(p: &mut P, field: &mut ObjectField, ctx: Context) {
    match field.kind {
        ObjectFieldKind::Local => {
            p.fodder(&mut field.fodder1, ctx);
            p.fodder(&mut field.fodder2, ctx);
            p.field_params(field, ctx);
            p.fodder(&mut field.op_fodder, ctx);
            visit_field_expr(p, &mut field.expr2, ctx);
        }

        ObjectFieldKind::FieldId => {
            p.fodder(&mut field.fodder1, ctx);
            p.field_params(field, ctx);
            p.fodder(&mut field.op_fodder, ctx);
            visit_field_expr(p, &mut field.expr2, ctx);
        }

        ObjectFieldKind::FieldStr => {
            visit_field_expr(p, &mut field.expr1, ctx);
            p.field_params(field, ctx);
            p.fodder(&mut field.op_fodder, ctx);
            visit_field_expr(p, &mut field.expr2, ctx);
        }

        ObjectFieldKind::FieldExpr => {
            p.fodder(&mut field.fodder1, ctx);
            visit_field_expr(p, &mut field.expr1, ctx);
            p.fodder(&mut field.fodder2, ctx);
            p.field_params(field, ctx);
            p.fodder(&mut field.op_fodder, ctx);
            visit_field_expr(p, &mut field.expr2, ctx);
        }

        ObjectFieldKind::Assert => {
            p.fodder(&mut field.fodder1, ctx);
            visit_field_expr(p, &mut field.expr2, ctx);
            if field.expr3.is_some() {
                p.fodder(&mut field.op_fodder, ctx);
                visit_field_expr(p, &mut field.expr3, ctx);
            }
        }
    }

    p.fodder(&mut field.comma_fodder, ctx);
}

fn visit_field_expr<P: AstPass + ?Sized>(p: &mut P, expr: &mut Option<ExprRef>, ctx: Context) {
    if let Some(expr) = expr {
        p.visit(expr, ctx);
    }
}

/// Traverses object fields.
pub fn base_object_fields<P: AstPass + ?Sized>(
    p: &mut P,
    fields: &mut [ObjectField],
    ctx: Context,
) {
    for field in fields.iter_mut() {
        p.object_field(field, ctx);
    }
}

pub fn base_apply<P: AstPass + ?Sized>(p: &mut P, node: &mut Apply, ctx: Context) {
    p.visit(&mut node.target, ctx);
    p.arguments(
        &mut node.fodder_left,
        &mut node.arguments,
        &mut node.fodder_right,
        ctx,
    );
    if node.tail_strict {
        p.fodder(&mut node.tail_strict_fodder, ctx);
    }
}

pub fn base_apply_brace<P: AstPass + ?Sized>(p: &mut P, node: &mut ApplyBrace, ctx: Context) {
    p.visit(&mut node.left, ctx);
    p.visit(&mut node.right, ctx);
}

pub fn base_array<P: AstPass + ?Sized>(p: &mut P, node: &mut Array, ctx: Context) {
    for element in node.elements.iter_mut() {
        p.visit(&mut element.expr, ctx);
        p.fodder(&mut element.comma_fodder, ctx);
    }
    p.fodder(&mut node.close_fodder, ctx);
}

pub fn base_array_comp<P: AstPass + ?Sized>(p: &mut P, node: &mut ArrayComp, ctx: Context) {
    p.visit(&mut node.body, ctx);
    p.fodder(&mut node.trailing_comma_fodder, ctx);
    p.for_spec(&mut node.spec, ctx);
    p.fodder(&mut node.close_fodder, ctx);
}

pub fn base_assert<P: AstPass + ?Sized>(p: &mut P, node: &mut Assert, ctx: Context) {
    p.visit(&mut node.cond, ctx);
    if let Some(message) = &mut node.message {
        p.fodder(&mut node.colon_fodder, ctx);
        p.visit(message, ctx);
    }
    p.fodder(&mut node.semicolon_fodder, ctx);
    p.visit(&mut node.rest, ctx);
}

pub fn base_binary<P: AstPass + ?Sized>(p: &mut P, node: &mut Binary, ctx: Context) {
    p.visit(&mut node.left, ctx);
    p.fodder(&mut node.op_fodder, ctx);
    p.visit(&mut node.right, ctx);
}

pub fn base_conditional<P: AstPass + ?Sized>(p: &mut P, node: &mut Conditional, ctx: Context) {
    p.visit(&mut node.cond, ctx);
    p.fodder(&mut node.then_fodder, ctx);
    p.visit(&mut node.branch_true, ctx);
    if let Some(branch_false) = &mut node.branch_false {
        p.fodder(&mut node.else_fodder, ctx);
        p.visit(branch_false, ctx);
    }
}

pub fn base_error<P: AstPass + ?Sized>(p: &mut P, node: &mut ErrorExpr, ctx: Context) {
    p.visit(&mut node.expr, ctx);
}

pub fn base_function<P: AstPass + ?Sized>(p: &mut P, node: &mut Function, ctx: Context) {
    p.parameters(
        &mut node.paren_left_fodder,
        &mut node.parameters,
        &mut node.paren_right_fodder,
        ctx,
    );
    p.visit(&mut node.body, ctx);
}

pub fn base_import_file<P: AstPass + ?Sized>(p: &mut P, file: &mut LiteralString, ctx: Context) {
    let mut fodder = std::mem::take(&mut file.base.fodder);
    p.fodder(&mut fodder, ctx);
    file.base.fodder = fodder;
    p.literal_string(file, ctx);
}

pub fn base_index<P: AstPass + ?Sized>(p: &mut P, node: &mut Index, ctx: Context) {
    p.visit(&mut node.target, ctx);
    p.fodder(&mut node.left_bracket_fodder, ctx);
    if node.id.is_none() {
        if let Some(index) = &mut node.index {
            p.visit(index, ctx);
        }
        p.fodder(&mut node.right_bracket_fodder, ctx);
    }
}

pub fn base_in_super<P: AstPass + ?Sized>(p: &mut P, node: &mut InSuper, ctx: Context) {
    p.visit(&mut node.index, ctx);
}

pub fn base_local<P: AstPass + ?Sized>(p: &mut P, node: &mut Local, ctx: Context) {
    for bind in node.binds.iter_mut() {
        p.fodder(&mut bind.var_fodder, ctx);
        if let Some(fun) = &mut bind.fun {
            p.parameters(
                &mut fun.paren_left_fodder,
                &mut fun.parameters,
                &mut fun.paren_right_fodder,
                ctx,
            );
        }
        p.fodder(&mut bind.eq_fodder, ctx);
        p.visit(&mut bind.body, ctx);
        p.fodder(&mut bind.close_fodder, ctx);
    }
    p.visit(&mut node.body, ctx);
}

pub fn base_object<P: AstPass + ?Sized>(p: &mut P, node: &mut Object, ctx: Context) {
    p.object_fields(&mut node.fields, ctx);
    p.fodder(&mut node.close_fodder, ctx);
}

pub fn base_object_comp<P: AstPass + ?Sized>(p: &mut P, node: &mut ObjectComp, ctx: Context) {
    p.object_fields(&mut node.fields, ctx);
    p.for_spec(&mut node.spec, ctx);
    p.fodder(&mut node.close_fodder, ctx);
}

pub fn base_parens<P: AstPass + ?Sized>(p: &mut P, node: &mut Parens, ctx: Context) {
    p.visit(&mut node.inner, ctx);
    p.fodder(&mut node.close_fodder, ctx);
}

pub fn base_slice<P: AstPass + ?Sized>(p: &mut P, node: &mut Slice, ctx: Context) {
    p.visit(&mut node.target, ctx);
    p.fodder(&mut node.left_bracket_fodder, ctx);
    if let Some(begin_index) = &mut node.begin_index {
        p.visit(begin_index, ctx);
    }
    p.fodder(&mut node.end_colon_fodder, ctx);
    if let Some(end_index) = &mut node.end_index {
        p.visit(end_index, ctx);
    }
    p.fodder(&mut node.step_colon_fodder, ctx);
    if let Some(step) = &mut node.step {
        p.visit(step, ctx);
    }
    p.fodder(&mut node.right_bracket_fodder, ctx);
}

pub fn base_super_index<P: AstPass + ?Sized>(p: &mut P, node: &mut SuperIndex, ctx: Context) {
    p.fodder(&mut node.dot_fodder, ctx);
    if node.id.is_none() {
        if let Some(index) = &mut node.index {
            p.visit(index, ctx);
        }
    }
    p.fodder(&mut node.id_fodder, ctx);
}

pub fn base_unary<P: AstPass + ?Sized>(p: &mut P, node: &mut Unary, ctx: Context) {
    p.visit(&mut node.expr, ctx);
}

/// Traverses into an arbitrary node type.
pub fn base_visit<P: AstPass + ?Sized>(p: &mut P, node: &mut ExprRef, ctx: Context) {
    let expr = Rc::make_mut(node);

    let mut fodder = std::mem::take(expr.open_fodder_mut());
    p.fodder(&mut fodder, ctx);
    *expr.open_fodder_mut() = fodder;

    match expr {
        Expr::Apply(node) => p.apply(node, ctx),
        Expr::ApplyBrace(node) => p.apply_brace(node, ctx),
        Expr::Array(node) => p.array(node, ctx),
        Expr::ArrayComp(node) => p.array_comp(node, ctx),
        Expr::Assert(node) => p.assert(node, ctx),
        Expr::Binary(node) => p.binary(node, ctx),
        Expr::Conditional(node) => p.conditional(node, ctx),
        Expr::Dollar(node) => p.dollar(node, ctx),
        Expr::Error(node) => p.error(node, ctx),
        Expr::Function(node) => p.function(node, ctx),
        Expr::Import(node) => p.import(node, ctx),
        Expr::ImportStr(node) => p.import_str(node, ctx),
        Expr::ImportBin(node) => p.import_bin(node, ctx),
        Expr::Index(node) => p.index(node, ctx),
        Expr::InSuper(node) => p.in_super(node, ctx),
        Expr::LiteralBoolean(node) => p.literal_boolean(node, ctx),
        Expr::LiteralNull(node) => p.literal_null(node, ctx),
        Expr::LiteralNumber(node) => p.literal_number(node, ctx),
        Expr::LiteralString(node) => p.literal_string(node, ctx),
        Expr::Local(node) => p.local(node, ctx),
        Expr::Object(node) => p.object(node, ctx),
        Expr::ObjectComp(node) => p.object_comp(node, ctx),
        Expr::Parens(node) => p.parens(node, ctx),
        Expr::SelfExpr(node) => p.self_expr(node, ctx),
        Expr::Slice(node) => p.slice(node, ctx),
        Expr::SuperIndex(node) => p.super_index(node, ctx),
        Expr::Unary(node) => p.unary(node, ctx),
        Expr::Var(node) => p.var(node, ctx),
        // These nodes only exist after desugaring, which the formatter never
        // does.
        Expr::DesugaredObject(_) | Expr::MakeArrayElement(_) => {}
    }
}

/// Processes a whole Jsonnet file.
pub fn base_file<P: AstPass + ?Sized>(p: &mut P, node: &mut ExprRef, final_fodder: &mut Fodder) {
    let ctx = Context::default();
    p.visit(node, ctx);
    p.fodder(final_fodder, ctx);
}
