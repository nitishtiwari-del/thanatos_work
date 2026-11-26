"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { VersionComponentSpec, VersionSpec } = require("../../src/bumpversion/versioning/models");
const { freezeTime } = require("../helpers");

/** The SemVer-like specification used by the tests. */
function semverVersionSpec() {
  return new VersionSpec({
    major: new VersionComponentSpec(),
    minor: new VersionComponentSpec(),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optional_value: "0", independent: true }),
    auto: new VersionComponentSpec({ optional_value: "0", independent: true, always_increment: true }),
  });
}

/** The CalVer specification used by the tests. */
function calverVersionSpec() {
  return new VersionSpec({
    release: new VersionComponentSpec({ calver_format: "{YYYY}.{MM}.{DD}" }),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optional_value: "0", independent: true }),
  });
}

/** The CalVer specification that does not increment automatically. */
function calverVersionSpecNoAutoIncrement() {
  return new VersionSpec({
    release: new VersionComponentSpec({ calver_format: "{YYYY}.{MM}.{DD}", always_increment: false }),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optional_value: "0", independent: true }),
  });
}

/** Join the component values of a version with dots. */
function versionString(version) {
  return Array.from(version.components.values())
    .map((item) => item.value)
    .join(".");
}

test("TestSemVerVersion", async (t) => {
  await t.test("test_acts_like_a_dict", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.strictEqual(version.get("major").value, "1");
    assert.strictEqual(version.get("minor").value, "2");
    assert.strictEqual(version.get("patch").value, "3");
    assert.strictEqual(version.get("build").value, "0");
    assert.strictEqual(version.get("auto").value, "0");
    assert.strictEqual(version.get("invalid"), undefined);
  });

  await t.test("test_length_is_number_of_parts", () => {
    assert.strictEqual(semverVersionSpec().createVersion({ major: "1" }).length, 5);
  });

  await t.test("test_is_iterable", () => {
    assert.deepStrictEqual(semverVersionSpec().createVersion({ major: "1" }).keys(), [
      "major",
      "minor",
      "patch",
      "build",
      "auto",
    ]);
  });

  await t.test("test_has_a_string_representation", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.strictEqual(version.__repr__(), "<bumpversion.Version:auto=0, build=0, major=1, minor=2, patch=3>");
  });

  await t.test("test_has_an_equality_comparison", () => {
    const spec = semverVersionSpec();
    const version1 = spec.createVersion({ major: "1", minor: "2", patch: "3" });
    const version2 = spec.createVersion({ major: "1", minor: "2", patch: "3" });
    const version3 = spec.createVersion({ major: "1", minor: "2", patch: "4" });
    assert.ok(version1.equals(version2));
    assert.ok(!version1.equals(version3));
  });

  await t.test("TestBump", async (bump) => {
    await bump.test("test_does_not_change_original_version", () => {
      const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      const version2 = version1.bump("patch");
      assert.strictEqual(version1.get("patch").value, "3");
      assert.strictEqual(version2.get("patch").value, "4");
    });

    await bump.test("test_returns_a_new_version", () => {
      const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.notStrictEqual(version1, version1.bump("patch"));
    });

    await bump.test("test_changes_component_and_dependents", () => {
      const version1 = semverVersionSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
        auto: "5",
      });
      assert.strictEqual(versionString(version1.bump("patch")), "1.2.4.4.6");
      assert.strictEqual(versionString(version1.bump("minor")), "1.3.0.4.6");
      assert.strictEqual(versionString(version1.bump("major")), "2.0.0.4.6");
      assert.strictEqual(versionString(version1.bump("build")), "1.2.3.5.6");
    });

    await bump.test("test_invalid_component_raises_error", () => {
      const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.throws(() => version1.bump("bugfix"), { name: "InvalidVersionPartError", message: /No part named 'bugfix'/ });
    });

    await bump.test("test_independent_component_is_independent", () => {
      const version1 = semverVersionSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
        auto: "5",
      });
      const buildVersionBump = version1.bump("build");
      assert.strictEqual(buildVersionBump.get("build").value, "5");
      assert.strictEqual(buildVersionBump.get("major").value, "1");
      const majorVersionBump = buildVersionBump.bump("major");
      assert.strictEqual(majorVersionBump.get("build").value, "5");
      assert.strictEqual(majorVersionBump.get("major").value, "2");
      const buildVersionBump2 = majorVersionBump.bump("build");
      assert.strictEqual(buildVersionBump2.get("build").value, "6");
      assert.strictEqual(buildVersionBump2.get("major").value, "2");
    });
  });

  await t.test("TestRequiredComponents", async (required) => {
    await required.test("test_returns_required_component_names", () => {
      const cases = [
        [{ major: "1", minor: "2", patch: "3" }, ["major", "minor", "patch"]],
        [{ major: "0", minor: "2", patch: "3", build: "4" }, ["minor", "patch", "build"]],
        [{ major: "1", minor: "0", patch: "3", build: "" }, ["major", "patch"]],
        [{ major: "0", minor: "0", patch: "3", build: "" }, ["patch"]],
      ];
      for (const [values, expected] of cases) {
        const version = semverVersionSpec().createVersion(values);
        assert.deepStrictEqual(version.requiredComponents(), expected, JSON.stringify(values));
      }
    });
  });
});

test("TestCalVerVersion", async (t) => {
  await t.test("test_acts_like_a_dict", () => {
    freezeTime("2020-05-01", () => {
      const version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
      assert.strictEqual(version.get("release").value, "2020.4.1");
      assert.strictEqual(version.get("patch").value, "3");
      assert.strictEqual(version.get("build").value, "10");
      assert.strictEqual(version.get("invalid"), undefined);
    });
  });

  await t.test("test_bump_alters_calver_by_default", () => {
    freezeTime("2020-05-01", () => {
      let version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
      version = version.bump("patch");
      assert.strictEqual(version.get("release").value, "2020.5.1");
      assert.strictEqual(version.get("patch").value, "0");
      assert.strictEqual(version.get("build").value, "10");
    });
  });

  await t.test("test_auto_increment_false_does_not_increment", () => {
    freezeTime("2020-05-01", () => {
      let version = calverVersionSpecNoAutoIncrement().createVersion({
        release: "2020.4.1",
        patch: "3",
        build: "10",
      });
      version = version.bump("patch");
      assert.strictEqual(version.get("release").value, "2020.4.1");
      assert.strictEqual(version.get("patch").value, "4");
      assert.strictEqual(version.get("build").value, "10");
    });
  });

  await t.test("test_length_is_number_of_parts", () => {
    assert.strictEqual(calverVersionSpec().createVersion({ release: "2020.4.1" }).length, 3);
  });

  await t.test("test_version_is_iterable", () => {
    assert.deepStrictEqual(calverVersionSpec().createVersion({ release: "2020.4.1" }).keys(), [
      "release",
      "patch",
      "build",
    ]);
  });

  await t.test("test_has_a_string_representation", () => {
    const version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
    assert.strictEqual(version.__repr__(), "<bumpversion.Version:build=0, patch=3, release=2020.4.1>");
  });

  await t.test("test_version_has_an_equality_comparison", () => {
    const spec = calverVersionSpec();
    const version1 = spec.createVersion({ release: "2020.4.1", patch: "3" });
    const version2 = spec.createVersion({ release: "2020.4.1", patch: "3" });
    const version3 = spec.createVersion({ release: "2020.5.1" });
    assert.ok(version1.equals(version2));
    assert.ok(!version1.equals(version3));
  });

  await t.test("TestBump", async (bump) => {
    await bump.test("test_bump_does_not_change_original_version", () => {
      freezeTime("2020-05-01", () => {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
        const version2 = version1.bump("patch");
        assert.strictEqual(version1.get("patch").value, "3");
        assert.strictEqual(version1.get("release").value, "2020.4.1");
        assert.strictEqual(version2.get("patch").value, "0");
        assert.strictEqual(version2.get("release").value, "2020.5.1");
      });
    });

    await bump.test("test_bump_returns_a_new_version", () => {
      freezeTime("2020-05-01", () => {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
        const version2 = version1.bump("patch");
        assert.strictEqual(version2.get("release").value, "2020.5.1");
        assert.strictEqual(version2.get("patch").value, "0");
        assert.notStrictEqual(version1, version2);
      });
    });

    await bump.test("test_bump_always_increments_calver", () => {
      freezeTime("2020-05-01", () => {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
        const version2 = version1.bump("patch");
        assert.strictEqual(version2.get("release").value, "2020.5.1");
        assert.strictEqual(version2.get("patch").value, "0");
      });
    });

    await bump.test("test_bump_changes_component_and_dependents", () => {
      freezeTime("2020-05-01", () => {
        const version1 = calverVersionSpec().createVersion({ release: "2020.5.1", patch: "3", build: "4" });
        assert.strictEqual(versionString(version1.bump("patch")), "2020.5.1.4.4");
        assert.strictEqual(versionString(version1.bump("release")), "2020.5.1.0.4");
        assert.strictEqual(versionString(version1.bump("build")), "2020.5.1.3.5");
      });
    });
  });

  await t.test("TestRequiredComponents", async (required) => {
    await required.test("test_returns_required_component_names", () => {
      freezeTime("2020-05-01", () => {
        const cases = [
          [{ release: "2020.4.1", patch: "3" }, ["release", "patch"]],
          [{ release: "2020.4.1", build: "4" }, ["release", "build"]],
          [{ release: "2020.4.1" }, ["release"]],
        ];
        for (const [values, expected] of cases) {
          const version = calverVersionSpec().createVersion(values);
          assert.deepStrictEqual(version.requiredComponents(), expected, JSON.stringify(values));
        }
      });
    });
  });
});

test("TestBumpTo", async (t) => {
  await t.test("test_sets_part_and_resets_dependents", () => {
    const version = semverVersionSpec().createVersion({ major: "0", minor: "9", patch: "3" });
    const updated = version.bumpTo("major", "1");
    assert.deepStrictEqual(
      [updated.get("major").value, updated.get("minor").value, updated.get("patch").value],
      ["1", "0", "0"]
    );
  });

  await t.test("test_can_move_backwards", () => {
    const version = semverVersionSpec().createVersion({ major: "2", minor: "1", patch: "3" });
    assert.strictEqual(version.bumpTo("major", "1").get("major").value, "1");
  });

  await t.test("test_values_part_jumps_to_last_value", () => {
    const spec = new VersionSpec({
      major: new VersionComponentSpec(),
      release: new VersionComponentSpec({ values: ["beta", "rc", "final"], optional_value: "final" }),
    });
    const version = spec.createVersion({ major: "1", release: "beta" });
    assert.strictEqual(version.bumpTo("release", "final").get("release").value, "final");
  });

  await t.test("test_invalid_values_part_value_raises", () => {
    const spec = new VersionSpec({ release: new VersionComponentSpec({ values: ["beta", "rc", "final"] }) });
    const version = spec.createVersion({ release: "beta" });
    assert.throws(() => version.bumpTo("release", "gamma"), { name: "ValueError", message: /beta/ });
  });

  await t.test("test_invalid_numeric_value_raises", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.throws(() => version.bumpTo("major", "abc"), { name: "ValueError" });
    assert.throws(
      () =>
        new VersionSpec({ major: new VersionComponentSpec({ first_value: "1" }) })
          .createVersion({ major: "2" })
          .bumpTo("major", "0"),
      { name: "ValueError" }
    );
  });

  await t.test("test_unknown_part_raises", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.throws(() => version.bumpTo("nope", "1"), { name: "InvalidVersionPartError" });
  });

  await t.test("test_calver_part_is_rejected", () => {
    const version = calverVersionSpec().createVersion({ release: "2024.1.1", patch: "1" });
    assert.throws(() => version.bumpTo("release", "2025.1.1"), { name: "ValueError", message: /CalVer/ });
  });

  await t.test("test_independent_part_resets_nothing", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3", build: "4" });
    const updated = version.bumpTo("build", "9");
    assert.deepStrictEqual([updated.get("build").value, updated.get("patch").value], ["9", "3"]);
  });

  await t.test("test_always_increment_parts_still_increment", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3", auto: "5" });
    const updated = version.bumpTo("minor", "7");
    assert.deepStrictEqual(
      [updated.get("minor").value, updated.get("patch").value, updated.get("auto").value],
      ["7", "0", "6"]
    );
  });
});
