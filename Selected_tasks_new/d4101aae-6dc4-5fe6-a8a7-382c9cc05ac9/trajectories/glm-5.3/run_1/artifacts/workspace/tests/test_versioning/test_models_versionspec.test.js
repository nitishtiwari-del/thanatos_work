/**
 * Tests of the VersionSpec model, ported from
 * `tests/test_versioning/test_models_versionspec.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const { VersionComponentSpec, VersionSpec } = require("../../lib/bumpversion/versioning/models.js");

describe("TestVersionSpec", () => {
  // Tests for the version spec.
  describe("TestCreation", () => {
    // Tests for creating a version spec.
    test("test_empty_components_raises_error", () => {
      // An empty components dict raises an error.
      assert.throws(() => new VersionSpec({}, []), { name: "ValueError" });
    });

    describe("TestComponentOrder", () => {
      test("test_empty_order_uses_order_of_components", () => {
        // If the order is empty, it uses the component order.
        const config = {
          major: new VersionComponentSpec(),
          minor: new VersionComponentSpec(),
          patch: new VersionComponentSpec(),
        };
        const versionSpec = new VersionSpec(config, []);
        assert.deepEqual(versionSpec.order, ["major", "minor", "patch"]);
      });

      test("test_extra_items_raises_error", () => {
        // If the order contains component names that do not exist, it raises and error.
        const config = {
          major: new VersionComponentSpec(),
          minor: new VersionComponentSpec(),
          patch: new VersionComponentSpec(),
        };
        assert.throws(() => new VersionSpec(config, ["major", "minor", "patch", "build"]), { name: "ValueError" });
      });

      test("test_subset_of_items_works_fine", () => {
        // An order containing a subset of component names works fine.
        const config = {
          major: new VersionComponentSpec(),
          minor: new VersionComponentSpec(),
          patch: new VersionComponentSpec(),
        };
        const versionSpec = new VersionSpec(config, ["major", "patch"]);
        assert.deepEqual({ ...versionSpec.dependencyMap }, { major: ["patch"] });
      });
    });

    test("test_dependency_map_follows_order", () => {
      // The order of components correctly creates the dependency map.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
      };

      const versionSpec = new VersionSpec(config, ["major", "minor", "patch"]);
      const versionSpec2 = new VersionSpec(config, ["patch", "minor", "major"]);

      assert.deepEqual({ ...versionSpec.dependencyMap }, { major: ["minor"], minor: ["patch"] });
      assert.deepEqual({ ...versionSpec2.dependencyMap }, { patch: ["minor"], minor: ["major"] });
    });

    test("test_dependency_map_skips_independent_components", () => {
      // Independent components are not in the dependency map.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec({ independent: true }),
        patch: new VersionComponentSpec(),
      };
      const versionSpec = new VersionSpec(config, ["major", "minor", "patch"]);
      assert.deepEqual({ ...versionSpec.dependencyMap }, { major: ["patch"] });
    });
  });

  describe("TestGenerateVersion", () => {
    // Tests of the generate_version method.
    test("test_empty_values_creates_default_version", () => {
      // An empty values dict raises an error.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
        build: new VersionComponentSpec({ independent: true }),
      };
      const versionSpec = new VersionSpec(config);

      const version = versionSpec.createVersion({});

      assert.equal(version.get("major").value, "0");
      assert.equal(version.get("minor").value, "0");
      assert.equal(version.get("patch").value, "0");
      assert.equal(version.get("build").value, "0");
    });

    test("test_missing_values_uses_component_first_value", () => {
      // A missing value raises an error.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
        build: new VersionComponentSpec({ independent: true }),
      };
      const versionSpec = new VersionSpec(config);

      const version = versionSpec.createVersion({ major: "1", minor: "2" });

      assert.equal(version.get("major").value, "1");
      assert.equal(version.get("minor").value, "2");
      assert.equal(version.get("patch").value, "0");
      assert.equal(version.get("build").value, "0");
    });

    test("test_extra_values_ignored", () => {
      // Extra values are ignored.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
      };
      const versionSpec = new VersionSpec(config);

      const version = versionSpec.createVersion({ major: "1", minor: "2", patch: "3", build: "4" });

      assert.equal(version.get("major").value, "1");
      assert.equal(version.get("minor").value, "2");
      assert.equal(version.get("patch").value, "3");
      assert.equal(Object.hasOwn(version.components, "build"), false);
    });
  });

  describe("TestGetDependents", () => {
    // Tests of the get_dependents method.
    test("test_bad_component_name_returns_empty_list", () => {
      // Getting the dependents of a non-existing component returns an empty list.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
      };
      const versionSpec = new VersionSpec(config);

      const dependents = versionSpec.getDependents("invalid");

      assert.deepEqual(dependents, []);
    });

    test("test_extra_values_ignored", () => {
      // Extra values are ignored.
      const config = {
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
      };
      const versionSpec = new VersionSpec(config);

      const patchDependents = versionSpec.getDependents("patch");
      const minorDependents = versionSpec.getDependents("minor");
      const majorDependents = versionSpec.getDependents("major");

      assert.deepEqual(patchDependents, []);
      assert.deepEqual(minorDependents, ["patch"]);
      assert.deepEqual(majorDependents, ["minor", "patch"]);
    });
  });
});
