/**
 * Tests for bumpversion.scm.models, ported from `tests/test_scm/test_models.py`.
 */

const { test } = require("node:test");

const { SCMConfig } = require("../../lib/bumpversion/scm/models.js");
const { DEFAULTS } = require("../../lib/bumpversion/config/index.js");
const { assert } = require("../helpers.js");

const simplePattern = "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)";
const complexPattern =
  "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)" +
  "(-(?P<release>[0-9A-Za-z]+))?(\\+build\\.(?P<build>.[0-9A-Za-z]+))?";

/**
 * The dummy SCMConfig fixture.
 *
 * @returns {SCMConfig} The configuration.
 */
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

for (const [tag, tagName, parsePattern, expected, id] of [
  ["1.2.3", "{new_version}", simplePattern, "1.2.3", "no-prefix, no-suffix"],
  ["v/1.2.3", "v/{new_version}", simplePattern, "1.2.3", "prefix, no-suffix"],
  ["v/1.2.3/12345", "v/{new_version}/{something}", simplePattern, "1.2.3", "prefix, suffix"],
  ["1.2.3/2024-01-01", "{new_version}/{today}", simplePattern, "1.2.3", "no-prefix, suffix"],
  [
    "app/4.0.3-beta+build.1047",
    "app/{new_version}",
    complexPattern,
    "4.0.3-beta+build.1047",
    "complex",
  ],
]) {
  test(`test_get_version_from_tag_returns_version_from_pattern[${id}]`, () => {
    // SCMConfig.get_version_from_tag properly returns the version from the tag.
    const scmConfig = scmConfigFixture();
    scmConfig.parsePattern = parsePattern;
    scmConfig.tagName = tagName;

    const version = scmConfig.getVersionFromTag(tag);

    assert.equal(version, expected);
  });
}
