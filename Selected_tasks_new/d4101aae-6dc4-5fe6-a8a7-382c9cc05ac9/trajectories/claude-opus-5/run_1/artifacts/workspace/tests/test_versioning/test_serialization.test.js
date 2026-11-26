"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { parseVersion, serialize } = require("../../src/bumpversion/versioning/serialization");
const { semverSpec, SEMVER_PATTERN } = require("../../src/bumpversion/versioning/conventions");
const { VersionSpec, VersionComponentSpec } = require("../../src/bumpversion/versioning/models");

test("TestParseVersion", async (t) => {
  await t.test("test_empty_version_returns_empty_dict", () => {
    assert.deepStrictEqual(parseVersion("", ""), {});
    assert.deepStrictEqual(parseVersion(null, ""), {});
  });

  await t.test("test_empty_parse_pattern_returns_empty_dict", () => {
    assert.deepStrictEqual(parseVersion("1.2.3", ""), {});
    assert.deepStrictEqual(parseVersion("1.2.3", null), {});
  });

  await t.test("test_parses_version_and_returns_full_dict", () => {
    const cases = [
      ["1.2.3", { buildmetadata: "", major: "1", minor: "2", patch: "3", pre_l: "", pre_n: "" }],
      ["1.2.3-alpha1", { buildmetadata: "", major: "1", minor: "2", patch: "3", pre_l: "alpha", pre_n: "1" }],
      ["1.2.3+build.1", { buildmetadata: "build.1", major: "1", minor: "2", patch: "3", pre_l: "", pre_n: "" }],
      [
        "1.2.3-alpha1+build.1",
        { buildmetadata: "build.1", major: "1", minor: "2", patch: "3", pre_l: "alpha", pre_n: "1" },
      ],
    ];
    for (const [versionString, expected] of cases) {
      const result = parseVersion(versionString, SEMVER_PATTERN);
      assert.deepStrictEqual(sortedKeys(result), sortedKeys(expected), versionString);
    }
  });

  await t.test("test_unmatched_pattern_returns_empty_dict", () => {
    assert.deepStrictEqual(parseVersion("1.2.3", "v(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)"), {});
  });

  await t.test("test_invalid_parse_pattern_raises_error", () => {
    assert.throws(() => parseVersion("1.2.3", "v(?P<major>\\d+\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)"), {
      name: "BumpVersionError",
    });
  });

  await t.test("test_parse_pattern_with_newlines", () => {
    const pattern = "MAJOR=(?P<major>\\d+)\\nMINOR=(?P<minor>\\d+)\\nPATCH=(?P<patch>\\d+)\\n";
    assert.deepStrictEqual(parseVersion("MAJOR=31\nMINOR=0\nPATCH=3\n", pattern), {
      major: "31",
      minor: "0",
      patch: "3",
    });
  });

  await t.test("test_parse_pattern_with_zero_padding", () => {
    const pattern = "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)";
    assert.deepStrictEqual(parseVersion("5.06.0", pattern), { major: "5", minor: "06", patch: "0" });
  });
});

/** Sort the keys of an object so that comparisons ignore insertion order. */
function sortedKeys(value) {
  return Object.fromEntries(Object.entries(value).sort(([left], [right]) => (left < right ? -1 : 1)));
}

test("TestSerialize", async (t) => {
  await t.test("TestFormatSelection", async (selection) => {
    await selection.test("test_is_string_with_fewest_required_labels", () => {
      const patterns = ["{major}.{minor}.{patch}", "{major}.{minor}", "{major}"];
      const cases = [
        [{ major: "1", minor: "2", patch: "3" }, "1.2.3"],
        [{ major: "1", minor: "2", patch: "0" }, "1.2"],
        [{ major: "1", minor: "0", patch: "0" }, "1"],
      ];
      for (const [values, expected] of cases) {
        const version = semverSpec().createVersion(values);
        assert.strictEqual(serialize(version, patterns, {}), expected);
      }
    });

    await selection.test("test_is_renderable_pattern_with_fewest_labels", () => {
      const version = semverSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        pre_l: "a",
        buildmetadata: "build.1",
      });
      assert.strictEqual(
        serialize(version, ["{major}.{minor}.{patch}+{buildmetadata}", "{major}.{minor}.{patch}"], {}),
        "1.2.3"
      );
    });

    await selection.test("test_is_first_pattern_with_fewest_labels", () => {
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3", buildmetadata: "build.1" });
      assert.strictEqual(
        serialize(version, ["{major}.{minor}.{buildmetadata}", "{major}.{minor}.{patch}"], {}),
        "1.2.build.1"
      );
    });

    await selection.test("test_includes_optional_component_when_dependent_is_not_optional", () => {
      const versionSpec = new VersionSpec({
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
        release: new VersionComponentSpec({
          optional_value: "g",
          first_value: "g",
          values: ["dev", "a", "b", "g"],
        }),
        build: new VersionComponentSpec(),
      });
      const serializePatterns = [
        "{major}.{minor}.{patch}{release}{build}",
        "{major}.{minor}.{patch}{release}",
        "{major}.{minor}.{patch}",
      ];
      const version = versionSpec.createVersion({ major: "0", minor: "3", patch: "1", build: "1" });
      assert.strictEqual(serialize(version, serializePatterns, {}), "0.3.1g1");
    });

    await selection.test("test_selects_first_pattern_when_all_are_invalid", () => {
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.strictEqual(serialize(version, ["{major}", "{major}.{minor}"], {}), "1");
    });
  });

  await t.test("TestRendersFormat", async (renders) => {
    await renders.test("test_with_newlines", () => {
      const version = semverSpec().createVersion({ major: "31", minor: "0", patch: "3" });
      assert.strictEqual(
        serialize(version, ["MAJOR={major}\nMINOR={minor}\nPATCH={patch}\n"], {}),
        "MAJOR=31\nMINOR=0\nPATCH=3\n"
      );
    });

    await renders.test("test_with_additional_context", () => {
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.strictEqual(
        serialize(version, ["{major}.{minor}.{patch}+{$BUILDMETADATA}"], { $BUILDMETADATA: "build.1" }),
        "1.2.3+build.1"
      );
    });

    await renders.test("test_zero_padding", () => {
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.strictEqual(serialize(version, ["{major}.{minor:02}.{patch}"], {}), "1.02.3");
    });
  });

  await t.test("TestRaisesError", async (raises) => {
    await raises.test("test_if_context_is_missing_values", () => {
      const version = semverSpec().createVersion({ major: "1", minor: "2" });
      assert.throws(() => serialize(version, ["{major}.{minor}.{patch}+{$BUILDMETADATA}"], {}), {
        name: "FormattingError",
      });
    });
  });
});
