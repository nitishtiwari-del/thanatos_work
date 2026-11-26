/**
 * Tests for the serialization of versioned objects, ported from
 * `tests/test_versioning/test_serialization.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const { parseVersion, serialize } = require("../../lib/bumpversion/versioning/serialization.js");
const { SEMVER_PATTERN, semverSpec } = require("../../lib/bumpversion/versioning/conventions.js");
const { VersionComponentSpec, VersionSpec } = require("../../lib/bumpversion/versioning/models.js");
const { BumpVersionError, FormattingError } = require("../../lib/bumpversion/exceptions.js");

describe("TestParseVersion", () => {
  // Test the parse_version function.
  test("test_empty_version_returns_empty_dict", () => {
    assert.deepEqual(parseVersion("", ""), {});
    assert.deepEqual(parseVersion(null, ""), {});
  });

  test("test_empty_parse_pattern_returns_empty_dict", () => {
    assert.deepEqual(parseVersion("1.2.3", ""), {});
    assert.deepEqual(parseVersion("1.2.3", null), {});
  });

  const parseCases = [
    [
      "1.2.3",
      SEMVER_PATTERN,
      { buildmetadata: "", major: "1", minor: "2", patch: "3", pre_l: "", pre_n: "" },
      "parse-version",
    ],
    [
      "1.2.3-alpha1",
      SEMVER_PATTERN,
      { buildmetadata: "", major: "1", minor: "2", patch: "3", pre_l: "alpha", pre_n: "1" },
      "parse-prerelease",
    ],
    [
      "1.2.3+build.1",
      SEMVER_PATTERN,
      { buildmetadata: "build.1", major: "1", minor: "2", patch: "3", pre_l: "", pre_n: "" },
      "parse-buildmetadata",
    ],
    [
      "1.2.3-alpha1+build.1",
      SEMVER_PATTERN,
      { buildmetadata: "build.1", major: "1", minor: "2", patch: "3", pre_l: "alpha", pre_n: "1" },
      "parse-prerelease-buildmetadata",
    ],
  ];
  for (const [versionString, parsePattern, expected, id] of parseCases) {
    test(`test_parses_version_and_returns_full_dict[${id}]`, () => {
      // The version string should be parsed into a dictionary of the parts and values,
      // including missing parts.
      const results = parseVersion(versionString, parsePattern);
      assert.deepEqual(results, expected);
    });
  }

  test("test_unmatched_pattern_returns_empty_dict", () => {
    // If the version string doesn't match the parse pattern, an empty dictionary should
    // be returned.
    assert.deepEqual(parseVersion("1.2.3", "v(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)"), {});
  });

  test("test_invalid_parse_pattern_raises_error", () => {
    // If the parse pattern is not a valid regular expression, a ValueError should be raised.
    assert.throws(() => parseVersion("1.2.3", "v(?P<major>\\d+\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)"), BumpVersionError);
  });

  test("test_parse_pattern_with_newlines", () => {
    // A parse pattern with newlines should be parsed correctly.
    const pattern = "MAJOR=(?P<major>\\d+)\\nMINOR=(?P<minor>\\d+)\\nPATCH=(?P<patch>\\d+)\\n";
    assert.deepEqual(parseVersion("MAJOR=31\nMINOR=0\nPATCH=3\n", pattern), {
      major: "31",
      minor: "0",
      patch: "3",
    });
  });

  test("test_parse_pattern_with_zero_padding", () => {
    // A parse pattern with zero padding should be parsed correctly.
    const pattern = "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)";
    assert.deepEqual(parseVersion("5.06.0", pattern), { major: "5", minor: "06", patch: "0" });
  });
});

describe("TestSerialize", () => {
  // Test the serialize function.
  describe("TestFormatSelection", () => {
    const fewestCases = [
      [semverSpec().createVersion({ major: "1", minor: "2", patch: "3" }), "1.2.3", "major-minor-patch"],
      [semverSpec().createVersion({ major: "1", minor: "2", patch: "0" }), "1.2", "major-minor-patch-zero"],
      [semverSpec().createVersion({ major: "1", minor: "0", patch: "0" }), "1", "major-minor-zero-patch-zero"],
    ];
    for (const [version, expected, id] of fewestCases) {
      test(`test_is_string_with_fewest_required_labels[${id}]`, () => {
        // The smallest pattern with all the required values should be picked.
        const patterns = ["{major}.{minor}.{patch}", "{major}.{minor}", "{major}"];
        assert.equal(serialize(version, patterns, {}), expected);
      });
    }

    test("test_is_renderable_pattern_with_fewest_labels", () => {
      // The smallest renderable pattern should be picked if no pattern has all the
      // required values.
      const version = semverSpec().createVersion({
        major: "1",
        minor: "2",
        patch: "3",
        pre_l: "a",
        buildmetadata: "build.1",
      });
      // None of the patterns have all the required values, so the smallest renderable
      // pattern should be picked
      assert.equal(
        serialize(version, ["{major}.{minor}.{patch}+{buildmetadata}", "{major}.{minor}.{patch}"], {}),
        "1.2.3",
      );
    });

    test("test_is_first_pattern_with_fewest_labels", () => {
      // The first pattern with the fewest labels should be picked if multiple have the
      // same number of labels.
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3", buildmetadata: "build.1" });
      assert.equal(
        serialize(version, ["{major}.{minor}.{buildmetadata}", "{major}.{minor}.{patch}"], {}),
        "1.2.build.1",
      );
    });

    test("test_includes_optional_component_when_dependent_is_not_optional", () => {
      // A format with an optional component should render when the dependent component
      // is not optional.
      const versionSpec = new VersionSpec({
        major: new VersionComponentSpec(),
        minor: new VersionComponentSpec(),
        patch: new VersionComponentSpec(),
        release: new VersionComponentSpec({
          optionalValue: "g",
          firstValue: "g",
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
      assert.equal(serialize(version, serializePatterns, {}), "0.3.1g1");
    });

    test("test_selects_first_pattern_when_all_are_invalid", () => {
      // If all patterns are invalid, the first pattern should be selected.
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.equal(serialize(version, ["{major}", "{major}.{minor}"], {}), "1");
    });
  });

  describe("TestRendersFormat", () => {
    test("test_with_newlines", () => {
      // A serialization format with newlines should be rendered correctly.
      const version = semverSpec().createVersion({ major: "31", minor: "0", patch: "3" });
      assert.equal(
        serialize(version, ["MAJOR={major}\nMINOR={minor}\nPATCH={patch}\n"], {}),
        "MAJOR=31\nMINOR=0\nPATCH=3\n",
      );
    });

    test("test_with_additional_context", () => {
      // A serialization format with additional context should be rendered correctly.
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.equal(
        serialize(version, ["{major}.{minor}.{patch}+{$BUILDMETADATA}"], { $BUILDMETADATA: "build.1" }),
        "1.2.3+build.1",
      );
    });

    test("test_zero_padding", () => {
      // A numeric component with zero-padding notation should be rendered correctly.
      const version = semverSpec().createVersion({ major: "1", minor: "2", patch: "3" });
      assert.equal(serialize(version, ["{major}.{minor:02}.{patch}"], {}), "1.02.3");
    });
  });

  describe("TestRaisesError", () => {
    test("test_if_context_is_missing_values", () => {
      // An error is raised if not all parts required in the format have values.
      const version = semverSpec().createVersion({ major: "1", minor: "2" });
      assert.throws(
        () => serialize(version, ["{major}.{minor}.{patch}+{$BUILDMETADATA}"], {}),
        FormattingError,
      );
    });
  });
});
