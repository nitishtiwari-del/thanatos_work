/**
 * Tests of the VersionPart model, ported from
 * `tests/test_versioning/test_models_versioncomponent.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const { CalVerFunction, NumericFunction, ValuesFunction } = require("../../lib/bumpversion/versioning/functions.js");
const { VersionComponentSpec } = require("../../lib/bumpversion/versioning/models.js");
const { setClock } = require("../../lib/py/values.js");

/** The version part configuration parameters, like the `params` dict. */
const params = {
  numeric: [{ optionalValue: "0", firstValue: "0" }],
  values: [{ values: ["alpha", "beta", "gamma"] }],
  calver: [{ calverFormat: "{YYYY}.{MM}.{DD}" }],
};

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

describe("TestVersionComponent", () => {
  describe("TestCreation", () => {
    for (const [id, opts] of [
      ["numeric", params.numeric[0]],
      ["values", params.values[0]],
    ]) {
      test(`test_none_value_uses_optional_value[${id}]`, () => {
        // When passing in no value, the optional value is used.
        const versionComponentConfig = new VersionComponentSpec(opts);
        const vp = versionComponentConfig.createComponent();
        assert.equal(vp.value, vp.func.optionalValue);
        assert.equal(vp._value, null);
      });
    }

    test("test_none_value_uses_current_date[calver]", () => {
      // When passing in no value, the current date is used for CalVer components.
      const restore = freezeTime("2020-05-01");
      try {
        const versionComponentConfig = new VersionComponentSpec(params.calver[0]);
        const vp = versionComponentConfig.createComponent();
        assert.equal(vp.value, "2020.5.1");
        assert.equal(vp._value, "2020.5.1");
      } finally {
        restore();
      }
    });

    test("test_config_with_values_selects_values_function", () => {
      const values = ["0", "1", "2"];
      const vp = new VersionComponentSpec({ values }).createComponent();
      assert.ok(vp.func instanceof ValuesFunction);
    });

    test("test_config_with_calver_selects_calver_function", () => {
      const vp = new VersionComponentSpec({ calverFormat: "{YYYY}.{MM}" }).createComponent();
      assert.ok(vp.func instanceof CalVerFunction);
    });

    test("test_config_defaults_to_numeric_function", () => {
      const vp = new VersionComponentSpec().createComponent();
      assert.ok(vp.func instanceof NumericFunction);
    });
  });

  for (const [id, opts] of [
    ["numeric", params.numeric[0]],
    ["values", params.values[0]],
    ["calver", params.calver[0]],
  ]) {
    test(`test_copy_returns_new_version_part[${id}]`, () => {
      const versionComponentConfig = new VersionComponentSpec(opts);
      const vp = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
      const vc = vp.copy();
      assert.equal(vp.value, vc.value);
      assert.notEqual(vp, vc);
    });
  }

  test("test_bump_increments_numeric_value[numeric]", () => {
    const versionComponentConfig = new VersionComponentSpec(params.numeric[0]);
    const vp = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
    const vc = vp.bump();
    assert.equal(vc.value, String(parseInt(versionComponentConfig.firstValue, 10) + 1));
  });

  test("test_bump_selects_next_value[values]", () => {
    const versionComponentConfig = new VersionComponentSpec(params.values[0]);
    const vp = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
    const vc = vp.bump();
    assert.equal(vc.value, String(versionComponentConfig.values[1]));
  });

  for (const [id, opts] of [
    ["numeric", params.numeric[0]],
    ["values", params.values[0]],
    ["calver", params.calver[0]],
  ]) {
    test(`test_non_first_value_is_not_optional[${id}]`, () => {
      const versionComponentConfig = new VersionComponentSpec(opts);
      assert.equal(versionComponentConfig.createComponent(versionComponentConfig.firstValue).bump().isOptional, false);
    });
  }

  test("test_calver_is_not_optional[calver]", () => {
    const versionComponentConfig = new VersionComponentSpec(params.calver[0]);
    const vc = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
    assert.equal(vc.isOptional, false);
  });

  for (const [id, opts] of [
    ["numeric", params.numeric[0]],
    ["values", params.values[0]],
  ]) {
    test(`test_first_value_is_optional[${id}]`, () => {
      const versionComponentConfig = new VersionComponentSpec(opts);
      const vc = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
      assert.equal(vc.isOptional, true);
    });
  }

  for (const [id, opts] of [
    ["numeric", params.numeric[0]],
    ["values", params.values[0]],
    ["calver", params.calver[0]],
  ]) {
    test(`test_versionparts_with_same_settings_are_equal[${id}]`, () => {
      const versionComponentConfig = new VersionComponentSpec(opts);
      const version1 = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
      const version2 = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
      assert.ok(version1.equals(version2));
    });
  }

  for (const [id, opts] of [
    ["numeric", params.numeric[0]],
    ["values", params.values[0]],
    ["calver", params.calver[0]],
  ]) {
    test(`test_null_resets_value_to_first_value[${id}]`, () => {
      const versionComponentConfig = new VersionComponentSpec(opts);
      const version1 = versionComponentConfig.createComponent(versionComponentConfig.firstValue);
      const version2 = version1.bump().null();
      assert.ok(version2.equals(version1));
    });
  }
});
