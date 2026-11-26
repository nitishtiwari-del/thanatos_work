import test from "node:test";
import assert from "node:assert/strict";
import os from "node:os";

import {
  Dotenv,
  DotenvException,
  clearProperty,
  getProperty,
  setClasspathRoots,
} from "dotenv-java";

// The fixtures live in src/test/resources, which the original held on its
// classpath; they are looked up through the resource roots.
setClasspathRoots(["./src/test/resources"]);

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

/** `assertThrows` */
function assertThrows(errorClass, fn) {
  assert.throws(fn, (error) => error instanceof errorClass, "expected " + errorClass.name);
}

function assertHostEnvVar(dotenv) {
  const isWindows = os.platform().startsWith("win");
  if (isWindows) {
    assert.notEqual(dotenv.get("PATH"), null);
  } else {
    assert.equal(dotenv.get("HOME"), os.homedir());
  }
}

function assertDirectory(directory, expected) {
  const dotenv = Dotenv.configure().directory(directory).load();
  assert.equal(dotenv.get("MY_TEST_EV1"), expected);
}

test("dotenvMalformed", () => {
  assertThrows(DotenvException, () => Dotenv.configure().directory("./src/test/resources").load());
});

test("dotenvIgnoreMalformed", () => {
  const dotenv = Dotenv.configure()
    .directory("./src/test/resources")
    .ignoreIfMalformed()
    .load();

  for (const [key, expected] of envVars) {
    assert.equal(dotenv.get(key), expected);
  }
  assertHostEnvVar(dotenv);
});

test("dotenvDuplicateVariable", () => {
  const dotenv = Dotenv.configure().directory("./duplicateVariable").load();

  assert.equal(dotenv.get("MY_TEST_EV1"), "Overridden Again Variable");
  assert.equal(dotenv.get("MY_TEST_EV2"), "Variable 2");
});

test("dotenvFilename", () => {
  const dotenv = Dotenv.configure()
    .directory("./src/test/resources")
    .filename("env")
    .ignoreIfMalformed()
    .load();

  for (const [key, expected] of envVars) {
    assert.equal(dotenv.get(key), expected);
  }
  assertHostEnvVar(dotenv);
});

test("resourceRelative", () => {
  const dotenv = Dotenv.configure().directory("./").ignoreIfMalformed().load();

  assert.equal(dotenv.get("MY_TEST_EV1"), "my test ev 1");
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

  assert.equal(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assertHostEnvVar(dotenv);
});

test("systemProperties", () => {
  const dotenv = Dotenv.configure()
    .ignoreIfMalformed()
    .systemProperties()
    .load();

  assertHostEnvVar(dotenv);
  assert.equal(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assert.equal(getProperty("MY_TEST_EV1"), "my test ev 1");
  for (const entry of dotenv.entries()) {
    clearProperty(entry.getKey());
  }
});

test("noSystemProperties", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  assertHostEnvVar(dotenv);
  assert.equal(dotenv.get("MY_TEST_EV1"), "my test ev 1");
  assert.equal(getProperty("MY_TEST_EV1"), null);
});

test("iterateOverDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  for (const e of dotenv.entries()) {
    assert.equal(dotenv.get(e.getKey()), e.getValue());
  }
});

test("iterateOverEnvVar", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  for (const [key, expected] of envVars) {
    assert.equal(dotenv.get(key), expected);
  }
});

test("dotenvMissing", () => {
  assertThrows(DotenvException, () => Dotenv.configure().directory("/missing/.env").load());
});

test("dotenvIgnoreMissing", () => {
  const dotenv = Dotenv.configure()
    .directory("/missing/.env")
    .ignoreIfMissing()
    .load();

  assertHostEnvVar(dotenv);
  assert.equal(dotenv.get("MY_TEST_EV1"), null);
});
