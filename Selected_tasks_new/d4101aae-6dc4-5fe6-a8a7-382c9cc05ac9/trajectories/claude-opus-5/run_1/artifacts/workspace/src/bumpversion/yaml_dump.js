"use strict";

const { PyDateTime, PyDate } = require("../py/datetime");
const { PyTuple, isDict } = require("../py/values");
const { floatRepr, pyStr } = require("../py/repr");
const { indent } = require("../py/textwrap");
const { SCMInfo } = require("./scm/models");

const INDENT = "  ";

/**
 * Dump a value to a YAML string, as `bumpversion.yaml_dump` does.
 *
 * @param {*} data The value to dump.
 * @returns {string} The YAML representation.
 */
function dump(data) {
  if (typeof data === "string") return formatStr(data);
  if (typeof data === "boolean") return formatBool(data);
  if (typeof data === "bigint") return data.toString();
  if (typeof data === "number") return formatFloat(data);
  if (data === null || data === undefined) return "null";
  if (Array.isArray(data) || data instanceof PyTuple) return formatSequence(data);
  if (data instanceof SCMInfo) return formatDict(data.asDict());
  if (data instanceof PyDateTime) return formatDatetime(data);
  if (data instanceof PyDate) return formatDate(data);
  if (data instanceof Map || isDict(data)) return formatDict(data);
  return formatStr(pyStr(data));
}

/**
 * The YAML representation of an integer.
 *
 * @param {bigint|number} value The integer.
 * @returns {string} The representation.
 */
function formatInt(value) {
  return String(value);
}

/**
 * The YAML representation of `None`.
 *
 * @returns {string} The representation.
 */
function formatNone() {
  return "null";
}

/**
 * The YAML representation of a date.
 *
 * @param {PyDate} value The date.
 * @returns {string} The representation.
 */
function formatDate(value) {
  return value.isoformat();
}

/**
 * The YAML representation of a datetime.
 *
 * @param {PyDateTime} value The datetime.
 * @returns {string} The representation.
 */
function formatDatetime(value) {
  return value.isoformat(" ");
}

/** The YAML representation of a string. */
function formatStr(value) {
  const escaped = value.split("\\").join("\\\\").split("\n").join("\\n");
  return `"${escaped}"`;
}

/** The YAML representation of a float. */
function formatFloat(data) {
  const infValue = 1e300;
  let value;
  if (Number.isNaN(data)) value = ".nan";
  else if (data === infValue) value = ".inf";
  else if (data === -infValue) value = "-.inf";
  else {
    value = floatRepr(data).toLowerCase();
    if (!value.includes(".") && value.includes("e")) value = value.replace("e", ".0e");
  }
  return String(value);
}

/** The YAML representation of a boolean. */
function formatBool(value) {
  return value ? "true" : "false";
}

/** Is the value rendered as a nested block? */
function isBlock(value) {
  return (
    Array.isArray(value) ||
    value instanceof PyTuple ||
    value instanceof SCMInfo ||
    value instanceof Map ||
    (isDict(value) && !(value instanceof PyDateTime))
  );
}

/** The YAML representation of a mapping. */
function formatDict(value) {
  const entries = value instanceof Map ? Array.from(value.entries()) : Object.entries(value);
  entries.sort((left, right) => (left[0] < right[0] ? -1 : left[0] > right[0] ? 1 : 0));
  let buffer = "";
  for (const [key, item] of entries) {
    let renderedValue = dump(item).replace(/^\s+|\s+$/g, "");
    if (isBlock(item)) renderedValue = `\n${indent(renderedValue, INDENT)}`;
    else renderedValue = ` ${renderedValue}`;
    buffer += `${key}:${renderedValue}\n`;
  }
  return buffer;
}

/** The YAML representation of a sequence. */
function formatSequence(value) {
  const items = value instanceof PyTuple ? value.toArray() : value;
  let buffer = "";
  for (const item of items) {
    let renderedValue = dump(item).replace(/^\s+|\s+$/g, "");
    if (item instanceof Map || isDict(item)) renderedValue = indent(renderedValue, INDENT).replace(/^\s+|\s+$/g, "");
    if (Array.isArray(item) || item instanceof PyTuple) renderedValue = `\n${indent(renderedValue, INDENT)}`;
    else renderedValue = ` ${renderedValue}`;
    buffer += `-${renderedValue}\n`;
  }
  return buffer;
}

module.exports = {
  dump,
  formatStr,
  formatInt,
  formatFloat,
  formatBool,
  formatNone,
  formatDate,
  formatDatetime,
  formatDict,
  formatSequence,
  INDENT,
};
