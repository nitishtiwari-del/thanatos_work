"use strict";

const test = require("node:test");
const assert = require("node:assert");
const { IndentedLoggerAdapter, LEVELS, loggingState } = require("../src/bumpversion/ui");
const { captureOutput } = require("./helpers");

/**
 * Collect the records a logger emits, as pytest's `caplog` does.
 *
 * @param {Function} callback Receives the logger.
 * @returns {Array<[string, number, string]>} The `[name, level, message]` records.
 */
function captureRecords(callback) {
  const records = [];
  const logger = new IndentedLoggerAdapter("root");
  const originalLevel = loggingState.level;
  const originalLog = IndentedLoggerAdapter.prototype.log;
  loggingState.level = LEVELS.DEBUG;
  IndentedLoggerAdapter.prototype.log = function log(level, message, ...args) {
    const { percentFormat } = require("../src/bumpversion/ui");
    records.push([this.name, level, this.indentStr + percentFormat(message, args)]);
  };
  try {
    callback(logger);
  } finally {
    IndentedLoggerAdapter.prototype.log = originalLog;
    loggingState.level = originalLevel;
  }
  return records;
}

test("test_does_not_indent_without_intent", () => {
  const records = captureRecords((logger) => {
    logger.reset();
    logger.debug("test debug");
    logger.info("test info");
    logger.warning("test warning");
    logger.error("test error");
    logger.log(LEVELS.CRITICAL, "test critical");
  });
  assert.deepStrictEqual(records, [
    ["root", 10, "test debug"],
    ["root", 20, "test info"],
    ["root", 30, "test warning"],
    ["root", 40, "test error"],
    ["root", 50, "test critical"],
  ]);
});

test("test_indents", () => {
  const records = captureRecords((logger) => {
    logger.reset();
    logger.info("test 1");
    logger.indent(2);
    logger.error("test %d", 2n);
    logger.indent();
    logger.debug("test 3");
    logger.warning("test 4");
    logger.indent();
    logger.log(LEVELS.CRITICAL, "test 5");
    logger.log(LEVELS.CRITICAL, "test 6");
    logger.reset();
  });
  assert.deepStrictEqual(records, [
    ["root", 20, "test 1"],
    ["root", 40, "    test 2"],
    ["root", 10, "      test 3"],
    ["root", 30, "      test 4"],
    ["root", 50, "        test 5"],
    ["root", 50, "        test 6"],
  ]);
});

test("test_dedents", () => {
  const records = captureRecords((logger) => {
    logger.reset();
    logger.indent(3);
    logger.info("test 1");
    logger.dedent(2);
    logger.error("test %d", 2n);
    logger.dedent();
    logger.debug("test 3");
    logger.warning("test 4");
  });
  assert.deepStrictEqual(records, [
    ["root", 20, "      test 1"],
    ["root", 40, "  test 2"],
    ["root", 10, "test 3"],
    ["root", 30, "test 4"],
  ]);
});

test("test_cant_dedent_below_zero", () => {
  const records = captureRecords((logger) => {
    logger.reset();
    logger.dedent(4);
    logger.info("test 1");
  });
  assert.deepStrictEqual(records, [["root", 20, "test 1"]]);
});

test("test_current_indent_shared_by_multiple_loggers", () => {
  const first = new IndentedLoggerAdapter("first");
  const second = new IndentedLoggerAdapter("second");
  first.reset();
  first.indent(2);
  assert.strictEqual(second.currentIndent, 2);
  assert.strictEqual(second.indentStr, "    ");
  second.dedent();
  assert.strictEqual(first.currentIndent, 1);
  first.reset();
});

test("test_logging_writes_to_stdout_when_configured", () => {
  const { setupLogging } = require("../src/bumpversion/ui");
  const logger = new IndentedLoggerAdapter("bumpversion");
  const originalLevel = loggingState.level;
  const originalConfigured = loggingState.configured;
  try {
    setupLogging(1);
    const { out } = captureOutput(() => logger.info("hello %s", "world"));
    assert.match(out, /^hello world\s*\n$/);
  } finally {
    loggingState.level = originalLevel;
    loggingState.configured = originalConfigured;
  }
});
