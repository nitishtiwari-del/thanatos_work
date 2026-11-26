"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const { execFileSync } = require("node:child_process");
const { doBump, getNextVersion, commitAndTag } = require("../src/bumpversion/bump");
const { getConfiguration } = require("../src/bumpversion/config");
const { getContext } = require("../src/bumpversion/context");
const { resolveFileConfig } = require("../src/bumpversion/files");
const { tmpPath, inDir, writeFile, captureOutput, gitInit } = require("./helpers");

/** Build a project directory with a configuration file. */
function project(t, config, files = {}) {
  const directory = tmpPath(t);
  writeFile(path.join(directory, ".bumpversion.toml"), config);
  for (const [name, contents] of Object.entries(files)) writeFile(path.join(directory, name), contents);
  return directory;
}

const SIMPLE_CONFIG =
  '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n[[tool.bumpversion.files]]\nfilename = "VERSION"\n';

test("TestGetNextVersion", async (t) => {
  await t.test("test_passing_a_new_version_should_override_a_version_part", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      const { value } = captureOutput(() => getNextVersion(version, config, "major", "4.5.6"));
      assert.strictEqual(config.versionConfig.serialize(value, getContext(config)), "4.5.6");
    });
  });

  await t.test("test_passing_version_part_should_increment_part", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      const { value } = captureOutput(() => getNextVersion(version, config, "minor", null));
      assert.strictEqual(config.versionConfig.serialize(value, getContext(config)), "1.3.0");
    });
  });

  await t.test("test_passing_no_arguments_raises_error", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      assert.throws(() => getNextVersion(version, config, null, null), { name: "ConfigurationError" });
    });
  });

  await t.test("test_passing_version_part_increments_part", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      const { value } = captureOutput(() => getNextVersion(version, config, "patch", null, "9"));
      assert.strictEqual(value.get("patch").value, "9");
    });
  });
});

test("TestDoBump", async (t) => {
  await t.test("test_passing_new_version_sets_version", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      captureOutput(() => doBump(null, "4.5.6", config, path.join(directory, ".bumpversion.toml")));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "4.5.6\n");
      assert.match(fs.readFileSync(path.join(directory, ".bumpversion.toml"), "utf-8"), /current_version = "4\.5\.6"/);
    });
  });

  await t.test("test_doesnt_commit_if_modify_error", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\ncommit = true\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "VERSION"\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "BAD"\n',
      { "VERSION": "1.2.3\n", "BAD": "no version\n" }
    );
    gitInit(directory);
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      assert.throws(() => captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml"))));
      assert.strictEqual(
        execFileSync("git", ["log", "--format=%s"], { cwd: directory, encoding: "utf-8" }).trim(),
        "initial"
      );
    });
  });

  await t.test("test_modify_error_leaves_files_and_config_current_version_untouched", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "VERSION"\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "BAD"\n',
      { "VERSION": "1.2.3\n", "BAD": "no version\n" }
    );
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      assert.throws(() => captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml"))));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
      assert.match(fs.readFileSync(path.join(directory, ".bumpversion.toml"), "utf-8"), /current_version = "1\.2\.3"/);
    });
  });

  await t.test("test_when_new_equals_current_nothing_happens", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      captureOutput(() => doBump(null, "1.2.3", config, path.join(directory, ".bumpversion.toml")));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
    });
  });

  await t.test("test_passing_no_arguments_raises_error", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      assert.throws(() => captureOutput(() => doBump(null, null, config, path.join(directory, ".bumpversion.toml"))), {
        name: "ConfigurationError",
      });
    });
  });

  await t.test("test_includes_files_with_include_bumps", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "VERSION"\ninclude_bumps = ["minor"]\n',
      { "VERSION": "1.2.3\n" }
    );
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml")));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
    });
  });

  await t.test("test_excludes_files_with_exclude_bumps", (subtest) => {
    const directory = project(
      subtest,
      '[tool.bumpversion]\ncurrent_version = "1.2.3"\n\n' +
        '[[tool.bumpversion.files]]\nfilename = "VERSION"\nexclude_bumps = ["patch"]\n',
      { "VERSION": "1.2.3\n" }
    );
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml")));
      assert.strictEqual(fs.readFileSync(path.join(directory, "VERSION"), "utf-8"), "1.2.3\n");
    });
  });

  await t.test("test_empty_files_config_is_ignored", (subtest) => {
    const directory = project(subtest, '[tool.bumpversion]\ncurrent_version = "1.2.3"\nfiles = []\n');
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      captureOutput(() => doBump("patch", null, config, path.join(directory, ".bumpversion.toml")));
      assert.match(fs.readFileSync(path.join(directory, ".bumpversion.toml"), "utf-8"), /current_version = "1\.2\.4"/);
    });
  });
});

test("TestCommitAndTag", async (t) => {
  await t.test("test_does_nothing_if_no_scm_tool", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      const next = version.bump("patch");
      captureOutput(() => commitAndTag(config, null, [], getContext(config, version, next), false));
    });
  });

  await t.test("test_calls_scm_tool_commit_and_tag_with_files", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    gitInit(directory);
    inDir(directory, () => {
      const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
      const version = config.versionConfig.parse(config.current_version);
      const next = version.bump("patch");
      const files = resolveFileConfig(config.filesToModify, config.versionConfig);
      const received = [];
      config.scm_info.tool.commitAndTag = (list) => received.push(...list);
      captureOutput(() => commitAndTag(config, null, files, getContext(config, version, next), false));
      assert.deepStrictEqual(received, ["VERSION"]);
    });
  });

  await t.test("test_includes_config_file_in_files", (subtest) => {
    const directory = project(subtest, SIMPLE_CONFIG, { "VERSION": "1.2.3\n" });
    gitInit(directory);
    inDir(directory, () => {
      const configFile = path.join(directory, ".bumpversion.toml");
      const config = getConfiguration(configFile);
      const version = config.versionConfig.parse(config.current_version);
      const next = version.bump("patch");
      const files = resolveFileConfig(config.filesToModify, config.versionConfig);
      const received = [];
      config.scm_info.tool.commitAndTag = (list) => received.push(...list);
      captureOutput(() => commitAndTag(config, configFile, files, getContext(config, version, next), false));
      assert.ok(received.includes(configFile));
    });
  });
});

test("TestPEP621", async (t) => {
  await t.test("test_uses_static_pep261_when_missing_current_version", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "pyproject.toml");
    writeFile(configFile, '[project]\nname = "demo"\nversion = "1.2.3"\n\n[tool.bumpversion]\n');
    inDir(directory, () => {
      assert.strictEqual(getConfiguration(configFile).current_version, "1.2.3");
    });
  });

  await t.test("test_does_not_use_dynamic_pep621", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "pyproject.toml");
    writeFile(
      configFile,
      '[project]\nname = "demo"\ndynamic = ["version"]\n\n[tool.bumpversion]\ncurrent_version = "9.9.9"\n'
    );
    inDir(directory, () => {
      const config = getConfiguration(configFile);
      assert.strictEqual(config.current_version, "9.9.9");
      assert.strictEqual(config.pep621_info.version, null);
    });
  });

  await t.test("test_static_pep621_value_always_updated", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "pyproject.toml");
    writeFile(configFile, '[project]\nname = "demo"\nversion = "1.2.3"\n\n[tool.bumpversion]\ncurrent_version = "1.2.3"\n');
    inDir(directory, () => {
      const config = getConfiguration(configFile);
      captureOutput(() => doBump("patch", null, config, configFile));
      const text = fs.readFileSync(configFile, "utf-8");
      assert.match(text, /\[project\][\s\S]*version = "1\.2\.4"/);
      assert.match(text, /current_version = "1\.2\.4"/);
    });
  });

  await t.test("test_dynamic_pep621_value_never_updated", (subtest) => {
    const directory = tmpPath(subtest);
    const configFile = path.join(directory, "pyproject.toml");
    writeFile(
      configFile,
      '[project]\nname = "demo"\ndynamic = ["version"]\n\n[tool.bumpversion]\ncurrent_version = "1.2.3"\n'
    );
    inDir(directory, () => {
      const config = getConfiguration(configFile);
      captureOutput(() => doBump("patch", null, config, configFile));
      const text = fs.readFileSync(configFile, "utf-8");
      assert.match(text, /dynamic = \["version"\]/);
      assert.match(text, /current_version = "1\.2\.4"/);
    });
  });
});

test("test_changes_to_files_are_committed", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\ncommit = true\ntag = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    { "VERSION": "1.2.3\n" }
  );
  gitInit(directory);
  inDir(directory, () => {
    const configFile = path.join(directory, ".bumpversion.toml");
    const config = getConfiguration(configFile);
    captureOutput(() => doBump("patch", null, config, configFile));
    assert.match(
      execFileSync("git", ["log", "-1", "--format=%s"], { cwd: directory, encoding: "utf-8" }),
      /Bump version: 1\.2\.3 → 1\.2\.4/
    );
    assert.match(execFileSync("git", ["tag", "--list"], { cwd: directory, encoding: "utf-8" }), /v1\.2\.4/);
  });
});

test("test_changes_are_committed_on_a_detached_head", (t) => {
  const directory = project(
    t,
    '[tool.bumpversion]\ncurrent_version = "1.2.3"\ncommit = true\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\n',
    { "VERSION": "1.2.3\n" }
  );
  gitInit(directory);
  const sha = execFileSync("git", ["rev-parse", "HEAD"], { cwd: directory, encoding: "utf-8" }).trim();
  execFileSync("git", ["checkout", "-q", sha], { cwd: directory });
  inDir(directory, () => {
    const configFile = path.join(directory, ".bumpversion.toml");
    const config = getConfiguration(configFile);
    captureOutput(() => doBump("patch", null, config, configFile));
    assert.match(
      execFileSync("git", ["log", "-1", "--format=%s"], { cwd: directory, encoding: "utf-8" }),
      /Bump version/
    );
  });
});
