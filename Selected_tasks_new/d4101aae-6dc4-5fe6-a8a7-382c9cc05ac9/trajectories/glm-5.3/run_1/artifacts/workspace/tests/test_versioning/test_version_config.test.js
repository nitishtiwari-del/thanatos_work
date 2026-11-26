/**
 * Tests for the version configuration, ported from
 * `tests/test_versioning/test_version_config.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const exceptions = require("../../lib/bumpversion/exceptions.js");
const { getContext } = require("../../lib/bumpversion/context.js");
const { VersionConfig } = require("../../lib/bumpversion/versioning/version_config.js");
const { SCMConfig, SCMInfo } = require("../../lib/bumpversion/scm/models.js");
const { getConfigData } = require("../helpers.js");

test("test_invalid_parse_raises_error", () => {
  // An invalid parse regex value raises an error.
  assert.throws(() => new VersionConfig("(.+", ["{major}.{minor}.{patch}"], "", ""), exceptions.UsageError);
});

describe("TestParse", () => {
  // Tests for parsing a version.
  test("test_cant_parse_returns_none", () => {
    // The default behavior when unable to parse a string is to return None.
    const overrides = {
      current_version: "19.6.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
      serialize: ["{major}.{minor}.{patch}"],
    };
    const [, versionConfig] = getConfigData(overrides);
    assert.equal(versionConfig.parse("A.B.C"), null);
  });

  test("test_cant_parse_raises_error_when_set", () => {
    // When `raise_error` is enabled, the inability to parse a string will raise an error.
    const overrides = {
      current_version: "19.6.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
      serialize: ["{major}.{minor}.{patch}"],
    };
    const [, versionConfig] = getConfigData(overrides);
    assert.throws(() => versionConfig.parse("A.B.C", true), exceptions.UsageError);
  });
});

describe("TestSerialize", () => {
  // Tests for the VersionConfig.serialize() method.
  test("test_distance_to_latest_tag_in_pattern", () => {
    // Using `distance_to_latest_tag` in the serialization string outputs correctly.
    const overrides = {
      current_version: "19.6.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
      serialize: ["{major}.{minor}.{patch}-pre{distance_to_latest_tag}"],
    };
    const [conf, versionConfig, currentVersion] = getConfigData(overrides);
    const scmConfig = SCMConfig.fromConfig(conf);
    const scmInfo = new SCMInfo(scmConfig);
    scmInfo.currentVersion = "19.6.0";
    scmInfo.distanceToLatestTag = 3;
    scmInfo.commitSha = "1234123412341234";
    conf.scmInfo = scmInfo;
    assert.equal(versionConfig.serialize(currentVersion, getContext(conf)), "19.6.0-pre3");
  });

  test("test_environment_var_in_serialize_pattern", () => {
    // Environment variables are serialized correctly.
    process.env.BUILD_NUMBER = "567";
    try {
      const overrides = {
        current_version: "2.3.4",
        parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
        serialize: ["{major}.{minor}.{patch}-pre{$BUILD_NUMBER}"],
      };
      const [conf, versionConfig, currentVersion] = getConfigData(overrides);
      assert.equal(versionConfig.serialize(currentVersion, getContext(conf)), "2.3.4-pre567");
    } finally {
      delete process.env.BUILD_NUMBER;
    }
  });
});
