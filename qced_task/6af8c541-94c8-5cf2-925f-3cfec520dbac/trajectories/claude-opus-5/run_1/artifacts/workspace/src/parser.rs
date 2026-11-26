//! The parser, a port of `parser/parser.go`.

use crate::ast::{
    allowed_negate_suffix, binary_operator, is_comparison_operator, unary_operator, Associativity,
    Node, NodeKind, Tree,
};
use crate::builtin;
use crate::file::{Error, Location, Source};
use crate::lexer::{self, is_valid_identifier, Kind, Token};
use crate::Config;

/// Which kind of argument a predicate builtin expects.
#[derive(Clone, Copy, PartialEq, Eq)]
enum Arg {
    Expr,
    Predicate,
    OptionalExpr,
    OptionalPredicate,
}

impl Arg {
    fn optional(self) -> bool {
        matches!(self, Arg::OptionalExpr | Arg::OptionalPredicate)
    }

    fn is_predicate(self) -> bool {
        matches!(self, Arg::Predicate | Arg::OptionalPredicate)
    }
}

/// The signatures of the builtins that take a predicate.
fn predicate_args(name: &str) -> Option<&'static [Arg]> {
    use Arg::*;
    const EXPR_PREDICATE: &[Arg] = &[Expr, Predicate];
    const EXPR_OPT_PREDICATE: &[Arg] = &[Expr, OptionalPredicate];
    const SORT_BY: &[Arg] = &[Expr, Predicate, OptionalExpr];
    match name {
        "all" | "none" | "any" | "one" | "filter" | "map" | "find" | "findIndex" | "findLast"
        | "findLastIndex" | "groupBy" => Some(EXPR_PREDICATE),
        "count" | "sum" => Some(EXPR_OPT_PREDICATE),
        "sortBy" | "reduce" => Some(SORT_BY),
        _ => None,
    }
}

struct Parser<'a> {
    tokens: Vec<Token>,
    pos: usize,
    current: Token,
    stashed: Option<Token>,
    err: Option<Error>,
    config: &'a Config,
    depth: usize,
    node_count: u64,
    /// The scan failure, adopted once the parser asks for that token.
    lexer_error: Option<Error>,
}

/// Parses an expression.
pub fn parse(input: &str, config: &Config) -> Result<Tree, Error> {
    let source = Source::new(input);
    let lexed = lexer::lex(&source, config.disable_if_operator);
    let eof = Token {
        location: Location::default(),
        kind: Kind::Eof,
        value: String::new(),
        bytes: Vec::new(),
    };
    let mut p = Parser {
        current: lexed.tokens.first().cloned().unwrap_or(eof),
        tokens: lexed.tokens,
        pos: 0,
        stashed: None,
        err: None,
        config,
        depth: 0,
        node_count: 0,
        lexer_error: lexed.error,
    };
    if p.tokens.is_empty() {
        // The very first token already failed to scan.
        p.take_lexer_error();
    }
    let node = p.parse_sequence_expression();
    if !p.current.is(Kind::Eof, &[]) {
        let message = format!("unexpected token {}", p.current.describe());
        p.error(message);
    }
    match p.err {
        Some(err) => Err(err),
        None => Ok(Tree {
            node: node.expect("a successful parse must produce a node"),
            source,
        }),
    }
}

impl<'a> Parser<'a> {
    fn error(&mut self, message: String) {
        let location = self.current.location;
        self.error_at(location, message);
    }

    fn error_at(&mut self, location: Location, message: String) {
        if self.err.is_none() {
            self.err = Some(Error::new(location, message));
        }
    }

    /// Adopts the lexer error, which overwrites an earlier parse error just
    /// like `Parser.next` of the Go implementation does.
    fn take_lexer_error(&mut self) {
        if let Some(err) = self.lexer_error.take() {
            self.err = Some(err);
        }
    }

    fn next(&mut self) {
        if let Some(stashed) = self.stashed.take() {
            self.current = stashed;
            return;
        }
        if self.pos + 1 < self.tokens.len() {
            self.pos += 1;
            self.current = self.tokens[self.pos].clone();
        } else if self.lexer_error.is_some() {
            self.take_lexer_error();
        } else if self.current.kind == Kind::Eof {
            self.error("unexpected end of expression".to_string());
        }
    }

    fn expect(&mut self, kind: Kind, values: &[&str]) {
        if self.current.is(kind, values) {
            self.next();
            return;
        }
        let message = format!("unexpected token {}", self.current.describe());
        self.error(message);
    }

    fn check_node_limit(&mut self) -> bool {
        self.node_count += 1;
        if self.config.max_nodes > 0 && self.node_count > self.config.max_nodes {
            self.error("compilation failed: expression exceeds maximum allowed nodes".to_string());
            return false;
        }
        true
    }

    fn create(&mut self, kind: NodeKind, location: Location) -> Option<Node> {
        if !self.check_node_limit() || self.err.is_some() {
            return None;
        }
        Some(Node::new(kind, location))
    }

    fn parse_sequence_expression(&mut self) -> Option<Node> {
        let mut nodes = vec![self.parse_expression(0)?];
        while self.current.is(Kind::Operator, &[";"]) && self.err.is_none() {
            self.next();
            if self.current.is(Kind::Eof, &[]) {
                break;
            }
            nodes.push(self.parse_expression(0)?);
        }
        if nodes.len() == 1 {
            return nodes.pop();
        }
        let location = nodes[0].location;
        self.create(NodeKind::Sequence(nodes), location)
    }

    fn parse_expression(&mut self, precedence: i32) -> Option<Node> {
        if self.err.is_some() {
            return None;
        }

        if precedence == 0 && self.current.is(Kind::Operator, &["let"]) {
            return self.parse_variable_declaration();
        }
        if precedence == 0
            && !self.config.disable_if_operator
            && self.current.is(Kind::Operator, &["if"])
        {
            return self.parse_conditional_if();
        }

        let mut node_left = self.parse_primary()?;

        let mut prev_operator = String::new();
        let mut op_token = self.current.clone();
        while op_token.is(Kind::Operator, &[]) && self.err.is_none() {
            let negate = op_token.is(Kind::Operator, &["not"]);
            let mut not_token = Token {
                location: Location::default(),
                kind: Kind::Operator,
                value: String::new(),
                bytes: Vec::new(),
            };

            // Handle "not *" operators, like "not in" or "not contains".
            if negate {
                let backup = self.current.clone();
                self.next();
                if allowed_negate_suffix(&self.current.value) {
                    match binary_operator(&self.current.value) {
                        Some(op) if op.precedence >= precedence => {
                            not_token = self.current.clone();
                            op_token = self.current.clone();
                        }
                        _ => {
                            self.stashed = Some(self.current.clone());
                            self.current = backup;
                            break;
                        }
                    }
                } else {
                    let message = format!("unexpected token {}", self.current.describe());
                    self.error(message);
                    break;
                }
            }

            let Some(op) = binary_operator(&op_token.value).filter(|o| o.precedence >= precedence)
            else {
                break;
            };
            self.next();

            if op_token.value == "|" {
                let ident_token = self.current.clone();
                self.expect(Kind::Identifier, &[]);
                node_left = self.parse_call(&ident_token, vec![node_left], true)?;
            } else if prev_operator == "??"
                && op_token.value != "??"
                && !op_token.is(Kind::Bracket, &["("])
            {
                let message = format!(
                    "Operator ({}) and coalesce expressions (??) cannot be mixed. Wrap either by parentheses.",
                    op_token.value
                );
                self.error_at(op_token.location, message);
                break;
            } else if is_comparison_operator(&op_token.value) {
                node_left = self.parse_comparison(node_left, &op_token, op.precedence)?;
            } else {
                let node_right = if op.associativity == Associativity::Left {
                    self.parse_expression(op.precedence + 1)
                } else {
                    self.parse_expression(op.precedence)
                };
                let node_right = node_right?;
                node_left = self.create(
                    NodeKind::Binary {
                        operator: op_token.value.clone(),
                        left: Box::new(node_left),
                        right: Box::new(node_right),
                    },
                    op_token.location,
                )?;
                if negate {
                    node_left = self.create(
                        NodeKind::Unary {
                            operator: "not".to_string(),
                            node: Box::new(node_left),
                        },
                        not_token.location,
                    )?;
                }
            }

            prev_operator = op_token.value.clone();
            op_token = self.current.clone();
        }

        if precedence == 0 {
            node_left = self.parse_conditional(node_left)?;
        }
        Some(node_left)
    }

    fn parse_variable_declaration(&mut self) -> Option<Node> {
        self.expect(Kind::Operator, &["let"]);
        let name_token = self.current.clone();
        self.expect(Kind::Identifier, &[]);
        self.expect(Kind::Operator, &["="]);
        let value = self.parse_expression(0)?;
        self.expect(Kind::Operator, &[";"]);
        let expr = self.parse_sequence_expression()?;
        self.create(
            NodeKind::VariableDeclarator {
                name: name_token.value.clone(),
                value: Box::new(value),
                expr: Box::new(expr),
            },
            name_token.location,
        )
    }

    fn parse_conditional_if(&mut self) -> Option<Node> {
        self.next();
        if self.err.is_some() {
            return None;
        }
        let cond = self.parse_expression(0)?;
        self.expect(Kind::Bracket, &["{"]);
        let exp1 = self.parse_sequence_expression()?;
        self.expect(Kind::Bracket, &["}"]);
        self.expect(Kind::Operator, &["else"]);

        let exp2 = if self.current.is(Kind::Operator, &["if"]) {
            self.parse_conditional_if()?
        } else {
            self.expect(Kind::Bracket, &["{"]);
            let node = self.parse_sequence_expression()?;
            self.expect(Kind::Bracket, &["}"]);
            node
        };

        // The Go parser builds this node without a node budget check.
        Some(Node::new(
            NodeKind::Conditional {
                ternary: false,
                cond: Box::new(cond),
                exp1: Box::new(exp1),
                exp2: Box::new(exp2),
            },
            Location::default(),
        ))
    }

    fn parse_conditional(&mut self, node: Node) -> Option<Node> {
        let mut node = node;
        while self.current.is(Kind::Operator, &["?"]) && self.err.is_none() {
            self.next();
            let (exp1, exp2) = if !self.current.is(Kind::Operator, &[":"]) {
                let exp1 = self.parse_expression(0)?;
                self.expect(Kind::Operator, &[":"]);
                let exp2 = self.parse_expression(0)?;
                (exp1, exp2)
            } else {
                self.next();
                let exp2 = self.parse_expression(0)?;
                (node.clone(), exp2)
            };
            let location = self.current.location;
            node = self.create(
                NodeKind::Conditional {
                    ternary: true,
                    cond: Box::new(node),
                    exp1: Box::new(exp1),
                    exp2: Box::new(exp2),
                },
                location,
            )?;
        }
        Some(node)
    }

    fn parse_primary(&mut self) -> Option<Node> {
        let token = self.current.clone();

        if token.is(Kind::Operator, &[]) {
            if let Some(op) = unary_operator(&token.value) {
                self.next();
                let expr = self.parse_expression(op.precedence)?;
                let node = self.create(
                    NodeKind::Unary {
                        operator: token.value.clone(),
                        node: Box::new(expr),
                    },
                    token.location,
                )?;
                return self.parse_postfix_expression(node);
            }
        }

        if token.is(Kind::Bracket, &["("]) {
            self.next();
            let expr = self.parse_sequence_expression()?;
            self.expect(Kind::Bracket, &[")"]);
            return self.parse_postfix_expression(expr);
        }

        if self.depth > 0 && (token.is(Kind::Operator, &["#"]) || token.is(Kind::Operator, &["."]))
        {
            let mut name = String::new();
            if token.is(Kind::Operator, &["#"]) {
                self.next();
                if self.current.is(Kind::Identifier, &[]) {
                    name = self.current.value.clone();
                    self.next();
                }
            }
            let node = self.create(NodeKind::Pointer(name), token.location)?;
            return self.parse_postfix_expression(node);
        }

        if token.is(Kind::Operator, &["::"]) {
            self.next();
            let token = self.current.clone();
            self.expect(Kind::Identifier, &[]);
            let call = self.parse_call(&token, Vec::new(), false)?;
            return self.parse_postfix_expression(call);
        }

        self.parse_secondary()
    }

    fn parse_secondary(&mut self) -> Option<Node> {
        let token = self.current.clone();
        let node = match token.kind {
            Kind::Identifier => {
                self.next();
                match token.value.as_str() {
                    "true" => return self.create(NodeKind::Bool(true), token.location),
                    "false" => return self.create(NodeKind::Bool(false), token.location),
                    "nil" => return self.create(NodeKind::Nil, token.location),
                    _ => {
                        if self.current.is(Kind::Bracket, &["("]) {
                            self.parse_call(&token, Vec::new(), true)?
                        } else {
                            self.create(NodeKind::Identifier(token.value.clone()), token.location)?
                        }
                    }
                }
            }
            Kind::Number => {
                self.next();
                return self.parse_number(&token);
            }
            Kind::String => {
                self.next();
                self.create(NodeKind::Str(token.value.clone()), token.location)?
            }
            Kind::Bytes => {
                self.next();
                self.create(NodeKind::Bytes(token.bytes.clone()), token.location)?
            }
            _ => {
                if token.is(Kind::Bracket, &["["]) {
                    self.parse_array_expression(&token)?
                } else if token.is(Kind::Bracket, &["{"]) {
                    self.parse_map_expression(&token)?
                } else {
                    let message = format!("unexpected token {}", token.describe());
                    self.error_at(token.location, message);
                    return None;
                }
            }
        };
        self.parse_postfix_expression(node)
    }

    fn parse_number(&mut self, token: &Token) -> Option<Node> {
        let value = token.value.replace('_', "");
        let lower = value.to_lowercase();
        let node = if let Some(hex) = lower.strip_prefix("0x") {
            match i64::from_str_radix(hex, 16) {
                Ok(number) => self.integer_node(number),
                Err(err) => {
                    let message = format!(
                        "invalid hex literal: {}",
                        go_num_error("ParseInt", &value, &err)
                    );
                    self.error(message);
                    None
                }
            }
        } else if lower.contains('.') || lower.contains('e') {
            match crate::govalue::parse_go_float(&value) {
                Ok(number) => self.float_node(number),
                Err(reason) => {
                    self.error(format!("invalid float literal: {reason}"));
                    None
                }
            }
        } else if let Some(bin) = lower.strip_prefix("0b") {
            match i64::from_str_radix(bin, 2) {
                Ok(number) => self.integer_node(number),
                Err(err) => {
                    let message = format!(
                        "invalid binary literal: {}",
                        go_num_error("ParseInt", &value, &err)
                    );
                    self.error(message);
                    None
                }
            }
        } else if let Some(oct) = lower.strip_prefix("0o") {
            match i64::from_str_radix(oct, 8) {
                Ok(number) => self.integer_node(number),
                Err(err) => {
                    let message = format!(
                        "invalid octal literal: {}",
                        go_num_error("ParseInt", &value, &err)
                    );
                    self.error(message);
                    None
                }
            }
        } else {
            match value.parse::<i64>() {
                Ok(number) => self.integer_node(number),
                Err(err) => {
                    let message = format!(
                        "invalid integer literal: {}",
                        go_num_error("ParseInt", &value, &err)
                    );
                    self.error(message);
                    None
                }
            }
        };
        let mut node = node?;
        node.location = token.location;
        Some(node)
    }

    fn integer_node(&mut self, number: i64) -> Option<Node> {
        let location = self.current.location;
        self.create(NodeKind::Integer(number), location)
    }

    fn float_node(&mut self, number: f64) -> Option<Node> {
        let location = self.current.location;
        self.create(NodeKind::Float(number), location)
    }

    fn parse_call(
        &mut self,
        token: &Token,
        mut arguments: Vec<Node>,
        check_overrides: bool,
    ) -> Option<Node> {
        let is_overridden = check_overrides && self.config.is_overridden(&token.value);

        if let Some(args) = predicate_args(&token.value).filter(|_| !is_overridden) {
            self.expect(Kind::Bracket, &["("]);
            // With the pipe operator the first argument is already parsed.
            let args = &args[arguments.len().min(args.len())..];
            for (i, arg) in args.iter().enumerate() {
                if arg.optional() {
                    if self.current.is(Kind::Bracket, &[")"]) {
                        break;
                    }
                } else if self.current.is(Kind::Bracket, &[")"]) {
                    let message = format!("expected at least {} arguments", args.len());
                    self.error(message);
                }
                if i > 0 {
                    self.expect(Kind::Operator, &[","]);
                }
                let node = if arg.is_predicate() {
                    self.parse_predicate()?
                } else {
                    self.parse_expression(0)?
                };
                arguments.push(node);
            }
            // Skip a trailing comma.
            if self.current.is(Kind::Operator, &[","]) {
                self.next();
            }
            self.expect(Kind::Bracket, &[")"]);
            return self.create(
                NodeKind::Builtin {
                    name: token.value.clone(),
                    arguments,
                    throws: false,
                    map: None,
                    threshold: None,
                },
                token.location,
            );
        }

        if builtin::lookup(&token.value).is_some()
            && !self.config.is_builtin_disabled(&token.value)
            && !is_overridden
        {
            let arguments = self.parse_arguments(arguments)?;
            return self.create(
                NodeKind::Builtin {
                    name: token.value.clone(),
                    arguments,
                    throws: false,
                    map: None,
                    threshold: None,
                },
                token.location,
            );
        }

        let callee = self.create(NodeKind::Identifier(token.value.clone()), token.location)?;
        let arguments = self.parse_arguments(arguments)?;
        self.create(
            NodeKind::Call {
                callee: Box::new(callee),
                arguments,
            },
            token.location,
        )
    }

    fn parse_arguments(&mut self, mut arguments: Vec<Node>) -> Option<Vec<Node>> {
        let offset = arguments.len();
        self.expect(Kind::Bracket, &["("]);
        while !self.current.is(Kind::Bracket, &[")"]) && self.err.is_none() {
            if arguments.len() > offset {
                self.expect(Kind::Operator, &[","]);
            }
            if self.current.is(Kind::Bracket, &[")"]) {
                break;
            }
            arguments.push(self.parse_expression(0)?);
        }
        self.expect(Kind::Bracket, &[")"]);
        Some(arguments)
    }

    fn parse_predicate(&mut self) -> Option<Node> {
        let start_token = self.current.clone();
        let with_brackets = self.current.is(Kind::Bracket, &["{"]);
        if with_brackets {
            self.next();
        }

        self.depth += 1;
        let node = if with_brackets {
            self.parse_sequence_expression()
        } else {
            let node = self.parse_expression(0);
            if self.current.is(Kind::Operator, &[";"]) {
                self.error("wrap predicate with brackets { and }".to_string());
            }
            node
        };
        self.depth -= 1;
        let node = node?;

        if with_brackets {
            self.expect(Kind::Bracket, &["}"]);
        }
        self.create(NodeKind::Predicate(Box::new(node)), start_token.location)
    }

    fn parse_array_expression(&mut self, token: &Token) -> Option<Node> {
        let mut nodes = Vec::new();
        self.expect(Kind::Bracket, &["["]);
        while !self.current.is(Kind::Bracket, &["]"]) && self.err.is_none() {
            if !nodes.is_empty() {
                self.expect(Kind::Operator, &[","]);
                if self.current.is(Kind::Bracket, &["]"]) {
                    break;
                }
            }
            nodes.push(self.parse_expression(0)?);
        }
        self.expect(Kind::Bracket, &["]"]);
        self.create(NodeKind::Array(nodes), token.location)
    }

    fn parse_map_expression(&mut self, token: &Token) -> Option<Node> {
        self.expect(Kind::Bracket, &["{"]);
        let mut nodes = Vec::new();
        while !self.current.is(Kind::Bracket, &["}"]) && self.err.is_none() {
            if !nodes.is_empty() {
                self.expect(Kind::Operator, &[","]);
                if self.current.is(Kind::Bracket, &["}"]) {
                    break;
                }
                if self.current.is(Kind::Operator, &[","]) {
                    let message = format!("unexpected token {}", self.current.describe());
                    self.error(message);
                }
            }

            // A map key is a number, a string, an identifier, or a
            // parenthesised expression.
            let key = if self.current.is(Kind::Number, &[])
                || self.current.is(Kind::String, &[])
                || self.current.is(Kind::Identifier, &[])
            {
                let key_token = self.current.clone();
                let key =
                    self.create(NodeKind::Str(key_token.value.clone()), key_token.location)?;
                self.next();
                key
            } else if self.current.is(Kind::Bracket, &["("]) {
                self.parse_expression(0)?
            } else {
                let message = format!(
                    "a map key must be a quoted string, a number, a identifier, or an expression enclosed in parentheses (unexpected token {})",
                    self.current.describe()
                );
                self.error(message);
                return None;
            };

            self.expect(Kind::Operator, &[":"]);
            let value = self.parse_expression(0)?;
            let pair = self.create(
                NodeKind::Pair {
                    key: Box::new(key),
                    value: Box::new(value),
                },
                token.location,
            )?;
            nodes.push(pair);
        }
        self.expect(Kind::Bracket, &["}"]);
        self.create(NodeKind::Map(nodes), token.location)
    }

    fn parse_postfix_expression(&mut self, node: Node) -> Option<Node> {
        let mut node = node;
        let mut postfix_token = self.current.clone();
        while (postfix_token.is(Kind::Operator, &[]) || postfix_token.is(Kind::Bracket, &[]))
            && self.err.is_none()
        {
            let bracket_optional = postfix_token.value == "?.";
            if postfix_token.value == "." || postfix_token.value == "?." {
                self.next();
                let mut property_token = self.current.clone();
                if bracket_optional && property_token.is(Kind::Bracket, &["["]) {
                    // `a?.[b]`: fall through to index handling.
                    postfix_token = property_token;
                    node = self.parse_index_expression(node, &postfix_token, true)?;
                    postfix_token = self.current.clone();
                    continue;
                }
                self.next();

                if property_token.kind != Kind::Identifier
                    && (property_token.kind != Kind::Operator
                        || !is_valid_identifier(&property_token.value))
                {
                    self.error_at(property_token.location, "expected name".to_string());
                    return None;
                }

                let property = self.create(
                    NodeKind::Str(property_token.value.clone()),
                    property_token.location,
                )?;

                let is_chain = matches!(node.kind, NodeKind::Chain(_));
                if let NodeKind::Chain(inner) = node.kind {
                    node = *inner;
                }
                let optional = postfix_token.value == "?.";

                if !self.check_node_limit() || self.err.is_some() {
                    return None;
                }
                let mut member = Node::new(
                    NodeKind::Member {
                        node: Box::new(node),
                        property: Box::new(property),
                        optional,
                        method: false,
                    },
                    property_token.location,
                );

                if self.current.is(Kind::Bracket, &["("]) {
                    if let NodeKind::Member { method, .. } = &mut member.kind {
                        *method = true;
                    }
                    let arguments = self.parse_arguments(Vec::new())?;
                    node = self.create(
                        NodeKind::Call {
                            callee: Box::new(member),
                            arguments,
                        },
                        property_token.location,
                    )?;
                } else {
                    node = member;
                }

                if is_chain || optional {
                    node = self.create(NodeKind::Chain(Box::new(node)), property_token.location)?;
                }
                property_token = self.current.clone();
                let _ = property_token;
            } else if postfix_token.value == "[" {
                node = self.parse_index_expression(node, &postfix_token, bracket_optional)?;
            } else {
                break;
            }
            postfix_token = self.current.clone();
        }
        Some(node)
    }

    fn parse_index_expression(
        &mut self,
        node: Node,
        postfix_token: &Token,
        optional: bool,
    ) -> Option<Node> {
        self.next();
        if self.current.is(Kind::Operator, &[":"]) {
            // A slice without a lower bound, like `a[:1]`.
            self.next();
            let to = if !self.current.is(Kind::Bracket, &["]"]) {
                Some(Box::new(self.parse_expression(0)?))
            } else {
                None
            };
            let node = self.create(
                NodeKind::Slice {
                    node: Box::new(node),
                    from: None,
                    to,
                },
                postfix_token.location,
            )?;
            self.expect(Kind::Bracket, &["]"]);
            return Some(node);
        }

        let from = self.parse_expression(0)?;
        if self.current.is(Kind::Operator, &[":"]) {
            self.next();
            let to = if !self.current.is(Kind::Bracket, &["]"]) {
                Some(Box::new(self.parse_expression(0)?))
            } else {
                None
            };
            let node = self.create(
                NodeKind::Slice {
                    node: Box::new(node),
                    from: Some(Box::new(from)),
                    to,
                },
                postfix_token.location,
            )?;
            self.expect(Kind::Bracket, &["]"]);
            return Some(node);
        }

        let mut node = self.create(
            NodeKind::Member {
                node: Box::new(node),
                property: Box::new(from),
                optional,
                method: false,
            },
            postfix_token.location,
        )?;
        if optional {
            node = self.create(NodeKind::Chain(Box::new(node)), postfix_token.location)?;
        }
        self.expect(Kind::Bracket, &["]"]);
        Some(node)
    }

    fn parse_comparison(&mut self, left: Node, token: &Token, precedence: i32) -> Option<Node> {
        let mut root: Option<Node> = None;
        let mut left = left;
        let mut token = token.clone();
        loop {
            let comparator = self.parse_expression(precedence + 1)?;
            let cmp = self.create(
                NodeKind::Binary {
                    operator: token.value.clone(),
                    left: Box::new(left),
                    right: Box::new(comparator.clone()),
                },
                token.location,
            )?;
            root = Some(match root {
                None => cmp,
                Some(previous) => self.create(
                    NodeKind::Binary {
                        operator: "&&".to_string(),
                        left: Box::new(previous),
                        right: Box::new(cmp),
                    },
                    token.location,
                )?,
            });

            left = comparator;
            token = self.current.clone();
            if !(token.is(Kind::Operator, &[])
                && is_comparison_operator(&token.value)
                && self.err.is_none())
            {
                break;
            }
            self.next();
        }
        root
    }
}

/// `strconv`'s `NumError` text, used in literal error messages.
fn go_num_error(func: &str, value: &str, err: &std::num::ParseIntError) -> String {
    let reason = match err.kind() {
        std::num::IntErrorKind::PosOverflow | std::num::IntErrorKind::NegOverflow => {
            "value out of range"
        }
        _ => "invalid syntax",
    };
    format!(
        "strconv.{func}: parsing {}: {reason}",
        crate::govalue::quote_go_string(value)
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    fn printed(input: &str) -> String {
        let config = Config::new();
        parse(input, &config).expect("parse").node.to_expr_string()
    }

    fn error(input: &str) -> String {
        let config = Config::new();
        let source = Source::new(input);
        parse(input, &config)
            .expect_err("expected a parse error")
            .bind(&source)
            .to_string()
    }

    #[test]
    fn precedence_is_preserved_when_printing() {
        assert_eq!(printed("1 + 2 * 3"), "1 + 2 * 3");
        assert_eq!(printed("(1 + 2) * 3"), "(1 + 2) * 3");
        assert_eq!(printed("a and b or c"), "(a and b) or c");
        assert_eq!(printed("-1 ** 2"), "-1 ** 2");
    }

    #[test]
    fn parses_predicates_and_pointers() {
        assert_eq!(printed("filter(a, # > 1)"), "filter(a, # > 1)");
        assert_eq!(printed("map(a, #index)"), "map(a, #index)");
        assert_eq!(printed("all(a, .b)"), "all(a, .b)");
    }

    #[test]
    fn parses_chains_and_slices() {
        assert_eq!(printed("a?.b.c"), "a?.b.c");
        assert_eq!(printed("a[1:2]"), "a[1:2]");
        assert_eq!(printed("a[:]"), "a[:]");
    }

    #[test]
    fn reports_unexpected_tokens() {
        assert_eq!(error("1 +"), "unexpected token EOF (1:3)\n | 1 +\n | ..^");
    }

    #[test]
    fn parses_numbers_in_every_base() {
        assert_eq!(printed("0x_FF"), "255");
        assert_eq!(printed("0b1010"), "10");
        assert_eq!(printed("0o17"), "15");
        assert_eq!(printed("1_000"), "1000");
        assert_eq!(printed("1.5e3"), "1500");
    }
}
