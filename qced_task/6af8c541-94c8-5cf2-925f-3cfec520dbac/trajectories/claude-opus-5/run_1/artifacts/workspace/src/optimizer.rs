//! The optimizer, a port of the `optimizer` package.

use std::rc::Rc;

use crate::ast::{is_boolean_operator, Node, NodeKind};
use crate::file::Error as FileError;
use crate::govalue::Value;
use crate::nature::Nature;
use crate::types::Type;
use crate::Config;

/// Applies all optimizations, in the order `optimizer.Optimize` does.
pub fn optimize(node: &mut Node, _config: &Config) -> Result<(), FileError> {
    node.walk(&mut in_array);
    for _ in 0..=1000 {
        let mut folder = Fold {
            applied: false,
            err: None,
        };
        node.walk(&mut |node| folder.visit(node));
        if let Some(err) = folder.err {
            return Err(err);
        }
        if !folder.applied {
            break;
        }
    }
    node.walk(&mut in_range);
    node.walk(&mut filter_map);
    node.walk(&mut filter_len);
    node.walk(&mut filter_last);
    node.walk(&mut filter_first);
    node.walk(&mut predicate_combination);
    node.walk(&mut sum_range);
    node.walk(&mut sum_array);
    node.walk(&mut sum_map);
    node.walk(&mut count_any);
    node.walk(&mut count_threshold);
    Ok(())
}

/// `optimizer.patchWithType`: the new node gets the type implied by its kind.
fn patch_with_type(node: &mut Node, kind: NodeKind) {
    let typ = match &kind {
        NodeKind::Bool(_) => Type::Bool,
        NodeKind::Integer(_) => Type::Int,
        NodeKind::Float(_) => Type::Float64,
        NodeKind::Str(_) => Type::Str,
        NodeKind::Constant(value) => value.go_type(),
        // A fresh binary node has no type yet, which Go reports as
        // `interface {}`.
        _ => Type::Any,
    };
    node.kind = kind;
    node.nature = Nature::from_type(typ);
}

/// `optimizer.patchCopyType`: the new node keeps the old node's type.
fn patch_copy_type(node: &mut Node, kind: NodeKind) {
    let typ = node.typ();
    node.kind = kind;
    node.nature = Nature::from_type(typ);
}

fn builtin_parts(node: &Node) -> Option<(&str, &Vec<Node>)> {
    match &node.kind {
        NodeKind::Builtin {
            name, arguments, ..
        } => Some((name, arguments)),
        _ => None,
    }
}

fn predicate_body(node: &Node) -> Option<&Node> {
    match &node.kind {
        NodeKind::Predicate(body) => Some(body),
        _ => None,
    }
}

// ---------------------------------------------------------------------------
// in_array
// ---------------------------------------------------------------------------

/// Turns `x in [...]` into a map lookup when the array holds only integers or
/// only strings.
fn in_array(node: &mut Node) {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &node.kind
    else {
        return;
    };
    if operator != "in" {
        return;
    }
    let NodeKind::Array(items) = &right.kind else {
        return;
    };
    if items.is_empty() {
        return;
    }

    let left_is_int = left.opt_type().map(|t| t == Type::Int) == Some(true);
    if left_is_int && items.iter().all(|item| item.as_integer().is_some()) {
        let keys: Vec<i64> = items.iter().filter_map(|item| item.as_integer()).collect();
        let constant = Node::new(
            NodeKind::Constant(Value::IntSet(Rc::new(keys))),
            right.location,
        );
        rebuild_in(node, constant);
        return;
    }
    if items.iter().all(|item| item.as_string().is_some()) {
        let keys: Vec<String> = items
            .iter()
            .filter_map(|item| item.as_string().map(|s| s.to_string()))
            .collect();
        let constant = Node::new(
            NodeKind::Constant(Value::StrSet(Rc::new(keys))),
            right.location,
        );
        rebuild_in(node, constant);
    }
}

fn rebuild_in(node: &mut Node, mut right: Node) {
    let NodeKind::Binary { operator, left, .. } = &node.kind else {
        return;
    };
    let operator = operator.clone();
    let left = left.clone();
    if let NodeKind::Constant(value) = &right.kind {
        right.nature = Nature::from_type(value.go_type());
    }
    patch_copy_type(
        node,
        NodeKind::Binary {
            operator,
            left,
            right: Box::new(right),
        },
    );
}

// ---------------------------------------------------------------------------
// fold
// ---------------------------------------------------------------------------

struct Fold {
    applied: bool,
    err: Option<FileError>,
}

impl Fold {
    fn patch(&mut self, node: &mut Node, kind: NodeKind) {
        self.applied = true;
        patch_with_type(node, kind);
    }

    fn patch_copy(&mut self, node: &mut Node, kind: NodeKind) {
        self.applied = true;
        patch_copy_type(node, kind);
    }

    fn visit(&mut self, node: &mut Node) {
        match &node.kind {
            NodeKind::Unary {
                operator,
                node: inner,
            } => {
                let kind = match operator.as_str() {
                    "-" => match (inner.as_integer(), inner.as_float()) {
                        (Some(v), _) => Some(NodeKind::Integer(-v)),
                        (_, Some(v)) => Some(NodeKind::Float(-v)),
                        _ => None,
                    },
                    "+" => match (inner.as_integer(), inner.as_float()) {
                        (Some(v), _) => Some(NodeKind::Integer(v)),
                        (_, Some(v)) => Some(NodeKind::Float(v)),
                        _ => None,
                    },
                    "!" | "not" => inner.as_bool().map(|v| NodeKind::Bool(!v)),
                    _ => None,
                };
                if let Some(kind) = kind {
                    self.patch(node, kind);
                }
            }
            NodeKind::Binary {
                operator,
                left,
                right,
            } => {
                let (operator, left, right) =
                    (operator.clone(), (**left).clone(), (**right).clone());
                self.fold_binary(node, operator, left, right)
            }
            NodeKind::Array(items) => {
                if items.is_empty() {
                    return;
                }
                let mut values = Vec::with_capacity(items.len());
                for item in items {
                    let value = match &item.kind {
                        NodeKind::Integer(v) => Value::Int(*v),
                        NodeKind::Float(v) => Value::Float(*v),
                        NodeKind::Str(v) => Value::string(v.clone()),
                        NodeKind::Bool(v) => Value::Bool(*v),
                        _ => return,
                    };
                    values.push(value);
                }
                self.patch(node, NodeKind::Constant(Value::array(values)));
            }
            NodeKind::Builtin {
                name, arguments, ..
            } if name == "filter" => {
                if arguments.len() != 2 {
                    return;
                }
                let Some(("filter", base_arguments)) = builtin_parts(&arguments[0]) else {
                    return;
                };
                if base_arguments.len() != 2 {
                    return;
                }
                let (Some(base_predicate), Some(predicate)) = (
                    predicate_body(&base_arguments[1]),
                    predicate_body(&arguments[1]),
                ) else {
                    return;
                };
                let combined = Node::new(
                    NodeKind::Predicate(Box::new(Node::new(
                        NodeKind::Binary {
                            operator: "&&".to_string(),
                            left: Box::new(base_predicate.clone()),
                            right: Box::new(predicate.clone()),
                        },
                        node.location,
                    ))),
                    node.location,
                );
                let kind = NodeKind::Builtin {
                    name: "filter".to_string(),
                    arguments: vec![base_arguments[0].clone(), combined],
                    throws: false,
                    map: None,
                    threshold: None,
                };
                self.patch_copy(node, kind);
            }
            _ => {}
        }
    }

    fn fold_binary(&mut self, node: &mut Node, operator: String, left: Node, right: Node) {
        match self.folded_binary(&operator, &left, &right, node.location) {
            Some(Folded::WithType(kind)) => self.patch(node, kind),
            Some(Folded::CopyType(kind)) => self.patch_copy(node, kind),
            Some(Folded::DivideByZero) => {
                self.err = Some(FileError::new(
                    node.location,
                    "integer divide by zero".to_string(),
                ));
            }
            None => {}
        }
    }

    /// The constant value of a binary operation on literals, if there is one.
    fn folded_binary(
        &self,
        operator: &str,
        left: &Node,
        right: &Node,
        location: crate::file::Location,
    ) -> Option<Folded> {
        let _ = location;
        let li = left.as_integer();
        let lf = left.as_float();
        let ri = right.as_integer();
        let rf = right.as_float();
        let floats = float_pair(li, lf, ri, rf);
        let integers = li.zip(ri);
        let strings = left.as_string().zip(right.as_string());
        let booleans = left.as_bool().zip(right.as_bool());

        let with_type = |kind| Some(Folded::WithType(kind));
        match operator {
            "+" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Integer(a.wrapping_add(b)));
                }
                if let Some((a, b)) = floats {
                    return with_type(NodeKind::Float(a + b));
                }
                strings.map(|(a, b)| Folded::WithType(NodeKind::Str(format!("{a}{b}"))))
            }
            "-" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Integer(a.wrapping_sub(b)));
                }
                floats.map(|(a, b)| Folded::WithType(NodeKind::Float(a - b)))
            }
            "*" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Integer(a.wrapping_mul(b)));
                }
                floats.map(|(a, b)| Folded::WithType(NodeKind::Float(a * b)))
            }
            "/" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Float(a as f64 / b as f64));
                }
                floats.map(|(a, b)| Folded::WithType(NodeKind::Float(a / b)))
            }
            "%" => match integers {
                Some((_, 0)) => Some(Folded::DivideByZero),
                Some((a, b)) => with_type(NodeKind::Integer(a.wrapping_rem(b))),
                None => None,
            },
            "**" | "^" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Float(crate::gomath::pow(a as f64, b as f64)));
                }
                floats.map(|(a, b)| Folded::WithType(NodeKind::Float(crate::gomath::pow(a, b))))
            }
            "and" | "&&" => {
                let (a, b) = (left.as_bool(), right.as_bool());
                if a == Some(true) {
                    return Some(Folded::CopyType(right.kind.clone()));
                }
                if b == Some(true) {
                    return Some(Folded::CopyType(left.kind.clone()));
                }
                if a == Some(false) || b == Some(false) {
                    return with_type(NodeKind::Bool(false));
                }
                None
            }
            "or" | "||" => {
                let (a, b) = (left.as_bool(), right.as_bool());
                if a == Some(false) {
                    return Some(Folded::CopyType(right.kind.clone()));
                }
                if b == Some(false) {
                    return Some(Folded::CopyType(left.kind.clone()));
                }
                if a == Some(true) || b == Some(true) {
                    return with_type(NodeKind::Bool(true));
                }
                None
            }
            "==" => {
                if let Some((a, b)) = integers {
                    return with_type(NodeKind::Bool(a == b));
                }
                if let Some((a, b)) = strings {
                    return with_type(NodeKind::Bool(a == b));
                }
                booleans.map(|(a, b)| Folded::WithType(NodeKind::Bool(a == b)))
            }
            _ => None,
        }
    }
}

/// What a successful constant fold produced.
enum Folded {
    /// The new node takes the type implied by its kind.
    WithType(NodeKind),
    /// The new node keeps the type of the node it replaces.
    CopyType(NodeKind),
    /// A constant `%` by zero, which is a compile error.
    DivideByZero,
}

/// The float operands of a fold, when at least one side is a float literal.
fn float_pair(
    li: Option<i64>,
    lf: Option<f64>,
    ri: Option<i64>,
    rf: Option<f64>,
) -> Option<(f64, f64)> {
    match (li, lf, ri, rf) {
        (Some(a), _, _, Some(b)) => Some((a as f64, b)),
        (_, Some(a), Some(b), _) => Some((a, b as f64)),
        (_, Some(a), _, Some(b)) => Some((a, b)),
        _ => None,
    }
}

// ---------------------------------------------------------------------------
// in_range
// ---------------------------------------------------------------------------

/// Turns `x in a..b` into `x >= a and x <= b` for constant integer bounds.
fn in_range(node: &mut Node) {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &node.kind
    else {
        return;
    };
    if operator != "in" || left.opt_type().map(|t| t == Type::Int) != Some(true) {
        return;
    }
    let NodeKind::Binary {
        operator: range,
        left: from,
        right: to,
    } = &right.kind
    else {
        return;
    };
    if range != ".." || from.as_integer().is_none() || to.as_integer().is_none() {
        return;
    }
    let location = node.location;
    let lower = Node::new(
        NodeKind::Binary {
            operator: ">=".to_string(),
            left: left.clone(),
            right: from.clone(),
        },
        location,
    );
    let upper = Node::new(
        NodeKind::Binary {
            operator: "<=".to_string(),
            left: left.clone(),
            right: to.clone(),
        },
        location,
    );
    patch_copy_type(
        node,
        NodeKind::Binary {
            operator: "and".to_string(),
            left: Box::new(lower),
            right: Box::new(upper),
        },
    );
}

// ---------------------------------------------------------------------------
// filter_map, filter_len, filter_first, filter_last
// ---------------------------------------------------------------------------

fn is_index_pointer(node: &Node) -> bool {
    matches!(&node.kind, NodeKind::Pointer(name) if name == "index")
}

/// Folds `map(filter(xs, p), m)` into a single pass.
fn filter_map(node: &mut Node) {
    let Some(("map", arguments)) = builtin_parts(node) else {
        return;
    };
    if arguments.len() != 2 || arguments[1].any(&is_index_pointer) {
        return;
    }
    let Some(predicate) = predicate_body(&arguments[1]) else {
        return;
    };
    let predicate = predicate.clone();
    let Some(("filter", filter_arguments)) = builtin_parts(&arguments[0]) else {
        return;
    };
    let already_folded = matches!(&arguments[0].kind, NodeKind::Builtin { map: Some(_), .. });
    if already_folded {
        return;
    }
    let kind = NodeKind::Builtin {
        name: "filter".to_string(),
        arguments: filter_arguments.clone(),
        throws: false,
        map: Some(Box::new(predicate)),
        threshold: None,
    };
    patch_copy_type(node, kind);
}

/// Turns `len(filter(xs, p))` into `count(xs, p)`.
fn filter_len(node: &mut Node) {
    let Some(("len", arguments)) = builtin_parts(node) else {
        return;
    };
    if arguments.len() != 1 {
        return;
    }
    let Some(("filter", filter_arguments)) = builtin_parts(&arguments[0]) else {
        return;
    };
    if filter_arguments.len() != 2 {
        return;
    }
    let kind = NodeKind::Builtin {
        name: "count".to_string(),
        arguments: filter_arguments.clone(),
        throws: false,
        map: None,
        threshold: None,
    };
    patch_copy_type(node, kind);
}

/// Turns `filter(xs, p)[0]` and `first(filter(xs, p))` into `find`.
fn filter_first(node: &mut Node) {
    filter_edge(node, 0, "find", "first");
}

/// Turns `filter(xs, p)[-1]` and `last(filter(xs, p))` into `findLast`.
fn filter_last(node: &mut Node) {
    filter_edge(node, -1, "findLast", "last");
}

fn filter_edge(node: &mut Node, index: i64, target: &str, edge: &str) {
    if let NodeKind::Member {
        node: base,
        property,
        optional,
        ..
    } = &node.kind
    {
        if !*optional && property.as_integer() == Some(index) {
            if let Some(("filter", filter_arguments)) = builtin_parts(base) {
                if filter_arguments.len() == 2 {
                    let map = match &base.kind {
                        NodeKind::Builtin { map, .. } => map.clone(),
                        _ => None,
                    };
                    let kind = NodeKind::Builtin {
                        name: target.to_string(),
                        arguments: filter_arguments.clone(),
                        // Matches the behaviour of indexing the filtered list.
                        throws: true,
                        map,
                        threshold: None,
                    };
                    patch_copy_type(node, kind);
                    return;
                }
            }
        }
    }
    if let Some((name, arguments)) = builtin_parts(node) {
        if name == edge && arguments.len() == 1 {
            if let Some(("filter", filter_arguments)) = builtin_parts(&arguments[0]) {
                if filter_arguments.len() == 2 {
                    let map = match &arguments[0].kind {
                        NodeKind::Builtin { map, .. } => map.clone(),
                        _ => None,
                    };
                    let kind = NodeKind::Builtin {
                        name: target.to_string(),
                        arguments: filter_arguments.clone(),
                        // `first` and `last` yield nil when nothing matches.
                        throws: false,
                        map,
                        threshold: None,
                    };
                    patch_copy_type(node, kind);
                }
            }
        }
    }
}

// ---------------------------------------------------------------------------
// predicate_combination
// ---------------------------------------------------------------------------

/// Combines `all(xs, a) && all(xs, b)` into `all(xs, a && b)`, and the
/// matching forms for `any` and `none`.
fn predicate_combination(node: &mut Node) {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &node.kind
    else {
        return;
    };
    if !is_boolean_operator(operator) {
        return;
    }
    let Some((name, left_arguments)) = builtin_parts(left) else {
        return;
    };
    let Some(combined) = combined_operator(name, operator) else {
        return;
    };
    let Some((right_name, right_arguments)) = builtin_parts(right) else {
        return;
    };
    if right_name != name || left_arguments.len() < 2 || right_arguments.len() < 2 {
        return;
    }
    if left_arguments[0].typ() != right_arguments[0].typ()
        || left_arguments[0].to_expr_string() != right_arguments[0].to_expr_string()
    {
        return;
    }
    let (Some(left_body), Some(right_body)) = (
        predicate_body(&left_arguments[1]),
        predicate_body(&right_arguments[1]),
    ) else {
        return;
    };
    let mut body = Node::new(
        NodeKind::Binary {
            operator: combined.to_string(),
            left: Box::new(left_body.clone()),
            right: Box::new(right_body.clone()),
        },
        node.location,
    );
    predicate_combination(&mut body);
    let kind = NodeKind::Builtin {
        name: name.to_string(),
        arguments: vec![
            left_arguments[0].clone(),
            Node::new(NodeKind::Predicate(Box::new(body)), node.location),
        ],
        throws: false,
        map: None,
        threshold: None,
    };
    patch_copy_type(node, kind);
}

fn combined_operator(function: &str, operator: &str) -> Option<&'static str> {
    match (function, operator) {
        ("all", "and") => Some("and"),
        ("all", "&&") => Some("&&"),
        ("any", "or") => Some("or"),
        ("any", "||") => Some("||"),
        ("none", "and") => Some("or"),
        ("none", "&&") => Some("||"),
        _ => None,
    }
}

// ---------------------------------------------------------------------------
// sum_range, sum_array, sum_map
// ---------------------------------------------------------------------------

/// Computes `sum(m..n)` and `reduce(m..n, # + #acc)` at compile time.
fn sum_range(node: &mut Node) {
    if let Some(("sum", arguments)) = builtin_parts(node) {
        if arguments.len() == 1 || arguments.len() == 2 {
            if let Some((m, n)) = constant_range(&arguments[0]) {
                if n >= m {
                    let count = n - m + 1;
                    let sum = count * (m + n) / 2;
                    if arguments.len() == 1 {
                        patch_with_type(node, NodeKind::Integer(sum));
                        return;
                    }
                    if let Some(result) = apply_sum_predicate(sum, count, &arguments[1]) {
                        patch_with_type(node, NodeKind::Integer(result));
                        return;
                    }
                }
            }
        }
    }
    if let Some(("reduce", arguments)) = builtin_parts(node) {
        if arguments.len() == 2 || arguments.len() == 3 {
            if let Some((m, n)) = constant_range(&arguments[0]) {
                if is_pointer_plus_acc(&arguments[1]) && n >= m {
                    let sum = (n - m + 1) * (m + n) / 2;
                    if arguments.len() == 3 {
                        if let Some(initial) = arguments[2].as_integer() {
                            patch_with_type(node, NodeKind::Integer(initial + sum));
                        }
                    } else {
                        patch_with_type(node, NodeKind::Integer(sum));
                    }
                }
            }
        }
    }
}

fn constant_range(node: &Node) -> Option<(i64, i64)> {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &node.kind
    else {
        return None;
    };
    if operator != ".." {
        return None;
    }
    Some((left.as_integer()?, right.as_integer()?))
}

fn is_pointer_plus_acc(node: &Node) -> bool {
    let Some(body) = predicate_body(node) else {
        return false;
    };
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &body.kind
    else {
        return false;
    };
    if operator != "+" {
        return false;
    }
    match (&left.kind, &right.kind) {
        (NodeKind::Pointer(a), NodeKind::Pointer(b)) => {
            (a.is_empty() && b == "acc") || (a == "acc" && b.is_empty())
        }
        _ => false,
    }
}

/// Computes `sum(m..n, predicate)` for the predicate shapes Go supports.
fn apply_sum_predicate(sum: i64, count: i64, argument: &Node) -> Option<i64> {
    let body = predicate_body(argument)?;
    if let NodeKind::Pointer(name) = &body.kind {
        if name.is_empty() {
            return Some(sum);
        }
    }
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &body.kind
    else {
        return None;
    };
    let (constant, pointer_on_left) = match (&left.kind, right.as_integer()) {
        (NodeKind::Pointer(name), Some(constant)) if name.is_empty() => (constant, true),
        _ => match (left.as_integer(), &right.kind) {
            (Some(constant), NodeKind::Pointer(name)) if name.is_empty() => (constant, false),
            _ => return None,
        },
    };
    match operator.as_str() {
        "*" => Some(constant * sum),
        "+" => Some(sum + count * constant),
        "-" => {
            if pointer_on_left {
                Some(sum - count * constant)
            } else {
                Some(count * constant - sum)
            }
        }
        _ => None,
    }
}

/// Unrolls `sum([a, b, c])` into `a + (b + c)`.
fn sum_array(node: &mut Node) {
    let Some(("sum", arguments)) = builtin_parts(node) else {
        return;
    };
    if arguments.len() != 1 {
        return;
    }
    let NodeKind::Array(items) = &arguments[0].kind else {
        return;
    };
    if items.len() < 2 {
        return;
    }
    let kind = sum_array_fold(items, node.location);
    patch_copy_type(node, kind);
}

fn sum_array_fold(items: &[Node], location: crate::file::Location) -> NodeKind {
    if items.len() > 2 {
        return NodeKind::Binary {
            operator: "+".to_string(),
            left: Box::new(items[0].clone()),
            right: Box::new(Node::new(sum_array_fold(&items[1..], location), location)),
        };
    }
    NodeKind::Binary {
        operator: "+".to_string(),
        left: Box::new(items[0].clone()),
        right: Box::new(items[1].clone()),
    }
}

/// Turns `sum(map(xs, p))` into `sum(xs, p)`.
fn sum_map(node: &mut Node) {
    let Some(("sum", arguments)) = builtin_parts(node) else {
        return;
    };
    if arguments.len() != 1 {
        return;
    }
    let Some(("map", map_arguments)) = builtin_parts(&arguments[0]) else {
        return;
    };
    if map_arguments.len() != 2 {
        return;
    }
    let kind = NodeKind::Builtin {
        name: "sum".to_string(),
        arguments: map_arguments.clone(),
        throws: false,
        map: None,
        threshold: None,
    };
    patch_copy_type(node, kind);
}

// ---------------------------------------------------------------------------
// count_any, count_threshold
// ---------------------------------------------------------------------------

/// Turns `count(xs, p) > 0` and `count(xs, p) >= 1` into `any(xs, p)`.
fn count_any(node: &mut Node) {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &node.kind
    else {
        return;
    };
    let Some(("count", arguments)) = builtin_parts(left) else {
        return;
    };
    if arguments.len() != 2 {
        return;
    }
    let Some(value) = right.as_integer() else {
        return;
    };
    if (operator == ">" && value == 0) || (operator == ">=" && value == 1) {
        let kind = NodeKind::Builtin {
            name: "any".to_string(),
            arguments: arguments.clone(),
            throws: false,
            map: None,
            threshold: None,
        };
        patch_copy_type(node, kind);
    }
}

/// Lets a counted comparison stop as soon as the answer is known.
fn count_threshold(node: &mut Node) {
    let NodeKind::Binary {
        operator,
        left,
        right,
    } = &mut node.kind
    else {
        return;
    };
    let Some(value) = right.as_integer() else {
        return;
    };
    if value < 0 {
        return;
    }
    let threshold = match operator.as_str() {
        ">" => value + 1,
        ">=" => value,
        "<" => value,
        "<=" => value + 1,
        _ => return,
    };
    // A threshold of zero or one is handled by count_any.
    if threshold <= 1 {
        return;
    }
    let NodeKind::Builtin {
        name,
        arguments,
        threshold: slot,
        ..
    } = &mut left.kind
    else {
        return;
    };
    if name != "count" || arguments.len() != 2 {
        return;
    }
    *slot = Some(threshold);
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{checker, parser};

    fn optimized(input: &str) -> String {
        let config = Config::new();
        let mut tree = parser::parse(input, &config).expect("parse");
        checker::check(&mut tree, &config).expect("check");
        optimize(&mut tree.node, &config).expect("optimize");
        tree.node.to_expr_string()
    }

    #[test]
    fn folds_constant_arithmetic() {
        assert_eq!(optimized("1 + 2"), "3");
        assert_eq!(optimized("2 * 3 + 1"), "7");
        assert_eq!(optimized("1 / 2"), "0.5");
        assert_eq!(optimized("\"a\" + \"b\""), "\"ab\"");
        assert_eq!(optimized("not true"), "false");
    }

    #[test]
    fn rewrites_predicate_pipelines() {
        assert_eq!(optimized("len(filter(a, # > 1))"), "count(a, # > 1)");
        assert_eq!(optimized("sum(map(a, #))"), "sum(a, #)");
        assert_eq!(optimized("sum(1..10)"), "55");
        assert_eq!(optimized("first(filter(a, # > 1))"), "find(a, # > 1)");
    }

    #[test]
    fn reports_constant_division_by_zero() {
        let config = Config::new();
        let mut tree = parser::parse("1 % 0", &config).expect("parse");
        checker::check(&mut tree, &config).expect("check");
        let err = optimize(&mut tree.node, &config).expect_err("expected an error");
        assert_eq!(err.message, "integer divide by zero");
    }
}
