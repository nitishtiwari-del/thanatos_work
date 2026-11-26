//! Type checker tests, adapted from `checker/checker_test.go`. The upstream
//! tables use a Go struct environment; the cases here use the JSON
//! environment the command provides.

mod common;

use common::{check_table, compile_error, compile_error_env, type_of, type_of_env};

const ENV: &str = r#"{
    "Int": 1,
    "Float": 1.5,
    "String": "string",
    "Bool": true,
    "Nil": null,
    "ArrayOfInt": [1, 2, 3],
    "ArrayOfString": ["a", "b"],
    "Map": {"Inner": {"Value": 1}, "Value": 2}
}"#;

#[test]
fn infers_the_type_of_an_expression() {
    let cases: &[(&str, &str)] = &[
        ("1", "int"),
        ("1.5", "float64"),
        ("\"a\"", "string"),
        ("b\"a\"", "[]uint8"),
        ("true", "bool"),
        ("nil", "interface {}"),
        ("1 + 1", "int"),
        ("1 + 1.5", "float64"),
        ("1 / 2", "float64"),
        ("1 % 2", "int"),
        ("2 ** 3", "float64"),
        ("1 == 1", "bool"),
        ("1 < 2", "bool"),
        ("\"a\" + \"b\"", "string"),
        ("\"a\" matches \"b\"", "bool"),
        ("[1, 2]", "[]interface {}"),
        ("[1, \"a\"]", "[]interface {}"),
        ("{a: 1}", "map[string]interface {}"),
        ("1..3", "[]interface {}"),
        ("len([1])", "int"),
        ("abs(-1)", "int"),
        ("abs(-1.5)", "float64"),
        ("ceil(1)", "float64"),
        ("int(\"1\")", "int"),
        ("float(\"1\")", "float64"),
        ("string(1)", "string"),
        ("split(\"a\", \"b\")", "[]string"),
        ("join([\"a\"])", "string"),
        ("keys({})", "[]interface {}"),
        ("values({})", "[]interface {}"),
        ("toPairs({})", "[]interface {}"),
        ("fromPairs([])", "map[interface {}]interface {}"),
        ("sort([1])", "[]interface {}"),
        ("reverse([1])", "[]interface {}"),
        ("concat([1], [2])", "[]interface {}"),
        ("flatten([1])", "[]interface {}"),
        ("uniq([1])", "[]interface {}"),
        ("take([1], 1)", "[]interface {}"),
        ("first([1])", "interface {}"),
        ("now()", "time.Time"),
        ("duration(\"1h\")", "time.Duration"),
        ("date(\"2024-01-01\")", "time.Time"),
        ("timezone(\"UTC\")", "*time.Location"),
        ("now() - now()", "time.Duration"),
        ("now() + duration(\"1h\")", "time.Time"),
        ("duration(\"1h\").Hours()", "float64"),
        ("now().Unix()", "int64"),
        ("now().Month()", "time.Month"),
        ("now().Weekday()", "time.Weekday"),
        ("now().Location()", "*time.Location"),
        ("filter([1], # > 0)", "[]interface {}"),
        ("map([1], # * 2)", "[]interface {}"),
        ("all([1], # > 0)", "bool"),
        ("count([1], # > 0)", "int"),
        ("find([1], # > 0)", "int"),
        ("findIndex([1], # > 0)", "int"),
        ("groupBy([1], #)", "map[interface {}][]interface {}"),
        ("sortBy([1], #)", "[]interface {}"),
        ("reduce([1], #acc + #)", "interface {}"),
        ("let x = 1; x", "int"),
        ("true ? 1 : 2", "int"),
        ("if true { 1 } else { 2 }", "int"),
        ("nil ?? 1", "int"),
        ("1 ?? nil", "int"),
        ("nil ?? nil", "interface {}"),
    ];
    check_table(
        "infers_the_type_of_an_expression",
        cases
            .iter()
            .map(|(input, want)| (*input, type_of(input), Ok(want.to_string()))),
    );
}

#[test]
fn infers_types_from_the_environment() {
    let cases: &[(&str, &str)] = &[
        ("Int", "int"),
        ("Int + 1", "int"),
        ("Float", "float64"),
        ("String", "string"),
        ("Bool", "bool"),
        ("Nil", "interface {}"),
        ("ArrayOfInt", "[]interface {}"),
        ("ArrayOfInt[0]", "interface {}"),
        ("Map", "map[string]interface {}"),
        ("Map.Value", "interface {}"),
        ("Map.Inner.Value", "interface {}"),
        ("len(ArrayOfInt)", "int"),
        ("filter(ArrayOfInt, # > 1)", "[]interface {}"),
        ("sum(ArrayOfInt)", "interface {}"),
        ("$env", "interface {}"),
        ("$env.Int", "int"),
        ("get($env, \"Int\")", "int"),
    ];
    check_table(
        "infers_types_from_the_environment",
        cases
            .iter()
            .map(|(input, want)| (*input, type_of_env(input, ENV), Ok(want.to_string()))),
    );
}

#[test]
fn reports_type_errors() {
    let cases: &[(&str, &str)] = &[
        (
            "\"a\" + 1",
            "invalid operation: + (mismatched types string and int)",
        ),
        (
            "1 + true",
            "invalid operation: + (mismatched types int and bool)",
        ),
        (
            "1 - \"a\"",
            "invalid operation: - (mismatched types int and string)",
        ),
        (
            "1 % 1.5",
            "invalid operation: % (mismatched types int and float64)",
        ),
        ("-\"a\"", "invalid operation: - (mismatched type string)"),
        ("!1", "invalid operation: ! (mismatched type int)"),
        (
            "1 and true",
            "invalid operation: and (mismatched types int and bool)",
        ),
        (
            "\"a\" contains 1",
            "invalid operation: contains (mismatched types string and int)",
        ),
        (
            "1 in \"a\"",
            "invalid operation: in (mismatched types int and string)",
        ),
        (
            "[1].foo",
            "array elements can only be selected using an integer (got string)",
        ),
        // The lexer reads `1.f` as a number, so this never reaches the checker.
        ("1.foo", "bad number syntax: \"1.f\""),
        ("nil.foo", "unexpected token Operator(\".\")"),
        ("1[0]", "unexpected token Bracket(\"[\")"),
        ("\"a\"[0]", "type string[int] is undefined"),
        (
            "[1][\"a\"]",
            "array elements can only be selected using an integer (got string)",
        ),
        ("[1,2][1:\"a\"]", "non-integer slice index string"),
        ("true ? 1", "unexpected token EOF"),
        (
            "1 ? 2 : 3",
            "non-bool expression (type int) used as condition",
        ),
        ("len()", "invalid number of arguments (expected 1, got 0)"),
        ("len(1)", "invalid argument for len (type int)"),
        ("len(nil)", "invalid argument for len (type %!s(<nil>))"),
        ("abs(\"a\")", "invalid argument for abs (type string)"),
        ("max()", "not enough arguments to call max"),
        ("max(\"a\")", "invalid argument for max (type string)"),
        ("keys([1])", "cannot get keys from []interface {}"),
        (
            "upper(1)",
            "cannot use int as argument (type string) to call upper ",
        ),
        (
            "filter(1, true)",
            "builtin filter takes only array (got int)",
        ),
        (
            "filter([1], 1)",
            "predicate should return boolean (got int)",
        ),
        ("map([1], #acc)", "unknown pointer #acc"),
        ("#", "unexpected token Operator(\"#\")"),
        ("let len = 1; len", "cannot redeclare builtin len"),
        ("let x = 1; let x = 2; x", "cannot redeclare variable x"),
        ("unknownFunc()", "<nil>"),
        (
            "\"a\" matches \"(\"",
            "error parsing regexp: missing closing ): `(`",
        ),
        ("1 % 0", "integer divide by zero"),
    ];
    let mut rows = Vec::new();
    for (input, want) in cases {
        let got = compile_error(input);
        let first = got.split(" (1:").next().unwrap_or(&got).to_string();
        rows.push((*input, first, want.to_string()));
    }
    check_table("reports_type_errors", rows);
}

#[test]
fn reports_environment_errors() {
    let cases: &[(&str, &str)] = &[
        ("Unknown", "unknown name Unknown"),
        ("Int.foo", "type int has no field foo"),
        ("Nil.foo", "type nil has no field foo"),
        ("Int[0]", "type int[int] is undefined"),
        ("Int[:]", "cannot slice int"),
        ("unknownFunc()", "unknown name unknownFunc"),
        ("Int()", "int is not callable"),
        ("$env.Unknown", "unknown name Unknown"),
        ("let Int = 1; Int", "cannot redeclare Int"),
        (
            "String + Int",
            "invalid operation: + (mismatched types string and int)",
        ),
    ];
    let mut rows = Vec::new();
    for (input, want) in cases {
        let got = compile_error_env(input, ENV);
        let first = got.split(" (1:").next().unwrap_or(&got).to_string();
        rows.push((*input, first, want.to_string()));
    }
    check_table("reports_environment_errors", rows);
}

/// `TestCheck_AllowUndefinedVariables`
#[test]
fn allows_undefined_variables_when_asked() {
    let mut config = expr::Config::new();
    config.with_env(std::rc::Rc::new(
        expr::gojson::decode_env(ENV).expect("valid environment"),
    ));
    config.strict = false;
    let program = expr::compile("Unknown", &config).expect("must compile");
    assert_eq!(program.node_type.to_string(), "interface {}");
}
