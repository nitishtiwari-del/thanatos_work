//! Evaluation tests, adapted from the tables of `expr_test.go`,
//! `vm/vm_test.go` and `builtin/builtin_test.go`. Results are compared
//! through the formatting `%v` produces, which is what the command prints.

mod common;

use common::{check_table, eval, eval_env_text, eval_text};

fn table(name: &str, cases: &[(&'static str, &'static str)]) {
    check_table(
        name,
        cases
            .iter()
            .map(|(input, want)| (*input, eval_text(input), Ok(want.to_string()))),
    );
}

fn error_table(name: &str, cases: &[(&'static str, &'static str)]) {
    let mut rows = Vec::new();
    for (input, want) in cases {
        let got = match eval(input) {
            Ok(value) => value.format(),
            Err(message) => message.split(" (1:").next().unwrap_or(&message).to_string(),
        };
        rows.push((*input, got, want.to_string()));
    }
    check_table(name, rows);
}

#[test]
fn evaluates_literals() {
    table(
        "evaluates_literals",
        &[
            ("1", "1"),
            ("-1", "-1"),
            ("1_000", "1000"),
            ("0xFF", "255"),
            ("0b1010", "10"),
            ("0o777", "511"),
            ("1.5", "1.5"),
            (".5", "0.5"),
            ("1e3", "1000"),
            ("1e-3", "0.001"),
            ("\"a\\tb\"", "a\tb"),
            ("\"\\u00e9\"", "é"),
            ("\"\\x41\"", "A"),
            ("\"\\101\"", "A"),
            ("\"\\u{1F600}\"", "😀"),
            ("'single'", "single"),
            ("`raw\\n`", "raw\\n"),
            ("`a``b`", "a`b"),
            ("b\"abc\"", "[97 98 99]"),
            ("true", "true"),
            ("false", "false"),
            ("nil", "<nil>"),
        ],
    );
}

#[test]
fn evaluates_arithmetic() {
    table(
        "evaluates_arithmetic",
        &[
            ("1 + 2", "3"),
            ("1 - 2", "-1"),
            ("2 * 3", "6"),
            ("1 / 2", "0.5"),
            ("7 % 3", "1"),
            ("-7 % 3", "-1"),
            ("2 ** 10", "1024"),
            ("2 ^ 10", "1024"),
            ("2 ** 3 ** 2", "512"),
            ("1 + 2 * 3", "7"),
            ("(1 + 2) * 3", "9"),
            ("1.5 + 1", "2.5"),
            ("1 / 0", "+Inf"),
            ("-1 / 0", "-Inf"),
            ("0 / 0", "NaN"),
            ("9223372036854775807 + 1", "-9223372036854775808"),
        ],
    );
}

#[test]
fn evaluates_comparisons_and_logic() {
    table(
        "evaluates_comparisons_and_logic",
        &[
            ("1 == 1", "true"),
            ("1 == 1.0", "true"),
            ("1 != 2", "true"),
            ("1 < 2", "true"),
            ("1 <= 1", "true"),
            ("2 > 1", "true"),
            ("2 >= 3", "false"),
            ("1 < 2 < 3", "true"),
            ("\"a\" < \"b\"", "true"),
            ("[1, 2] == [1, 2]", "true"),
            ("[[1]] == [[1]]", "true"),
            ("{} == {}", "true"),
            ("nil == nil", "true"),
            ("nil == 1", "false"),
            ("true and false", "false"),
            ("true or false", "true"),
            ("true && true", "true"),
            ("false || false", "false"),
            ("not true", "false"),
            ("!false", "true"),
            ("!!true", "true"),
        ],
    );
}

#[test]
fn evaluates_membership_and_string_operators() {
    table(
        "evaluates_membership_and_string_operators",
        &[
            ("1 in [1, 2]", "true"),
            ("4 in [1, 2]", "false"),
            ("\"a\" in [\"a\"]", "true"),
            ("\"a\" in {a: 1}", "true"),
            ("\"b\" in {a: 1}", "false"),
            ("2 in 1..3", "true"),
            ("0 in 1..3", "false"),
            ("1 not in [2]", "true"),
            ("\"abc\" contains \"b\"", "true"),
            ("\"abc\" not contains \"z\"", "true"),
            ("\"abc\" startsWith \"a\"", "true"),
            ("\"abc\" endsWith \"c\"", "true"),
            ("\"abc\" matches \"b+\"", "true"),
            ("\"abc\" not matches \"z\"", "true"),
            ("\"A\" matches \"(?i)a\"", "true"),
            ("b\"ab\" matches \"a\"", "true"),
        ],
    );
}

#[test]
fn evaluates_members_slices_and_chains() {
    table(
        "evaluates_members_slices_and_chains",
        &[
            ("[1, 2, 3][1]", "2"),
            ("[1, 2, 3][-1]", "3"),
            ("[1, 2, 3][1:]", "[2 3]"),
            ("[1, 2, 3][:2]", "[1 2]"),
            ("[1, 2, 3][:]", "[1 2 3]"),
            ("[1, 2, 3][-2:]", "[2 3]"),
            ("\"hello\"[1:3]", "el"),
            ("{a: 1, b: 2}.a", "1"),
            ("{a: 1}[\"a\"]", "1"),
            ("{\"a b\": 1}[\"a b\"]", "1"),
            ("{a: {b: 1}}.a.b", "1"),
            ("{a: nil}?.a?.b", "<nil>"),
            ("{a: {b: 1}}?.a?.b", "1"),
            ("nil ?? \"d\"", "d"),
            ("1 ?? 2", "1"),
            ("[1][0] ?? 2", "1"),
            ("1..3", "[1 2 3]"),
            ("3..1", "[]"),
            ("-3..-1", "[-3 -2 -1]"),
        ],
    );
}

#[test]
fn evaluates_control_flow() {
    table(
        "evaluates_control_flow",
        &[
            ("true ? 1 : 2", "1"),
            ("false ? 1 : 2", "2"),
            ("1 > 0 ? \"y\" : \"n\"", "y"),
            ("if true { 1 } else { 2 }", "1"),
            ("if false { 1 } else if true { 2 } else { 3 }", "2"),
            ("let x = 2; x * 3", "6"),
            ("let x = 1; let y = 2; x + y", "3"),
            ("1; 2; 3", "3"),
            ("[1, 2] | len()", "2"),
            ("\"a\" | upper()", "A"),
            ("[1, 2, 3] | filter(# > 1) | len()", "2"),
        ],
    );
}

#[test]
fn evaluates_predicate_builtins() {
    table(
        "evaluates_predicate_builtins",
        &[
            ("all([1, 2], # > 0)", "true"),
            ("all([], false)", "true"),
            ("any([1, 2], # > 1)", "true"),
            ("any([], true)", "false"),
            ("none([1, 2], # > 5)", "true"),
            ("one([1, 2], # > 1)", "true"),
            ("one([1, 2], # > 0)", "false"),
            ("filter([1, 2, 3], # > 1)", "[2 3]"),
            ("map([1, 2], # * 2)", "[2 4]"),
            ("map([1, 2], #index)", "[0 1]"),
            ("map([1, 2], # + #index)", "[1 3]"),
            ("count([1, 2, 3], # > 1)", "2"),
            // With one argument `count` counts the true elements.
            ("count([true, false, true])", "2"),
            ("sum([1, 2, 3])", "6"),
            ("sum([1, 2, 3], # * 2)", "12"),
            ("sum([])", "0"),
            ("find([1, 2, 3], # > 1)", "2"),
            ("find([1], # > 5)", "<nil>"),
            ("findIndex([1, 2, 3], # > 1)", "1"),
            ("findIndex([1], # > 5)", "<nil>"),
            ("findLast([1, 2, 3], # > 1)", "3"),
            ("findLastIndex([1, 2, 3], # > 1)", "2"),
            (
                "groupBy([1, 2, 3, 4], # % 2 == 0)",
                "map[false:[1 3] true:[2 4]]",
            ),
            ("sortBy([3, 1, 2], #)", "[1 2 3]"),
            ("sortBy([3, 1, 2], #, \"desc\")", "[3 2 1]"),
            ("reduce([1, 2, 3], #acc + #)", "6"),
            ("reduce([1, 2, 3], #acc + #, 10)", "16"),
            ("reduce([1, 2], #index)", "1"),
        ],
    );
}

#[test]
fn evaluates_string_builtins() {
    table(
        "evaluates_string_builtins",
        &[
            ("len(\"\")", "0"),
            ("len(\"abc\")", "3"),
            ("len(\"日本語\")", "3"),
            ("trim(\"  a  \")", "a"),
            ("trim(\"xxaxx\", \"x\")", "a"),
            ("trimPrefix(\"abc\", \"a\")", "bc"),
            ("trimSuffix(\"abc\", \"c\")", "ab"),
            ("trimPrefix(\" abc\")", "abc"),
            ("upper(\"abc\")", "ABC"),
            ("lower(\"ABC\")", "abc"),
            ("upper(\"ß\")", "ß"),
            ("split(\"a,b,c\", \",\")", "[a b c]"),
            ("split(\"a,b,c\", \",\", 2)", "[a b,c]"),
            ("split(\"abc\", \"\")", "[a b c]"),
            ("splitAfter(\"a,b\", \",\")", "[a, b]"),
            ("replace(\"aaa\", \"a\", \"b\")", "bbb"),
            ("replace(\"aaa\", \"a\", \"b\", 2)", "bba"),
            ("replace(\"ab\", \"\", \"-\")", "-a-b-"),
            ("repeat(\"ab\", 2)", "abab"),
            ("join([\"a\", \"b\"])", "ab"),
            ("join([\"a\", \"b\"], \"-\")", "a-b"),
            ("indexOf(\"abcabc\", \"b\")", "1"),
            ("indexOf(\"abc\", \"z\")", "-1"),
            ("lastIndexOf(\"abcabc\", \"b\")", "4"),
            ("hasPrefix(\"abc\", \"ab\")", "true"),
            ("hasSuffix(\"abc\", \"bc\")", "true"),
            ("toBase64(\"hello\")", "aGVsbG8="),
            ("fromBase64(\"aGVsbG8=\")", "hello"),
            ("string(1)", "1"),
            ("string(1.5)", "1.5"),
            ("string(nil)", "<nil>"),
            ("string([1, 2])", "[1 2]"),
            ("string({a: 1})", "map[a:1]"),
        ],
    );
}

#[test]
fn evaluates_number_builtins() {
    table(
        "evaluates_number_builtins",
        &[
            ("abs(-1)", "1"),
            ("abs(-1.5)", "1.5"),
            ("ceil(1.1)", "2"),
            ("ceil(-1.1)", "-1"),
            ("floor(1.9)", "1"),
            ("floor(-1.9)", "-2"),
            ("round(1.5)", "2"),
            ("round(-1.5)", "-2"),
            ("round(2.5)", "3"),
            ("int(1.9)", "1"),
            ("int(-1.9)", "-1"),
            ("int(\"42\")", "42"),
            ("float(1)", "1"),
            ("float(\"1.5\")", "1.5"),
            ("max(1, 2, 3)", "3"),
            ("max([1, 2, 3])", "3"),
            ("max([])", "<nil>"),
            ("min(1, 2, 3)", "1"),
            ("min([1, 2], [3])", "1"),
            ("mean([1, 2, 3, 4])", "2.5"),
            ("mean([])", "0"),
            ("median([1, 2, 3])", "2"),
            ("median([1, 2, 3, 4])", "2.5"),
            ("bitand(12, 10)", "8"),
            ("bitor(12, 10)", "14"),
            ("bitxor(12, 10)", "6"),
            ("bitnand(12, 10)", "4"),
            ("bitshl(1, 4)", "16"),
            ("bitshr(16, 2)", "4"),
            ("bitushr(-16, 2)", "4611686018427387900"),
            ("bitnot(12)", "-13"),
        ],
    );
}

#[test]
fn evaluates_collection_builtins() {
    table(
        "evaluates_collection_builtins",
        &[
            ("len([1, 2])", "2"),
            ("len({a: 1})", "1"),
            ("type(nil)", "nil"),
            ("type(1)", "int"),
            ("type(1.5)", "float"),
            ("type(\"a\")", "string"),
            ("type(true)", "bool"),
            ("type([1])", "array"),
            ("type({})", "map"),
            ("type(1..3)", "array"),
            ("first([1, 2])", "1"),
            ("first([])", "<nil>"),
            ("last([1, 2])", "2"),
            ("get([1, 2], 0)", "1"),
            ("get([1, 2], -1)", "2"),
            ("get([1, 2], 5)", "<nil>"),
            ("get({a: 1}, \"a\")", "1"),
            ("get({a: 1}, \"b\")", "<nil>"),
            ("take([1, 2, 3], 2)", "[1 2]"),
            ("take([1, 2, 3], 10)", "[1 2 3]"),
            ("take([1, 2, 3], 0)", "[]"),
            ("keys({a: 1})", "[a]"),
            ("values({a: 1})", "[1]"),
            ("toPairs({a: 1})", "[[a 1]]"),
            ("fromPairs([[\"a\", 1]])", "map[a:1]"),
            ("reverse([1, 2, 3])", "[3 2 1]"),
            ("reverse([])", "[]"),
            ("uniq([1, 1, 2, 2, 3])", "[1 2 3]"),
            ("concat([1], [2], [3])", "[1 2 3]"),
            ("flatten([1, [2, [3]]])", "[1 2 3]"),
            ("sort([3, 1, 2])", "[1 2 3]"),
            ("sort([3, 1, 2], \"desc\")", "[3 2 1]"),
            ("sort([\"b\", \"a\"])", "[a b]"),
            ("toJSON([1, \"a\", nil])", "[\n  1,\n  \"a\",\n  null\n]"),
            ("fromJSON(\"[1, 2]\")", "[1 2]"),
            ("fromJSON(\"{\\\"a\\\": 1}\")", "map[a:1]"),
            ("fromJSON(\"null\")", "<nil>"),
        ],
    );
}

#[test]
fn evaluates_time_builtins() {
    table(
        "evaluates_time_builtins",
        &[
            ("duration(\"1h\")", "1h0m0s"),
            ("duration(\"1h30m\")", "1h30m0s"),
            ("duration(\"1.5s\")", "1.5s"),
            ("duration(\"100ms\")", "100ms"),
            ("duration(\"-1h\")", "-1h0m0s"),
            ("duration(\"1h\") + duration(\"30m\")", "1h30m0s"),
            ("duration(\"1h\") - duration(\"30m\")", "30m0s"),
            ("duration(\"1h\") * 2", "2h0m0s"),
            ("2 * duration(\"1h\")", "2h0m0s"),
            ("duration(\"1h\") > duration(\"30m\")", "true"),
            ("duration(\"1h\").Hours()", "1"),
            ("duration(\"90s\").Seconds()", "90"),
            ("duration(\"1h\").Milliseconds()", "3600000"),
            ("duration(\"-1h\").Abs()", "1h0m0s"),
            ("date(\"2024-03-05\")", "2024-03-05 00:00:00 +0000 UTC"),
            (
                "date(\"2024-03-05T06:07:08Z\")",
                "2024-03-05 06:07:08 +0000 UTC",
            ),
            (
                "date(\"2024-03-05 06:07:08\")",
                "2024-03-05 06:07:08 +0000 UTC",
            ),
            ("date(\"2024-03-05\", \"2006-01-02\")", "2024-03-05 00:00:00 +0000 UTC"),
            ("date(\"2024-03-05\").Year()", "2024"),
            ("date(\"2024-03-05\").Month()", "March"),
            ("date(\"2024-03-05\").Day()", "5"),
            ("date(\"2024-03-05\").Weekday()", "Tuesday"),
            ("date(\"2024-03-05\").YearDay()", "65"),
            ("date(\"2024-03-05\").Unix()", "1709596800"),
            ("date(\"2024-03-05\").Format(\"2006/01/02\")", "2024/03/05"),
            ("date(\"2024-03-05\").ISOWeek()", "2024"),
            ("date(\"2024-03-05\").Zone()", "UTC"),
            (
                "date(\"2024-03-05\") + duration(\"24h\")",
                "2024-03-06 00:00:00 +0000 UTC",
            ),
            ("date(\"2024-03-05\") - date(\"2024-03-04\")", "24h0m0s"),
            ("date(\"2024-03-05\") > date(\"2024-03-04\")", "true"),
            ("date(\"2024-03-05\") == date(\"2024-03-05\")", "true"),
            ("date(\"0001-01-01\").IsZero()", "true"),
            ("timezone(\"UTC\")", "UTC"),
            ("timezone(\"Europe/Berlin\")", "Europe/Berlin"),
            (
                "date(\"2024-07-05\").In(timezone(\"Europe/Berlin\")).Format(\"2006-01-02 15:04:05 MST\")",
                "2024-07-05 02:00:00 CEST",
            ),
            (
                "date(\"2024-03-05\", \"2006-01-02\", \"Europe/Berlin\")",
                "2024-03-05 00:00:00 +0100 CET",
            ),
        ],
    );
}

#[test]
fn evaluates_against_an_environment() {
    const ENV: &str = r#"{"a":1,"b":"x","c":true,"d":null,"e":[1,2,3],"f":{"g":3},"h":1.5}"#;
    let cases: &[(&str, &str)] = &[
        ("a", "1"),
        ("a + 1", "2"),
        ("b", "x"),
        ("c", "true"),
        ("d", "<nil>"),
        ("d ?? 7", "7"),
        ("e", "[1 2 3]"),
        ("e[0]", "1"),
        ("len(e)", "3"),
        ("sum(e)", "6"),
        ("filter(e, # > 1)", "[2 3]"),
        ("f.g", "3"),
        ("\"g\" in f", "true"),
        ("h + 1", "2.5"),
        ("int(h)", "1"),
        ("$env.a", "1"),
        ("get($env, \"a\")", "1"),
    ];
    check_table(
        "evaluates_against_an_environment",
        cases
            .iter()
            .map(|(input, want)| (*input, eval_env_text(input, ENV), Ok(want.to_string()))),
    );
}

/// Results that depend on Go's own `math.Pow` and on how Go breaks a tie when
/// it prints the shortest decimal form of a float.
#[test]
fn matches_go_float_arithmetic_and_formatting() {
    table(
        "matches_go_float_arithmetic_and_formatting",
        &[
            ("2 ** 1.5", "2.82842712474619"),
            ("10 ** 100", "1.0000000000000002e+100"),
            ("3 ** 100", "5.153775207320114e+47"),
            ("1e10 ** 1.5", "1.0000000000000002e+15"),
            ("2 ** 10", "1024"),
            ("2 ** 0.5", "1.4142135623730951"),
            ("(-2) ** 0.5", "NaN"),
            ("2 ** -1", "0.5"),
            ("0.1 + 0.2", "0.30000000000000004"),
            ("1234567.0 + 0.0", "1.234567e+06"),
            ("123456.0 + 0.0", "123456"),
            ("0.00001 + 0.0", "1e-05"),
        ],
    );
}

/// Details of the virtual machine that the Go implementation inherits from
/// `reflect` and from the order in which the opcodes pop their operands.
#[test]
fn matches_go_runtime_details() {
    table(
        "matches_go_runtime_details",
        &[
            // A repeated key keeps the value of its first occurrence.
            ("{a: 1, a: 2}.a", "1"),
            // `reflect.Value.Len` accepts a map, and `Index` does not.
            ("len({a: 1, b: 2})", "2"),
            ("\"abc\"[1:3]", "bc"),
            ("[1, 2, 3][1:]", "[2 3]"),
        ],
    );
}

#[test]
fn reports_runtime_errors() {
    error_table(
        "reports_runtime_errors",
        &[
            ("[1][5]", "index out of range: 5 (array length is 1)"),
            ("[1][-5]", "index out of range: -4 (array length is 1)"),
            ("1 % 0", "integer divide by zero"),
            ("int(\"abc\")", "invalid operation: int(abc)"),
            ("float(\"abc\")", "invalid operation: float(abc)"),
            ("duration(\"abc\")", "time: invalid duration \"abc\""),
            ("date(\"abc\")", "invalid date abc"),
            (
                "date(\"abc\", \"2006\")",
                "parsing time \"abc\" as \"2006\": cannot parse \"abc\" as \"2006\"",
            ),
            ("timezone(\"abc\")", "unknown time zone abc"),
            (
                "fromJSON(\"x\")",
                "invalid character 'x' looking for beginning of value",
            ),
            ("fromBase64(\"!\")", "illegal base64 data at input byte 0"),
            ("fromPairs([[1]])", "invalid pair length [1]"),
            (
                "repeat(\"a\", -1)",
                "invalid argument for repeat (expected positive integer, got -1)",
            ),
            (
                "reduce([], # + #acc)",
                "reduce of empty array with no initial value",
            ),
            ("sortBy([1], #, \"bad\")", "unknown order, use asc or desc"),
            (
                "join([1])",
                "interface conversion: interface {} is int, not string",
            ),
            (
                "filter([1, 2], # > 1)[5]",
                "index out of range: 5 (array length is 1)",
            ),
        ],
    );
}
