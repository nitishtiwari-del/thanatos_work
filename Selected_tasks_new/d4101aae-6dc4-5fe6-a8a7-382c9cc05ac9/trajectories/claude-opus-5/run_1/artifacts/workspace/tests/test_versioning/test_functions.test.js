"use strict";

const test = require("node:test");
const assert = require("node:assert");
const re = require("../../src/py/re");
const { calverStringToRegex } = require("../../src/bumpversion/context");
const {
  NumericFunction,
  ValuesFunction,
  IndependentFunction,
  CalVerFunction,
} = require("../../src/bumpversion/versioning/functions");
const { freezeTime } = require("../helpers");

test("TestNumericFunction", async (t) => {
  await t.test("TestCreation", async (creation) => {
    await creation.test("test_without_first_value_is_zero", () => {
      assert.strictEqual(new NumericFunction().firstValue, "0");
    });

    await creation.test("test_with_first_value_is_value", () => {
      assert.strictEqual(new NumericFunction(null, "5").firstValue, "5");
    });

    await creation.test("test_non_numeric_first_value_raises_value_error", () => {
      assert.throws(() => new NumericFunction(null, "a"), { name: "ValueError" });
    });

    await creation.test("test_alphanumeric_value_is_accepted", () => {
      assert.strictEqual(new NumericFunction(null, "v10b").firstValue, "v10b");
    });

    await creation.test("test_without_optional_value_is_first_value", () => {
      let func = new NumericFunction();
      assert.strictEqual(func.optionalValue, "0");
      assert.strictEqual(func.firstValue, "0");
      func = new NumericFunction(null, "5");
      assert.strictEqual(func.optionalValue, "5");
      assert.strictEqual(func.firstValue, "5");
    });
  });

  await t.test("TestBump", async (bump) => {
    await bump.test("test_number_increments", () => {
      assert.strictEqual(new NumericFunction().bump("0"), "1");
    });

    await bump.test("test_alphanumeric_increments", () => {
      const func = new NumericFunction();
      assert.strictEqual(func.bump("v10"), "v11");
      assert.strictEqual(func.bump("10b"), "11b");
      assert.strictEqual(func.bump("v10b"), "v11b");
      assert.strictEqual(func.bump("r3-001"), "r4-001");
    });

    await bump.test("test_bump_before_first_value_raises_value_error", () => {
      assert.throws(() => new NumericFunction().bump("-1"), { name: "ValueError" });
      assert.throws(() => new NumericFunction(null, "5").bump("3"), { name: "ValueError" });
    });

    await bump.test("test_bump_non_numeric_value_raises_value_error", () => {
      assert.throws(() => new NumericFunction().bump("a"), { name: "ValueError" });
    });
  });
});

test("TestValuesFunction", async (t) => {
  await t.test("TestCreation", async (creation) => {
    await creation.test("test_values_set_first_value_and_optional_value", () => {
      const func = new ValuesFunction(["0", "1", "2"]);
      assert.strictEqual(func.optionalValue, "0");
      assert.strictEqual(func.firstValue, "0");
    });

    await creation.test("test_optional_value_can_be_different_from_first_value", () => {
      let func = new ValuesFunction(["0", "1", "2"], "1");
      assert.strictEqual(func.optionalValue, "1");
      assert.strictEqual(func.firstValue, "0");
      func = new ValuesFunction(["0", "1", "2"], "0", "1");
      assert.strictEqual(func.optionalValue, "0");
      assert.strictEqual(func.firstValue, "1");
    });

    await creation.test("test_optional_value_must_be_in_values", () => {
      assert.throws(() => new ValuesFunction(["0", "1", "2"], "3"), { name: "ValueError" });
    });

    await creation.test("test_first_value_doesnt_need_to_be_first_in_values", () => {
      const func = new ValuesFunction(["0", "1", "2"], null, "1");
      assert.strictEqual(func.optionalValue, "0");
      assert.strictEqual(func.firstValue, "1");
    });

    await creation.test("test_values_are_required", () => {
      assert.throws(() => new ValuesFunction([]), { name: "ValueError" });
    });

    await creation.test("test_first_value_must_be_in_values", () => {
      assert.throws(() => new ValuesFunction(["0", "1", "2"], null, "3"), { name: "ValueError" });
    });
  });

  await t.test("TestBump", async (bump) => {
    await bump.test("test_bump_returns_next_item", () => {
      assert.strictEqual(new ValuesFunction(["0", "5", "10"]).bump("0"), "5");
    });

    await bump.test("test_cannot_bump_beyond_max_value", () => {
      assert.throws(() => new ValuesFunction(["0", "5", "10"]).bump("10"), { name: "ValueError" });
    });

    await bump.test("test_bump_non_value_raises_value_error", () => {
      assert.throws(() => new ValuesFunction(["0", "5", "10"]).bump("3"), { name: "ValueError" });
    });
  });
});

test("TestIndependentFunction", async (t) => {
  await t.test("TestCreation", async (creation) => {
    await creation.test("test_value_sets_first_value_and_optional_value", () => {
      const func = new IndependentFunction("value");
      assert.strictEqual(func.optionalValue, "value");
      assert.strictEqual(func.firstValue, "value");
    });

    await creation.test("test_value_is_not_required", () => {
      assert.strictEqual(new IndependentFunction().optionalValue, "");
      assert.strictEqual(new IndependentFunction("").optionalValue, "");
    });
  });

  await t.test("TestBump", async (bump) => {
    await bump.test("test_bump_with_value_returns_value", () => {
      assert.strictEqual(new IndependentFunction("1").bump("5"), "5");
    });

    await bump.test("test_bump_with_no_value_returns_initial_value", () => {
      assert.strictEqual(new IndependentFunction("1").bump(), "1");
    });
  });
});

test("TestCalVerFunction", async (t) => {
  await t.test("test_creation_sets_first_value_and_optional_value", () => {
    freezeTime("2020-05-01", () => {
      const func = new CalVerFunction("{YYYY}.{MM}");
      assert.strictEqual(func.optionalValue, "There isn't an optional value for CalVer.");
      assert.strictEqual(func.firstValue, "2020.5");
      assert.strictEqual(func.calverFormat, "{YYYY}.{MM}");
    });
  });

  await t.test("test_bump_with_value_ignores_value", () => {
    freezeTime("2020-05-01", () => {
      assert.strictEqual(new CalVerFunction("{YYYY}.{MM}.{DD}").bump("123456"), "2020.5.1");
    });
  });

  await t.test("test_calver_formatting_renders_correctly", () => {
    const cases = [
      ["{YYYY}", "2002"],
      ["{YY}", "2"],
      ["{0Y}", "02"],
      ["{MMM}", "May"],
      ["{MM}", "5"],
      ["{0M}", "05"],
      ["{DD}", "1"],
      ["{0D}", "01"],
      ["{JJJ}", "121"],
      ["{00J}", "121"],
      ["{Q}", "2"],
      ["{WW}", "17"],
      ["{0W}", "17"],
      ["{UU}", "17"],
      ["{0U}", "17"],
      ["{VV}", "18"],
      ["{0V}", "18"],
      ["{GGGG}", "2002"],
      ["{GG}", "2"],
      ["{0G}", "02"],
    ];
    freezeTime("2002-05-01", () => {
      for (const [calver, expected] of cases) {
        assert.strictEqual(new CalVerFunction(calver).bump(), expected, calver);
      }
    });
  });

  await t.test("test_years_after_2099_follow_calver_org", () => {
    freezeTime("2106-05-01", () => {
      assert.strictEqual(new CalVerFunction("{YYYY}").bump(), "2106");
      assert.strictEqual(new CalVerFunction("{YY}").bump(), "106");
      assert.strictEqual(new CalVerFunction("{0Y}").bump(), "106");
    });
  });

  await t.test("test_short_year_round_trips_through_parse_regex", () => {
    for (const calver of ["{YY}", "{0Y}"]) {
      for (const year of [2000, 2006, 2024, 2099, 2100, 2106]) {
        const rendered = freezeTime(`${year}-05-01`, () => new CalVerFunction(calver).bump());
        const pattern = re.compile(calverStringToRegex(calver));
        assert.ok(pattern.fullmatch(rendered), `${calver} ${year} ${rendered}`);
      }
    }
  });

  await t.test("test_century_years_return_zeros", () => {
    const cases = [
      ["{YYYY}", "2000"],
      ["{YY}", "0"],
      ["{0Y}", "00"],
      ["{GGGG}", "1999"],
      ["{GG}", "99"],
      ["{0G}", "99"],
    ];
    freezeTime("2000-01-01", () => {
      for (const [calver, expected] of cases) {
        assert.strictEqual(new CalVerFunction(calver).bump(), expected, calver);
      }
    });
  });
});
