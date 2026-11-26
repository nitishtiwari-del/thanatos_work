//! Tests for the `expr` command: its flags, output formats, messages and exit
//! statuses.

mod common;

use std::io::Write;
use std::process::{Command, Stdio};

/// The result of one run of the command.
#[derive(Debug, PartialEq, Eq)]
struct Output {
    status: i32,
    stdout: String,
    stderr: String,
}

fn run(args: &[&str]) -> Output {
    run_with_stdin(args, "")
}

fn run_with_stdin(args: &[&str], stdin: &str) -> Output {
    let binary = env!("CARGO_BIN_EXE_expr");
    let mut child = Command::new(binary)
        .args(args)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("the command must start");
    child
        .stdin
        .take()
        .expect("stdin")
        .write_all(stdin.as_bytes())
        .expect("writing to stdin must succeed");
    let output = child.wait_with_output().expect("the command must finish");
    Output {
        status: output.status.code().unwrap_or(-1),
        stdout: String::from_utf8_lossy(&output.stdout).into_owned(),
        stderr: String::from_utf8_lossy(&output.stderr).into_owned(),
    }
}

fn ok(stdout: &str) -> Output {
    Output {
        status: 0,
        stdout: stdout.to_string(),
        stderr: String::new(),
    }
}

fn failed(status: i32, stderr: &str) -> Output {
    Output {
        status,
        stdout: String::new(),
        stderr: stderr.to_string(),
    }
}

#[test]
fn prints_the_result_of_an_expression() {
    assert_eq!(run(&["1 + 2"]), ok("3\n"));
    assert_eq!(run(&["-env", "{\"a\":2}", "a * 3"]), ok("6\n"));
    assert_eq!(run(&["[1, 2]"]), ok("[1 2]\n"));
    assert_eq!(run(&["{b: 2, a: 1}"]), ok("map[a:1 b:2]\n"));
    assert_eq!(run(&["nil"]), ok("<nil>\n"));
}

#[test]
fn supports_every_output_format() {
    assert_eq!(run(&["-output", "value", "1.5"]), ok("1.5\n"));
    assert_eq!(run(&["-output", "typed", "1.5"]), ok("float64 1.5\n"));
    assert_eq!(run(&["-output", "typed", "nil"]), ok("<nil> <nil>\n"));
    assert_eq!(run(&["-output", "json", "{a: 1}"]), ok("{\"a\":1}\n"));
    assert_eq!(
        run(&["-output", "json", "1/0"]),
        failed(4, "json: unsupported value: +Inf\n")
    );
}

#[test]
fn checks_without_running() {
    assert_eq!(run(&["-check", "1 + 2"]), ok("int\n"));
    assert_eq!(run(&["-check", "nil"]), ok("interface {}\n"));
    assert_eq!(run(&["-check", "[1]"]), ok("[]interface {}\n"));
    assert_eq!(run(&["-check", "now()"]), ok("time.Time\n"));
}

#[test]
fn reports_compile_and_run_errors() {
    assert_eq!(
        run(&["1 +"]),
        failed(1, "unexpected token EOF (1:3)\n | 1 +\n | ..^\n")
    );
    assert_eq!(
        run(&["-env", "{\"a\":1}", "a.b"]),
        failed(1, "type int has no field b (1:3)\n | a.b\n | ..^\n")
    );
    assert_eq!(
        run(&["-env", "{\"a\":[1]}", "a[5]"]),
        failed(
            3,
            "index out of range: 5 (array length is 1) (1:2)\n | a[5]\n | .^\n"
        )
    );
}

#[test]
fn reports_usage_errors() {
    let missing = run(&[]);
    assert_eq!(missing.status, 2);
    assert!(missing.stderr.starts_with("expr: missing expression\n"));
    assert!(missing.stderr.contains("usage: expr [flags] EXPRESSION\n"));

    let unknown = run(&["-nope", "1"]);
    assert_eq!(unknown.status, 2);
    assert!(unknown
        .stderr
        .starts_with("flag provided but not defined: -nope\n"));

    let format = run(&["-output", "bad", "1"]);
    assert_eq!(format.status, 2);
    assert!(format
        .stderr
        .starts_with("expr: invalid output format \"bad\"\n"));

    // Failures while building the options do not print the usage text.
    assert_eq!(
        run(&["-as", "nope", "1"]),
        failed(2, "expr: unknown kind \"nope\"\n")
    );
    assert_eq!(
        run(&["-timezone", "Nope/Nope", "1"]),
        failed(2, "expr: unknown time zone Nope/Nope\n")
    );
    assert_eq!(
        run(&["-env", "[1]", "1"]),
        failed(
            2,
            "expr: invalid environment: the environment must be a JSON object, not an array\n"
        )
    );
    let both = run(&["-env", "{\"a\":1}", "-env-file", "x", "1"]);
    assert_eq!(both.status, 2);
    assert!(both
        .stderr
        .starts_with("expr: -env and -env-file cannot be used together\n"));
}

#[test]
fn reads_the_expression_and_environment_from_standard_input() {
    assert_eq!(run_with_stdin(&["-file", "-"], "2 * 3"), ok("6\n"));
    assert_eq!(
        run_with_stdin(&["-env-file", "-", "a + 1"], "{\"a\":41}"),
        ok("42\n")
    );
    let both = run(&["-file", "-", "-env-file", "-", "1"]);
    assert_eq!(both.status, 2);
    assert!(both
        .stderr
        .starts_with("expr: standard input can be read only once\n"));
}

#[test]
fn honours_the_as_flag() {
    assert_eq!(run(&["-as", "int", "1.9"]), ok("1\n"));
    assert_eq!(run(&["-as", "int64", "1"]), ok("1\n"));
    assert_eq!(run(&["-as", "float64", "1"]), ok("1\n"));
    assert_eq!(run(&["-as", "bool", "1 > 0"]), ok("true\n"));
    assert_eq!(run(&["-as", "any", "1"]), ok("1\n"));
    assert_eq!(
        run(&["-as", "string", "1"]),
        failed(1, "expected string, but got int\n")
    );
    assert_eq!(
        run(&["-warn-on-any", "1"]),
        failed(
            1,
            "WarnOnAny() works only with combination with AsInt(), AsBool(), etc. options\n"
        )
    );
    assert_eq!(
        run(&["-allow-undefined", "-as", "int", "-warn-on-any", "x"]),
        failed(1, "expected int, but got unknown\n")
    );
}

#[test]
fn honours_the_builtin_flags() {
    // A disabled builtin becomes an ordinary name, which the environment
    // cannot provide.
    assert_eq!(
        run(&["-disable", "len", "-allow-undefined", "len"]),
        failed(3, "cannot fetch len from <nil> (1:1)\n | len\n | ^\n")
    );
    assert_eq!(
        run(&["-disable", "len", "-enable", "len", "len([1])"]),
        ok("1\n")
    );
    assert_eq!(
        run(&["-disable", "all", "-enable", "len", "len([1])"]),
        ok("1\n")
    );
    let disabled_if = run(&["-disable-if", "if true { 1 } else { 2 }"]);
    assert_eq!(disabled_if.status, 1);
    assert!(disabled_if
        .stderr
        .starts_with("unexpected token Identifier(\"true\")"));
}

#[test]
fn honours_the_optimizer_flags() {
    assert_eq!(run(&["-no-optimize", "1 + 2"]), ok("3\n"));
    assert_eq!(
        run(&["-no-optimize", "1 % 0"]),
        failed(
            3,
            "runtime error: integer divide by zero (1:3)\n | 1 % 0\n | ..^\n"
        )
    );
    assert_eq!(
        run(&["1 % 0"]),
        failed(1, "integer divide by zero (1:3)\n | 1 % 0\n | ..^\n")
    );
    assert_eq!(run(&["-no-short-circuit", "true or 1 == 1"]), ok("true\n"));
}

#[test]
fn honours_the_node_budget_flag() {
    assert_eq!(run(&["-max-nodes", "0", "1+1+1+1"]), ok("4\n"));
    let budget = run(&["-max-nodes", "3", "1+1+1"]);
    assert_eq!(budget.status, 1);
    assert!(budget
        .stderr
        .starts_with("compilation failed: expression exceeds maximum allowed nodes"));
}

#[test]
fn honours_the_timezone_flag() {
    assert_eq!(
        run(&["-timezone", "Europe/Berlin", "date(\"2024-01-01\")"]),
        ok("2024-01-01 00:00:00 +0100 CET\n")
    );
    assert_eq!(
        run(&["-timezone", "UTC", "date(\"2024-01-01\")"]),
        ok("2024-01-01 00:00:00 +0000 UTC\n")
    );
}
