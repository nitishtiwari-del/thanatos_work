import assert from "node:assert/strict";
import test, { beforeEach } from "node:test";
import { fileURLToPath } from "node:url";

import {
  Dotenv,
  DotenvEntry,
  DotenvException,
  UnsupportedOperationException,
  setClasspathRoots,
} from "dotenv-java";

// The tests load fixtures through the resource roots, which take the place of the
// Java classpath entry for src/test/resources.
process.chdir(fileURLToPath(new URL("..", import.meta.url)));
setClasspathRoots(["src/test/resources"]);

let envVars;

beforeEach(() => {
  envVars = new Map([
    ["MY_TEST_EV1", "my test ev 1"],
    ["MY_TEST_EV2", "my test ev 2"],
    ["WITHOUT_VALUE", ""],
  ]);
});

function iterateEntries(dotenv) {
  const entries = dotenv.entries();

  for (const entry of entries) {
    entries.delete(entry);
  }
}

test("throwIfMalconfigured", () => {
  assert.throws(() => Dotenv.configure().load(), DotenvException);
});

test("load", () => {
  assert.throws(() => {
    const dotenv = Dotenv.load();
    envVars.forEach((expected, envName) =>
      assert.strictEqual(dotenv.get(envName), expected),
    );
  }, DotenvException);
});

test("iteratorOverDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  dotenv.entries().forEach((e) => assert.strictEqual(e.getValue(), dotenv.get(e.getKey())));

  for (const e of dotenv.entries()) {
    assert.strictEqual(e.getValue(), dotenv.get(e.getKey()));
  }
});

test("iteratorOverDotenvWithFilter", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  const entriesInFile = dotenv.entries(Dotenv.Filter.DECLARED_IN_ENV_FILE);
  const entriesAll = dotenv.entries();
  assert.ok(entriesInFile.size < entriesAll.size);

  for (const [key, value] of envVars) {
    assert.strictEqual(value, dotenv.get(key));
  }
});

test("failToRemoveFromDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  assert.throws(() => iterateEntries(dotenv), UnsupportedOperationException);
});

test("failToAddToDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  const entries = dotenv.entries();
  assert.throws(
    () => entries.add(new DotenvEntry("new", "value")),
    UnsupportedOperationException,
  );
});

test("configureWithIgnoreMalformed", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  for (const envName of envVars.keys()) {
    assert.strictEqual(dotenv.get(envName), envVars.get(envName));
  }
});

test("configureWithIgnoreMissingAndMalformed", () => {
  const dotenv = Dotenv.configure()
    .directory("/missing/dir")
    .ignoreIfMalformed()
    .ignoreIfMissing()
    .load();

  assert.notStrictEqual(dotenv.get("PATH"), null);
});

test("malformedWithUncloseQuote", () => {
  const dotenv = Dotenv.configure()
    .directory("/unclosed.quote")
    .ignoreIfMalformed()
    .load();

  assert.strictEqual(dotenv.get("FOO"), null);
  assert.strictEqual(dotenv.get("BAZ"), null, "baz");
});
