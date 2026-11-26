//! Helpers shared by the integration tests. Each test binary includes the
//! whole module but uses only part of it.
#![allow(dead_code)]

use std::rc::Rc;

use expr::file::Source;
use expr::govalue::{StringMap, Value};
use expr::{gojson, Config};

/// Compiles and runs an expression without an environment.
pub fn eval(input: &str) -> Result<Value, String> {
    eval_with(input, None)
}

/// Compiles and runs an expression against a JSON environment.
pub fn eval_env(input: &str, env_json: &str) -> Result<Value, String> {
    let env = gojson::decode_env(env_json).expect("the environment must be valid JSON");
    eval_with(input, Some(Rc::new(env)))
}

fn eval_with(input: &str, env: Option<Rc<StringMap>>) -> Result<Value, String> {
    let mut config = Config::new();
    if let Some(env) = &env {
        config.with_env(env.clone());
    }
    let program = expr::compile(input, &config).map_err(|err| err.to_string())?;
    expr::run(&program, env.as_ref()).map_err(|err| err.to_string())
}

/// Runs an expression and formats the result the way `%v` does.
pub fn eval_text(input: &str) -> Result<String, String> {
    eval(input).map(|value| value.format())
}

/// Runs an expression against an environment and formats the result.
pub fn eval_env_text(input: &str, env_json: &str) -> Result<String, String> {
    eval_env(input, env_json).map(|value| value.format())
}

/// The compile error of an expression, or `<nil>` when it compiles.
pub fn compile_error(input: &str) -> String {
    let config = Config::new();
    match expr::compile(input, &config) {
        Ok(_) => "<nil>".to_string(),
        Err(err) => err.to_string(),
    }
}

/// The compile error of an expression checked against an environment.
pub fn compile_error_env(input: &str, env_json: &str) -> String {
    let env = gojson::decode_env(env_json).expect("the environment must be valid JSON");
    let mut config = Config::new();
    config.with_env(Rc::new(env));
    match expr::compile(input, &config) {
        Ok(_) => "<nil>".to_string(),
        Err(err) => err.to_string(),
    }
}

/// The inferred type of an expression, as `-check` prints it.
pub fn type_of(input: &str) -> Result<String, String> {
    let config = Config::new();
    expr::compile(input, &config)
        .map(|program| program.node_type.to_string())
        .map_err(|err| err.to_string())
}

/// The inferred type of an expression checked against an environment.
pub fn type_of_env(input: &str, env_json: &str) -> Result<String, String> {
    let env = gojson::decode_env(env_json).expect("the environment must be valid JSON");
    let mut config = Config::new();
    config.with_env(Rc::new(env));
    expr::compile(input, &config)
        .map(|program| program.node_type.to_string())
        .map_err(|err| err.to_string())
}

/// The textual form of the optimized syntax tree.
pub fn optimized_tree(input: &str) -> String {
    let config = Config::new();
    let mut tree = expr::parser::parse(input, &config)
        .map_err(|err| err.bind(&Source::new(input)).to_string())
        .expect("the expression must parse");
    expr::checker::check(&mut tree, &config).expect("the expression must type check");
    expr::optimizer::optimize(&mut tree.node, &config).expect("optimization must succeed");
    tree.node.to_expr_string()
}

/// Checks every row of a table, reporting each mismatch with its case.
pub fn check_table<T: std::fmt::Debug + PartialEq>(
    name: &str,
    rows: impl IntoIterator<Item = (&'static str, T, T)>,
) {
    let mut failures = Vec::new();
    for (input, got, want) in rows {
        if got != want {
            failures.push(format!("{input}\n   got: {got:?}\n  want: {want:?}"));
        }
    }
    assert!(
        failures.is_empty(),
        "{name}: {} case(s) differ:\n{}",
        failures.len(),
        failures.join("\n")
    );
}
