"use strict";

const { getNextVersion } = require("./bump");
const { baseContext, getContext } = require("./context");
const { BumpVersionError } = require("./exceptions");
const { ValueErrorPy } = require("./versioning/functions");
const { printInfo } = require("./ui");

const BOX_CHARS = {
  ascii: ["+", "+", "+", "+", "+", "+", "+", "+", "-", "|", "+"],
  light: ["╯", "╮", "╭", "╰", "┤", "┴", "┬", "├", "─", "│", "┼"],
};

/** A border definition. */
class Border {
  /** @param {string[]} chars The eleven border characters. */
  constructor(chars) {
    [
      this.cornerBottomRight,
      this.cornerTopRight,
      this.cornerTopLeft,
      this.cornerBottomLeft,
      this.dividerLeft,
      this.dividerUp,
      this.dividerDown,
      this.dividerRight,
      this.line,
      this.pipe,
      this.cross,
    ] = chars;
  }
}

/**
 * The first part of a line with the bump characters or the equivalent spaces.
 *
 * @param {string} versionStr The version string.
 * @param {Border} border The border definition.
 * @param {boolean} [blank] Return spaces instead of the bump string.
 * @returns {string} The lead string.
 */
function leadString(versionStr, border, blank = false) {
  const versionBump = `${versionStr} ${border.line.repeat(2)} bump ${border.line}`;
  return blank ? " ".repeat(Array.from(versionBump).length) : versionBump;
}

/**
 * The connection string based on the next and previous lines.
 *
 * @param {Border} border The border definition.
 * @param {boolean} [hasNext] There is a next line.
 * @param {boolean} [hasPrevious] There is a previous line.
 * @returns {string} The connection string.
 */
function connectionStr(border, hasNext = false, hasPrevious = false) {
  if (hasNext && hasPrevious) return border.dividerRight + border.line;
  if (hasNext) return border.dividerDown + border.line;
  if (hasPrevious) return border.cornerBottomLeft + border.line;
  return border.line.repeat(2);
}

/**
 * The version part string with the correct padding.
 *
 * @param {string} label The label to render.
 * @param {Border} border The border definition.
 * @param {number|null} [fitLength] The length to fit the label to.
 * @returns {string} The labeled line.
 */
function labeledLine(label, border, fitLength = null) {
  const length = fitLength === null ? label.length : fitLength;
  return ` ${label} ${border.line.repeat(length - label.length)}${border.line} `;
}

/**
 * The version parts that are in the configuration.
 *
 * @param {object} config The configuration.
 * @returns {string[]} The version parts.
 */
function filterVersionParts(config) {
  const versionParts = config.versionConfig.order.filter((part) => !part.startsWith("$"));
  const defaultContext = baseContext(config);
  return versionParts.filter((part) => !defaultContext.has(part));
}

/**
 * Output a visualization of the bump-my-version bump process.
 *
 * @param {object} config The configuration.
 * @param {string} versionStr The version to visualize.
 * @param {string} [boxStyle] The box style, `light` or `ascii`.
 */
function visualize(config, versionStr, boxStyle = "light") {
  const version = config.versionConfig.parse(versionStr, true);
  const versionParts = filterVersionParts(config);
  const numParts = versionParts.length;
  const style = Object.prototype.hasOwnProperty.call(BOX_CHARS, boxStyle) ? boxStyle : "light";
  const border = new Border(BOX_CHARS[style]);
  const versionLead = leadString(versionStr, border);
  const blankLead = leadString(versionStr, border, true);
  const versionPartLength = Math.max(...versionParts.map((part) => part.length));
  const lines = [];
  versionParts.forEach((part, index) => {
    const line = [index === 0 ? versionLead : blankLead];
    let nextVersionStr;
    try {
      const nextVersion = getNextVersion(version, config, part, null);
      nextVersionStr = config.versionConfig.serialize(nextVersion, getContext(config));
    } catch (error) {
      if (error instanceof BumpVersionError || error instanceof ValueErrorPy || error.name === "ValueError") {
        nextVersionStr = `invalid: ${error.message}`;
      } else {
        throw error;
      }
    }
    const hasNext = index < numParts - 1;
    const hasPrevious = index > 0;
    line.push(connectionStr(border, hasNext, hasPrevious));
    line.push(labeledLine(part, border, versionPartLength));
    line.push(nextVersionStr);
    lines.push(line.join(""));
  });
  printInfo(lines.join("\n"));
}

module.exports = { BOX_CHARS, Border, leadString, connectionStr, labeledLine, filterVersionParts, visualize };
