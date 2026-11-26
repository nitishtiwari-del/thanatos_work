"use strict";

const fs = require("node:fs");
const { pyRepr } = require("./repr");

const SECTCRE = /^\[(?<header>.+)\]/;
const OPTCRE = /^(?<option>(?:(?!=|:)\S)*(?:\s+(?:(?!=|:)\S)+)*)\s*(?<vi>=|:)\s*(?<value>.*)$/;
const NONSPACECRE = /\S/;
const KEYCRE = /%\(([^)]*)\)s/;

/** Raised for the errors Python's `configparser` raises. */
class ConfigParserError extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "ConfigParserError";
  }
}

/**
 * A port of Python's `configparser.RawConfigParser` with optional basic
 * interpolation, as used by the legacy configuration file format.
 */
class RawConfigParser {
  /** @param {{interpolation?: boolean, defaultSection?: string}} [options] Parser options. */
  constructor(options = {}) {
    this.useInterpolation = options.interpolation ?? false;
    this.defaultSection = options.defaultSection ?? "DEFAULT";
    this._sections = new Map();
    this._defaults = new Map();
  }

  /**
   * Read and parse a file.
   *
   * @param {string} filePath The path of the file.
   */
  read(filePath) {
    let text;
    try {
      text = fs.readFileSync(filePath, "utf-8");
    } catch (error) {
      return;
    }
    this.readString(text, filePath);
  }

  /**
   * Parse configuration from a string.
   *
   * @param {string} text The configuration text.
   * @param {string} [fpname] The file name used in error messages.
   */
  readString(text, fpname = "<string>") {
    const lines = text.split("\n");
    if (lines.length && lines[lines.length - 1] === "") lines.pop();
    let cursect = null;
    let sectname = null;
    let optname = null;
    let indentLevel = 0;
    const elementsAdded = new Set();
    for (let lineno = 0; lineno < lines.length; lineno++) {
      const line = lines[lineno];
      let commentStart = null;
      const stripped = line.trim();
      if (stripped.startsWith("#") || stripped.startsWith(";")) commentStart = 0;
      const value = (commentStart === null ? line : line.slice(0, commentStart)).trim();
      if (!value) {
        if (cursect !== null && optname && cursect.get(optname) !== null && commentStart === null) {
          cursect.get(optname).push("");
        }
        continue;
      }
      const firstNonspace = NONSPACECRE.exec(line);
      const curIndentLevel = firstNonspace ? firstNonspace.index : 0;
      if (cursect !== null && optname && curIndentLevel > indentLevel) {
        cursect.get(optname).push(value);
        continue;
      }
      indentLevel = curIndentLevel;
      const sectionMatch = SECTCRE.exec(value);
      if (sectionMatch) {
        sectname = sectionMatch.groups.header;
        if (this._sections.has(sectname)) {
          cursect = this._sections.get(sectname);
          elementsAdded.add(sectname);
        } else if (sectname === this.defaultSection) {
          cursect = this._defaults;
        } else {
          cursect = new Map();
          this._sections.set(sectname, cursect);
          elementsAdded.add(sectname);
        }
        optname = null;
        continue;
      }
      if (cursect === null) {
        throw new ConfigParserError(`File contains no section headers.\nfile: ${fpname}, line: ${lineno + 1}\n${pyRepr(line)}`);
      }
      const optionMatch = OPTCRE.exec(value);
      if (optionMatch) {
        optname = this.optionxform(optionMatch.groups.option.replace(/\s+$/, ""));
        const optval = optionMatch.groups.value;
        if (optval !== undefined && optval !== null) cursect.set(optname, [optval.trim()]);
        else cursect.set(optname, null);
      }
    }
    this.joinMultilineValues();
  }

  /** Join the collected value lines of every option. */
  joinMultilineValues() {
    const all = [[this.defaultSection, this._defaults], ...this._sections.entries()];
    for (const [, options] of all) {
      for (const [name, value] of options) {
        if (Array.isArray(value)) options.set(name, value.join("\n").replace(/\s+$/, ""));
      }
    }
  }

  /**
   * Normalize an option name, like Python's `optionxform`.
   *
   * @param {string} optionstr The option name.
   * @returns {string} The normalized name.
   */
  optionxform(optionstr) {
    return optionstr.toLowerCase();
  }

  /** @returns {string[]} The section names, excluding `DEFAULT`. */
  sections() {
    return Array.from(this._sections.keys());
  }

  /** @returns {boolean} Does the section exist? */
  hasSection(name) {
    return this._sections.has(name);
  }

  /**
   * All option name/value pairs of a section, including the defaults.
   *
   * @param {string} section The section name.
   * @returns {Array<[string, string]>} The items.
   */
  items(section) {
    if (!this._sections.has(section)) throw new ConfigParserError(`No section: ${pyRepr(section)}`);
    const merged = new Map(this._defaults);
    for (const [key, value] of this._sections.get(section)) merged.set(key, value);
    const result = [];
    for (const [key, value] of merged) result.push([key, this.interpolate(section, key, value, merged)]);
    return result;
  }

  /**
   * Get a single option value.
   *
   * @param {string} section The section name.
   * @param {string} option The option name.
   * @returns {string|null} The value.
   */
  get(section, option) {
    const name = this.optionxform(option);
    const sectionMap = this._sections.get(section);
    const merged = new Map(this._defaults);
    if (sectionMap) for (const [key, value] of sectionMap) merged.set(key, value);
    if (!merged.has(name)) return null;
    return this.interpolate(section, name, merged.get(name), merged);
  }

  /** Apply basic interpolation to a value when enabled. */
  interpolate(section, option, value, map) {
    if (!this.useInterpolation || typeof value !== "string") return value;
    const accum = [];
    this.interpolateSome(option, accum, value, section, map, 1);
    return accum.join("");
  }

  /** The recursive part of basic interpolation. */
  interpolateSome(option, accum, rest, section, map, depth) {
    if (depth > 10) throw new ConfigParserError(`Recursion limit exceeded in value substitution: option ${option} in section ${section}`);
    let remaining = rest;
    while (remaining) {
      const position = remaining.indexOf("%");
      if (position < 0) {
        accum.push(remaining);
        return;
      }
      if (position > 0) {
        accum.push(remaining.slice(0, position));
        remaining = remaining.slice(position);
      }
      const next = remaining.slice(1, 2);
      if (next === "%") {
        accum.push("%");
        remaining = remaining.slice(2);
      } else if (next === "(") {
        const match = KEYCRE.exec(remaining);
        if (!match || match.index !== 0) {
          throw new ConfigParserError(`bad interpolation variable reference ${pyRepr(remaining)}`);
        }
        const name = this.optionxform(match[1]);
        remaining = remaining.slice(match[0].length);
        if (!map.has(name)) {
          throw new ConfigParserError(
            `Bad value substitution: option ${pyRepr(option)} in section ${pyRepr(section)} contains an interpolation key ${pyRepr(name)} which is not a valid option name.`
          );
        }
        const value = map.get(name);
        if (value.includes("%")) this.interpolateSome(option, accum, value, section, map, depth + 1);
        else accum.push(value);
      } else {
        throw new ConfigParserError(`'%' must be followed by '%' or '(', found: ${pyRepr(remaining)}`);
      }
    }
  }
}

/** `configparser.ConfigParser`: a raw parser with basic interpolation. */
class ConfigParser extends RawConfigParser {
  /** @param {object} [options] Parser options. */
  constructor(options = {}) {
    super({ ...options, interpolation: options.interpolation ?? true });
  }
}

module.exports = { RawConfigParser, ConfigParser, ConfigParserError };
