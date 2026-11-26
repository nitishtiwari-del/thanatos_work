//! The abstract syntax tree, operator tables and the textual form of nodes.

use crate::file::Location;
use crate::govalue::Value;
use crate::lexer::is_valid_identifier;
use crate::nature::Nature;
use crate::types::Type;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Associativity {
    Left,
    Right,
}

#[derive(Clone, Copy, Debug)]
pub struct Operator {
    pub precedence: i32,
    pub associativity: Associativity,
}

/// `operator.Unary`
pub fn unary_operator(op: &str) -> Option<Operator> {
    let o = |precedence| {
        Some(Operator {
            precedence,
            associativity: Associativity::Left,
        })
    };
    match op {
        "not" | "!" => o(50),
        "-" | "+" => o(90),
        _ => None,
    }
}

/// `operator.Binary`
pub fn binary_operator(op: &str) -> Option<Operator> {
    let left = |precedence| {
        Some(Operator {
            precedence,
            associativity: Associativity::Left,
        })
    };
    let right = |precedence| {
        Some(Operator {
            precedence,
            associativity: Associativity::Right,
        })
    };
    match op {
        "|" => left(0),
        "or" | "||" => left(10),
        "and" | "&&" => left(15),
        "==" | "!=" | "<" | ">" | ">=" | "<=" | "in" | "matches" | "contains" | "startsWith"
        | "endsWith" => left(20),
        ".." => left(25),
        "+" | "-" => left(30),
        "*" | "/" | "%" => left(60),
        "**" | "^" => right(100),
        "??" => left(500),
        _ => None,
    }
}

fn precedence_of(op: &str) -> i32 {
    binary_operator(op).map(|o| o.precedence).unwrap_or(0)
}

pub fn is_boolean_operator(op: &str) -> bool {
    matches!(op, "and" | "or" | "&&" | "||")
}

pub fn is_comparison_operator(op: &str) -> bool {
    matches!(op, "<" | ">" | ">=" | "<=")
}

pub fn allowed_negate_suffix(op: &str) -> bool {
    matches!(
        op,
        "contains" | "matches" | "startsWith" | "endsWith" | "in"
    )
}

/// A node of the syntax tree with its location and inferred nature.
#[derive(Clone, Debug)]
pub struct Node {
    pub kind: NodeKind,
    pub location: Location,
    pub nature: Nature,
}

#[derive(Clone, Debug)]
pub enum NodeKind {
    Nil,
    Identifier(String),
    Integer(i64),
    Float(f64),
    Bool(bool),
    Str(String),
    Bytes(Vec<u8>),
    /// A folded constant, only produced by the optimizer.
    Constant(Value),
    Unary {
        operator: String,
        node: Box<Node>,
    },
    Binary {
        operator: String,
        left: Box<Node>,
        right: Box<Node>,
    },
    Chain(Box<Node>),
    Member {
        node: Box<Node>,
        property: Box<Node>,
        optional: bool,
        method: bool,
    },
    Slice {
        node: Box<Node>,
        from: Option<Box<Node>>,
        to: Option<Box<Node>>,
    },
    Call {
        callee: Box<Node>,
        arguments: Vec<Node>,
    },
    Builtin {
        name: String,
        arguments: Vec<Node>,
        /// Accessing a missing element throws instead of returning nil.
        throws: bool,
        /// Folded `map()` body, set by the optimizer.
        map: Option<Box<Node>>,
        /// Early termination threshold for `count`, set by the optimizer.
        threshold: Option<i64>,
    },
    Predicate(Box<Node>),
    Pointer(String),
    VariableDeclarator {
        name: String,
        value: Box<Node>,
        expr: Box<Node>,
    },
    Sequence(Vec<Node>),
    Conditional {
        ternary: bool,
        cond: Box<Node>,
        exp1: Box<Node>,
        exp2: Box<Node>,
    },
    Array(Vec<Node>),
    Map(Vec<Node>),
    Pair {
        key: Box<Node>,
        value: Box<Node>,
    },
}

impl Node {
    pub fn new(kind: NodeKind, location: Location) -> Node {
        Node {
            kind,
            location,
            nature: Nature::unknown(),
        }
    }

    /// The node type, defaulting to `interface {}` like `ast.base.Type`.
    pub fn typ(&self) -> Type {
        self.nature.typ.clone().unwrap_or(Type::Any)
    }

    /// The node type, or `None` when the nature carries no type.
    pub fn opt_type(&self) -> Option<Type> {
        self.nature.typ.clone()
    }

    pub fn set_type(&mut self, t: Type) {
        self.nature = Nature::from_type(t);
    }

    /// Replaces the node, preserving the location like `ast.Patch`.
    pub fn patch(&mut self, kind: NodeKind) {
        self.kind = kind;
        self.nature = Nature::unknown();
    }

    /// Visits the node and all of its children, children first.
    pub fn walk(&mut self, visit: &mut impl FnMut(&mut Node)) {
        match &mut self.kind {
            NodeKind::Nil
            | NodeKind::Identifier(_)
            | NodeKind::Integer(_)
            | NodeKind::Float(_)
            | NodeKind::Bool(_)
            | NodeKind::Str(_)
            | NodeKind::Bytes(_)
            | NodeKind::Constant(_)
            | NodeKind::Pointer(_) => {}
            NodeKind::Unary { node, .. } => node.walk(visit),
            NodeKind::Binary { left, right, .. } => {
                left.walk(visit);
                right.walk(visit);
            }
            NodeKind::Chain(node) | NodeKind::Predicate(node) => node.walk(visit),
            NodeKind::Member { node, property, .. } => {
                node.walk(visit);
                property.walk(visit);
            }
            NodeKind::Slice { node, from, to } => {
                node.walk(visit);
                if let Some(from) = from {
                    from.walk(visit);
                }
                if let Some(to) = to {
                    to.walk(visit);
                }
            }
            NodeKind::Call { callee, arguments } => {
                callee.walk(visit);
                for argument in arguments.iter_mut() {
                    argument.walk(visit);
                }
            }
            NodeKind::Builtin { arguments, .. } => {
                for argument in arguments.iter_mut() {
                    argument.walk(visit);
                }
            }
            NodeKind::VariableDeclarator { value, expr, .. } => {
                value.walk(visit);
                expr.walk(visit);
            }
            NodeKind::Sequence(nodes) | NodeKind::Array(nodes) | NodeKind::Map(nodes) => {
                for node in nodes.iter_mut() {
                    node.walk(visit);
                }
            }
            NodeKind::Conditional {
                cond, exp1, exp2, ..
            } => {
                cond.walk(visit);
                exp1.walk(visit);
                exp2.walk(visit);
            }
            NodeKind::Pair { key, value } => {
                key.walk(visit);
                value.walk(visit);
            }
        }
        visit(self);
    }

    /// Returns true when the node or any descendant satisfies the predicate.
    pub fn any(&self, test: &impl Fn(&Node) -> bool) -> bool {
        if test(self) {
            return true;
        }
        self.children().iter().any(|child| child.any(test))
    }

    fn children(&self) -> Vec<&Node> {
        match &self.kind {
            NodeKind::Unary { node, .. } => vec![node],
            NodeKind::Binary { left, right, .. } => vec![left, right],
            NodeKind::Chain(node) | NodeKind::Predicate(node) => vec![node],
            NodeKind::Member { node, property, .. } => vec![node, property],
            NodeKind::Slice { node, from, to } => {
                let mut out: Vec<&Node> = vec![node];
                out.extend(from.as_deref());
                out.extend(to.as_deref());
                out
            }
            NodeKind::Call { callee, arguments } => {
                let mut out: Vec<&Node> = vec![callee];
                out.extend(arguments.iter());
                out
            }
            NodeKind::Builtin { arguments, .. } => arguments.iter().collect(),
            NodeKind::VariableDeclarator { value, expr, .. } => vec![value, expr],
            NodeKind::Sequence(nodes) | NodeKind::Array(nodes) | NodeKind::Map(nodes) => {
                nodes.iter().collect()
            }
            NodeKind::Conditional {
                cond, exp1, exp2, ..
            } => vec![cond, exp1, exp2],
            NodeKind::Pair { key, value } => vec![key, value],
            _ => Vec::new(),
        }
    }

    pub fn as_integer(&self) -> Option<i64> {
        match self.kind {
            NodeKind::Integer(v) => Some(v),
            _ => None,
        }
    }

    pub fn as_float(&self) -> Option<f64> {
        match self.kind {
            NodeKind::Float(v) => Some(v),
            _ => None,
        }
    }

    pub fn as_bool(&self) -> Option<bool> {
        match self.kind {
            NodeKind::Bool(v) => Some(v),
            _ => None,
        }
    }

    pub fn as_string(&self) -> Option<&str> {
        match &self.kind {
            NodeKind::Str(v) => Some(v),
            _ => None,
        }
    }

    pub fn is_identifier(&self, name: &str) -> bool {
        matches!(&self.kind, NodeKind::Identifier(v) if v == name)
    }

    /// The textual form of the node, like `ast.Node.String`.
    pub fn to_expr_string(&self) -> String {
        match &self.kind {
            NodeKind::Nil => "nil".to_string(),
            NodeKind::Identifier(name) => name.clone(),
            NodeKind::Integer(v) => v.to_string(),
            NodeKind::Float(v) => crate::govalue::format_float(*v),
            NodeKind::Bool(v) => v.to_string(),
            NodeKind::Str(v) => crate::govalue::quote_go_string(v),
            NodeKind::Bytes(v) => format!(
                "b{}",
                crate::govalue::quote_go_string(&String::from_utf8_lossy(v))
            ),
            NodeKind::Constant(value) => {
                crate::gojson::marshal(value).unwrap_or_else(|_| value.format())
            }
            NodeKind::Unary { operator, node } => {
                let op = if operator == "not" {
                    format!("{operator} ")
                } else {
                    operator.clone()
                };
                let wrap = match &node.kind {
                    NodeKind::Binary {
                        operator: inner, ..
                    } => {
                        precedence_of(inner)
                            < unary_operator(operator).map(|o| o.precedence).unwrap_or(0)
                    }
                    NodeKind::Conditional { .. } => true,
                    _ => false,
                };
                if wrap {
                    format!("{op}({})", node.to_expr_string())
                } else {
                    format!("{op}{}", node.to_expr_string())
                }
            }
            NodeKind::Binary {
                operator,
                left,
                right,
            } => {
                if operator == ".." {
                    return format!("{}..{}", left.to_expr_string(), right.to_expr_string());
                }
                let mut lwrap = false;
                let mut rwrap = false;
                if let NodeKind::Unary {
                    operator: inner, ..
                } = &left.kind
                {
                    if unary_operator(inner).map(|o| o.precedence).unwrap_or(0)
                        < precedence_of(operator)
                    {
                        lwrap = true;
                    }
                }
                if let NodeKind::Binary {
                    operator: inner, ..
                } = &left.kind
                {
                    if precedence_of(inner) < precedence_of(operator) {
                        lwrap = true;
                    }
                    if precedence_of(inner) == precedence_of(operator)
                        && binary_operator(operator).map(|o| o.associativity)
                            == Some(Associativity::Right)
                    {
                        lwrap = true;
                    }
                    if inner == "??" {
                        lwrap = true;
                    }
                    if is_boolean_operator(inner) && operator != inner {
                        lwrap = true;
                    }
                }
                if let NodeKind::Binary {
                    operator: inner, ..
                } = &right.kind
                {
                    if precedence_of(inner) < precedence_of(operator) {
                        rwrap = true;
                    }
                    if precedence_of(inner) == precedence_of(operator)
                        && binary_operator(operator).map(|o| o.associativity)
                            == Some(Associativity::Left)
                    {
                        rwrap = true;
                    }
                    if is_boolean_operator(inner) && operator != inner {
                        rwrap = true;
                    }
                }
                if matches!(left.kind, NodeKind::Conditional { .. }) {
                    lwrap = true;
                }
                if matches!(right.kind, NodeKind::Conditional { .. }) {
                    rwrap = true;
                }
                let lhs = if lwrap {
                    format!("({})", left.to_expr_string())
                } else {
                    left.to_expr_string()
                };
                let rhs = if rwrap {
                    format!("({})", right.to_expr_string())
                } else {
                    right.to_expr_string()
                };
                format!("{lhs} {operator} {rhs}")
            }
            NodeKind::Chain(node) | NodeKind::Predicate(node) => node.to_expr_string(),
            NodeKind::Member {
                node,
                property,
                optional,
                ..
            } => {
                let base = if matches!(node.kind, NodeKind::Binary { .. }) {
                    format!("({})", node.to_expr_string())
                } else {
                    node.to_expr_string()
                };
                if *optional {
                    return match property.as_string() {
                        Some(name) if is_valid_identifier(name) => format!("{base}?.{name}"),
                        _ => format!("{base}?.[{}]", property.to_expr_string()),
                    };
                }
                match property.as_string() {
                    Some(name) if is_valid_identifier(name) => {
                        if matches!(node.kind, NodeKind::Pointer(_)) {
                            format!(".{name}")
                        } else {
                            format!("{base}.{name}")
                        }
                    }
                    _ => format!("{base}[{}]", property.to_expr_string()),
                }
            }
            NodeKind::Slice { node, from, to } => {
                let base = node.to_expr_string();
                match (from, to) {
                    (None, None) => format!("{base}[:]"),
                    (None, Some(to)) => format!("{base}[:{}]", to.to_expr_string()),
                    (Some(from), None) => format!("{base}[{}:]", from.to_expr_string()),
                    (Some(from), Some(to)) => {
                        format!("{base}[{}:{}]", from.to_expr_string(), to.to_expr_string())
                    }
                }
            }
            NodeKind::Call { callee, arguments } => {
                format!("{}({})", callee.to_expr_string(), join_nodes(arguments))
            }
            NodeKind::Builtin {
                name, arguments, ..
            } => {
                format!("{name}({})", join_nodes(arguments))
            }
            NodeKind::Pointer(name) => format!("#{name}"),
            NodeKind::VariableDeclarator { name, value, expr } => format!(
                "let {name} = {}; {}",
                value.to_expr_string(),
                expr.to_expr_string()
            ),
            NodeKind::Sequence(nodes) => nodes
                .iter()
                .map(|n| n.to_expr_string())
                .collect::<Vec<_>>()
                .join("; "),
            NodeKind::Conditional {
                ternary,
                cond,
                exp1,
                exp2,
            } => {
                if !*ternary {
                    let cond = cond.to_expr_string();
                    let exp1 = exp1.to_expr_string();
                    if let NodeKind::Conditional { ternary: false, .. } = &exp2.kind {
                        return format!("if {cond} {{ {exp1} }} else {}", exp2.to_expr_string());
                    }
                    return format!(
                        "if {cond} {{ {exp1} }} else {{ {} }}",
                        exp2.to_expr_string()
                    );
                }
                let wrap = |node: &Node| {
                    if matches!(node.kind, NodeKind::Conditional { .. }) {
                        format!("({})", node.to_expr_string())
                    } else {
                        node.to_expr_string()
                    }
                };
                format!("{} ? {} : {}", wrap(cond), wrap(exp1), wrap(exp2))
            }
            NodeKind::Array(nodes) => format!("[{}]", join_nodes(nodes)),
            NodeKind::Map(pairs) => format!("{{{}}}", join_nodes(pairs)),
            NodeKind::Pair { key, value } => match key.as_string() {
                Some(name) if is_valid_identifier(name) => {
                    format!("{name}: {}", value.to_expr_string())
                }
                Some(_) => format!("{}: {}", key.to_expr_string(), value.to_expr_string()),
                None => format!("({}): {}", key.to_expr_string(), value.to_expr_string()),
            },
        }
    }
}

fn join_nodes(nodes: &[Node]) -> String {
    nodes
        .iter()
        .map(|n| n.to_expr_string())
        .collect::<Vec<_>>()
        .join(", ")
}

/// The result of parsing: a tree and its source.
#[derive(Debug)]
pub struct Tree {
    pub node: Node,
    pub source: crate::file::Source,
}
