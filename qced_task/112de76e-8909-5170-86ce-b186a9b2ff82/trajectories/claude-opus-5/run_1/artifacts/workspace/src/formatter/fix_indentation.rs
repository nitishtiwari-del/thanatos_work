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

use std::rc::Rc;

use crate::ast::*;
use crate::formatter::Options;

/// Changes the indentation of new line fodder so that it follows the nested
/// structure of the code.
pub struct FixIndentation {
    column: usize,
    options: Options,
}

/// The representation of the indentation level.
///
/// The field `line_up` is what is generally used to indent after a new line.
/// The field `base` is used to help derive a new indent when the indentation
/// level increases.  `line_up` is generally > `base`.
///
/// In the following case (where spaces are replaced with underscores):
///
/// ```text
/// ____foobar(1,
/// ___________2)
/// ```
///
/// At the AST representing the 2, the indent has base == 4 and line_up == 11.
#[derive(Clone, Copy)]
struct Indent {
    base: usize,
    line_up: usize,
}

impl FixIndentation {
    pub fn new(options: Options) -> FixIndentation {
        FixIndentation { column: 0, options }
    }

    /// Sets the indentation values within the fodder elements.  The last one
    /// gets a special indentation value, all the others are set to the same
    /// thing.
    fn set_indents(&self, fodder: &mut Fodder, all_but_last_indent: usize, last_indent: usize) {
        // First count how many there are.
        let count = fodder
            .iter()
            .filter(|f| f.kind != FodderKind::Interstitial)
            .count();
        // Now set the indents.
        let mut i = 0;
        for f in fodder.iter_mut() {
            if f.kind != FodderKind::Interstitial {
                if i + 1 < count {
                    f.indent = all_but_last_indent;
                } else {
                    f.indent = last_indent;
                }
                i += 1;
            }
        }
    }

    /// Sets the indentation on the fodder elements and adjusts the column
    /// counter as if it was printed.
    ///
    /// To understand fodder, crowded and separate_token, see the
    /// documentation of the unparser's fill.
    ///
    /// `all_but_last_indent` is the new indentation value for all but the
    /// final fodder element, `last_indent` is the one for the final element.
    fn fill_last(
        &mut self,
        fodder: &mut Fodder,
        crowded: bool,
        separate_token: bool,
        all_but_last_indent: usize,
        last_indent: usize,
    ) {
        self.set_indents(fodder, all_but_last_indent, last_indent);

        // A model of the unparser's fill that just keeps track of the column
        // counter.
        let mut crowded = crowded;
        for fod in fodder.iter() {
            match fod.kind {
                FodderKind::Paragraph => {
                    self.column = fod.indent;
                    crowded = false;
                }

                FodderKind::LineEnd => {
                    self.column = fod.indent;
                    crowded = false;
                }

                FodderKind::Interstitial => {
                    if crowded {
                        self.column += 1;
                    }
                    self.column += fod.comment[0].len();
                    crowded = true;
                }
            }
        }
        if separate_token && crowded {
            self.column += 1;
        }
    }

    /// Like `fill_last` but where the final and prior fodder get the same
    /// indent.
    fn fill(&mut self, fodder: &mut Fodder, crowded: bool, separate_token: bool, indent: usize) {
        self.fill_last(fodder, crowded, separate_token, indent, indent);
    }

    /// Calculates the indentation of sub-expressions.
    ///
    /// If the first sub-expression is on the same line as the current node,
    /// then subsequent ones will be lined up, otherwise subsequent ones will
    /// be on the next line indented by the configured amount.
    fn new_indent(&self, first_fodder: &Fodder, old: Indent, line_up: usize) -> Indent {
        if first_fodder.is_empty() || first_fodder[0].kind == FodderKind::Interstitial {
            return Indent {
                base: old.base,
                line_up,
            };
        }
        // Reset.
        Indent {
            base: old.base + self.options.indent,
            line_up: old.base + self.options.indent,
        }
    }

    /// Calculates the indentation of sub-expressions.
    ///
    /// If the first sub-expression is on the same line as the current node,
    /// then subsequent ones will be lined up and further indentations in their
    /// sub-expressions will be based from this column.
    fn new_indent_strong(&self, first_fodder: &Fodder, old: Indent, line_up: usize) -> Indent {
        if first_fodder.is_empty() || first_fodder[0].kind == FodderKind::Interstitial {
            return Indent {
                base: line_up,
                line_up,
            };
        }
        // Reset.
        Indent {
            base: old.base + self.options.indent,
            line_up: old.base + self.options.indent,
        }
    }

    /// Calculates the indentation of sub-expressions.
    ///
    /// If the first sub-expression is on the same line as the current node,
    /// then subsequent ones will be lined up, otherwise subsequent ones will
    /// be on the next line with no additional indent.
    fn align(&self, first_fodder: &Fodder, old: Indent, line_up: usize) -> Indent {
        if first_fodder.is_empty() || first_fodder[0].kind == FodderKind::Interstitial {
            return Indent {
                base: old.base,
                line_up,
            };
        }
        // Reset.
        old
    }

    /// Calculates the indentation of sub-expressions.
    ///
    /// If the first sub-expression is on the same line as the current node,
    /// then subsequent ones will be lined up and further indentations in their
    /// sub-expressions will be based from this column.  Otherwise, subsequent
    /// ones will be on the next line with no additional indent.
    fn align_strong(&self, first_fodder: &Fodder, old: Indent, line_up: usize) -> Indent {
        if first_fodder.is_empty() || first_fodder[0].kind == FodderKind::Interstitial {
            return Indent {
                base: line_up,
                line_up,
            };
        }
        // Reset.
        old
    }

    /// Does the given fodder contain at least one new line?
    fn has_new_lines(&self, fodder: &Fodder) -> bool {
        fodder.iter().any(|f| f.kind != FodderKind::Interstitial)
    }

    /// Indents comprehension for-specs.
    fn specs(&mut self, spec: &mut ForSpec, curr_indent: Indent) {
        if let Some(outer) = &mut spec.outer {
            self.specs(outer, curr_indent);
        }
        self.fill(&mut spec.for_fodder, true, true, curr_indent.line_up);
        self.column += 3; // for
        self.fill(&mut spec.var_fodder, true, true, curr_indent.line_up);
        self.column += spec.var_name.len();
        self.fill(&mut spec.in_fodder, true, true, curr_indent.line_up);
        self.column += 2; // in
        let new_indent = self.new_indent(open_fodder(&spec.expr), curr_indent, self.column);
        self.visit(&mut spec.expr, new_indent, true);
        for index in 0..spec.conditions.len() {
            self.fill(
                &mut spec.conditions[index].if_fodder,
                true,
                true,
                curr_indent.line_up,
            );
            self.column += 2; // if
            let new_indent = self.new_indent(open_fodder(&spec.expr), curr_indent, self.column);
            // The original implementation indents the collection expression
            // again rather than the condition.
            self.visit(&mut spec.expr, new_indent, true);
        }
    }

    fn params(
        &mut self,
        fodder_l: &mut Fodder,
        params: &mut [Parameter],
        trailing_comma: bool,
        fodder_r: &mut Fodder,
        curr_indent: Indent,
    ) {
        self.fill(fodder_l, false, false, curr_indent.line_up);
        self.column += 1; // (
        let first_inside = match params.first() {
            Some(param) => param.name_fodder.clone(),
            None => fodder_r.clone(),
        };
        let new_indent = self.new_indent(&first_inside, curr_indent, self.column);
        let mut first = true;
        for param in params.iter_mut() {
            if !first {
                self.column += 1; // ','
            }
            self.fill(&mut param.name_fodder, !first, true, new_indent.line_up);
            self.column += param.name.len();
            if let Some(default_arg) = &mut param.default_arg {
                self.fill(&mut param.eq_fodder, false, false, new_indent.line_up);
                // Default arg, no spacing: x=e
                self.column += 1;
                self.visit(default_arg, new_indent, false);
            }
            self.fill(&mut param.comma_fodder, false, false, new_indent.line_up);
            first = false;
        }
        if trailing_comma {
            self.column += 1;
        }
        self.fill_last(
            fodder_r,
            false,
            false,
            new_indent.line_up,
            curr_indent.line_up,
        );
        self.column += 1; // )
    }

    fn field_params(&mut self, field: &mut ObjectField, curr_indent: Indent) {
        if let Some(method) = &mut field.method {
            let mut fodder_l = std::mem::take(&mut method.paren_left_fodder);
            let mut params = std::mem::take(&mut method.parameters);
            let mut fodder_r = std::mem::take(&mut method.paren_right_fodder);
            let trailing_comma = method.trailing_comma;
            self.params(
                &mut fodder_l,
                &mut params,
                trailing_comma,
                &mut fodder_r,
                curr_indent,
            );
            if let Some(method) = &mut field.method {
                method.paren_left_fodder = fodder_l;
                method.parameters = params;
                method.paren_right_fodder = fodder_r;
            }
        }
    }

    /// Indents fields within an object.
    ///
    /// `curr_indent` is the indent of the first field and `crowded` is whether
    /// the first field is crowded (see the unparser's fill).
    fn fields(&mut self, fields: &mut [ObjectField], curr_indent: Indent, crowded: bool) {
        let new_indent = curr_indent.line_up;
        for (i, field) in fields.iter_mut().enumerate() {
            if i > 0 {
                self.column += 1; // ','
            }

            match field.kind {
                ObjectFieldKind::Local => {
                    self.fill(
                        &mut field.fodder1,
                        i > 0 || crowded,
                        true,
                        curr_indent.line_up,
                    );
                    self.column += 5; // local
                    self.fill(&mut field.fodder2, true, true, curr_indent.line_up);
                    self.column += field.id.as_ref().expect("local field has an id").len();
                    self.field_params(field, curr_indent);
                    self.fill(&mut field.op_fodder, true, true, curr_indent.line_up);
                    self.column += 1; // =
                    let expr2 = field.expr2.as_mut().expect("local field has a body");
                    let new_indent2 = self.new_indent(open_fodder(expr2), curr_indent, self.column);
                    self.visit(expr2, new_indent2, true);
                }

                ObjectFieldKind::FieldId => {
                    self.fill(&mut field.fodder1, i > 0 || crowded, true, new_indent);
                    self.column += field.id.as_ref().expect("field has an id").len();
                    self.unparse_field_remainder(field, curr_indent, new_indent);
                }

                ObjectFieldKind::FieldStr => {
                    let expr1 = field.expr1.as_mut().expect("field has a name");
                    self.visit(expr1, curr_indent, i > 0 || crowded);
                    self.unparse_field_remainder(field, curr_indent, new_indent);
                }

                ObjectFieldKind::FieldExpr => {
                    self.fill(&mut field.fodder1, i > 0 || crowded, true, new_indent);
                    self.column += 1; // [
                    let expr1 = field.expr1.as_mut().expect("field has a name");
                    self.visit(expr1, curr_indent, false);
                    self.fill(&mut field.fodder2, false, false, new_indent);
                    self.column += 1; // ]
                    self.unparse_field_remainder(field, curr_indent, new_indent);
                }

                ObjectFieldKind::Assert => {
                    self.fill(&mut field.fodder1, i > 0 || crowded, true, new_indent);
                    self.column += 6; // assert
                    let expr2 = field.expr2.as_mut().expect("assert has a condition");
                    // + 1 for the space after the assert
                    let new_indent2 =
                        self.new_indent(open_fodder(expr2), curr_indent, self.column + 1);
                    self.visit(expr2, curr_indent, true);
                    if field.expr3.is_some() {
                        self.fill(&mut field.op_fodder, true, true, new_indent2.line_up);
                        self.column += 1; // ":"
                        let expr3 = field.expr3.as_mut().expect("assert has a message");
                        self.visit(expr3, new_indent2, true);
                    }
                }
            }
            self.fill(&mut field.comma_fodder, false, false, new_indent);
        }
    }

    /// The part of a field after its name, factored out so we don't repeat
    /// ourselves for the 3 kinds of basic field.
    fn unparse_field_remainder(
        &mut self,
        field: &mut ObjectField,
        curr_indent: Indent,
        new_indent: usize,
    ) {
        self.field_params(field, curr_indent);
        self.fill(&mut field.op_fodder, false, false, new_indent);
        if field.super_sugar {
            self.column += 1;
        }
        match field.hide {
            ObjectFieldHide::Inherit => self.column += 1,
            ObjectFieldHide::Hidden => self.column += 2,
            ObjectFieldHide::Visible => self.column += 3,
        }
        let expr2 = field.expr2.as_mut().expect("field has a body");
        let indent = self.new_indent(open_fodder(expr2), curr_indent, self.column);
        self.visit(expr2, indent, true);
    }

    /// Logic common to all nodes.
    fn visit(&mut self, expr: &mut ExprRef, curr_indent: Indent, crowded: bool) {
        let node = Rc::make_mut(expr);
        let separate_token = node.left_recursive().is_none();
        let mut fodder = std::mem::take(node.open_fodder_mut());
        self.fill(&mut fodder, crowded, separate_token, curr_indent.line_up);
        *node.open_fodder_mut() = fodder;

        match node {
            Expr::Apply(node) => {
                let init_fodder = open_fodder(&node.target).clone();
                let mut new_column = self.column;
                if crowded {
                    new_column += 1;
                }
                let new_indent = self.align(&init_fodder, curr_indent, new_column);
                self.visit(&mut node.target, new_indent, crowded);
                self.fill(&mut node.fodder_left, false, false, new_indent.line_up);
                self.column += 1; // (
                let mut first_fodder = node.fodder_right.clone();
                if let Some(arg) = node.arguments.named.first() {
                    first_fodder = arg.name_fodder.clone();
                }
                if let Some(arg) = node.arguments.positional.first() {
                    first_fodder = open_fodder(&arg.expr).clone();
                }
                let mut strong_indent = false;
                // Need to use strong indent if any of the arguments (except
                // the first) are preceded by newlines.
                let mut first = true;
                for arg in node.arguments.positional.iter() {
                    if first {
                        // Skip the first element.
                        first = false;
                        continue;
                    }
                    if self.has_new_lines(open_fodder(&arg.expr)) {
                        strong_indent = true;
                    }
                }
                for arg in node.arguments.named.iter() {
                    if first {
                        // Skip the first element.
                        first = false;
                        continue;
                    }
                    if self.has_new_lines(&arg.name_fodder) {
                        strong_indent = true;
                    }
                }
                let arg_indent = if strong_indent {
                    self.new_indent_strong(&first_fodder, curr_indent, self.column)
                } else {
                    self.new_indent(&first_fodder, curr_indent, self.column)
                };

                let mut first = true;
                for index in 0..node.arguments.positional.len() {
                    if !first {
                        self.column += 1; // ","
                    }
                    let space = !first;
                    let mut arg = node.arguments.positional[index].expr.clone();
                    self.visit(&mut arg, arg_indent, space);
                    node.arguments.positional[index].expr = arg;
                    self.fill(
                        &mut node.arguments.positional[index].comma_fodder,
                        false,
                        false,
                        arg_indent.line_up,
                    );
                    first = false;
                }
                for index in 0..node.arguments.named.len() {
                    if !first {
                        self.column += 1; // ","
                    }
                    let space = !first;
                    self.fill(
                        &mut node.arguments.named[index].name_fodder,
                        space,
                        false,
                        arg_indent.line_up,
                    );
                    self.column += node.arguments.named[index].name.len();
                    self.column += 1; // "="
                    let mut arg = node.arguments.named[index].arg.clone();
                    self.visit(&mut arg, arg_indent, false);
                    node.arguments.named[index].arg = arg;
                    self.fill(
                        &mut node.arguments.named[index].comma_fodder,
                        false,
                        false,
                        arg_indent.line_up,
                    );
                    first = false;
                }
                if node.trailing_comma {
                    self.column += 1; // ","
                }
                self.fill_last(
                    &mut node.fodder_right,
                    false,
                    false,
                    arg_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // )
                if node.tail_strict {
                    self.fill(&mut node.tail_strict_fodder, true, true, curr_indent.base);
                    self.column += 10; // tailstrict
                }
            }

            Expr::ApplyBrace(node) => {
                let init_fodder = open_fodder(&node.left).clone();
                let mut new_column = self.column;
                if crowded {
                    new_column += 1;
                }
                let new_indent = self.align(&init_fodder, curr_indent, new_column);
                self.visit(&mut node.left, new_indent, crowded);
                self.visit(&mut node.right, new_indent, true);
            }

            Expr::Array(node) => {
                self.column += 1; // '['
                                  // The first fodder element exists and is a newline.
                let first_fodder = match node.elements.first() {
                    Some(element) => open_fodder(&element.expr).clone(),
                    None => node.close_fodder.clone(),
                };
                let mut new_column = self.column;
                if self.options.pad_arrays {
                    new_column += 1;
                }
                let mut strong_indent = false;
                // Need to use strong indent if there are not newlines before
                // any of the sub-expressions.
                for (index, el) in node.elements.iter().enumerate() {
                    if index == 0 {
                        continue;
                    }
                    if self.has_new_lines(open_fodder(&el.expr)) {
                        strong_indent = true;
                    }
                }

                let new_indent = if strong_indent {
                    self.new_indent_strong(&first_fodder, curr_indent, new_column)
                } else {
                    self.new_indent(&first_fodder, curr_indent, new_column)
                };

                for index in 0..node.elements.len() {
                    if index > 0 {
                        self.column += 1;
                    }
                    let mut el = node.elements[index].expr.clone();
                    self.visit(&mut el, new_indent, index > 0 || self.options.pad_arrays);
                    node.elements[index].expr = el;
                    self.fill(
                        &mut node.elements[index].comma_fodder,
                        false,
                        false,
                        new_indent.line_up,
                    );
                }
                if node.trailing_comma {
                    self.column += 1;
                }

                // Handle penultimate newlines from the close fodder if there
                // are any.
                let crowded = !node.elements.is_empty();
                let pad_arrays = self.options.pad_arrays;
                self.fill_last(
                    &mut node.close_fodder,
                    crowded,
                    pad_arrays,
                    new_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // ']'
            }

            Expr::ArrayComp(node) => {
                self.column += 1; // [
                let mut new_column = self.column;
                if self.options.pad_arrays {
                    new_column += 1;
                }
                let new_indent = self.new_indent(open_fodder(&node.body), curr_indent, new_column);
                let pad_arrays = self.options.pad_arrays;
                self.visit(&mut node.body, new_indent, pad_arrays);
                self.fill(
                    &mut node.trailing_comma_fodder,
                    false,
                    false,
                    new_indent.line_up,
                );
                if node.trailing_comma {
                    self.column += 1; // ','
                }
                self.specs(&mut node.spec, new_indent);
                self.fill_last(
                    &mut node.close_fodder,
                    true,
                    pad_arrays,
                    new_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // ]
            }

            Expr::Assert(node) => {
                self.column += 6; // assert
                                  // + 1 for the space after the assert
                let new_indent =
                    self.new_indent(open_fodder(&node.cond), curr_indent, self.column + 1);
                self.visit(&mut node.cond, new_indent, true);
                if let Some(message) = &mut node.message {
                    self.fill(&mut node.colon_fodder, true, true, new_indent.line_up);
                    self.column += 1; // ":"
                    self.visit(message, new_indent, true);
                }
                self.fill(&mut node.semicolon_fodder, false, false, new_indent.line_up);
                self.column += 1; // ";"
                self.visit(&mut node.rest, curr_indent, true);
            }

            Expr::Binary(node) => {
                let first_fodder = open_fodder(&node.left).clone();
                // Need to use strong indent in the case of
                //
                //     A
                //     + B
                //
                // or
                //
                //     A +
                //     B
                let mut inner_column = self.column;
                if crowded {
                    inner_column += 1;
                }
                let new_indent = if self.has_new_lines(&node.op_fodder)
                    || self.has_new_lines(open_fodder(&node.right))
                {
                    self.align_strong(&first_fodder, curr_indent, inner_column)
                } else {
                    self.align(&first_fodder, curr_indent, inner_column)
                };
                self.visit(&mut node.left, new_indent, crowded);
                self.fill(&mut node.op_fodder, true, true, new_indent.line_up);
                self.column += node.op.as_str().len();
                // Don't calculate a new indent for here, because we like being
                // able to do:
                //
                //     true &&
                //     true &&
                //     true
                self.visit(&mut node.right, new_indent, true);
            }

            Expr::Conditional(node) => {
                self.column += 2; // if
                let cond_indent =
                    self.new_indent(open_fodder(&node.cond), curr_indent, self.column + 1);
                self.visit(&mut node.cond, cond_indent, true);
                self.fill(&mut node.then_fodder, true, true, curr_indent.base);
                self.column += 4; // then
                let true_indent =
                    self.new_indent(open_fodder(&node.branch_true), curr_indent, self.column + 1);
                self.visit(&mut node.branch_true, true_indent, true);
                if let Some(branch_false) = &mut node.branch_false {
                    self.fill(&mut node.else_fodder, true, true, curr_indent.base);
                    self.column += 4; // else
                    let false_indent =
                        self.new_indent(open_fodder(branch_false), curr_indent, self.column + 1);
                    self.visit(branch_false, false_indent, true);
                }
            }

            Expr::Dollar(_) => {
                self.column += 1; // $
            }

            Expr::Error(node) => {
                self.column += 5; // error
                let new_indent =
                    self.new_indent(open_fodder(&node.expr), curr_indent, self.column + 1);
                self.visit(&mut node.expr, new_indent, true);
            }

            Expr::Function(node) => {
                self.column += 8; // function
                let trailing_comma = node.trailing_comma;
                let mut fodder_l = std::mem::take(&mut node.paren_left_fodder);
                let mut params = std::mem::take(&mut node.parameters);
                let mut fodder_r = std::mem::take(&mut node.paren_right_fodder);
                self.params(
                    &mut fodder_l,
                    &mut params,
                    trailing_comma,
                    &mut fodder_r,
                    curr_indent,
                );
                node.paren_left_fodder = fodder_l;
                node.parameters = params;
                node.paren_right_fodder = fodder_r;
                let new_indent =
                    self.new_indent(open_fodder(&node.body), curr_indent, self.column + 1);
                self.visit(&mut node.body, new_indent, true);
            }

            Expr::Import(node) => {
                self.column += 6; // import
                self.visit_file(&mut node.file, curr_indent);
            }

            Expr::ImportStr(node) => {
                self.column += 9; // importstr
                self.visit_file(&mut node.file, curr_indent);
            }

            Expr::ImportBin(node) => {
                self.column += 9; // importbin
                self.visit_file(&mut node.file, curr_indent);
            }

            Expr::InSuper(node) => {
                self.visit(&mut node.index, curr_indent, crowded);
                self.fill(&mut node.in_fodder, true, true, curr_indent.line_up);
                self.column += 2; // in
                self.fill(&mut node.super_fodder, true, true, curr_indent.line_up);
                self.column += 5; // super
            }

            Expr::Index(node) => {
                self.visit(&mut node.target, curr_indent, crowded);
                // Can also be the fodder before a '.'.
                self.fill(
                    &mut node.left_bracket_fodder,
                    false,
                    false,
                    curr_indent.line_up,
                );
                match &node.id {
                    Some(id) => {
                        self.column += 1; // "."
                        let new_indent =
                            self.new_indent(&node.right_bracket_fodder, curr_indent, self.column);
                        // Can also be the fodder before the id.
                        let id_len = id.len();
                        self.fill(
                            &mut node.right_bracket_fodder,
                            false,
                            false,
                            new_indent.line_up,
                        );
                        self.column += id_len;
                    }
                    None => {
                        self.column += 1; // "["
                        let index = node.index.as_mut().expect("index has an index");
                        let new_indent =
                            self.new_indent(open_fodder(index), curr_indent, self.column);
                        self.visit(index, new_indent, false);
                        self.fill_last(
                            &mut node.right_bracket_fodder,
                            false,
                            false,
                            new_indent.line_up,
                            curr_indent.base,
                        );
                        self.column += 1; // "]"
                    }
                }
            }

            Expr::Slice(node) => {
                self.visit(&mut node.target, curr_indent, crowded);
                self.fill(
                    &mut node.left_bracket_fodder,
                    false,
                    false,
                    curr_indent.line_up,
                );
                self.column += 1; // "["
                let mut new_indent = Indent {
                    base: curr_indent.base,
                    line_up: curr_indent.line_up,
                };
                if node.begin_index.is_some() {
                    let begin_index = node.begin_index.as_mut().expect("slice has a begin index");
                    new_indent =
                        self.new_indent(open_fodder(begin_index), curr_indent, self.column);
                    self.visit(begin_index, new_indent, false);
                }
                if node.end_index.is_some() {
                    new_indent = self.new_indent(&node.end_colon_fodder, curr_indent, self.column);
                    self.fill(&mut node.end_colon_fodder, false, false, new_indent.line_up);
                    self.column += 1; // ":"
                    let end_index = node.end_index.as_mut().expect("slice has an end index");
                    self.visit(end_index, new_indent, false);
                }
                if node.step.is_some() {
                    if node.end_index.is_none() {
                        new_indent =
                            self.new_indent(&node.end_colon_fodder, curr_indent, self.column);
                        self.fill(&mut node.end_colon_fodder, false, false, new_indent.line_up);
                        self.column += 1; // ":"
                    }
                    self.fill(
                        &mut node.step_colon_fodder,
                        false,
                        false,
                        new_indent.line_up,
                    );
                    self.column += 1; // ":"
                    let step = node.step.as_mut().expect("slice has a step");
                    self.visit(step, new_indent, false);
                }
                if node.begin_index.is_none() && node.end_index.is_none() && node.step.is_none() {
                    new_indent = self.new_indent(&node.end_colon_fodder, curr_indent, self.column);
                    self.fill(&mut node.end_colon_fodder, false, false, new_indent.line_up);
                    self.column += 1; // ":"
                }
                self.column += 1; // "]"
            }

            Expr::Local(node) => {
                self.column += 5; // local
                assert!(!node.binds.is_empty(), "not enough binds in local");
                let mut first = true;
                let new_indent =
                    self.new_indent(&node.binds[0].var_fodder, curr_indent, self.column + 1);
                for index in 0..node.binds.len() {
                    if !first {
                        self.column += 1; // ','
                    }
                    first = false;
                    self.fill(
                        &mut node.binds[index].var_fodder,
                        true,
                        true,
                        new_indent.line_up,
                    );
                    self.column += node.binds[index].variable.len();
                    if node.binds[index].fun.is_some() {
                        let mut fun = node.binds[index]
                            .fun
                            .take()
                            .expect("bind has a function sugar");
                        let trailing_comma = fun.trailing_comma;
                        self.params(
                            &mut fun.paren_left_fodder,
                            &mut fun.parameters,
                            trailing_comma,
                            &mut fun.paren_right_fodder,
                            new_indent,
                        );
                        node.binds[index].fun = Some(fun);
                    }
                    self.fill(
                        &mut node.binds[index].eq_fodder,
                        true,
                        true,
                        new_indent.line_up,
                    );
                    self.column += 1; // '='
                    let mut body = node.binds[index].body.clone();
                    let new_indent2 =
                        self.new_indent(open_fodder(&body), new_indent, self.column + 1);
                    self.visit(&mut body, new_indent2, true);
                    node.binds[index].body = body;
                    self.fill_last(
                        &mut node.binds[index].close_fodder,
                        false,
                        false,
                        new_indent2.line_up,
                        curr_indent.base,
                    );
                }
                self.column += 1; // ';'
                self.visit(&mut node.body, curr_indent, true);
            }

            Expr::LiteralBoolean(node) => {
                if node.value {
                    self.column += 4;
                } else {
                    self.column += 5;
                }
            }

            Expr::LiteralNumber(node) => {
                self.column += node.original_string.len();
            }

            Expr::LiteralString(node) => match node.kind {
                LiteralStringKind::Double | LiteralStringKind::Single => {
                    // Include the quotes.
                    self.column += 2 + node.value.len();
                }
                LiteralStringKind::Block => {
                    node.block_indent = " ".repeat(curr_indent.base + self.options.indent);
                    node.block_term_indent = " ".repeat(curr_indent.base);
                    self.column = curr_indent.base; // block_term_indent
                                                    // Always "|||" (never "|||-" because we're only accounting
                                                    // for the block end).
                    self.column += 3;
                }
                LiteralStringKind::VerbatimSingle => {
                    // Include the @, start and end quotes.
                    self.column += 3;
                    for c in node.value.chars() {
                        if c == '\'' {
                            self.column += 2;
                        } else {
                            self.column += 1;
                        }
                    }
                }
                LiteralStringKind::VerbatimDouble => {
                    // Include the @, start and end quotes.
                    self.column += 3;
                    for c in node.value.chars() {
                        if c == '"' {
                            self.column += 2;
                        } else {
                            self.column += 1;
                        }
                    }
                }
            },

            Expr::LiteralNull(_) => {
                self.column += 4; // null
            }

            Expr::Object(node) => {
                self.column += 1; // '{'
                let first_fodder = match node.fields.first() {
                    None => node.close_fodder.clone(),
                    Some(field) => {
                        if field.kind == ObjectFieldKind::FieldStr {
                            open_fodder(field.expr1.as_ref().expect("field has a name")).clone()
                        } else {
                            field.fodder1.clone()
                        }
                    }
                };
                let mut new_column = self.column;
                if self.options.pad_objects {
                    new_column += 1;
                }
                let new_indent = self.new_indent(&first_fodder, curr_indent, new_column);
                let pad_objects = self.options.pad_objects;
                let mut fields = std::mem::take(&mut node.fields);
                self.fields(&mut fields, new_indent, pad_objects);
                node.fields = fields;
                if node.trailing_comma {
                    self.column += 1;
                }
                let crowded = !node.fields.is_empty();
                self.fill_last(
                    &mut node.close_fodder,
                    crowded,
                    pad_objects,
                    new_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // '}'
            }

            Expr::ObjectComp(node) => {
                self.column += 1; // '{'
                let first_fodder = match node.fields.first() {
                    None => node.close_fodder.clone(),
                    Some(field) => {
                        if field.kind == ObjectFieldKind::FieldStr {
                            open_fodder(field.expr1.as_ref().expect("field has a name")).clone()
                        } else {
                            field.fodder1.clone()
                        }
                    }
                };
                let mut new_column = self.column;
                if self.options.pad_objects {
                    new_column += 1;
                }
                let new_indent = self.new_indent(&first_fodder, curr_indent, new_column);
                let pad_objects = self.options.pad_objects;

                let mut fields = std::mem::take(&mut node.fields);
                self.fields(&mut fields, new_indent, pad_objects);
                node.fields = fields;
                if node.trailing_comma {
                    self.column += 1; // ','
                }
                self.specs(&mut node.spec, new_indent);
                self.fill_last(
                    &mut node.close_fodder,
                    true,
                    pad_objects,
                    new_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // '}'
            }

            Expr::Parens(node) => {
                self.column += 1; // (
                let new_indent =
                    self.new_indent_strong(open_fodder(&node.inner), curr_indent, self.column);
                self.visit(&mut node.inner, new_indent, false);
                self.fill_last(
                    &mut node.close_fodder,
                    false,
                    false,
                    new_indent.line_up,
                    curr_indent.base,
                );
                self.column += 1; // )
            }

            Expr::SelfExpr(_) => {
                self.column += 4; // self
            }

            Expr::SuperIndex(node) => {
                self.column += 5; // super
                self.fill(&mut node.dot_fodder, false, false, curr_indent.line_up);
                match &node.id {
                    Some(id) => {
                        self.column += 1; // ".";
                        let new_indent = self.new_indent(&node.id_fodder, curr_indent, self.column);
                        let id_len = id.len();
                        self.fill(&mut node.id_fodder, false, false, new_indent.line_up);
                        self.column += id_len;
                    }
                    None => {
                        self.column += 1; // "[";
                        let index = node.index.as_mut().expect("super index has an index");
                        let new_indent =
                            self.new_indent(open_fodder(index), curr_indent, self.column);
                        self.visit(index, new_indent, false);
                        self.fill_last(
                            &mut node.id_fodder,
                            false,
                            false,
                            new_indent.line_up,
                            curr_indent.base,
                        );
                        self.column += 1; // "]";
                    }
                }
            }

            Expr::Unary(node) => {
                self.column += node.op.as_str().len();
                let new_indent = self.new_indent(open_fodder(&node.expr), curr_indent, self.column);
                let left_is_dollar = matches!(node.expr.left_recursive_deep(), Expr::Dollar(_));
                self.visit(&mut node.expr, new_indent, left_is_dollar);
            }

            Expr::Var(node) => {
                self.column += node.id.len();
            }

            // These nodes only exist after desugaring, which the formatter
            // never does.
            Expr::DesugaredObject(_) | Expr::MakeArrayElement(_) => {}
        }
    }

    fn visit_file(&mut self, file: &mut LiteralString, curr_indent: Indent) {
        let mut node = Rc::new(Expr::LiteralString(file.clone()));
        let new_indent = self.new_indent(&file.base.fodder, curr_indent, self.column + 1);
        self.visit(&mut node, new_indent, true);
        if let Expr::LiteralString(lit) = &*node {
            *file = lit.clone();
        }
    }

    /// Corrects the whole file including the final fodder.
    pub fn visit_whole_file(&mut self, body: &mut ExprRef, final_fodder: &mut Fodder) {
        self.visit(
            body,
            Indent {
                base: 0,
                line_up: 0,
            },
            false,
        );
        self.set_indents(final_fodder, 0, 0);
    }
}
