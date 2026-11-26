/**
 * Tests for the Version class, ported from
 * `tests/test_versioning/test_models_version.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const exceptions = require("../../lib/bumpversion/exceptions.js");
const { VersionComponentSpec, VersionSpec } = require("../../lib/bumpversion/versioning/models.js");
const { setClock } = require("../../lib/py/values.js");

/** The semver version spec, like the `semver_version_spec` fixture. */
function semverVersionSpec() {
  return new VersionSpec({
    major: new VersionComponentSpec(),
    minor: new VersionComponentSpec(),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optionalValue: "0", independent: true }),
    auto: new VersionComponentSpec({ optionalValue: "0", independent: true, alwaysIncrement: true }),
  });
}

/** The calver version spec, like the `calver_version_spec` fixture. */
function calverVersionSpec() {
  return new VersionSpec({
    release: new VersionComponentSpec({ calverFormat: "{YYYY}.{MM}.{DD}" }),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optionalValue: "0", independent: true }),
  });
}

/** The calver version spec with auto increment disabled. */
function calverVersionSpecNoAutoIncrement() {
  return new VersionSpec({
    release: new VersionComponentSpec({ calverFormat: "{YYYY}.{MM}.{DD}", alwaysIncrement: false }),
    patch: new VersionComponentSpec(),
    build: new VersionComponentSpec({ optionalValue: "0", independent: true }),
  });
}

/** Freeze the clock, like `freeze_time`. */
function freezeTime(date) {
  setClock(() => new Date(`${date}T00:00:00Z`));
  return () => setClock(null);
}

describe("TestSemVerVersion", () => {
  // Test how a SemVer-style Version model should behave.
  test("test_acts_like_a_dict", () => {
    // You can get version components by name.
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });

    assert.equal(version.get("major").value, "1");
    assert.equal(version.get("minor").value, "2");
    assert.equal(version.get("patch").value, "3");
    assert.equal(version.get("build").value, "0");
    assert.equal(version.get("auto").value, "0");

    assert.throws(() => version.get("invalid"), { name: "KeyError" });
  });

  test("test_length_is_number_of_parts", () => {
    const version = semverVersionSpec().createVersion({ major: "1" });
    assert.equal(version.length, 5);
  });

  test("test_is_iterable", () => {
    const version = semverVersionSpec().createVersion({ major: "1" });
    assert.deepEqual([...version], ["major", "minor", "patch", "build", "auto"]);
  });

  test("test_has_a_string_representation", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.equal(version.repr(), "<bumpversion.Version:auto=0, build=0, major=1, minor=2, patch=3>");
  });

  test("test_has_an_equality_comparison", () => {
    const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    const version2 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    const version3 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "4" });

    assert.ok(version1.equals(version2));
    assert.equal(version1.equals(version3), false);
  });

  describe("TestBump", () => {
    // Tests of the bump method.
    test("test_does_not_change_original_version", () => {
      // Bumping a version does not change the original version.
      const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      const version2 = version1.bump("patch");

      assert.equal(version1.get("patch").value, "3");
      assert.equal(version2.get("patch").value, "4");
    });

    test("test_returns_a_new_version", () => {
      // Bumping a version returns a new version.
      const version1 = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      const version2 = version1.bump("patch");

      assert.notEqual(version1, version2);
    });

    test("test_changes_component_and_dependents", () => {
      // Bumping a version bumps the specified component and changes its dependents.
      const version1 = semverVersionSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
        auto: "5",
      });

      const patchVersion = version1.bump("patch");
      const minorVersion = version1.bump("minor");
      const majorVersion = version1.bump("major");
      const buildVersion = version1.bump("build");

      const join = (version) => Object.values(version.components).map((item) => item.value).join(".");
      assert.equal(join(patchVersion), "1.2.4.4.6");
      assert.equal(join(minorVersion), "1.3.0.4.6");
      assert.equal(join(majorVersion), "2.0.0.4.6");
      assert.equal(join(buildVersion), "1.2.3.5.6");
    });

    test("test_invalid_component_raises_error", () => {
      // Bumping a version with an invalid component name raises an error.
      const version1 = semverVersionSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
        auto: "5",
      });
      assert.throws(() => version1.bump("bugfix"), (err) => {
        assert.ok(err instanceof exceptions.InvalidVersionPartError);
        assert.ok(err.message.includes("No part named 'bugfix'"));
        return true;
      });
    });

    test("test_independent_component_is_independent", () => {
      // An independent component can only get bumped independently.
      const version1 = semverVersionSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        build: "4",
        auto: "5",
      });

      const buildVersionBump = version1.bump("build");
      assert.equal(buildVersionBump.get("build").value, "5");
      assert.equal(buildVersionBump.get("major").value, "1");

      const majorVersionBump = buildVersionBump.bump("major");
      assert.equal(majorVersionBump.get("build").value, "5");
      assert.equal(majorVersionBump.get("major").value, "2");

      const buildVersionBump2 = majorVersionBump.bump("build");
      assert.equal(buildVersionBump2.get("build").value, "6");
      assert.equal(buildVersionBump2.get("major").value, "2");
    });
  });

  describe("TestRequiredComponents", () => {
    // Tests of the required_keys function.
    const cases = [
      [{ major: "1", minor: "2", patch: "3" }, ["major", "minor", "patch"], "major-minor-patch"],
      [{ major: "0", minor: "2", patch: "3", build: "4" }, ["minor", "patch", "build"], "minor-patch-build"],
      [{ major: "1", minor: "0", patch: "3", build: "" }, ["major", "patch"], "major-patch"],
      [{ major: "0", minor: "0", patch: "3", build: "" }, ["patch"], "patch"],
    ];
    for (const [values, expected, id] of cases) {
      test(`test_returns_required_component_names[${id}]`, () => {
        // The required_keys function returns all required keys.
        const version = semverVersionSpec().createVersion(values);
        const requiredComponents = version.requiredComponents();
        assert.deepEqual(requiredComponents, expected);
      });
    }
  });
});

describe("TestCalVerVersion", () => {
  // Test how a CalVer-style Version model should behave.
  test("test_acts_like_a_dict", () => {
    // You can get version components by name.
    const restore = freezeTime("2020-05-01");
    try {
      const version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });

      assert.equal(version.get("release").value, "2020.4.1");
      assert.equal(version.get("patch").value, "3");
      assert.equal(version.get("build").value, "10");

      assert.throws(() => version.get("invalid"), { name: "KeyError" });
    } finally {
      restore();
    }
  });

  test("test_bump_alters_calver_by_default", () => {
    // By default, the CalVer component should automatically increment.
    const restore = freezeTime("2020-05-01");
    try {
      let version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
      version = version.bump("patch");

      assert.equal(version.get("release").value, "2020.5.1");
      assert.equal(version.get("patch").value, "0");
      assert.equal(version.get("build").value, "10");
    } finally {
      restore();
    }
  });

  test("test_auto_increment_false_does_not_increment", () => {
    // If auto_increment is False, the CalVer component does not increment.
    const restore = freezeTime("2020-05-01");
    try {
      let version = calverVersionSpecNoAutoIncrement().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
      version = version.bump("patch");

      assert.equal(version.get("release").value, "2020.4.1");
      assert.equal(version.get("patch").value, "4");
      assert.equal(version.get("build").value, "10");
    } finally {
      restore();
    }
  });

  test("test_length_is_number_of_parts", () => {
    const version = calverVersionSpec().createVersion({ release: "2020.4.1" });
    assert.equal(version.length, 3);
  });

  test("test_version_is_iterable", () => {
    const version = calverVersionSpec().createVersion({ release: "2020.4.1" });
    assert.deepEqual([...version], ["release", "patch", "build"]);
  });

  test("test_has_a_string_representation", () => {
    const version = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
    assert.equal(version.repr(), "<bumpversion.Version:build=0, patch=3, release=2020.4.1>");
  });

  test("test_version_has_an_equality_comparison", () => {
    const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
    const version2 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
    const version3 = calverVersionSpec().createVersion({ release: "2020.5.1" });

    assert.ok(version1.equals(version2));
    assert.equal(version1.equals(version3), false);
  });

  describe("TestBump", () => {
    // Tests of the bump method.
    test("test_bump_does_not_change_original_version", () => {
      // Bumping a version does not change the original version.
      const restore = freezeTime("2020-05-01");
      try {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
        const version2 = version1.bump("patch");

        assert.equal(version1.get("patch").value, "3");
        assert.equal(version1.get("release").value, "2020.4.1");
        assert.equal(version2.get("patch").value, "0");
        assert.equal(version2.get("release").value, "2020.5.1");
      } finally {
        restore();
      }
    });

    test("test_bump_returns_a_new_version", () => {
      // Bumping a version returns a new version.
      const restore = freezeTime("2020-05-01");
      try {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3" });
        const version2 = version1.bump("patch");

        assert.equal(version2.get("release").value, "2020.5.1");
        assert.equal(version2.get("patch").value, "0");

        assert.notEqual(version1, version2);
      } finally {
        restore();
      }
    });

    test("test_bump_always_increments_calver", () => {
      // Bumping a version always increments the calver.
      const restore = freezeTime("2020-05-01");
      try {
        const version1 = calverVersionSpec().createVersion({ release: "2020.4.1", patch: "3", build: "10" });
        const version2 = version1.bump("patch");

        assert.equal(version2.get("release").value, "2020.5.1");
        assert.equal(version2.get("patch").value, "0");
      } finally {
        restore();
      }
    });

    test("test_bump_changes_component_and_dependents", () => {
      // Bumping a version bumps the specified component and changes its dependents.
      const restore = freezeTime("2020-05-01");
      try {
        const version1 = calverVersionSpec().createVersion({ release: "2020.5.1", patch: "3", build: "4" });

        const patchVersion = version1.bump("patch");
        const releaseVersion = version1.bump("release");
        const buildVersion = version1.bump("build");

        const join = (version) => Object.values(version.components).map((item) => item.value).join(".");
        assert.equal(join(patchVersion), "2020.5.1.4.4");
        assert.equal(join(releaseVersion), "2020.5.1.0.4");
        assert.equal(join(buildVersion), "2020.5.1.3.5");
      } finally {
        restore();
      }
    });
  });

  describe("TestRequiredComponents", () => {
    // Tests of the required_keys function.
    const cases = [
      [{ release: "2020.4.1", patch: "3" }, ["release", "patch"], "release-patch"],
      [{ release: "2020.4.1", build: "4" }, ["release", "build"], "release-build"],
      [{ release: "2020.4.1" }, ["release"], "release"],
    ];
    for (const [values, expected, id] of cases) {
      test(`test_returns_required_component_names[${id}]`, () => {
        // The required_keys function returns all required keys.
        const restore = freezeTime("2020-05-01");
        try {
          const version = calverVersionSpec().createVersion(values);
          const requiredComponents = version.requiredComponents();
          assert.deepEqual(requiredComponents, expected);
        } finally {
          restore();
        }
      });
    }
  });
});

describe("TestBumpTo", () => {
  // Tests for Version.bump_to.
  test("test_sets_part_and_resets_dependents", () => {
    const version = semverVersionSpec().createVersion({ major: "0", minor: "9", patch: "3" });
    const newVersion = version.bumpTo("major", "1");
    assert.deepEqual(
      [newVersion.get("major").value, newVersion.get("minor").value, newVersion.get("patch").value],
      ["1", "0", "0"],
    );
  });

  test("test_can_move_backwards", () => {
    const version = semverVersionSpec().createVersion({ major: "2", minor: "1", patch: "3" });
    assert.equal(version.bumpTo("major", "1").get("major").value, "1");
  });

  test("test_values_part_jumps_to_last_value", () => {
    const spec = new VersionSpec({
      major: new VersionComponentSpec(),
      release: new VersionComponentSpec({ values: ["beta", "rc", "final"], optionalValue: "final" }),
    });
    const version = spec.createVersion({ major: "1", release: "beta" });
    assert.equal(version.bumpTo("release", "final").get("release").value, "final");
  });

  test("test_invalid_values_part_value_raises", () => {
    const spec = new VersionSpec({ release: new VersionComponentSpec({ values: ["beta", "rc", "final"] }) });
    const version = spec.createVersion({ release: "beta" });
    assert.throws(
      () => version.bumpTo("release", "gamma"),
      (err) => err.name === "ValueError" && err.message.includes("beta"),
    );
  });

  test("test_invalid_numeric_value_raises", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.throws(() => version.bumpTo("major", "abc"), { name: "ValueError" });
    const spec = new VersionSpec({ major: new VersionComponentSpec({ firstValue: "1" }) });
    assert.throws(() => spec.createVersion({ major: "2" }).bumpTo("major", "0"), { name: "ValueError" });
  });

  test("test_unknown_part_raises", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3" });
    assert.throws(() => version.bumpTo("nope", "1"), exceptions.InvalidVersionPartError);
  });

  test("test_calver_part_is_rejected", () => {
    const version = calverVersionSpec().createVersion({ release: "2024.1.1", patch: "1" });
    assert.throws(
      () => version.bumpTo("release", "2025.1.1"),
      (err) => err.name === "ValueError" && err.message.includes("CalVer"),
    );
  });

  test("test_independent_part_resets_nothing", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3", build: "4" });
    const newVersion = version.bumpTo("build", "9");
    assert.deepEqual([newVersion.get("build").value, newVersion.get("patch").value], ["9", "3"]);
  });

  test("test_always_increment_parts_still_increment", () => {
    const version = semverVersionSpec().createVersion({ major: "1", minor: "2", patch: "3", auto: "5" });
    const newVersion = version.bumpTo("minor", "7");
    assert.deepEqual(
      [newVersion.get("minor").value, newVersion.get("patch").value, newVersion.get("auto").value],
      ["7", "0", "6"],
    );
  });
});
