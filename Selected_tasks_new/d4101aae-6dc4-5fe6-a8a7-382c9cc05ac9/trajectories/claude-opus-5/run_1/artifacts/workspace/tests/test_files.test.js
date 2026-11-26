"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { ConfiguredFile, DataFileUpdater, modifyFiles, resolveFileConfig } = require("../src/bumpversion/files");
const { FileChange } = require("../src/bumpversion/config/models");
const { getConfiguration, DEFAULTS } = require("../src/bumpversion/config");
const { getContext } = require("../src/bumpversion/context");
const { doBump } = require("../src/bumpversion/bump");
const { tmpPath, inDir, writeFile, captureOutput, FIXTURES_PATH } = require("./helpers");

/** Build a project with a configuration file and return its configuration. */
function project(t, { config, files = {} }) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, ".bumpversion.toml"), config);
  for (const [name, contents] of Object.entries(files)) writeFile(path.join(directory, name), contents);
  return directory;
}

test("test_do_bump_uses_correct_serialization_for_tag_and_commit_messages", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n' +
      'parse = "(?P<major>\\\\d+)\\\\.(?P<minor>\\\\d+)\\\\.(?P<patch>\\\\d+)"\n' +
      'serialize = ["{major}.{minor}.{patch}"]\n' +
      "commit = false\ntag = false\n",
    files: { "VERSION": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    config.addFiles(["VERSION"]);
    const { out } = captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml")));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.1\n");
  });
});

test("test_raises_correct_missing_version_string", (t) => {
  const directory = project(t, {
    config: '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    files: { "VERSION": "nothing here\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    assert.throws(
      () => captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next))),
      { name: "VersionNotFoundError", message: /Did not find '1\.0\.0' in file: 'VERSION'/ }
    );
  });
});

test("test_non_matching_search_does_not_modify_file", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n' +
      'search = "nope {current_version}"\nignore_missing_version = true\n',
    files: { "VERSION": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.0\n");
  });
});

test("test_failing_file_leaves_every_file_untouched", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "good.txt"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "bad.txt"\n',
    files: { "good.txt": "1.0.0\n", "bad.txt": "no version\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    assert.throws(() => captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next))), {
      name: "VersionNotFoundError",
    });
    assert.strictEqual(fs.readFileSync(path.join(directory, "good.txt"), "utf-8"), "1.0.0\n");
  });
});

test("test_missing_file_leaves_every_file_untouched", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "good.txt"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "missing.txt"\n',
    files: { "good.txt": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    assert.throws(() => captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next))), {
      name: "FileNotFoundError",
    });
    assert.strictEqual(fs.readFileSync(path.join(directory, "good.txt"), "utf-8"), "1.0.0\n");
  });
});

test("test_changes_to_the_same_file_are_chained", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "version {current_version}"\nreplace = "version {new_version}"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "tag v{current_version}"\nreplace = "tag v{new_version}"\n',
    files: { "VERSION": "version 1.0.0\ntag v1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "version 1.0.1\ntag v1.0.1\n");
  });
});

test("test_dry_run_writes_nothing", (t) => {
  const directory = project(t, {
    config: '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    files: { "VERSION": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next), true));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.0\n");
  });
});

test("test_ignored_files_do_not_stop_the_other_files_from_being_written", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "missing.txt"\nignore_missing_file = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    files: { "VERSION": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.1\n");
  });
});

test("test_failing_write_restores_the_files_already_written", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "first.txt"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "second.txt"\n',
    files: { "first.txt": "1.0.0\n", "second.txt": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    const secondFile = files.find((item) => item.file_change.filename === "second.txt");
    secondFile.writeFileContents = () => {
      const error = new Error("disk full");
      error.name = "OSError";
      throw error;
    };
    assert.throws(() => captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next))));
    assert.strictEqual(fs.readFileSync(path.join(directory, "first.txt"), "utf-8"), "1.0.0\n");
  });
});

test("test_failing_restore_is_logged_and_the_write_error_is_raised", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "first.txt"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "second.txt"\n',
    files: { "first.txt": "1.0.0\n", "second.txt": "1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    const failing = (message) => () => {
      const error = new Error(message);
      error.name = "OSError";
      throw error;
    };
    files[0].writeFileContents = failing("cannot restore");
    files[1].writeFileContents = failing("disk full");
    assert.throws(() => captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next))));
  });
});

test("test_ignore_missing_version_ignores_correctly", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\nignore_missing_version = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    files: { "VERSION": "no version here\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "no version here\n");
  });
});

test("test_regex_search_string_is_replaced", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\nregex = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "version:\\\\s*{current_version}"\nreplace = "version: {new_version}"\n',
    files: { "VERSION": "version:   1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "version: 1.0.1\n");
  });
});

test("test_escaped_chars_are_respected", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "a.b.c {current_version}"\n',
    files: { "VERSION": "a.b.c 1.0.0\naxbxc 1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.1\naxbxc 1.0.0\n");
  });
});

test("test_caret_matches_beginning_of_line", (t) => {
  const directory = tmpPath(t);
  fs.copyFileSync(path.join(FIXTURES_PATH, "regex_with_caret_config.toml"), path.join(directory, ".bumpversion.toml"));
  fs.copyFileSync(path.join(FIXTURES_PATH, "regex_with_caret.yaml"), path.join(directory, "thingy.yaml"));
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("minor");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    const contents = fs.readFileSync(path.join(directory, "thingy.yaml"), "utf-8");
    assert.ok(contents.includes("1.1.0"));
  });
});

test("test_bad_regex_falls_back_to_string_search", (t) => {
  const directory = project(t, {
    config:
      '[tool.bumpversion]\ncurrent_version = "1.0.0"\nregex = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "(unbalanced {current_version}"\n',
    files: { "VERSION": "(unbalanced 1.0.0\n" },
  });
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const version = config.versionConfig.parse(config.current_version);
    const next = version.bump("patch");
    const files = resolveFileConfig(config.filesToModify, config.versionConfig);
    captureOutput(() => modifyFiles(files, version, next, getContext(config, version, next)));
    assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.0.1\n");
  });
});

test("TestDataFileUpdater", async (t) => {
  await t.test("test_update_file_does_not_modify_non_toml_files", (subtest) => {
    const directory = tmpPath(subtest);
    const target = path.join(directory, "version.json");
    writeFile(target, '{"version": "1.0.0"}\n');
    inDir(directory, () => {
      const config = getConfiguration(null, { current_version: "1.0.0" });
      const fileChange = new FileChange({
        filename: target,
        key_path: "version",
        search: DEFAULTS.search,
        replace: DEFAULTS.replace,
        regex: false,
        ignore_missing_version: true,
        ignore_missing_file: true,
        serialize: DEFAULTS.serialize,
        parse: DEFAULTS.parse,
      });
      const version = config.versionConfig.parse("1.0.0");
      const next = version.bump("patch");
      new DataFileUpdater(fileChange, config.versionConfig.partConfigs).updateFile(
        version,
        next,
        getContext(config, version, next)
      );
      assert.strictEqual(fs.readFileSync(target, "utf-8"), '{"version": "1.0.0"}\n');
    });
  });

  await t.test("test_update_replaces_key", (subtest) => {
    const directory = tmpPath(subtest);
    const target = path.join(directory, "pyproject.toml");
    writeFile(target, '[project]\nversion = "1.0.0"\n');
    inDir(directory, () => {
      const config = getConfiguration(null, { current_version: "1.0.0" });
      const fileChange = new FileChange({
        filename: target,
        key_path: "project.version",
        search: DEFAULTS.search,
        replace: DEFAULTS.replace,
        regex: false,
        ignore_missing_version: true,
        ignore_missing_file: true,
        serialize: DEFAULTS.serialize,
        parse: DEFAULTS.parse,
      });
      const version = config.versionConfig.parse("1.0.0");
      const next = version.bump("minor");
      captureOutput(() =>
        new DataFileUpdater(fileChange, config.versionConfig.partConfigs).updateFile(
          version,
          next,
          getContext(config, version, next)
        )
      );
      assert.strictEqual(fs.readFileSync(target, "utf-8"), '[project]\nversion = "1.1.0"\n');
    });
  });

  await t.test("test_search_in_toml", (subtest) => {
    const directory = tmpPath(subtest);
    const target = path.join(directory, "config.toml");
    writeFile(target, '[tool.demo]\nversion = "the version is 1.0.0"\n');
    inDir(directory, () => {
      const config = getConfiguration(null, { current_version: "1.0.0" });
      const fileChange = new FileChange({
        filename: target,
        key_path: "tool.demo.version",
        search: "is {current_version}",
        replace: "is {new_version}",
        regex: false,
        ignore_missing_version: false,
        ignore_missing_file: false,
        serialize: DEFAULTS.serialize,
        parse: DEFAULTS.parse,
      });
      const version = config.versionConfig.parse("1.0.0");
      const next = version.bump("patch");
      captureOutput(() =>
        new DataFileUpdater(fileChange, config.versionConfig.partConfigs).updateFile(
          version,
          next,
          getContext(config, version, next)
        )
      );
      assert.strictEqual(fs.readFileSync(target, "utf-8"), '[tool.demo]\nversion = "the version is 1.0.1"\n');
    });
  });

  await t.test("test_key_path_required_for_toml_change", (subtest) => {
    const directory = tmpPath(subtest);
    const target = path.join(directory, "config.toml");
    writeFile(target, '[tool.demo]\nversion = "1.0.0"\n');
    inDir(directory, () => {
      const config = getConfiguration(null, { current_version: "1.0.0" });
      const fileChange = new FileChange({
        filename: target,
        key_path: "tool.demo.missing",
        search: DEFAULTS.search,
        replace: DEFAULTS.replace,
        regex: false,
        ignore_missing_version: false,
        ignore_missing_file: false,
        serialize: DEFAULTS.serialize,
        parse: DEFAULTS.parse,
      });
      const version = config.versionConfig.parse("1.0.0");
      const next = version.bump("patch");
      assert.throws(
        () =>
          new DataFileUpdater(fileChange, config.versionConfig.partConfigs).updateFile(
            version,
            next,
            getContext(config, version, next)
          ),
        { name: "KeyError" }
      );
    });
  });
});
