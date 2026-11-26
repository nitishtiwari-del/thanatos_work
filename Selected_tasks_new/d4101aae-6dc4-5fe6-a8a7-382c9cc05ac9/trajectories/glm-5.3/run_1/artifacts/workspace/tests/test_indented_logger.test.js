/**
 * Tests for the indented logger, ported from `tests/test_indented_logger.py`.
 */

const { describe, test } = require("node:test");
const assert = require("node:assert/strict");

const { IndentedLoggerAdapter, setCurrentIndent } = require("../lib/bumpversion/indented_logger.js");
const { getRootLogger } = require("../lib/bumpversion/ui.js");

/**
 * Capture log records, like pytest's `caplog` fixture.
 *
 * @param {Function} fn The function to run while capturing.
 * @param {string} [level] The level to set, like `caplog.set_level`.
 * @returns {Array<[string, number, string]>} The record tuples.
 */
function captureRecords(fn, level = "DEBUG") {
  const root = getRootLogger();
  const oldLevel = root.level;
  const oldHandlers = root.handlers;
  const oldIndent = require("../lib/bumpversion/indented_logger.js").getCurrentIndent();
  const records = [];
  setCurrentIndent(0);
  root.setLevel(level);
  root.handlers = [{ emit: (record) => records.push([record.name, record.levelno, record.message]) }];
  try {
    fn();
  } finally {
    root.setLevel(oldLevel);
    root.handlers = oldHandlers;
    setCurrentIndent(oldIndent);
  }
  return records;
}

describe("test_indented_logger", () => {
  test("test_does_not_indent_without_intent", () => {
    const tuples = captureRecords(() => {
      const logger = new IndentedLoggerAdapter("root", 2, " ", true);
      logger.debug("test debug");
      logger.info("test info");
      logger.warning("test warning");
      logger.error("test error");
      logger.critical("test critical");
    });
    assert.deepEqual(tuples, [
      ["root", 10, "test debug"],
      ["root", 20, "test info"],
      ["root", 30, "test warning"],
      ["root", 40, "test error"],
      ["root", 50, "test critical"],
    ]);
  });

  test("test_indents", () => {
    const tuples = captureRecords(() => {
      const logger = new IndentedLoggerAdapter("root", 2, " ", true);
      logger.info("test 1");
      logger.indent(2);
      logger.error("test %d", 2);
      logger.indent();
      logger.debug("test 3");
      logger.warning("test 4");
      logger.indent();
      logger.critical("test 5");
      logger.critical("test 6");
    });
    assert.deepEqual(tuples, [
      ["root", 20, "test 1"],
      ["root", 40, "    test 2"],
      ["root", 10, "      test 3"],
      ["root", 30, "      test 4"],
      ["root", 50, "        test 5"],
      ["root", 50, "        test 6"],
    ]);
  });

  test("test_dedents", () => {
    const tuples = captureRecords(() => {
      const logger = new IndentedLoggerAdapter("root", 2, " ", true);
      logger.indent(3);
      logger.info("test 1");
      logger.dedent(2);
      logger.error("test %d", 2);
      logger.dedent();
      logger.debug("test 3");
      logger.warning("test 4");
    });
    assert.deepEqual(tuples, [
      ["root", 20, "      test 1"],
      ["root", 40, "  test 2"],
      ["root", 10, "test 3"],
      ["root", 30, "test 4"],
    ]);
  });

  test("test_cant_dedent_below_zero", () => {
    const tuples = captureRecords(() => {
      const logger = new IndentedLoggerAdapter("root", 2, " ");
      logger.dedent(4);
      logger.info("test 1");
    });
    assert.deepEqual(tuples, [["root", 20, "test 1"]]);
  });

  test("test_current_indent_shared_by_multiple_loggers", () => {
    // Indenting one logger indents all loggers.
    const tuples = captureRecords(() => {
      const logger1 = new IndentedLoggerAdapter("logger1", 2, " ", true);
      logger1.info("test 1");
      logger1.indent();
      const logger2 = new IndentedLoggerAdapter("logger2", 2, " ");
      logger2.info("test 2");
      const logger3 = new IndentedLoggerAdapter("logger3", 2, " ");
      logger3.indent();
      logger3.info("test 3");
      logger3.info("test 4");
      logger2.dedent();
      logger2.info("test 5");
    });
    assert.deepEqual(tuples, [
      ["logger1", 20, "test 1"],
      ["logger2", 20, "  test 2"],
      ["logger3", 20, "    test 3"],
      ["logger3", 20, "    test 4"],
      ["logger2", 20, "  test 5"],
    ]);
  });
});
