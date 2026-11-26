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
use crate::formatter::pass::{
    base_arguments, base_array, base_array_comp, base_local, base_object, base_object_comp,
    base_parameters, base_parens, AstPass, Context,
};

/// Adds newlines inside complex structures (arrays, objects etc.).
///
/// The main principle is that a structure can either be:
/// * expanded and contain newlines in all the designated places
/// * unexpanded and contain newlines in none of the designated places
///
/// It only looks shallowly at the AST nodes, so there may be some newlines
/// deeper that don't affect expanding.  For example:
///
/// ```text
/// [{
///     'a': 'b',
///     'c': 'd',
/// }]
/// ```
///
/// The outer array can stay unexpanded, because there are no newlines between
/// the square brackets and the braces.
pub struct FixNewlines;

fn object_field_open_fodder(field: &mut ObjectField) -> &mut Fodder {
    if field.kind == ObjectFieldKind::FieldStr {
        // This can only ever be a string literal, so open_fodder_mut will
        // return without recursing.
        if let Some(expr1) = &mut field.expr1 {
            return open_fodder_mut(Rc::make_mut(expr1));
        }
    }
    &mut field.fodder1
}

fn object_field_newlines(field: &ObjectField) -> usize {
    if field.kind == ObjectFieldKind::FieldStr {
        if let Some(expr1) = &field.expr1 {
            return fodder_count_newlines(open_fodder(expr1));
        }
    }
    fodder_count_newlines(&field.fodder1)
}

fn should_expand_spec(spec: &ForSpec) -> bool {
    let mut should_expand = match &spec.outer {
        Some(outer) => should_expand_spec(outer),
        None => false,
    };
    if fodder_count_newlines(&spec.for_fodder) > 0 {
        should_expand = true;
    }
    for if_spec in spec.conditions.iter() {
        if fodder_count_newlines(&if_spec.if_fodder) > 0 {
            should_expand = true;
        }
    }
    should_expand
}

fn ensure_spec_expanded(spec: &mut ForSpec) {
    if let Some(outer) = &mut spec.outer {
        ensure_spec_expanded(outer);
    }
    fodder_ensure_clean_newline(&mut spec.for_fodder);
    for cond in spec.conditions.iter_mut() {
        fodder_ensure_clean_newline(&mut cond.if_fodder);
    }
}

impl AstPass for FixNewlines {
    fn array(&mut self, array: &mut Array, ctx: Context) {
        let mut should_expand = false;
        for element in array.elements.iter() {
            if fodder_count_newlines(open_fodder(&element.expr)) > 0 {
                should_expand = true;
            }
        }
        if fodder_count_newlines(&array.close_fodder) > 0 {
            should_expand = true;
        }
        if should_expand {
            for element in array.elements.iter_mut() {
                fodder_ensure_clean_newline(open_fodder_mut(Rc::make_mut(&mut element.expr)));
            }
            fodder_ensure_clean_newline(&mut array.close_fodder);
        }
        base_array(self, array, ctx);
    }

    fn object(&mut self, object: &mut Object, ctx: Context) {
        let mut should_expand = false;
        for field in object.fields.iter() {
            if object_field_newlines(field) > 0 {
                should_expand = true;
            }
        }
        if fodder_count_newlines(&object.close_fodder) > 0 {
            should_expand = true;
        }
        if should_expand {
            for field in object.fields.iter_mut() {
                fodder_ensure_clean_newline(object_field_open_fodder(field));
            }
            fodder_ensure_clean_newline(&mut object.close_fodder);
        }
        base_object(self, object, ctx);
    }

    fn local(&mut self, local: &mut Local, ctx: Context) {
        let mut should_expand = false;
        for bind in local.binds.iter() {
            if fodder_count_newlines(&bind.var_fodder) > 0 {
                should_expand = true;
            }
        }
        if should_expand {
            for (index, bind) in local.binds.iter_mut().enumerate() {
                if index > 0 {
                    fodder_ensure_clean_newline(&mut bind.var_fodder);
                }
            }
        }
        base_local(self, local, ctx);
    }

    fn array_comp(&mut self, array_comp: &mut ArrayComp, ctx: Context) {
        let mut should_expand = false;
        if fodder_count_newlines(open_fodder(&array_comp.body)) > 0 {
            should_expand = true;
        }
        if should_expand_spec(&array_comp.spec) {
            should_expand = true;
        }
        if fodder_count_newlines(&array_comp.close_fodder) > 0 {
            should_expand = true;
        }
        if should_expand {
            fodder_ensure_clean_newline(open_fodder_mut(Rc::make_mut(&mut array_comp.body)));
            ensure_spec_expanded(&mut array_comp.spec);
            fodder_ensure_clean_newline(&mut array_comp.close_fodder);
        }
        base_array_comp(self, array_comp, ctx);
    }

    fn object_comp(&mut self, object_comp: &mut ObjectComp, ctx: Context) {
        let mut should_expand = false;
        for field in object_comp.fields.iter() {
            if object_field_newlines(field) > 0 {
                should_expand = true;
            }
        }
        if should_expand_spec(&object_comp.spec) {
            should_expand = true;
        }
        if fodder_count_newlines(&object_comp.close_fodder) > 0 {
            should_expand = true;
        }
        if should_expand {
            for field in object_comp.fields.iter_mut() {
                fodder_ensure_clean_newline(object_field_open_fodder(field));
            }
            ensure_spec_expanded(&mut object_comp.spec);
            fodder_ensure_clean_newline(&mut object_comp.close_fodder);
        }
        base_object_comp(self, object_comp, ctx);
    }

    fn parens(&mut self, parens: &mut Parens, ctx: Context) {
        let mut should_expand = false;
        if fodder_count_newlines(open_fodder(&parens.inner)) > 0 {
            should_expand = true;
        }
        if fodder_count_newlines(&parens.close_fodder) > 0 {
            should_expand = true;
        }
        if should_expand {
            fodder_ensure_clean_newline(open_fodder_mut(Rc::make_mut(&mut parens.inner)));
            fodder_ensure_clean_newline(&mut parens.close_fodder);
        }
        base_parens(self, parens, ctx);
    }

    /// Handles parameters.
    ///
    /// Example:
    ///
    /// ```text
    /// f(1, 2,
    ///   3)
    /// ```
    ///
    /// Should be expanded to:
    ///
    /// ```text
    /// f(1,
    ///   2,
    ///   3)
    /// ```
    ///
    /// And:
    ///
    /// ```text
    /// foo(
    ///     1, 2, 3)
    /// ```
    ///
    /// Should be expanded to:
    ///
    /// ```text
    /// foo(
    ///     1, 2, 3
    /// )
    /// ```
    fn parameters(
        &mut self,
        left: &mut Fodder,
        params: &mut [Parameter],
        right: &mut Fodder,
        ctx: Context,
    ) {
        let mut should_expand_between = false;
        let mut should_expand_near_parens = false;
        let mut first = true;
        for param in params.iter() {
            if fodder_count_newlines(&param.name_fodder) > 0 {
                if first {
                    should_expand_near_parens = true;
                } else {
                    should_expand_between = true;
                }
            }
            first = false;
        }
        if fodder_count_newlines(right) > 0 {
            should_expand_near_parens = true;
        }
        let mut first = true;
        for param in params.iter_mut() {
            if (first && should_expand_near_parens) || (!first && should_expand_between) {
                fodder_ensure_clean_newline(&mut param.name_fodder);
            }
            first = false;
        }
        if should_expand_near_parens {
            fodder_ensure_clean_newline(right);
        }
        base_parameters(self, left, params, right, ctx);
    }

    /// Handles arguments, in the same way as parameters.
    fn arguments(
        &mut self,
        left: &mut Fodder,
        args: &mut Arguments,
        right: &mut Fodder,
        ctx: Context,
    ) {
        let mut should_expand_between = false;
        let mut should_expand_near_parens = false;
        let mut first = true;
        for arg in args.positional.iter() {
            if fodder_count_newlines(open_fodder(&arg.expr)) > 0 {
                if first {
                    should_expand_near_parens = true;
                } else {
                    should_expand_between = true;
                }
            }
            first = false;
        }
        for arg in args.named.iter() {
            if fodder_count_newlines(&arg.name_fodder) > 0 {
                if first {
                    should_expand_near_parens = true;
                } else {
                    should_expand_between = true;
                }
            }
            first = false;
        }
        if fodder_count_newlines(right) > 0 {
            should_expand_near_parens = true;
        }
        let mut first = true;
        for arg in args.positional.iter_mut() {
            if (first && should_expand_near_parens) || (!first && should_expand_between) {
                fodder_ensure_clean_newline(open_fodder_mut(Rc::make_mut(&mut arg.expr)));
            }
            first = false;
        }
        for arg in args.named.iter_mut() {
            if (first && should_expand_near_parens) || (!first && should_expand_between) {
                fodder_ensure_clean_newline(&mut arg.name_fodder);
            }
            first = false;
        }
        if should_expand_near_parens {
            fodder_ensure_clean_newline(right);
        }
        base_arguments(self, left, args, right, ctx);
    }
}
