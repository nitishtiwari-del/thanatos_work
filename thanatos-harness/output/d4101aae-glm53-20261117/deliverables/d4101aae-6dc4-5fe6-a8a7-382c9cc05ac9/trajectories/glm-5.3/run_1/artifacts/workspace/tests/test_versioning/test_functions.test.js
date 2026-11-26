/**
 * Tests for the version component functions, ported from
 * `tests/test_versioning/test_functions.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const { compile: reCompile } = require("../../lib/py/regex.js");
const { setClock } = require("../../lib/py/values.js");
const { calverStringToRegex } = require("../../lib/bumpversion/context.js");
const {
  CalVerFunction,
  IndependentFunction,
  NumericFunction,
  ValuesFunction,
} = require("../../lib/bumpversion/versioning/functions.js");

/**
 * Freeze the clock, like `freeze_time`.
 *
 * @param {string} date The date as `YYYY-MM-DD`.
 * @returns {Function} The restore function.
 */
function freezeTime(date) {
  setClock(() => new Date(`${date}T00:00:00Z`));
  return () => setClock(null);
}

describe("TestNumericFunction", () => {
  // The numeric function manages incrementing and resetting numeric version parts.
  describe("TestCreation", () => {
    // The numeric function can be created.
    test("test_without_first_value_is_zero", () => {
      const func = new NumericFunction();
      assert.equal(func.firstValue, "0");
    });

    test("test_with_first_value_is_value", () => {
      const func = new NumericFunction(null, "5");
      assert.equal(func.firstValue, "5");
    });

    test("test_non_numeric_first_value_raises_value_error", () => {
      assert.throws(() => new NumericFunction(null, "a"), { name: "ValueError" });
    });

    test("test_alphanumeric_value_is_accepted", () => {
      const func = new NumericFunction(null, "v10b");
      assert.equal(func.firstValue, "v10b");
    });

    test("test_without_optional_value_is_first_value", () => {
      let func = new NumericFunction();
      assert.equal(func.optionalValue, func.firstValue);
      assert.equal(func.firstValue, "0");
      func = new NumericFunction(null, "5");
      assert.equal(func.optionalValue, func.firstValue);
      assert.equal(func.firstValue, "5");
    });
  });

  describe("TestBump", () => {
    // Tests for incrementing a value.
    test("test_number_increments", () => {
      const func = new NumericFunction();
      assert.equal(func.bump("0"), "1");
    });

    const alphanumericCases = [
      ["v10", "v11", "alphanumeric-prefix"],
      ["10b", "11b", "alphanumeric-suffix"],
      ["v10b", "v11b", "alphanumeric-prefix-suffix"],
      ["r3-001", "r4-001", "alphanumeric-prefix-suffix-with-numeric-suffix"],
    ];
    for (const [value, expected, id] of alphanumericCases) {
      test(`test_alphanumeric_increments[${id}]`, () => {
        const func = new NumericFunction();
        assert.equal(func.bump(value), expected);
      });
    }

    test("test_bump_before_first_value_raises_value_error", () => {
      let func = new NumericFunction();
      assert.throws(() => func.bump("-1"), { name: "ValueError" });

      func = new NumericFunction(null, "5");
      assert.throws(() => func.bump("3"), { name: "ValueError" });
    });

    test("test_bump_non_numeric_value_raises_value_error", () => {
      const func = new NumericFunction();
      assert.throws(() => func.bump("a"), { name: "ValueError" });
    });
  });
});

describe("TestValuesFunction", () => {
  // The values function manages incrementing and resetting non-numeric version parts.
  describe("TestCreation", () => {
    // The values function can be created.
    test("test_values_set_first_value_and_optional_value", () => {
      const func = new ValuesFunction(["0", "1", "2"]);
      assert.equal(func.optionalValue, "0");
      assert.equal(func.firstValue, "0");
    });

    test("test_optional_value_can_be_different_from_first_value", () => {
      let func = new ValuesFunction(["0", "1", "2"], "1");
      assert.equal(func.optionalValue, "1");
      assert.equal(func.firstValue, "0");

      func = new ValuesFunction(["0", "1", "2"], "0", "1");
      assert.equal(func.optionalValue, "0");
      assert.equal(func.firstValue, "1");
    });

    test("test_optional_value_must_be_in_values", () => {
      assert.throws(() => new ValuesFunction(["0", "1", "2"], "3"), { name: "ValueError" });
    });

    test("test_first_value_doesnt_need_to_be_first_in_values", () => {
      const func = new ValuesFunction(["0", "1", "2"], null, "1");
      assert.equal(func.optionalValue, "0");
      assert.equal(func.firstValue, "1");
    });

    test("test_values_are_required", () => {
      assert.throws(() => new ValuesFunction([]), { name: "ValueError" });
    });

    test("test_first_value_must_be_in_values", () => {
      assert.throws(() => new ValuesFunction(["0", "1", "2"], null, "3"), { name: "ValueError" });
    });
  });

  describe("TestBump", () => {
    test("test_bump_returns_next_item", () => {
      const func = new ValuesFunction(["0", "5", "10"]);
      assert.equal(func.bump("0"), "5");
    });

    test("test_cannot_bump_beyond_max_value", () => {
      const func = new ValuesFunction(["0", "5", "10"]);
      assert.throws(() => func.bump("10"), { name: "ValueError" });
    });

    test("test_bump_non_value_raises_value_error", () => {
      const func = new ValuesFunction(["0", "5", "10"]);
      assert.throws(() => func.bump("3"), { name: "ValueError" });
    });
  });
});

describe("TestIndependentFunction", () => {
  // The independent function manages incrementing and resetting version parts.
  describe("TestCreation", () => {
    // The independent function can be created.
    test("test_value_sets_first_value_and_optional_value", () => {
      const func = new IndependentFunction("value");
      assert.equal(func.optionalValue, "value");
      assert.equal(func.firstValue, "value");
    });

    test("test_value_is_not_required", () => {
      assert.equal(new IndependentFunction().optionalValue, "");
      assert.equal(new IndependentFunction("").optionalValue, "");
    });
  });

  describe("TestBump", () => {
    test("test_bump_with_value_returns_value", () => {
      const func = new IndependentFunction("1");
      assert.equal(func.bump("5"), "5");
    });

    test("test_bump_with_no_value_returns_initial_value", () => {
      const func = new IndependentFunction("1");
      assert.equal(func.bump(), "1");
    });
  });
});

describe("TestCalVerFunction", () => {
  // The calver function manages incrementing and resetting calver version parts.
  test("test_creation_sets_first_value_and_optional_value", () => {
    const restore = freezeTime("2020-05-01");
    try {
      const func = new CalVerFunction("{YYYY}.{MM}");
      assert.equal(func.optionalValue, "There isn't an optional value for CalVer.");
      assert.equal(func.firstValue, "2020.5");
      assert.equal(func.calverFormat, "{YYYY}.{MM}");
    } finally {
      restore();
    }
  });

  test("test_bump_with_value_ignores_value", () => {
    const restore = freezeTime("2020-05-01");
    try {
      const func = new CalVerFunction("{YYYY}.{MM}.{DD}");
      assert.equal(func.bump("123456"), "2020.5.1");
    } finally {
      restore();
    }
  });

  const calverFormattingCases = [
    ["{YYYY}", "2002", "{YYYY}"],
    ["{YY}", "2", "{YY}"],
    ["{0Y}", "02", "{0Y}"],
    ["{MMM}", "May", "{MMM}"],
    ["{MM}", "5", "{MM}"],
    ["{0M}", "05", "{0M}"],
    ["{DD}", "1", "{DD}"],
    ["{0D}", "01", "{0D}"],
    ["{JJJ}", "121", "{JJJ}"],
    ["{00J}", "121", "{00J}"],
    ["{Q}", "2", "{Q}"],
    ["{WW}", "17", "{WW}"],
    ["{0W}", "17", "{0W}"],
    ["{UU}", "17", "{UU}"],
    ["{0U}", "17", "{0U}"],
    ["{VV}", "18", "{VV}"],
    ["{0V}", "18", "{0V}"],
    ["{GGGG}", "2002", "{GGGG}"],
    ["{GG}", "2", "{GG}"],
    ["{0G}", "02", "{0G}"],
  ];
  for (const [calver, expected, id] of calverFormattingCases) {
    test(`test_calver_formatting_renders_correctly[${id}]`, () => {
      // Test that the calver is formatted correctly.
      const restore = freezeTime("2002-05-01");
      try {
        const func = new CalVerFunction(calver);
        assert.equal(func.bump(), expected);
      } finally {
        restore();
      }
    });
  }

  const yearsAfter2099Cases = [
    ["{YYYY}", "2106", "{YYYY}"],
    ["{YY}", "106", "{YY}"],
    ["{0Y}", "106", "{0Y}"],
  ];
  for (const [calver, expected, id] of yearsAfter2099Cases) {
    test(`test_years_after_2099_follow_calverorg[${id}]`, () => {
      // calver.org renders 2106 as `106` for both `YY` and `0Y`.
      const restore = freezeTime("2106-05-01");
      try {
        assert.equal(new CalVerFunction(calver).bump(), expected);
      } finally {
        restore();
      }
    });
  }

  for (const year of [2000, 2006, 2024, 2099, 2100, 2106]) {
    for (const calver of ["{YY}", "{0Y}"]) {
      test(`test_short_year_round_trips_through_parse_regex[${calver}-${year}]`, () => {
        // The rendered `YY` and `0Y` values can be parsed back, including the year 2000.
        const restore = freezeTime(`${year}-05-01`);
        try {
          const rendered = new CalVerFunction(calver).bump();
          assert.ok(reCompile(calverStringToRegex(calver)).fullmatch(rendered));
        } finally {
          restore();
        }
      });
    }
  }

  const centuryYearCases = [
    ["{YYYY}", "2000", "{YYYY}"],
    ["{YY}", "0", "{YY}"],
    ["{0Y}", "00", "{0Y}"],
    ["{GGGG}", "1999", "{GGGG}"],
    ["{GG}", "99", "{GG}"],
    ["{0G}", "99", "{0G}"],
  ];
  for (const [calver, expected, id] of centuryYearCases) {
    test(`test_century_years_return_zeros[${id}]`, () => {
      const restore = freezeTime("2000-01-01");
      try {
        const func = new CalVerFunction(calver);
        assert.equal(func.bump(), expected);
      } finally {
        restore();
      }
    });
  }
});
