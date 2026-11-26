"use strict";

const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const path = require("node:path");
const configFiles = require("../../src/bumpversion/config/files");
const { getConfiguration } = require("../../src/bumpversion/config");
const { getContext } = require("../../src/bumpversion/context");
const { tmpPath, inDir, writeFile, FIXTURES_PATH, captureOutput } = require("../helpers");

test("TestFindConfigFile", async (t) => {
  await t.test("TestWhenExplicitFileIsPassed", async (explicit) => {
    await explicit.test("test_returns_path_to_existing_file", (subtest) => {
      const directory = tmpPath(subtest);
      const configPath = path.join(directory, "explicit.toml");
      writeFile(configPath, '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
      assert.strictEqual(configFiles.findConfigFile(configPath), configPath);
    });

    await explicit.test("test_returns_none_when_missing_file", (subtest) => {
      const directory = tmpPath(subtest);
      assert.strictEqual(configFiles.findConfigFile(path.join(directory, "missing.toml")), null);
    });
  });

  await t.test("TestWhenNoFileIsPassed", async (implicit) => {
    await implicit.test("test_returns_path_to_existing_default_file", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), path.join(directory, ".bumpversion.toml"));
      });
    });

    await implicit.test("test_returns_none_when_missing_file", (subtest) => {
      const directory = tmpPath(subtest);
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), null);
      });
    });

    await implicit.test("test_returns_path_to_existing_file_in_correct_order", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(path.join(directory, "setup.cfg"), "[bumpversion]\ncurrent_version = 1.0.0\n");
      writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), path.join(directory, ".bumpversion.toml"));
      });
    });

    await implicit.test("test_files_only_table_is_discovered", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(
        path.join(directory, ".bumpversion.toml"),
        '[[tool.bumpversion.files]]\nfilename = "VERSION"\n'
      );
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), path.join(directory, ".bumpversion.toml"));
      });
    });

    await implicit.test("test_bare_static_version_is_used_for_current_version", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(path.join(directory, "pyproject.toml"), '[project]\nname = "demo"\nversion = "3.2.1"\n');
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), path.join(directory, "pyproject.toml"));
        assert.strictEqual(getConfiguration(configFiles.findConfigFile()).current_version, "3.2.1");
      });
    });

    await implicit.test("test_dynamic_version_is_not_a_source", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(
        path.join(directory, "pyproject.toml"),
        '[project]\nname = "demo"\ndynamic = ["version"]\n'
      );
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), null);
      });
    });

    await implicit.test("test_bumpversion_toml_takes_precedence", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(path.join(directory, "pyproject.toml"), '[project]\nversion = "3.2.1"\n');
      writeFile(path.join(directory, ".bumpversion.toml"), '[tool.bumpversion]\ncurrent_version = "1.0.0"\n');
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), path.join(directory, ".bumpversion.toml"));
      });
    });

    await implicit.test("test_malformed_input_does_not_raise", (subtest) => {
      const directory = tmpPath(subtest);
      writeFile(path.join(directory, "pyproject.toml"), "this is not = valid toml [[[\n");
      inDir(directory, () => {
        assert.strictEqual(configFiles.findConfigFile(), null);
      });
    });
  });
});

test("TestReadConfigFile", async (t) => {
  await t.test("test_returns_empty_dict_when_missing_file", (subtest) => {
    const directory = tmpPath(subtest);
    const { err } = captureOutput(() =>
      assert.deepStrictEqual(configFiles.readConfigFile(path.join(directory, "missing.toml")), {})
    );
    assert.match(err, /Configuration file not found/);
  });

  await t.test("test_emits_warning_when_missing_file", () => {
    const { err } = captureOutput(() => configFiles.readConfigFile(null));
    assert.match(err, /No configuration file found/);
  });

  await t.test("test_returns_dict_of_cfg_file", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, ".bumpversion.cfg");
    writeFile(configPath, "[bumpversion]\ncurrent_version = 1.0.0\ntag = True\n");
    const { value } = captureOutput(() => configFiles.readConfigFile(configPath));
    assert.strictEqual(value.current_version, "1.0.0");
    assert.strictEqual(value.tag, true);
  });

  await t.test("test_returns_dict_of_toml_file", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, ".bumpversion.toml");
    writeFile(configPath, '[tool.bumpversion]\ncurrent_version = "1.0.0"\ntag = true\n');
    const config = configFiles.readConfigFile(configPath);
    assert.strictEqual(config.current_version, "1.0.0");
    assert.strictEqual(config.tag, true);
  });

  await t.test("test_returns_empty_dict_with_unknown_suffix", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, "config.ini");
    writeFile(configPath, "[bumpversion]\ncurrent_version = 1.0.0\n");
    const { value } = captureOutput(() => configFiles.readConfigFile(configPath));
    assert.deepStrictEqual(value, {});
  });

  await t.test("test_returns_empty_dict", () => {
    const { value } = captureOutput(() => configFiles.readConfigFile(null));
    assert.deepStrictEqual(value, {});
  });
});

test("test_finds_correct_file_from_multiple_options", (t) => {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "setup.cfg"), "[metadata]\nname = demo\n");
  writeFile(path.join(directory, "pyproject.toml"), '[tool.bumpversion]\ncurrent_version = "2.0.0"\n');
  inDir(directory, () => {
    assert.strictEqual(configFiles.findConfigFile(), path.join(directory, "pyproject.toml"));
  });
});

test("test_update_config_file", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, ".bumpversion.toml");
  writeFile(configPath, '[tool.bumpversion]\ncurrent_version = "1.0.0"  # keep\n');
  inDir(directory, () => {
    const config = getConfiguration(configPath);
    const currentVersion = config.versionConfig.parse(config.current_version);
    const newVersion = currentVersion.bump("minor");
    const ctx = getContext(config, currentVersion, newVersion);
    captureOutput(() => configFiles.updateConfigFile(configPath, config, currentVersion, newVersion, ctx, false));
    assert.strictEqual(fs.readFileSync(configPath, "utf-8"), '[tool.bumpversion]\ncurrent_version = "1.1.0"  # keep\n');
  });
});

test("test_pep440_config", (t) => {
  const directory = tmpPath(t);
  const configPath = path.join(directory, "pep440.toml");
  fs.copyFileSync(path.join(FIXTURES_PATH, "pep440.toml"), configPath);
  inDir(directory, () => {
    const config = getConfiguration(configPath);
    assert.ok(config.current_version.length > 0);
    assert.ok(config.parse.includes("major"));
  });
});

test("test_get_glob_files", (t) => {
  const directory = tmpPath(t);
  writeFile(path.join(directory, "docs", "a.md"), "1.0.0\n");
  writeFile(path.join(directory, "docs", "b.md"), "1.0.0\n");
  writeFile(
    path.join(directory, ".bumpversion.toml"),
    '[tool.bumpversion]\ncurrent_version = "1.0.0"\n\n[[tool.bumpversion.files]]\nglob = "docs/*.md"\n'
  );
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    const filenames = config.filesToModify.map((item) => item.filename).sort();
    assert.deepStrictEqual(filenames, ["docs/a.md", "docs/b.md"]);
  });
});

test("test_file_overrides_config", (t) => {
  const directory = tmpPath(t);
  writeFile(
    path.join(directory, ".bumpversion.toml"),
    '[tool.bumpversion]\ncurrent_version = "1.0.0"\nsearch = "global {current_version}"\n\n' +
      '[[tool.bumpversion.files]]\nfilename = "VERSION"\nsearch = "local {current_version}"\n'
  );
  inDir(directory, () => {
    const config = getConfiguration(path.join(directory, ".bumpversion.toml"));
    assert.strictEqual(config.files[0].search, "local {current_version}");
    assert.strictEqual(config.search, "global {current_version}");
  });
});
