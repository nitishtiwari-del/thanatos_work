"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { SCMConfig } = require("../../src/bumpversion/scm/models");

test("test_get_version_from_tag_returns_version_from_pattern", () => {
  const config = new SCMConfig({
    tag: false,
    push_tag: false,
    sign_tags: false,
    tag_name: "v{new_version}",
    allow_dirty: false,
    commit: false,
    message: "Bump version: {current_version} → {new_version}",
    parse_pattern: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  });
  assert.strictEqual(config.getVersionFromTag("v1.2.3"), "1.2.3");
  assert.strictEqual(config.getVersionFromTag("release"), null);

  const prefixed = new SCMConfig({
    tag: false,
    push_tag: false,
    sign_tags: false,
    tag_name: "release-{new_version}",
    allow_dirty: false,
    commit: false,
    message: "",
    parse_pattern: "(?P<major>\\d+)\\.(?P<minor>\\d+)\\.(?P<patch>\\d+)",
  });
  assert.strictEqual(prefixed.getVersionFromTag("release-9.8.7"), "9.8.7");
});
