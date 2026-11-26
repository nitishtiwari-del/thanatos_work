/**
 * Tests for the config.__init__ module, ported from
 * `tests/test_config/test_init.py`.
 */

const { describe, test } = require("node:test");

const { DEFAULTS, checkCurrentVersion } = require("../../lib/bumpversion/config/index.js");
const { PEP621Info } = require("../../lib/bumpversion/config/models.js");
const { getAllPartConfigs } = require("../../lib/bumpversion/config/utils.js");
const { SCMConfig, SCMInfo } = require("../../lib/bumpversion/scm/models.js");
const { VersionConfig } = require("../../lib/bumpversion/versioning/version_config.js");
const { assert, captureLog } = require("../helpers.js");

const SUFFIX_FORMAT = {
  parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(?P<suffix>[a-z]*)",
  serialize: ["{major}.{minor}.{patch}{suffix}"],
};
const RELEASE_VALUES_FORMAT = {
  parse: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)(-(?P<release>[a-z]+))?",
  serialize: ["{major}.{minor}.{patch}-{release}", "{major}.{minor}.{patch}"],
  parts: { release: { values: ["dev", "rc", "final"], optional_value: "final" } },
};

/** The dummy SCMConfig fixture. */
function scmConfigFixture() {
  return new SCMConfig({
    tag: DEFAULTS.tag,
    push_tag: DEFAULTS.push_tag,
    sign_tags: DEFAULTS.sign_tags,
    tag_name: DEFAULTS.tag_name,
    allow_dirty: DEFAULTS.allow_dirty,
    commit: DEFAULTS.commit,
    message: DEFAULTS.message,
    moveable_tags: DEFAULTS.moveable_tags,
    parse_pattern: DEFAULTS.parse,
    tag_message: DEFAULTS.tag_message,
    commit_args: DEFAULTS.commit_args,
  });
}

/**
 * Create a config with a real VersionConfig, like `make_config`.
 *
 * @param {object} scmCfg The SCM configuration.
 * @param {string} current The configured version.
 * @param {string|null} tagged The tagged version.
 * @param {object|null} [overrides] The overrides.
 * @returns {object} The mock config.
 */
function makeConfig(scmCfg, current, tagged, overrides = null) {
  const settings = { ...DEFAULTS, ...(overrides ?? {}) };
  const parts = getAllPartConfigs(settings);
  const versionConfig = new VersionConfig(settings.parse, settings.serialize, "", "", parts);
  const scmInfo = new SCMInfo(scmCfg);
  scmInfo.currentVersion = tagged;
  return {
    currentVersion: current,
    pep621Info: null,
    scmInfo,
    versionConfig,
  };
}

describe("TestCheckCurrentVersion", () => {
  // Tests for the check_current_version function.
  test("test_uses_pep621_version_when_missing_current_version", () => {
    // When the config does not have a current_version, the PEP 621 project.version is used.
    const pep621Info = new PEP621Info("1.2.4");
    const scmInfo = new SCMInfo(scmConfigFixture());
    scmInfo.currentVersion = "1.2.3";
    const config = { currentVersion: null, pep621Info, scmInfo };

    const result = checkCurrentVersion(config);

    assert.equal(result, "1.2.4");
  });

  for (const [current, tagged, overrides, warns, id] of [
    ["1.2.4", "1.2.3", null, false, "ahead-of-tag"],
    ["1.2.3", "1.2.3", null, false, "equal-to-tag"],
    ["1.2.2", "1.2.3", null, true, "behind-tag"],
    ["1.10.0", "1.9.0", null, false, "numeric-not-lexical"],
    ["1.2.03", "1.2.3", null, false, "equal-parsed-components"],
    ["not-a-version", "1.2.3", null, false, "unparsable"],
    ["1.2.3", null, null, false, "no-tag"],
    ["1.2.3a", "1.2.3b", SUFFIX_FORMAT, false, "non-numeric-component"],
    ["1.0.0-dev", "1.0.0-rc", RELEASE_VALUES_FORMAT, true, "values-component-behind"],
  ]) {
    test(`test_warns_only_when_version_is_behind_tag[${id}]`, () => {
      // Only a version provably behind the last tag logs a warning; otherwise it
      // is at most a debug message.
      const config = makeConfig(scmConfigFixture(), current, tagged, overrides);

      const { records, value: result } = captureLog(() => checkCurrentVersion(config), "DEBUG");

      assert.equal(result, current);
      assert.equal(records.some((r) => r.levelno === 30), warns);
    });
  }

  for (const [pep621Info, id] of [
    [new PEP621Info(null), "version-none"],
    [null, "null"],
  ]) {
    test(`test_uses_tag_when_missing_current_version[${id}]`, () => {
      // When the config has neither current_version nor PEP 621 project.version,
      // the last tag is used.
      const scmInfo = new SCMInfo(scmConfigFixture());
      scmInfo.currentVersion = "1.2.3";
      const config = { currentVersion: null, pep621Info, scmInfo };

      const result = checkCurrentVersion(config);

      assert.equal(result, "1.2.3");
    });
  }
});
