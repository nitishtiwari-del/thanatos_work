"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { ConfiguredFile } = require("../src/bumpversion/files");
const { FileChange } = require("../src/bumpversion/config/models");
const { getConfiguration, DEFAULTS } = require("../src/bumpversion/config");
const { getContext } = require("../src/bumpversion/context");
const { tmpPath, inDir, writeFile, captureOutput } = require("./helpers");

/** Build a file change with the default settings. */
function fileChange(options = {}) {
  return new FileChange({
    parse: DEFAULTS.parse,
    serialize: DEFAULTS.serialize,
    search: DEFAULTS.search,
    replace: DEFAULTS.replace,
    regex: false,
    ignore_missing_version: false,
    ignore_missing_file: false,
    ...options,
  });
}

/** Build a configuration in a temporary directory. */
function configIn(t, overrides = {}) {
  const directory = tmpPath(t);
  const config = inDir(directory, () => getConfiguration(null, { current_version: "1.2.3", ...overrides }));
  return { directory, config };
}

test("TestConfiguredFileInit", async (t) => {
  await t.test("test_file_change_is_identical_to_input", (subtest) => {
    const { config } = configIn(subtest);
    const change = fileChange({ filename: "VERSION" });
    const configured = new ConfiguredFile(change, config.versionConfig);
    assert.strictEqual(configured.file_change.filename, "VERSION");
    assert.strictEqual(configured.file_change.search, change.search);
    assert.strictEqual(configured.file_change.replace, change.replace);
  });

  await t.test("test_version_config_uses_file_change_attrs", (subtest) => {
    const { config } = configIn(subtest);
    const change = fileChange({ filename: "VERSION", search: "v{current_version}", replace: "v{new_version}" });
    const configured = new ConfiguredFile(change, config.versionConfig);
    assert.strictEqual(configured.version_config.search, "v{current_version}");
    assert.strictEqual(configured.version_config.replace, "v{new_version}");
  });
});

test("TestGetFileContents", async (t) => {
  await t.test("test_returns_contents_of_existing_file", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      assert.strictEqual(configured.getFileContents(), "1.2.3\n");
    });
  });

  await t.test("test_raises_exception_if_file_not_found", (subtest) => {
    const { directory, config } = configIn(subtest);
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "missing.txt" }), config.versionConfig);
      assert.throws(() => configured.getFileContents(), { name: "FileNotFoundError" });
    });
  });
});

test("TestMakeFileChange", async (t) => {
  await t.test("test_writes_the_changed_file_unless_dry_run", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next), true));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next), false));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4\n");
    });
  });

  await t.test("test_get_changed_contents_without_new_version_keeps_the_version", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      const version = config.versionConfig.parse("1.2.3");
      const { value } = captureOutput(() =>
        configured.getChangedContents(version, null, getContext(config, version, null))
      );
      assert.strictEqual(value, "1.2.3\n");
    });
  });

  await t.test("test_contains_change_pattern_reads_the_file_when_no_contents_are_given", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      const version = config.versionConfig.parse("1.2.3");
      const [pattern, raw] = configured.file_change.getSearchPattern(getContext(config, version, null));
      const { value } = captureOutput(() => configured.containsChangePattern(pattern, raw, version));
      assert.strictEqual(value, true);
    });
  });

  await t.test("test_logs_missing_file_when_ignore_missing_file_set", (subtest) => {
    const { directory, config } = configIn(subtest);
    inDir(directory, () => {
      const configured = new ConfiguredFile(
        fileChange({ filename: "missing.txt", ignore_missing_file: true }),
        config.versionConfig
      );
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      const { value } = captureOutput(() =>
        configured.getChangedContents(version, next, getContext(config, version, next))
      );
      assert.strictEqual(value, null);
    });
  });

  await t.test("test_dedents_properly_when_file_does_not_contain_pattern", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "nothing\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(
        fileChange({ filename: "VERSION", ignore_missing_version: true }),
        config.versionConfig
      );
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      const { value } = captureOutput(() =>
        configured.getChangedContents(version, next, getContext(config, version, next))
      );
      assert.strictEqual(value, null);
      const { getIndentedLogger } = require("../src/bumpversion/ui");
      assert.strictEqual(getIndentedLogger("test").currentIndent, 0);
    });
  });

  await t.test("test_can_process_single_file_twice", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "1.2.3 and 1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next)));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.4 and 1.2.4\n");
    });
  });

  await t.test("test_can_multi_file_configuration", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "a.txt"), "1.2.3\n");
    writeFile(path.join(directory, "b.txt"), "1.2.3\n");
    inDir(directory, () => {
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("minor");
      for (const name of ["a.txt", "b.txt"]) {
        const configured = new ConfiguredFile(fileChange({ filename: name }), config.versionConfig);
        captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next)));
      }
      assert.strictEqual(fs.readFileSync(path.join(directory, "a.txt"), "utf-8"), "1.3.0\n");
      assert.strictEqual(fs.readFileSync(path.join(directory, "b.txt"), "utf-8"), "1.3.0\n");
    });
  });

  await t.test("test_make_file_change_search_replace_to_avoid_updating_unconcerned_lines", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "requirements.txt"), "pytest==1.2.3\nversion=1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(
        fileChange({ filename: "requirements.txt", search: "version={current_version}", replace: "version={new_version}" }),
        config.versionConfig
      );
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next)));
      assert.strictEqual(
        fs.readFileSync(path.join(directory, "requirements.txt"), "utf-8"),
        "pytest==1.2.3\nversion=1.2.4\n"
      );
    });
  });

  await t.test("test_make_file_change_simple_replacement_in_utf8_file", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "VERSION"), "Kröt1.2.3\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(fileChange({ filename: "VERSION" }), config.versionConfig);
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next)));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "Kröt1.2.4\n");
    });
  });

  await t.test("test_make_file_change_multi_line_search_is_found", (subtest) => {
    const { directory, config } = configIn(subtest);
    writeFile(path.join(directory, "CHANGELOG.md"), "**unreleased**\n**v1.2.3**\nstuff\n");
    inDir(directory, () => {
      const configured = new ConfiguredFile(
        fileChange({
          filename: "CHANGELOG.md",
          search: "**unreleased**\n**v{current_version}**",
          replace: "**unreleased**\n**v{new_version}**",
        }),
        config.versionConfig
      );
      const version = config.versionConfig.parse("1.2.3");
      const next = version.bump("patch");
      captureOutput(() => configured.makeFileChange(version, next, getContext(config, version, next)));
      assert.strictEqual(
        fs.readFileSync(path.join(directory, "CHANGELOG.md"), "utf-8"),
        "**unreleased**\n**v1.2.4**\nstuff\n"
      );
    });
  });
});
