"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { VersionComponentSpec, VersionSpec } = require("../../src/bumpversion/versioning/models");

/** The three default components. */
function majorMinorPatch(extra = {}) {
  return {
    major: new VersionComponentSpec(),
    minor: new VersionComponentSpec(),
    patch: new VersionComponentSpec(),
    ...extra,
  };
}

/** The dependency map as a plain object. */
function dependencyMap(versionSpec) {
  return Object.fromEntries(versionSpec.dependencyMap);
}

test("TestVersionSpec", async (t) => {
  await t.test("TestCreation", async (creation) => {
    await creation.test("test_empty_components_raises_error", () => {
      assert.throws(() => new VersionSpec({}, []));
    });

    await creation.test("TestComponentOrder", async (order) => {
      await order.test("test_empty_order_uses_order_of_components", () => {
        const versionSpec = new VersionSpec(majorMinorPatch(), []);
        assert.deepStrictEqual(versionSpec.order, ["major", "minor", "patch"]);
      });

      await order.test("test_extra_items_raises_error", () => {
        assert.throws(() => new VersionSpec(majorMinorPatch(), ["major", "minor", "patch", "build"]));
      });

      await order.test("test_subset_of_items_works_fine", () => {
        const versionSpec = new VersionSpec(majorMinorPatch(), ["major", "patch"]);
        assert.deepStrictEqual(dependencyMap(versionSpec), { major: ["patch"] });
      });
    });

    await creation.test("test_dependency_map_follows_order", () => {
      const config = majorMinorPatch();
      const versionSpec = new VersionSpec(config, ["major", "minor", "patch"]);
      const versionSpec2 = new VersionSpec(config, ["patch", "minor", "major"]);
      assert.deepStrictEqual(dependencyMap(versionSpec), { major: ["minor"], minor: ["patch"] });
      assert.deepStrictEqual(dependencyMap(versionSpec2), { patch: ["minor"], minor: ["major"] });
    });

    await creation.test("test_dependency_map_skips_independent_components", () => {
      const config = majorMinorPatch({ minor: new VersionComponentSpec({ independent: true }) });
      const versionSpec = new VersionSpec(config, ["major", "minor", "patch"]);
      assert.deepStrictEqual(dependencyMap(versionSpec), { major: ["patch"] });
    });
  });

  await t.test("TestGenerateVersion", async (generate) => {
    const withBuild = () => majorMinorPatch({ build: new VersionComponentSpec({ independent: true }) });

    await generate.test("test_empty_values_creates_default_version", () => {
      const version = new VersionSpec(withBuild()).createVersion({});
      assert.strictEqual(version.get("major").value, "0");
      assert.strictEqual(version.get("minor").value, "0");
      assert.strictEqual(version.get("patch").value, "0");
      assert.strictEqual(version.get("build").value, "0");
    });

    await generate.test("test_missing_values_uses_component_first_value", () => {
      const version = new VersionSpec(withBuild()).createVersion({ major: "1", minor: "2" });
      assert.strictEqual(version.get("major").value, "1");
      assert.strictEqual(version.get("minor").value, "2");
      assert.strictEqual(version.get("patch").value, "0");
      assert.strictEqual(version.get("build").value, "0");
    });

    await generate.test("test_extra_values_ignored", () => {
      const version = new VersionSpec(majorMinorPatch()).createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
      });
      assert.strictEqual(version.get("major").value, "1");
      assert.strictEqual(version.get("minor").value, "2");
      assert.strictEqual(version.get("patch").value, "3");
      assert.ok(!version.keys().includes("build"));
    });
  });

  await t.test("TestGetDependents", async (dependents) => {
    await dependents.test("test_bad_component_name_returns_empty_list", () => {
      const versionSpec = new VersionSpec(majorMinorPatch());
      assert.deepStrictEqual(versionSpec.getDependents("invalid"), []);
    });

    await dependents.test("test_extra_values_ignored", () => {
      const versionSpec = new VersionSpec(majorMinorPatch());
      assert.deepStrictEqual(versionSpec.getDependents("patch"), []);
      assert.deepStrictEqual(versionSpec.getDependents("minor"), ["patch"]);
      assert.deepStrictEqual(versionSpec.getDependents("major"), ["minor", "patch"]);
    });
  });
});
