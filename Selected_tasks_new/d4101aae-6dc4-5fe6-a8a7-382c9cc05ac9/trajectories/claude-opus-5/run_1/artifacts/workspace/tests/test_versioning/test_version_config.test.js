"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { VersionConfig } = require("../../src/bumpversion/versioning/version_config");
const { getConfiguration } = require("../../src/bumpversion/config");
const { getContext } = require("../../src/bumpversion/context");
const { SCMConfig, SCMInfo } = require("../../src/bumpversion/scm/models");
const { tmpPath, inDir } = require("../helpers");

/**
 * Build a configuration, its version config and the parsed current version.
 *
 * @param {object} t The test context.
 * @param {object} overrides The configuration overrides.
 * @returns {{config: object, versionConfig: object, currentVersion: object}} The data.
 */
function getConfigData(t, overrides) {
  const directory = tmpPath(t);
  return inDir(directory, () => {
    const config = getConfiguration(null, overrides);
    const versionConfig = config.versionConfig;
    const currentVersion = versionConfig.parse(config.current_version);
    return { config, versionConfig, currentVersion };
  });
}

test("test_invalid_parse_raises_error", () => {
  assert.throws(() => new VersionConfig("(.+", ["{major}.{minor}.{patch}"], "", ""), { name: "UsageError" });
});

test("TestParse", async (t) => {
  const overrides = {
    current_version: "19.6.0",
    parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
    serialize: ["{major}.{minor}.{patch}"],
  };

  await t.test("test_cant_parse_returns_none", (subtest) => {
    const { versionConfig } = getConfigData(subtest, overrides);
    assert.strictEqual(versionConfig.parse("A.B.C"), null);
  });

  await t.test("test_cant_parse_raises_error_when_set", (subtest) => {
    const { versionConfig } = getConfigData(subtest, overrides);
    assert.throws(() => versionConfig.parse("A.B.C", true), { name: "BumpVersionError" });
  });
});

test("TestSerialize", async (t) => {
  await t.test("test_distance_to_latest_tag_in_pattern", (subtest) => {
    const { config, versionConfig, currentVersion } = getConfigData(subtest, {
      current_version: "19.6.0",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
      serialize: ["{major}.{minor}.{patch}-pre{distance_to_latest_tag}"],
    });
    const scmInfo = new SCMInfo(SCMConfig.fromConfig(config));
    scmInfo.current_version = "19.6.0";
    scmInfo.distance_to_latest_tag = 3n;
    scmInfo.commit_sha = "1234123412341234";
    config.scm_info = scmInfo;
    assert.strictEqual(versionConfig.serialize(currentVersion, getContext(config)), "19.6.0-pre3");
  });

  await t.test("test_environment_var_in_serialize_pattern", (subtest) => {
    process.env.BUILD_NUMBER = "567";
    const { config, versionConfig, currentVersion } = getConfigData(subtest, {
      current_version: "2.3.4",
      parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+).*",
      serialize: ["{major}.{minor}.{patch}+build.{$BUILD_NUMBER}"],
    });
    assert.strictEqual(versionConfig.serialize(currentVersion, getContext(config)), "2.3.4+build.567");
    delete process.env.BUILD_NUMBER;
  });
});
