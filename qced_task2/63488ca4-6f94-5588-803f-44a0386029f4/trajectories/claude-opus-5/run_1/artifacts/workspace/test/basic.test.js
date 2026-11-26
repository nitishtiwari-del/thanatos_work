import assert from "node:assert/strict";
import { homedir } from "node:os";
import test from "node:test";
import { fileURLToPath } from "node:url";

import {
  Dotenv,
  DotenvException,
  clearProperty,
  getProperty,
  setClasspathRoots,
} from "dotenv-java";

// The tests load fixtures by relative path and through the resource roots, which
// take the place of the Java classpath entry for src/test/resources.
process.chdir(fileURLToPath(new URL("..", import.meta.url)));
setClasspathRoots(["src/test/resources"]);

const envVars = new Map([
  ["MY_TEST_EV1", "my test ev 1"],
  ["MY_TEST_EV2", "my test ev 2"],
  ["WITHOUT_VALUE", ""],
  ["MULTI_LINE", "hello\nworld\n# not a comment\nmulti"],
  ["TWO_LINE", "hello\nworld"],
  ["TRAILING_COMMENT", "value"],
  ["QUOTED_VALUE", "iH4>hb_d0#_GN8d]6"],
  ["MY_TEST_EV4", "my test ev 4"],
  ["MULTI_LINE_WITH_SHARP", "hello\n#world"],
  ["UTF8_STRING", "äöüßé😀"],
]);

function assertDirectory(directory, expected) {
  const dotenv = Dotenv.configure().directory(directory).load();

  assert.strictEqual(dotenv.get("MY_TEST_EV1"), expected);
}

function assertHostEnvVar(env) {
  const isWindows = process.platform === "win32";
  if (isWindows) {
    assert.notStrictEqual(env.get("PATH"), null);
  } else {
    const expectedHome = homedir();
    const actualHome = env.get("HOME");
    assert.strictEqual(actualHome, expectedHome);
  }
}

test("dotenvMalformed", () => {
  assert.throws(
    () => Dotenv.configure().directory("./src/test/resources").load(),
    DotenvException,
  );
});

test("dotenvIgnoreMalformed", () => {
  const dotenv = Dotenv.configure()
    .directory("./src/test/resources")
    .ignoreIfMalformed()
    .load();

  envVars.forEach((expected, key) => assert.strictEqual(dotenv.get(key), expected));
  assertHostEnvVar(dotenv);
});

test("dotenvDuplicateVariable", () => {
  const dotenv = Dotenv.configure().directory("./duplicateVariable").load();

  assert.strictEqual(dotenv.get("MY_TEST_EV1"), "Overridden Again Variable");
  assert.strictEqual(dotenv.get("MY_TEST_EV2"), "Variable 2");
});

test("dotenvFilename", () => {
  const dotenv = Dotenv.configure()
    .directory("./src/test/resources")
    .filename("env")
    .ignoreIfMalformed()
    .load();

  envVars.forEach((expected, key) => assert.strictEqual(dotenv.get(key), expected));
  assertHostEnvVar(dotenv);
});

test("resourceRelative", () => {
  const dotenv = Dotenv.configure().directory("./").ignoreIfMalformed().load();

  assert.strictEqual(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assertHostEnvVar(dotenv);
});

test("resourceAbsoluteDir", () => {
  assertDirectory("/envdir", "Simple Subdirectory");
});

test("resourceRelativeDir", () => {
  assertDirectory("./envdir", "Simple Subdirectory");
});

test("resourceUnanchoredDir", () => {
  assertDirectory("envdir", "Simple Subdirectory");
});

test("resourceAbsoluteTrailingDotDir", () => {
  assertDirectory("/trailingdot./envdir", "Trailing Dot Directory With Subdirectory");
});

test("resourceRelativeTrailingDotDir", () => {
  assertDirectory("./trailingdot./envdir", "Trailing Dot Directory With Subdirectory");
});

test("resourceUnanchoredTrailingDotDir", () => {
  assertDirectory("trailingdot./envdir", "Trailing Dot Directory With Subdirectory");
});

test("resourceCurrent", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  assert.strictEqual(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assertHostEnvVar(dotenv);
});

test("systemProperties", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().systemProperties().load();

  assertHostEnvVar(dotenv);
  assert.strictEqual(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assert.strictEqual(getProperty("MY_TEST_EV1"), "my test ev 1");
  dotenv.entries().forEach((entry) => clearProperty(entry.getKey()));
});

test("noSystemProperties", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  assertHostEnvVar(dotenv);
  assert.strictEqual(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assert.strictEqual(getProperty("MY_TEST_EV1"), null);
});

test("iterateOverDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  for (const e of dotenv.entries()) {
    assert.strictEqual(e.getValue(), dotenv.get(e.getKey()));
  }
});

test("iterateOverEnvVar", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  envVars.forEach((expected, key) => assert.strictEqual(dotenv.get(key), expected));
});

test("dotenvMissing", () => {
  assert.throws(
    () => Dotenv.configure().directory("/missing/.env").load(),
    DotenvException,
  );
});

test("dotenvIgnoreMissing", () => {
  const dotenv = Dotenv.configure()
    .directory("/missing/.env")
    .ignoreIfMissing()
    .load();

  assertHostEnvVar(dotenv);
  assert.strictEqual(dotenv.get("MY_TEST_EV1"), null);
});
