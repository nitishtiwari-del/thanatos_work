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

//! The smaller formatter passes.

use std::rc::Rc;

use crate::ast::*;
use crate::formatter::pass::{
    base_index, base_object_field, base_parens, base_visit, AstPass, Context,
};
use crate::formatter::{CommentStyle, Options, StringStyle};
use crate::parser::{is_valid_identifier, string_escape, string_unescape};

/// Replaces `((e))` with `(e)`.
pub struct FixParens;

impl AstPass for FixParens {
    fn parens(&mut self, node: &mut Parens, ctx: Context) {
        let inner = node.inner.clone();
        if let Expr::Parens(inner_parens) = &*inner {
            let mut inner_fodder = inner_parens.base.fodder.clone();
            let mut inner_close_fodder = inner_parens.close_fodder.clone();
            node.inner = inner_parens.inner.clone();
            fodder_move_front(&mut node.base.fodder, &mut inner_fodder);
            fodder_move_front(&mut node.close_fodder, &mut inner_close_fodder);
        }
        base_parens(self, node, ctx);
    }
}

/// Replaces `e {}` with `e + {}`.
///
/// The context is used to determine the operator precedence of the context in
/// which an implicit plus is replaced with an explicit one, to decide whether
/// it is necessary to introduce parentheses.
///
/// Consider various cases:
///
/// ```text
///     {a:1} {b:2}  =>
///         No parens needed (context is top-level)
///     {a:1} {b:2}(42)  =>
///         Need parens. Context is an Apply, which binds tighter than operator +,
///         so {a:1}+{b:2}(42) without parens would have the wrong parse tree.
///     {a:1} {b:2}.a  =>
///         Need parens. Context is an Index operation, same as Apply.
///     {a:1} + {b:2} {c:3}  =>
///         Need parens. Context is Binary{+}, and we're on the right. If this was
///         formatted as {a:1} + {b:2} + {c:3} then it would parse differently
///         (because + is left-associative).
///     {a:1} {b:2} + {c:3}  =>
///         No parens! Context is Binary{+}, but we're on the left. Since plus is
///         left-associative anyway, {a:1} + {b:2} + {c:3} produces the same parse
///         tree without adding parens.
///     + 42 {b:2}  =>
///         Needs parens! The actual parse tree is (+ (implicit-plus 42 {b:2})),
///         so the ApplyBrace is in the context of a Unary{+}. Explicit plus
///         binds looser than unary plus so parens are needed to keep the same
///         parse tree.
///         The expression won't evaluate correctly (you can't add an object to
///         a number), but it still _parses_ so we need to format it correctly.
/// ```
///
/// Things to note here:
/// - Since this is formatting not evaluation, we need to cope with ASTs that
///   parsed but do not represent correct expressions (eg, syntactically correct
///   but otherwise nonsensical operations).
/// - Associativity matters; binary operations are left-associative so an
///   operation on the right may need parens even if it wouldn't if it were on
///   the left.
pub struct AddPlusObject;

const PLUS_PREC: Precedence = 6;

impl AstPass for AddPlusObject {
    fn visit(&mut self, node: &mut ExprRef, ctx: Context) {
        let apply_brace = match &**node {
            Expr::ApplyBrace(apply_brace) => Some(apply_brace.clone()),
            _ => None,
        };
        if let Some(apply_brace) = apply_brace {
            let mut binary = Binary {
                base: apply_brace.base.clone(),
                left: apply_brace.left.clone(),
                op: BinaryOp::Plus,
                right: apply_brace.right.clone(),
                op_fodder: Fodder::new(),
            };
            if ctx.plus_needs_parens {
                let base = NodeBase {
                    fodder: std::mem::take(&mut binary.base.fodder),
                    ctx: None,
                    free_vars: Vec::new(),
                    loc: binary.base.loc.clone(),
                };
                *node = Rc::new(Expr::Parens(Parens {
                    base,
                    inner: Rc::new(Expr::Binary(binary)),
                    close_fodder: Fodder::new(),
                }));
            } else {
                *node = Rc::new(Expr::Binary(binary));
            }
        }

        // Note we visit starting from the replacement node, we don't go
        // directly to its children.
        base_visit(self, node, Context::default());
    }

    fn apply(&mut self, node: &mut Apply, _ctx: Context) {
        // Apply binds tighter than a binary operation, so the target needs
        // parens.  The arguments are delimited, so they do not.
        self.visit(&mut node.target, Context::plus_needs_parens(true));
        self.arguments(
            &mut node.fodder_left,
            &mut node.arguments,
            &mut node.fodder_right,
            Context::default(),
        );
        if node.tail_strict {
            self.fodder(&mut node.tail_strict_fodder, Context::default());
        }
    }

    fn index(&mut self, node: &mut Index, _ctx: Context) {
        // Index binds tighter than a binary operation, so the target needs
        // parens.  The index is delimited, so it does not.
        self.visit(&mut node.target, Context::plus_needs_parens(true));
        self.fodder(&mut node.left_bracket_fodder, Context::default());
        if node.id.is_none() {
            if let Some(index) = &mut node.index {
                self.visit(index, Context::default());
            }
            self.fodder(&mut node.right_bracket_fodder, Context::default());
        }
    }

    fn in_super(&mut self, node: &mut InSuper, _ctx: Context) {
        // We can only be on the left, because the right hand side of `in
        // super` is always exactly `super`.
        let needs_parens = binary_op_precedence(BinaryOp::In) <= PLUS_PREC;
        self.visit(&mut node.index, Context::plus_needs_parens(needs_parens));
    }

    fn binary(&mut self, node: &mut Binary, _ctx: Context) {
        let op_prec = binary_op_precedence(node.op);
        self.visit(
            &mut node.left,
            Context::plus_needs_parens(op_prec < PLUS_PREC),
        );
        self.fodder(&mut node.op_fodder, Context::default());
        self.visit(
            &mut node.right,
            Context::plus_needs_parens(op_prec <= PLUS_PREC),
        );
    }

    fn unary(&mut self, node: &mut Unary, _ctx: Context) {
        let needs_parens = UNARY_PRECEDENCE < PLUS_PREC;
        self.visit(&mut node.expr, Context::plus_needs_parens(needs_parens));
    }
}

/// Replaces `e + { ... }` with an implicit plus in some situations.
pub struct RemovePlusObject;

impl AstPass for RemovePlusObject {
    fn visit(&mut self, node: &mut ExprRef, ctx: Context) {
        let replacement = match &**node {
            Expr::Binary(binary) => {
                // Could relax this to allow more ASTs on the LHS but this
                // seems OK for now.
                let left_is_var_or_index = matches!(&*binary.left, Expr::Var(_) | Expr::Index(_));
                match (&*binary.right, left_is_var_or_index, binary.op) {
                    (Expr::Object(rhs), true, BinaryOp::Plus) => {
                        let mut rhs = rhs.clone();
                        let mut op_fodder = binary.op_fodder.clone();
                        fodder_move_front(&mut rhs.base.fodder, &mut op_fodder);
                        Some(Expr::ApplyBrace(ApplyBrace {
                            base: binary.base.clone(),
                            left: binary.left.clone(),
                            right: Rc::new(Expr::Object(rhs)),
                        }))
                    }
                    _ => None,
                }
            }
            _ => None,
        };
        if let Some(replacement) = replacement {
            *node = Rc::new(replacement);
        }
        base_visit(self, node, ctx);
    }
}

/// Preserves fodder in the case of `arr[1::]` being formatted as `arr[1:]`.
pub struct NoRedundantSliceColon;

impl AstPass for NoRedundantSliceColon {
    fn slice(&mut self, slice: &mut Slice, ctx: Context) {
        if slice.step.is_none() && !slice.step_colon_fodder.is_empty() {
            let mut step_colon_fodder = std::mem::take(&mut slice.step_colon_fodder);
            fodder_move_front(&mut slice.right_bracket_fodder, &mut step_colon_fodder);
        }
        crate::formatter::pass::base_slice(self, slice, ctx);
    }
}

/// Ensures there are not too many blank lines in the code.
pub struct EnforceMaxBlankLines {
    pub options: Options,
}

impl AstPass for EnforceMaxBlankLines {
    fn fodder_element(&mut self, element: &mut FodderElement, _ctx: Context) {
        if element.kind != FodderKind::Interstitial && element.blanks > self.options.max_blank_lines
        {
            element.blanks = self.options.max_blank_lines;
        }
    }
}

/// Manages string literals.
pub struct EnforceStringStyle {
    pub options: Options,
}

impl AstPass for EnforceStringStyle {
    fn literal_string(&mut self, lit: &mut LiteralString, _ctx: Context) {
        if matches!(
            lit.kind,
            LiteralStringKind::Block
                | LiteralStringKind::VerbatimDouble
                | LiteralStringKind::VerbatimSingle
        ) {
            return;
        }

        let canonical = string_unescape(&lit.base.loc, &lit.value)
            .expect("badly formatted string, should have been caught in the lexer");
        let mut num_single = 0;
        let mut num_double = 0;
        for c in canonical.chars() {
            if c == '\'' {
                num_single += 1;
            }
            if c == '"' {
                num_double += 1;
            }
        }
        if num_single > 0 && num_double > 0 {
            // Don't change it.
            return;
        }
        let mut use_single = self.options.string_style == StringStyle::Single;

        if num_single > 0 {
            use_single = false;
        }
        if num_double > 0 {
            use_single = true;
        }

        // Change it.
        lit.value = string_escape(&canonical, use_single);
        lit.kind = if use_single {
            LiteralStringKind::Single
        } else {
            LiteralStringKind::Double
        };
    }
}

/// Ensures the comments are styled according to the configuration in the
/// options.
pub struct EnforceCommentStyle {
    pub options: Options,
    pub seen_first_fodder: bool,
}

impl AstPass for EnforceCommentStyle {
    fn fodder_element(&mut self, element: &mut FodderElement, _ctx: Context) {
        if element.kind != FodderKind::Interstitial {
            if element.comment.len() == 1 {
                let comment = &mut element.comment[0];
                if self.options.comment_style == CommentStyle::Hash && comment.starts_with('/') {
                    *comment = format!("#{}", &comment[2..]);
                }
                if self.options.comment_style == CommentStyle::Slash && comment.starts_with('#') {
                    if !self.seen_first_fodder && comment.starts_with("#!") {
                        return;
                    }
                    *comment = format!("//{}", &comment[1..]);
                }
            }
            self.seen_first_fodder = true;
        }
    }
}

/// Forces minimal syntax with field lookups and definitions.
pub struct PrettyFieldNames;

impl AstPass for PrettyFieldNames {
    fn index(&mut self, index: &mut Index, ctx: Context) {
        if let Some(index_expr) = &index.index {
            // Maybe we can use an id instead.
            if let Expr::LiteralString(lit) = &**index_expr {
                if is_valid_identifier(&lit.value) {
                    index.id = Some(Rc::from(lit.value.as_str()));
                    index.right_bracket_fodder = lit.base.fodder.clone();
                    index.index = None;
                }
            }
        }
        base_index(self, index, ctx);
    }

    fn object_field(&mut self, field: &mut ObjectField, ctx: Context) {
        if field.kind == ObjectFieldKind::FieldExpr {
            // First try ["foo"] -> "foo".
            if let Some(expr1) = &field.expr1 {
                if matches!(&**expr1, Expr::LiteralString(_)) {
                    field.kind = ObjectFieldKind::FieldStr;
                    let mut expr1 = expr1.clone();
                    let lit = match Rc::make_mut(&mut expr1) {
                        Expr::LiteralString(lit) => lit,
                        _ => unreachable!("field name is a literal string"),
                    };
                    fodder_move_front(&mut lit.base.fodder, &mut field.fodder1);
                    field.expr1 = Some(expr1);
                    match &mut field.method {
                        Some(method) => {
                            fodder_move_front(&mut method.paren_left_fodder, &mut field.fodder2)
                        }
                        None => fodder_move_front(&mut field.op_fodder, &mut field.fodder2),
                    }
                }
            }
        }
        if field.kind == ObjectFieldKind::FieldStr {
            // Then try "foo" -> foo.
            if let Some(expr1) = &field.expr1 {
                if let Expr::LiteralString(lit) = &**expr1 {
                    if is_valid_identifier(&lit.value) {
                        field.kind = ObjectFieldKind::FieldId;
                        field.id = Some(Rc::from(lit.value.as_str()));
                        field.fodder1 = lit.base.fodder.clone();
                        field.expr1 = None;
                    }
                }
            }
        }
        base_object_field(self, field, ctx);
    }
}

/// Removes all comments.
pub struct StripComments;

impl AstPass for StripComments {
    fn fodder(&mut self, fodder: &mut Fodder, _ctx: Context) {
        let mut new_fodder = Fodder::new();
        for el in fodder.iter() {
            if el.kind == FodderKind::LineEnd {
                let mut new_element = el.clone();
                new_element.comment = Vec::new();
                new_fodder.push(new_element);
            }
        }
        *fodder = new_fodder;
    }
}

/// Removes all comments and newlines.
pub struct StripEverything;

impl AstPass for StripEverything {
    fn fodder(&mut self, fodder: &mut Fodder, _ctx: Context) {
        fodder.clear();
    }
}

/// Removes everything but comments.
#[derive(Default)]
pub struct StripAllButComments {
    comments: Fodder,
}

impl AstPass for StripAllButComments {
    /// Remembers all the fodder.
    fn fodder(&mut self, fodder: &mut Fodder, _ctx: Context) {
        for el in fodder.iter() {
            if el.kind == FodderKind::Paragraph {
                self.comments.push(FodderElement::new(
                    FodderKind::Paragraph,
                    0,
                    0,
                    el.comment.clone(),
                ));
            } else if el.kind == FodderKind::Interstitial {
                self.comments.push(el.clone());
                self.comments
                    .push(FodderElement::new(FodderKind::LineEnd, 0, 0, Vec::new()));
            }
        }
        fodder.clear();
    }

    /// Replaces the entire file with the remembered comments.
    fn file(&mut self, node: &mut ExprRef, final_fodder: &mut Fodder) {
        crate::formatter::pass::base_file(self, node, final_fodder);
        *node = Rc::new(Expr::LiteralNull(LiteralNull {
            base: NodeBase {
                fodder: std::mem::take(&mut self.comments),
                ctx: None,
                free_vars: Vec::new(),
                loc: node.loc().clone(),
            },
        }));
        final_fodder.clear();
    }
}
