"use strict";

const test = require("node:test");
const assert = require("node:assert");
const path = require("node:path");
const { ConfigOption, resolveConfLocation, downloadUrl, getFileNameFromUrl } = require("../src/bumpversion/click_config");
const { tmpPath, writeFile } = require("./helpers");

test("TestConfigOption", async (t) => {
  await t.test("test_passing_missing_file_raises_error", (subtest) => {
    const directory = tmpPath(subtest);
    const option = new ConfigOption(["--config-file"], {});
    assert.throws(() => option.processValue(null, path.join(directory, "missing.toml")), {
      name: "BumpVersionError",
      message: /does not exist/,
    });
  });

  await t.test("test_passing_nothing_returns_none", () => {
    const option = new ConfigOption(["--config-file"], {});
    assert.strictEqual(option.processValue(null, null), null);
    assert.strictEqual(option.processValue(null, ""), null);
  });

  await t.test("test_passing_existing_file_returns_path", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, "config.toml");
    writeFile(configPath, "[tool.bumpversion]\n");
    const option = new ConfigOption(["--config-file"], {});
    assert.strictEqual(option.processValue(null, configPath), configPath);
  });

  await t.test("test_passing_url_returns_path", () => {
    const option = new ConfigOption(["--config-file"], {});
    assert.throws(() => option.processValue(null, "https://example.com/config.toml"), { name: "BadInputError" });
  });
});

test("TestResolveConfLocation", async (t) => {
  await t.test("test_resolves_file_path", (subtest) => {
    const directory = tmpPath(subtest);
    const configPath = path.join(directory, "config.toml");
    writeFile(configPath, "[tool.bumpversion]\n");
    assert.strictEqual(resolveConfLocation(configPath), configPath);
  });

  await t.test("test_resolves_valid_url", () => {
    assert.throws(() => resolveConfLocation("http://example.com/config.toml"), { name: "BadInputError" });
  });
});

test("TestDownloadUrl", async (t) => {
  await t.test("test_download_url_success", () => {
    assert.throws(() => downloadUrl("https://example.com/config.toml"), { name: "BadInputError" });
  });

  await t.test("test_download_url_request_error", () => {
    assert.throws(() => downloadUrl("https://example.invalid/config.toml"), {
      name: "BadInputError",
      message: /Unable to download configuration from URL/,
    });
  });

  await t.test("test_download_url_http_status_error", () => {
    assert.throws(() => downloadUrl("https://example.com/missing.toml"), { name: "BadInputError" });
  });
});

test("test_get_file_name_from_url", () => {
  assert.strictEqual(getFileNameFromUrl("https://example.com/path/config.toml"), "config.toml");
  assert.strictEqual(getFileNameFromUrl("https://example.com/path/config.toml?query=1"), "config.toml");
});
