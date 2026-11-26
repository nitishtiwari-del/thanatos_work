import test from "node:test";
import assert from "node:assert/strict";

import {
  Dotenv,
  DotenvEntry,
  DotenvException,
  UnsupportedOperationException,
  setClasspathRoots,
} from "dotenv-java";

// The fixtures live in src/test/resources, which the original held on its
// classpath; they are looked up through the resource roots.
setClasspathRoots(["./src/test/resources"]);

const envVars = new Map([
  ["MY_TEST_EV1", "my test ev 1"],
  ["MY_TEST_EV2", "my test ev 2"],
  ["WITHOUT_VALUE", ""],
]);

/** `assertThrows` */
function assertThrows(errorClass, fn) {
  assert.throws(fn, (error) => error instanceof errorClass, "expected " + errorClass.name);
}

test("throwIfMalconfigured", () => {
  assertThrows(DotenvException, () => Dotenv.configure().load());
});

test("load", () => {
  assertThrows(DotenvException, () => {
    const dotenv = Dotenv.load();
    for (const envName of envVars.keys()) {
      assert.equal(dotenv.get(envName), envVars.get(envName));
    }
  });
});

test("iteratorOverDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  dotenv.entries().forEach((e) => assert.equal(dotenv.get(e.getKey()), e.getValue()));

  for (const e of dotenv.entries()) {
    assert.equal(dotenv.get(e.getKey()), e.getValue());
  }
});

test("iteratorOverDotenvWithFilter", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();

  const entriesInFile = dotenv.entries(Dotenv.Filter.DECLARED_IN_ENV_FILE);
  const entriesAll = dotenv.entries();
  assert.ok(entriesInFile.size < entriesAll.size);

  for (const [key, expected] of envVars) {
    assert.equal(dotenv.get(key), expected);
  }
});

test("failToRemoveFromDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  assertThrows(UnsupportedOperationException, () => {
    for (const e of dotenv.entries()) {
      dotenv.entries().delete(e);
    }
  });
});

test("failToAddToDotenv", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  const entries = dotenv.entries();
  assertThrows(UnsupportedOperationException, () => {
    entries.add(new DotenvEntry("new", "value"));
  });
});

test("configureWithIgnoreMalformed", () => {
  const dotenv = Dotenv.configure().ignoreIfMalformed().load();
  for (const envName of envVars.keys()) {
    assert.equal(dotenv.get(envName), envVars.get(envName));
  }
});

test("configureWithIgnoreMissingAndMalformed", () => {
  const dotenv = Dotenv.configure()
    .directory("/missing/dir")
    .ignoreIfMalformed()
    .ignoreIfMissing()
    .load();

  assert.notEqual(dotenv.get("PATH"), null);
});

test("malformedWithUncloseQuote", () => {
  const dotenv = Dotenv.configure()
    .directory("/unclosed.quote")
    .ignoreIfMalformed()
    .load();

  assert.equal(dotenv.get("FOO"), null);
  assert.equal(dotenv.get("BAZ"), null, "baz");
});
