"use strict";

const test = require("node:test");
const assert = require("node:assert");
const {
  CalVerFunction,
  NumericFunction,
  ValuesFunction,
} = require("../../src/bumpversion/versioning/functions");
const { VersionComponentSpec } = require("../../src/bumpversion/versioning/models");
const { freezeTime } = require("../helpers");

const params = {
  numeric: { optional_value: "0", first_value: "0" },
  values: { values: ["alpha", "beta", "gamma"] },
  calver: { calver_format: "{YYYY}.{MM}.{DD}" },
};

/** Build the component configuration for a parameter set. */
function spec(name) {
  return new VersionComponentSpec(params[name]);
}

test("TestVersionComponent", async (t) => {
  await t.test("TestCreation", async (creation) => {
    await creation.test("test_none_value_uses_optional_value", () => {
      for (const name of ["numeric", "values"]) {
        const vp = spec(name).createComponent();
        assert.strictEqual(vp.value, vp.func.optionalValue, name);
        assert.strictEqual(vp._value, null, name);
      }
    });

    await creation.test("test_none_value_uses_current_date", () => {
      freezeTime("2020-05-01", () => {
        const vp = spec("calver").createComponent();
        assert.strictEqual(vp.value, "2020.5.1");
        assert.strictEqual(vp._value, "2020.5.1");
      });
    });

    await creation.test("test_config_with_values_selects_values_function", () => {
      const vp = new VersionComponentSpec({ values: ["0", "1", "2"] }).createComponent();
      assert.ok(vp.func instanceof ValuesFunction);
    });

    await creation.test("test_config_with_calver_selects_calver_function", () => {
      const vp = new VersionComponentSpec({ calver_format: "{YYYY}.{MM}" }).createComponent();
      assert.ok(vp.func instanceof CalVerFunction);
    });

    await creation.test("test_config_defaults_to_numeric_function", () => {
      const vp = new VersionComponentSpec().createComponent();
      assert.ok(vp.func instanceof NumericFunction);
    });
  });

  await t.test("test_copy_returns_new_version_part", () => {
    for (const name of ["numeric", "values", "calver"]) {
      const config = spec(name);
      const vp = config.createComponent(config.first_value);
      const vc = vp.copy();
      assert.strictEqual(vp.value, vc.value, name);
      assert.notStrictEqual(vp, vc, name);
    }
  });

  await t.test("test_bump_increments_numeric_value", () => {
    const config = spec("numeric");
    const vp = config.createComponent(config.first_value);
    assert.strictEqual(vp.bump().value, String(BigInt(config.first_value) + 1n));
  });

  await t.test("test_bump_selects_next_value", () => {
    const config = spec("values");
    const vp = config.createComponent(config.first_value);
    assert.strictEqual(vp.bump().value, String(config.values[1]));
  });

  await t.test("test_non_first_value_is_not_optional", () => {
    for (const name of ["numeric", "values", "calver"]) {
      const config = spec(name);
      assert.strictEqual(config.createComponent(config.first_value).bump().isOptional, false, name);
    }
  });

  await t.test("test_calver_is_not_optional", () => {
    const config = spec("calver");
    assert.strictEqual(config.createComponent(config.first_value).isOptional, false);
  });

  await t.test("test_first_value_is_optional", () => {
    for (const name of ["numeric", "values"]) {
      const config = spec(name);
      assert.strictEqual(config.createComponent(config.first_value).isOptional, true, name);
    }
  });

  await t.test("test_versionparts_with_same_settings_are_equal", () => {
    for (const name of ["numeric", "values", "calver"]) {
      const config = spec(name);
      const version1 = config.createComponent(config.first_value);
      const version2 = config.createComponent(config.first_value);
      assert.ok(version1.equals(version2), name);
    }
  });

  await t.test("test_null_resets_value_to_first_value", () => {
    for (const name of ["numeric", "values", "calver"]) {
      const config = spec(name);
      const version1 = config.createComponent(config.first_value);
      const version2 = version1.bump().null();
      assert.strictEqual(version2.value, version1.func.firstValue, name);
    }
  });
});
