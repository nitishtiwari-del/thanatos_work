//! The type checker, a port of `checker/checker.go`.

use std::rc::Rc;

use crate::ast::{Node, NodeKind, Tree};
use crate::builtin::{self, Function};
use crate::file::{Error as FileError, Location};
use crate::nature::{Check, Nature};
use crate::types::{Kind, Type};
use crate::{Config, Error};

struct VarScope {
    name: String,
    nature: Nature,
}

struct PredicateScope {
    collection: Nature,
    vars: Vec<VarScope>,
}

struct Checker<'a> {
    config: &'a Config,
    predicate_scopes: Vec<PredicateScope>,
    var_scopes: Vec<VarScope>,
    err: Option<FileError>,
}

/// Checks the tree and returns the type of the root node.
pub fn check(tree: &mut Tree, config: &Config) -> Result<Type, Error> {
    if let Some(timezone) = &config.timezone {
        // `Checker.PatchAndCheck` type checks the tree before running the
        // patchers, and again afterwards. The first pass leaves natures on the
        // tree, which the second pass reuses for call nodes.
        let mut first = Checker {
            config,
            predicate_scopes: Vec::new(),
            var_scopes: Vec::new(),
            err: None,
        };
        first.visit(&mut tree.node);
        apply_timezone(&mut tree.node, timezone);
    }
    let mut checker = Checker {
        config,
        predicate_scopes: Vec::new(),
        var_scopes: Vec::new(),
        err: None,
    };
    let nature = checker.visit(&mut tree.node);
    let typ = nature.typ.clone().unwrap_or(Type::Any);

    if let Some(err) = checker.err {
        return Err(Error::Located(err));
    }

    if config.expect != Kind::Invalid {
        if config.expect_any && nature.is_unknown() {
            return Ok(typ);
        }
        match config.expect {
            Kind::Int | Kind::Int64 | Kind::Float64 => {
                if !nature.is_number() {
                    return Err(Error::Plain(format!(
                        "expected {}, but got {}",
                        config.expect,
                        nature.describe()
                    )));
                }
            }
            expect => {
                if nature.kind != expect {
                    return Err(Error::Plain(format!(
                        "expected {}, but got {}",
                        expect,
                        nature.describe()
                    )));
                }
            }
        }
    }
    Ok(typ)
}

/// `patcher.WithTimezone`: passes the location to `date()` and `now()`.
fn apply_timezone(node: &mut Node, location: &Rc<crate::gotime::Location>) {
    node.walk(&mut |node| {
        if let NodeKind::Builtin {
            name, arguments, ..
        } = &mut node.kind
        {
            if name == "date" || name == "now" {
                let mut patched = vec![Node::new(
                    NodeKind::Constant(crate::govalue::Value::Location(location.clone())),
                    node.location,
                )];
                patched.append(arguments);
                *arguments = patched;
            }
        }
    });
}

impl<'a> Checker<'a> {
    fn error(&mut self, location: Location, message: String) -> Nature {
        if self.err.is_none() {
            self.err = Some(FileError::new(location, message));
        }
        Nature::unknown()
    }

    fn visit(&mut self, node: &mut Node) -> Nature {
        let nature = self.visit_kind(node);
        node.nature = nature.clone();
        nature
    }

    fn visit_kind(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        match &mut node.kind {
            NodeKind::Nil => Nature::of_nil(),
            NodeKind::Identifier(name) => {
                let name = name.clone();
                self.identifier(location, &name)
            }
            NodeKind::Integer(_) => Nature::from_type(Type::Int),
            NodeKind::Float(_) => Nature::from_type(Type::Float64),
            NodeKind::Bool(_) => Nature::from_type(Type::Bool),
            NodeKind::Str(_) => Nature::from_type(Type::Str),
            NodeKind::Bytes(_) => Nature::from_type(Type::byte_slice()),
            NodeKind::Constant(value) => Nature::of_value(value),
            NodeKind::Unary { .. } => self.unary(node),
            NodeKind::Binary { .. } => self.binary(node),
            NodeKind::Chain(inner) => self.visit(inner),
            NodeKind::Member { .. } => self.member(node),
            NodeKind::Slice { .. } => self.slice(node),
            NodeKind::Call { .. } => self.call(node),
            NodeKind::Builtin { .. } => self.builtin(node),
            NodeKind::Predicate(inner) => {
                let body = self.visit(inner);
                Nature::predicate(body)
            }
            NodeKind::Pointer(name) => {
                let name = name.clone();
                self.pointer(location, &name)
            }
            NodeKind::VariableDeclarator { .. } => self.variable_declarator(node),
            NodeKind::Sequence(nodes) => {
                if nodes.is_empty() {
                    return self.error(location, "empty sequence expression".to_string());
                }
                let mut last = Nature::unknown();
                for node in nodes.iter_mut() {
                    last = self.visit(node);
                }
                last
            }
            NodeKind::Conditional { .. } => self.conditional(node),
            NodeKind::Array(nodes) => {
                let mut previous = Nature::unknown();
                let mut same = true;
                for (i, node) in nodes.iter_mut().enumerate() {
                    let current = self.visit(node);
                    if i > 0 && current.kind != previous.kind {
                        same = false;
                    }
                    previous = current;
                }
                if same {
                    previous.make_array_of()
                } else {
                    Nature::from_type(Type::any_slice())
                }
            }
            NodeKind::Map(pairs) => {
                for pair in pairs.iter_mut() {
                    self.visit(pair);
                }
                Nature::from_type(Type::string_any_map())
            }
            NodeKind::Pair { key, value } => {
                self.visit(key);
                self.visit(value);
                Nature::of_nil()
            }
        }
    }

    fn identifier(&mut self, location: Location, name: &str) -> Nature {
        for scope in self.var_scopes.iter().rev() {
            if scope.name == name {
                return scope.nature.clone();
            }
        }
        if name == "$env" {
            return Nature::unknown();
        }
        self.ident(location, name, self.config.strict, true)
    }

    /// `Checker.ident`: the nature of an environment variable or a builtin.
    fn ident(&mut self, location: Location, name: &str, strict: bool, builtins: bool) -> Nature {
        if let Some(nature) = self.config.env_nature.get(name) {
            return nature;
        }
        if builtins {
            if let Some(function) = builtin::lookup(name) {
                if !self.config.is_builtin_disabled(name) {
                    return Nature::of_function(function);
                }
            }
        }
        if self.config.strict && strict {
            return self.error(location, format!("unknown name {name}"));
        }
        Nature::unknown()
    }

    fn unary(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::Unary {
            operator,
            node: inner,
        } = &mut node.kind
        else {
            unreachable!("unary node");
        };
        let operator = operator.clone();
        let nature = self.visit(inner).deref();
        match operator.as_str() {
            "!" | "not" => {
                if nature.is_bool() || nature.is_unknown() {
                    return Nature::from_type(Type::Bool);
                }
            }
            "+" | "-" => {
                if nature.is_number() {
                    return nature;
                }
                if nature.is_unknown() {
                    return Nature::unknown();
                }
            }
            other => {
                return self.error(location, format!("unknown operator ({other})"));
            }
        }
        self.error(
            location,
            format!(
                "invalid operation: {operator} (mismatched type {})",
                nature.describe()
            ),
        )
    }

    fn binary(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::Binary {
            operator,
            left,
            right,
        } = &mut node.kind
        else {
            unreachable!("binary node");
        };
        let operator = operator.clone();
        let l = self.visit(left).deref();
        let right_is_string_literal = right.as_string().map(|s| s.to_string());
        let r = self.visit(right).deref();

        let bool_type = || Nature::from_type(Type::Bool);
        match operator.as_str() {
            "==" | "!=" => {
                if l.comparable_to(&r) {
                    return bool_type();
                }
            }
            "or" | "||" | "and" | "&&" => {
                if l.is_bool() && r.is_bool() {
                    return bool_type();
                }
                if l.maybe_compatible(&r, &[Check::Bool]) {
                    return bool_type();
                }
            }
            "<" | ">" | ">=" | "<=" => {
                if l.is_number() && r.is_number()
                    || l.is_string() && r.is_string()
                    || l.is_time() && r.is_time()
                    || l.is_duration() && r.is_duration()
                {
                    return bool_type();
                }
                if l.maybe_compatible(
                    &r,
                    &[Check::Number, Check::String, Check::Time, Check::Duration],
                ) {
                    return bool_type();
                }
            }
            "-" => {
                if l.is_number() && r.is_number() {
                    return l.promote_numeric(&r);
                }
                if l.is_time() && r.is_time() {
                    return Nature::from_type(Type::Duration);
                }
                if l.is_time() && r.is_duration() {
                    return Nature::from_type(Type::Time);
                }
                if l.is_duration() && r.is_duration() {
                    return Nature::from_type(Type::Duration);
                }
                if l.maybe_compatible(&r, &[Check::Number, Check::Time, Check::Duration]) {
                    return Nature::unknown();
                }
            }
            "*" => {
                if l.is_number() && r.is_number() {
                    return l.promote_numeric(&r);
                }
                if l.is_number() && r.is_duration()
                    || l.is_duration() && r.is_number()
                    || l.is_duration() && r.is_duration()
                {
                    return Nature::from_type(Type::Duration);
                }
                if l.maybe_compatible(&r, &[Check::Number, Check::Duration]) {
                    return Nature::unknown();
                }
            }
            "/" | "**" | "^" => {
                if l.is_number() && r.is_number() {
                    return Nature::from_type(Type::Float64);
                }
                if l.maybe_compatible(&r, &[Check::Number]) {
                    return Nature::from_type(Type::Float64);
                }
            }
            "%" => {
                if l.is_integer && r.is_integer {
                    return Nature::from_type(Type::Int);
                }
                if l.maybe_compatible(&r, &[Check::Integer]) {
                    return Nature::from_type(Type::Int);
                }
            }
            "+" => {
                if l.is_number() && r.is_number() {
                    return l.promote_numeric(&r);
                }
                if l.is_string() && r.is_string() {
                    return Nature::from_type(Type::Str);
                }
                if l.is_time() && r.is_duration() || l.is_duration() && r.is_time() {
                    return Nature::from_type(Type::Time);
                }
                if l.is_duration() && r.is_duration() {
                    return Nature::from_type(Type::Duration);
                }
                if l.maybe_compatible(
                    &r,
                    &[Check::Number, Check::String, Check::Time, Check::Duration],
                ) {
                    return Nature::unknown();
                }
            }
            "in" => {
                if (l.is_string() || l.is_unknown()) && r.is_struct() {
                    return bool_type();
                }
                if r.is_map() {
                    let key = r.key();
                    if !l.is_unknown() && !l.assignable_to(&key) {
                        return self.error(
                            location,
                            format!(
                                "cannot use {} as type {} in map key",
                                l.describe(),
                                key.describe()
                            ),
                        );
                    }
                    return bool_type();
                }
                if r.is_array() {
                    let elem = r.elem();
                    if !l.comparable_to(&elem) {
                        return self.error(
                            location,
                            format!(
                                "cannot use {} as type {} in array",
                                l.describe(),
                                elem.describe()
                            ),
                        );
                    }
                    return bool_type();
                }
                if l.is_unknown() && r.is_any_of(&[Check::String, Check::Array, Check::Map]) {
                    return bool_type();
                }
                if r.is_unknown() {
                    return bool_type();
                }
            }
            "matches" => {
                if let Some(pattern) = &right_is_string_literal {
                    if let Err(message) = crate::goregexp::compile(pattern) {
                        return self.error(location, message);
                    }
                }
                if (l.is_string() || l.is_byte_slice()) && r.is_string() {
                    return bool_type();
                }
                if l.maybe_compatible(&r, &[Check::String]) {
                    return bool_type();
                }
            }
            "contains" | "startsWith" | "endsWith" => {
                if l.is_string() && r.is_string() {
                    return bool_type();
                }
                if l.maybe_compatible(&r, &[Check::String]) {
                    return bool_type();
                }
            }
            ".." => {
                if l.is_integer && r.is_integer || l.maybe_compatible(&r, &[Check::Integer]) {
                    let mut nature = Nature::from_type(Type::any_slice());
                    nature.reference = Some(Rc::new(Nature::from_type(Type::Int)));
                    return nature;
                }
            }
            "??" => {
                if l.nil && !r.nil {
                    return r;
                }
                if !l.nil && r.nil {
                    return l;
                }
                if l.nil && r.nil {
                    return Nature::of_nil();
                }
                if r.assignable_to(&l) {
                    return l;
                }
                return Nature::unknown();
            }
            other => {
                return self.error(location, format!("unknown operator ({other})"));
            }
        }
        self.error(
            location,
            format!(
                "invalid operation: {operator} (mismatched types {} and {})",
                l.describe(),
                r.describe()
            ),
        )
    }

    fn member(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::Member {
            node: base_node,
            property,
            optional,
            method,
        } = &mut node.kind
        else {
            unreachable!("member node");
        };
        let optional = *optional;
        let method = *method;

        // The `$env` pseudo variable.
        if base_node.is_identifier("$env") {
            if let Some(name) = property.as_string() {
                let name = name.to_string();
                let strict = if optional { false } else { self.config.strict };
                return self.ident(location, &name, strict, false);
            }
            return Nature::unknown();
        }

        let base = self.visit(base_node);
        let property_location = property.location;
        let mut prop = self.visit(property);
        let property_name = property.as_string().map(|s| s.to_string());

        if base.is_unknown() {
            return Nature::unknown();
        }

        if let Some(name) = &property_name {
            if base.nil {
                return self.error(location, format!("type nil has no field {name}"));
            }
            // Methods are defined on the type itself, without dereferencing.
            if let Some(nature) = base.method_by_name(name) {
                return nature;
            }
        }

        let base = base.deref();
        match base.kind {
            Kind::Map => {
                let key = base.key();
                if !prop.assignable_to(&key) {
                    let deref = prop.deref();
                    if deref.assignable_to(&key) {
                        prop = deref;
                    }
                }
                if !prop.assignable_to(&key) && !prop.is_unknown() {
                    return self.error(
                        property_location,
                        format!(
                            "cannot use {} to get an element from {}",
                            prop.describe(),
                            base.describe()
                        ),
                    );
                }
                if let Some(name) = &property_name {
                    if base.has_type_data {
                        if let Some(fields) = &base.fields {
                            if let Some(field) = fields.get(name) {
                                return field.clone();
                            }
                            if base.strict {
                                return self
                                    .error(property_location, format!("unknown field {name}"));
                            }
                        }
                    }
                }
                base.elem()
            }
            Kind::Array | Kind::Slice => {
                let prop = prop.deref();
                if !prop.is_integer && !prop.is_unknown() {
                    return self.error(
                        property_location,
                        format!(
                            "array elements can only be selected using an integer (got {})",
                            prop.describe()
                        ),
                    );
                }
                base.elem()
            }
            _ => match &property_name {
                Some(name) if method => self.error(
                    location,
                    format!("type {} has no method {name}", base.describe()),
                ),
                Some(name) => self.error(
                    location,
                    format!("type {} has no field {name}", base.describe()),
                ),
                None => self.error(
                    location,
                    format!("type {}[{}] is undefined", base.describe(), prop.describe()),
                ),
            },
        }
    }

    fn slice(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::Slice {
            node: base,
            from,
            to,
        } = &mut node.kind
        else {
            unreachable!("slice node");
        };
        let nature = self.visit(base);
        if nature.is_unknown() {
            return Nature::unknown();
        }
        if !matches!(nature.kind, Kind::String | Kind::Array | Kind::Slice) {
            return self.error(location, format!("cannot slice {}", nature.describe()));
        }
        if let Some(from) = from {
            let location = from.location;
            let bound = self.visit(from).deref();
            if !bound.is_integer && !bound.is_unknown() {
                return self.error(
                    location,
                    format!("non-integer slice index {}", bound.describe()),
                );
            }
        }
        if let Some(to) = to {
            let location = to.location;
            let bound = self.visit(to).deref();
            if !bound.is_integer && !bound.is_unknown() {
                return self.error(
                    location,
                    format!("non-integer slice index {}", bound.describe()),
                );
            }
        }
        nature
    }

    fn call(&mut self, node: &mut Node) -> Nature {
        // A type already set on the node, for instance by an earlier pass,
        // wins over the function's return type.
        if let Some(typ) = node.opt_type() {
            if typ != Type::Any {
                return node.nature.clone();
            }
        }

        let location = node.location;
        let NodeKind::Call { callee, arguments } = &mut node.kind else {
            unreachable!("call node");
        };

        if callee.is_identifier("$env") {
            let message = format!("{} is not callable", self.config.env_nature.describe());
            return self.error(location, message);
        }

        let mut callee_node =
            std::mem::replace(callee, Box::new(Node::new(NodeKind::Nil, location)));
        let mut arguments_taken = std::mem::take(arguments);
        let nature = self.visit(&mut callee_node);

        let result = if nature.is_unknown() {
            for argument in arguments_taken.iter_mut() {
                self.visit(argument);
            }
            Nature::unknown()
        } else if let Some(function) = nature.func {
            self.check_function(
                function,
                location,
                &mut arguments_taken,
                Some(&mut callee_node),
            )
        } else {
            let mut name = "function".to_string();
            if let NodeKind::Identifier(ident) = &callee_node.kind {
                name = ident.clone();
            }
            if let NodeKind::Member { property, .. } = &callee_node.kind {
                if let Some(property) = property.as_string() {
                    name = property.to_string();
                }
            }
            if nature.nil {
                self.error(
                    location,
                    format!("{name} is nil; cannot call nil as function"),
                )
            } else if nature.kind == Kind::Func {
                match self.check_arguments(&name, &nature, location, &mut arguments_taken) {
                    Ok(out) => out,
                    Err(err) => {
                        if self.err.is_none() {
                            self.err = Some(err);
                        }
                        Nature::unknown()
                    }
                }
            } else {
                self.error(location, format!("{} is not callable", nature.describe()))
            }
        };

        if let NodeKind::Call { callee, arguments } = &mut node.kind {
            *callee = callee_node;
            *arguments = arguments_taken;
        }
        result
    }

    /// `Checker.checkFunction`
    fn check_function(
        &mut self,
        function: &'static Function,
        location: Location,
        arguments: &mut [Node],
        mut callee: Option<&mut Box<Node>>,
    ) -> Nature {
        if let Some(validate) = function.validate {
            let mut types = Vec::with_capacity(arguments.len());
            for argument in arguments.iter_mut() {
                let nature = self.visit(argument);
                if nature.is_unknown() {
                    types.push(Some(Type::Any));
                } else {
                    types.push(nature.typ.clone());
                }
            }
            return match validate(&types) {
                Ok(typ) => Nature::from_type(typ),
                Err(message) => self.error(location, message),
            };
        }
        if function.types.is_empty() {
            let nature = Nature::from_type(function.signature());
            return match self.check_arguments(function.name, &nature, location, arguments) {
                Ok(out) => out,
                Err(err) => {
                    if self.err.is_none() {
                        self.err = Some(err);
                    }
                    Nature::unknown()
                }
            };
        }
        let mut last_err: Option<FileError> = None;
        for typ in &function.types {
            let nature = Nature::from_type(typ.clone());
            match self.check_arguments(function.name, &nature, location, arguments) {
                Ok(out) => {
                    // Record the matching overload so the compiler knows which
                    // signature to use.
                    if let Some(callee) = callee.as_mut() {
                        callee.set_type(typ.clone());
                    }
                    return out;
                }
                Err(err) => last_err = Some(err),
            }
        }
        if let Some(err) = last_err {
            if self.err.is_none() {
                self.err = Some(err);
            }
            return Nature::unknown();
        }
        self.error(
            location,
            format!("no matching overload for {}", function.name),
        )
    }

    /// `Checker.checkArguments`
    fn check_arguments(
        &mut self,
        name: &str,
        func: &Nature,
        location: Location,
        arguments: &mut [Node],
    ) -> Result<Nature, FileError> {
        if func.is_unknown() {
            return Ok(Nature::unknown());
        }
        let num_out = func.num_out();
        if num_out == 0 {
            return Err(FileError::new(
                location,
                format!("func {name} doesn't return value"),
            ));
        }
        if num_out > 2 {
            return Err(FileError::new(
                location,
                format!("func {name} returns more then two values"),
            ));
        }

        // A method's receiver counts as its first input.
        let mut num_in = func.num_in();
        let mut in_offset = 0usize;
        if func.method {
            num_in -= 1;
            in_offset = 1;
        }

        let variadic = func.is_variadic();
        let mut err = None;
        if variadic {
            if arguments.len() + 1 < num_in {
                err = Some(FileError::new(
                    location,
                    format!("not enough arguments to call {name}"),
                ));
            }
        } else {
            if arguments.len() > num_in {
                err = Some(FileError::new(
                    location,
                    format!("too many arguments to call {name}"),
                ));
            }
            if arguments.len() < num_in {
                err = Some(FileError::new(
                    location,
                    format!("not enough arguments to call {name}"),
                ));
            }
        }

        if let Some(err) = err {
            // Still visit the arguments so they get natures.
            for argument in arguments.iter_mut() {
                self.visit(argument);
            }
            return Err(err);
        }

        for (i, argument) in arguments.iter_mut().enumerate() {
            let argument_nature = self.visit(argument);
            let argument_location = argument.location;
            let want = if variadic && i + 1 >= num_in {
                func.in_elem(num_in - 1 + in_offset)
            } else {
                func.in_at(i + in_offset)
            };

            if want.is_float && argument_nature.is_integer {
                replace_integers_with_floats(argument, &want);
                continue;
            }
            if want.is_integer && argument_nature.is_integer && argument_nature.kind != want.kind {
                replace_integer_types(argument, &want);
                continue;
            }
            if argument_nature.nil {
                if matches!(want.kind, Kind::Ptr | Kind::Interface) {
                    continue;
                }
                return Err(FileError::new(
                    argument_location,
                    format!(
                        "cannot use nil as argument (type {}) to call {name}",
                        want.describe()
                    ),
                ));
            }

            let mut assignable = argument_nature.assignable_to(&want);
            if !assignable && argument_nature.is_pointer() {
                assignable = argument_nature.deref().assignable_to(&want);
            }
            if !assignable && !argument_nature.is_unknown() {
                return Err(FileError::new(
                    argument_location,
                    // The trailing space is present in the Go message.
                    format!(
                        "cannot use {} as argument (type {}) to call {name} ",
                        argument_nature.describe(),
                        want.describe()
                    ),
                ));
            }
        }

        Ok(func.out_at(0))
    }

    fn pointer(&mut self, location: Location, name: &str) -> Nature {
        let Some(scope) = self.predicate_scopes.last() else {
            return self.error(
                location,
                "cannot use pointer accessor outside predicate".to_string(),
            );
        };
        if name.is_empty() {
            if scope.collection.is_unknown() {
                return Nature::unknown();
            }
            if matches!(scope.collection.kind, Kind::Array | Kind::Slice) {
                return scope.collection.elem();
            }
            let message = format!("cannot use {} as array", describe_scope(scope));
            return self.error(location, message);
        }
        for var in &scope.vars {
            if var.name == name {
                return var.nature.clone();
            }
        }
        self.error(location, format!("unknown pointer #{name}"))
    }

    fn variable_declarator(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::VariableDeclarator { name, value, expr } = &mut node.kind else {
            unreachable!("variable declarator node");
        };
        let name = name.clone();
        if self.config.env_nature.get(&name).is_some() {
            return self.error(location, format!("cannot redeclare {name}"));
        }
        if builtin::lookup(&name).is_some() && !self.config.is_builtin_disabled(&name) {
            return self.error(location, format!("cannot redeclare builtin {name}"));
        }
        if self.var_scopes.iter().any(|scope| scope.name == name) {
            return self.error(location, format!("cannot redeclare variable {name}"));
        }
        let nature = self.visit(value);
        self.var_scopes.push(VarScope { name, nature });
        let result = self.visit(expr);
        self.var_scopes.pop();
        result
    }

    fn conditional(&mut self, node: &mut Node) -> Nature {
        let NodeKind::Conditional {
            cond, exp1, exp2, ..
        } = &mut node.kind
        else {
            unreachable!("conditional node");
        };
        let cond_location = cond.location;
        let c = self.visit(cond).deref();
        if !c.is_bool() && !c.is_unknown() {
            return self.error(
                cond_location,
                format!(
                    "non-bool expression (type {}) used as condition",
                    c.describe()
                ),
            );
        }
        let t1 = self.visit(exp1);
        let t2 = self.visit(exp2);
        if t1.nil && !t2.nil {
            return t2;
        }
        if !t1.nil && t2.nil {
            return t1;
        }
        if t1.nil && t2.nil {
            return Nature::of_nil();
        }
        if t1.assignable_to(&t2) {
            if t1.is_array() && t2.is_array() {
                let e1 = t1.elem();
                let e2 = t2.elem();
                if !e1.assignable_to(&e2) || !e2.assignable_to(&e1) {
                    return Nature::from_type(Type::any_slice());
                }
            }
            return t1;
        }
        Nature::unknown()
    }

    fn begin(&mut self, collection: Nature, vars: Vec<VarScope>) {
        self.predicate_scopes
            .push(PredicateScope { collection, vars });
    }

    fn end(&mut self) {
        self.predicate_scopes.pop();
    }

    /// Checks the collection argument shared by all predicate builtins.
    fn collection_of(&mut self, name: &str, arguments: &mut [Node]) -> Result<Nature, Nature> {
        let location = arguments[0].location;
        let collection = self.visit(&mut arguments[0]).deref();
        if !collection.is_array() && !collection.is_unknown() {
            return Err(self.error(
                location,
                format!(
                    "builtin {name} takes only array (got {})",
                    collection.describe()
                ),
            ));
        }
        Ok(collection)
    }

    fn builtin(&mut self, node: &mut Node) -> Nature {
        let location = node.location;
        let NodeKind::Builtin {
            name, arguments, ..
        } = &mut node.kind
        else {
            unreachable!("builtin node");
        };
        let name = name.clone();
        let mut arguments_taken = std::mem::take(arguments);
        let result = self.builtin_inner(&name, location, &mut arguments_taken);
        if let NodeKind::Builtin { arguments, .. } = &mut node.kind {
            *arguments = arguments_taken;
        }
        result
    }

    fn builtin_inner(&mut self, name: &str, location: Location, arguments: &mut [Node]) -> Nature {
        /// The shape a predicate must have for the checker to accept it.
        fn is_single_argument_predicate(predicate: &Nature) -> bool {
            predicate.is_func()
                && predicate.num_out() == 1
                && predicate.num_in() == 1
                && predicate.is_first_arg_unknown()
        }

        match name {
            "all" | "none" | "any" | "one" | "filter" | "find" | "findLast" | "findIndex"
            | "findLastIndex" | "count" | "map" | "sum" | "groupBy" | "sortBy" | "reduce" => {}
            _ => {
                if let Some(function) = builtin::lookup(name) {
                    if name == "get" {
                        return self.check_builtin_get(location, arguments);
                    }
                    return self.check_function(function, location, arguments, None);
                }
                return self.error(location, format!("unknown builtin {name}"));
            }
        }

        let collection = match self.collection_of(name, arguments) {
            Ok(collection) => collection,
            Err(nature) => return nature,
        };

        let predicate_error = |checker: &mut Self, location: Location, two: bool| {
            let message = if two {
                "predicate should has two input and one output param"
            } else {
                "predicate should has one input and one output param"
            };
            checker.error(location, message.to_string())
        };

        match name {
            "all" | "none" | "any" | "one" | "find" | "findLast" | "findIndex"
            | "findLastIndex" | "filter" => {
                let predicate_location = arguments[1].location;
                self.begin(collection.clone(), Vec::new());
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if !is_single_argument_predicate(&predicate) {
                    return predicate_error(self, predicate_location, false);
                }
                let out = predicate.out_at(0);
                if !out.is_bool() && !out.is_unknown() {
                    return self.error(
                        predicate_location,
                        format!("predicate should return boolean (got {})", out.describe()),
                    );
                }
                match name {
                    "filter" => {
                        if collection.is_unknown() {
                            return Nature::from_type(Type::any_slice());
                        }
                        collection.elem().make_array_of()
                    }
                    "find" | "findLast" => {
                        if collection.is_unknown() {
                            return Nature::unknown();
                        }
                        collection.elem()
                    }
                    "findIndex" | "findLastIndex" => Nature::from_type(Type::Int),
                    _ => Nature::from_type(Type::Bool),
                }
            }
            "count" => {
                if arguments.len() == 1 {
                    return Nature::from_type(Type::Int);
                }
                let predicate_location = arguments[1].location;
                self.begin(collection, Vec::new());
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if !is_single_argument_predicate(&predicate) {
                    return predicate_error(self, predicate_location, false);
                }
                let out = predicate.out_at(0);
                if !out.is_bool() && !out.is_unknown() {
                    return self.error(
                        predicate_location,
                        format!("predicate should return boolean (got {})", out.describe()),
                    );
                }
                Nature::from_type(Type::Int)
            }
            "map" => {
                let predicate_location = arguments[1].location;
                self.begin(
                    collection,
                    vec![VarScope {
                        name: "index".to_string(),
                        nature: Nature::from_type(Type::Int),
                    }],
                );
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if !is_single_argument_predicate(&predicate) {
                    return predicate_error(self, predicate_location, false);
                }
                match &predicate.reference {
                    Some(body) => body.make_array_of(),
                    None => Nature::from_type(Type::any_slice()),
                }
            }
            "sum" => {
                if arguments.len() == 2 {
                    self.begin(collection, Vec::new());
                    let predicate = self.visit(&mut arguments[1]);
                    self.end();
                    if is_single_argument_predicate(&predicate) {
                        return predicate.out_at(0);
                    }
                    // Go falls through to the generic builtin check.
                    let function = builtin::lookup("sum").expect("sum is a builtin");
                    return self.check_function(function, location, arguments, None);
                }
                if collection.is_unknown() {
                    return Nature::unknown();
                }
                collection.elem()
            }
            "groupBy" => {
                let predicate_location = arguments[1].location;
                self.begin(collection.clone(), Vec::new());
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if !is_single_argument_predicate(&predicate) {
                    return predicate_error(self, predicate_location, false);
                }
                let elements = collection.elem().make_array_of();
                let mut nature = Nature::from_type(Type::map_of(Type::Any, Type::any_slice()));
                nature.reference = Some(Rc::new(elements));
                nature
            }
            "sortBy" => {
                let predicate_location = arguments[1].location;
                self.begin(collection.clone(), Vec::new());
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if arguments.len() == 3 {
                    let order_location = arguments[2].location;
                    let order = self.visit(&mut arguments[2]);
                    if !order.is_string() && !order.is_unknown() {
                        return self.error(
                            order_location,
                            format!(
                                "sortBy order argument must be a string (got {})",
                                order.describe()
                            ),
                        );
                    }
                }
                if !is_single_argument_predicate(&predicate) {
                    return predicate_error(self, predicate_location, false);
                }
                collection
            }
            "reduce" => {
                let predicate_location = arguments[1].location;
                self.begin(
                    collection,
                    vec![
                        VarScope {
                            name: "index".to_string(),
                            nature: Nature::from_type(Type::Int),
                        },
                        VarScope {
                            name: "acc".to_string(),
                            nature: Nature::unknown(),
                        },
                    ],
                );
                let predicate = self.visit(&mut arguments[1]);
                self.end();
                if arguments.len() == 3 {
                    self.visit(&mut arguments[2]);
                }
                if predicate.is_func() && predicate.num_out() == 1 {
                    return match &predicate.reference {
                        Some(body) => (**body).clone(),
                        None => Nature::unknown(),
                    };
                }
                predicate_error(self, predicate_location, true)
            }
            _ => self.error(location, format!("unknown builtin {name}")),
        }
    }

    /// `Checker.checkBuiltinGet`
    fn check_builtin_get(&mut self, location: Location, arguments: &mut [Node]) -> Nature {
        if arguments.len() != 2 {
            return self.error(
                location,
                format!(
                    "invalid number of arguments (expected 2, got {})",
                    arguments.len()
                ),
            );
        }
        let base_is_env = arguments[0].is_identifier("$env");
        let key = arguments[1].as_string().map(|s| s.to_string());
        let base_location = arguments[0].location;
        let prop_location = arguments[1].location;
        let base = self.visit(&mut arguments[0]);
        let prop = self.visit(&mut arguments[1]).deref();

        if base_is_env {
            if let Some(key) = key {
                if let Some(nature) = self.config.env_nature.get(&key) {
                    return nature;
                }
            }
            return Nature::unknown();
        }
        if base.is_unknown() {
            return Nature::unknown();
        }
        match base.kind {
            Kind::Slice | Kind::Array => {
                if !prop.is_integer && !prop.is_unknown() {
                    return self.error(
                        prop_location,
                        format!("non-integer slice index {}", prop.describe()),
                    );
                }
                base.elem()
            }
            Kind::Map => {
                let key = base.key();
                if !prop.assignable_to(&key) && !prop.is_unknown() {
                    return self.error(
                        prop_location,
                        format!(
                            "cannot use {} to get an element from {}",
                            prop.describe(),
                            base.describe()
                        ),
                    );
                }
                base.elem()
            }
            _ => self.error(
                base_location,
                format!("type {} does not support indexing", base.describe()),
            ),
        }
    }
}

fn describe_scope(scope: &PredicateScope) -> String {
    // Go prints the whole predicateScope struct with %v here. The branch is
    // unreachable, because the collection is always an array or unknown.
    format!("{{{} []}}", scope.collection.describe())
}

/// `traverseAndReplaceIntegerNodesWithFloatNodes`
fn replace_integers_with_floats(node: &mut Node, want: &Nature) {
    match &mut node.kind {
        NodeKind::Integer(value) => {
            let value = *value as f64;
            node.kind = NodeKind::Float(value);
            if let Some(typ) = &want.typ {
                node.set_type(typ.clone());
            }
        }
        NodeKind::Unary { node: inner, .. } => replace_integers_with_floats(inner, want),
        NodeKind::Binary {
            operator,
            left,
            right,
        } => {
            if matches!(operator.as_str(), "+" | "-" | "*") {
                replace_integers_with_floats(left, want);
                replace_integers_with_floats(right, want);
            }
        }
        _ => {}
    }
}

/// `traverseAndReplaceIntegerNodesWithIntegerNodes`
fn replace_integer_types(node: &mut Node, want: &Nature) {
    match &mut node.kind {
        NodeKind::Integer(_) => {
            if let Some(typ) = &want.typ {
                node.set_type(typ.clone());
            }
        }
        NodeKind::Unary { .. } => {
            if let Some(typ) = &want.typ {
                node.set_type(typ.clone());
            }
            if let NodeKind::Unary { node: inner, .. } = &mut node.kind {
                replace_integer_types(inner, want);
            }
        }
        NodeKind::Binary {
            operator,
            left,
            right,
        } => {
            if matches!(operator.as_str(), "+" | "-" | "*") {
                replace_integer_types(left, want);
                replace_integer_types(right, want);
            }
        }
        _ => {}
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::parser;

    fn check_type(input: &str) -> Result<String, String> {
        let config = Config::new();
        let mut tree = parser::parse(input, &config).map_err(|e| e.message)?;
        check(&mut tree, &config)
            .map(|t| t.to_string())
            .map_err(|e| e.to_string())
    }

    #[test]
    fn infers_types_like_go() {
        assert_eq!(check_type("1").unwrap(), "int");
        assert_eq!(check_type("1.5").unwrap(), "float64");
        assert_eq!(check_type("nil").unwrap(), "interface {}");
        assert_eq!(check_type("[1, 2]").unwrap(), "[]interface {}");
        assert_eq!(check_type("{a: 1}").unwrap(), "map[string]interface {}");
        assert_eq!(check_type("1..2").unwrap(), "[]interface {}");
        assert_eq!(check_type("split(\"a\", \"b\")").unwrap(), "[]string");
        assert_eq!(
            check_type("groupBy([1], #)").unwrap(),
            "map[interface {}][]interface {}"
        );
        assert_eq!(check_type("b\"a\"").unwrap(), "[]uint8");
    }

    #[test]
    fn reports_mismatched_operations() {
        assert_eq!(
            check_type("\"a\" + 1").unwrap_err(),
            "invalid operation: + (mismatched types string and int)"
        );
        assert_eq!(
            check_type("1 + nil").unwrap_err(),
            "invalid operation: + (mismatched types int and unknown)"
        );
    }

    #[test]
    fn reports_regexp_errors_like_go() {
        assert_eq!(
            check_type("\"a\" matches \"(\"").unwrap_err(),
            "error parsing regexp: missing closing ): `(`"
        );
    }
}
