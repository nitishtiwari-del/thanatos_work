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

use crate::ast::*;
use crate::formatter::pass::{
    base_array, base_array_comp, base_object, base_object_comp, AstPass, Context,
};

fn contains_newline(fodder: &[FodderElement]) -> bool {
    fodder.iter().any(|f| f.kind != FodderKind::Interstitial)
}

/// Ensures trailing commas are present when a list is split over several
/// lines.
pub struct FixTrailingCommas;

impl FixTrailingCommas {
    fn fix_comma(
        &self,
        last_comma_fodder: &mut Fodder,
        trailing_comma: &mut bool,
        close_fodder: &mut Fodder,
    ) {
        let needs_comma = contains_newline(close_fodder) || contains_newline(last_comma_fodder);
        if *trailing_comma {
            if !needs_comma {
                // Remove it but keep the fodder.
                *trailing_comma = false;
                fodder_move_front(close_fodder, last_comma_fodder);
            } else if contains_newline(last_comma_fodder) {
                // The comma is needed but currently is separated by a newline.
                fodder_move_front(close_fodder, last_comma_fodder);
            }
        } else if needs_comma {
            // There was no comma, but there was a newline before the closing
            // token, so add a comma.
            *trailing_comma = true;
        }
    }

    fn remove_comma(
        &self,
        last_comma_fodder: &mut Fodder,
        trailing_comma: &mut bool,
        close_fodder: &mut Fodder,
    ) {
        if *trailing_comma {
            // Remove it but keep the fodder.
            *trailing_comma = false;
            fodder_move_front(close_fodder, last_comma_fodder);
        }
    }
}

impl AstPass for FixTrailingCommas {
    fn array(&mut self, node: &mut Array, ctx: Context) {
        if node.elements.is_empty() {
            // No comma present and none can be added.
            return;
        }
        let last = node.elements.len() - 1;
        self.fix_comma(
            &mut node.elements[last].comma_fodder,
            &mut node.trailing_comma,
            &mut node.close_fodder,
        );
        base_array(self, node, ctx);
    }

    fn array_comp(&mut self, node: &mut ArrayComp, ctx: Context) {
        self.remove_comma(
            &mut node.trailing_comma_fodder,
            &mut node.trailing_comma,
            &mut node.spec.for_fodder,
        );
        base_array_comp(self, node, ctx);
    }

    fn object(&mut self, node: &mut Object, ctx: Context) {
        if node.fields.is_empty() {
            // No comma present and none can be added.
            return;
        }
        let last = node.fields.len() - 1;
        self.fix_comma(
            &mut node.fields[last].comma_fodder,
            &mut node.trailing_comma,
            &mut node.close_fodder,
        );
        base_object(self, node, ctx);
    }

    fn object_comp(&mut self, node: &mut ObjectComp, ctx: Context) {
        let last = node.fields.len() - 1;
        self.remove_comma(
            &mut node.fields[last].comma_fodder,
            &mut node.trailing_comma,
            &mut node.spec.for_fodder,
        );
        base_object_comp(self, node, ctx);
    }
}
