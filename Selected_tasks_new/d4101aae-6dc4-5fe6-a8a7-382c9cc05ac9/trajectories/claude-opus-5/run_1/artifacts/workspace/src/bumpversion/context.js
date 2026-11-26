"use strict";

const { PyDateTime, MONTH_NAMES } = require("../py/datetime");

const MONTH_ABBREVIATIONS = MONTH_NAMES.map((name) => name.slice(0, 3));

const CALVER_PATTERN_MAP = {
  "{YYYY}": "(?:[1-9][0-9]{3})",
  "{YY}": "(?:[1-9][0-9]?|0|[1-9][0-9]{2})",
  "{0Y}": "(?:[0-9]{2}|[0-9]{3})",
  "{MMM}": `(?:${MONTH_ABBREVIATIONS.join("|")})`,
  "{MM}": "(?:1[0-2]|[1-9])",
  "{0M}": "(?:1[0-2]|0[1-9])",
  "{DD}": "(?:3[0-1]|[1-2][0-9]|[1-9])",
  "{0D}": "(?:3[0-1]|[1-2][0-9]|0[1-9])",
  "{JJJ}": "(?:36[0-6]|3[0-5][0-9]|[1-2][0-9][0-9]|[1-9][0-9]|[1-9])",
  "{00J}": "(?:36[0-6]|3[0-5][0-9]|[1-2][0-9][0-9]|0[1-9][0-9]|00[1-9])",
  "{Q}": "(?:[1-4])",
  "{WW}": "(?:5[0-3]|[1-4][0-9]|[0-9])",
  "{0W}": "(?:5[0-3]|[0-4][0-9])",
  "{UU}": "(?:5[0-3]|[1-4][0-9]|[0-9])",
  "{0U}": "(?:5[0-3]|[0-4][0-9])",
  "{VV}": "(?:5[0-3]|[1-4][0-9]|[1-9])",
  "{0V}": "(?:5[0-3]|[1-4][0-9]|0[1-9])",
  "{GGGG}": "(?:[1-9][0-9]{3})",
  "{GG}": "(?:[0-9][0-9]?)",
  "{0G}": "(?:[0-9]{2})",
  "{INC0}": "(?:[0-9]+)",
  "{INC1}": "[1-9][0-9]*",
};

/**
 * Convert a CalVer format string into a regular expression pattern.
 *
 * @param {string} calverFormat The CalVer format.
 * @returns {string} The regex pattern.
 */
function calverStringToRegex(calverFormat) {
  let pattern = calverFormat;
  for (const [key, value] of Object.entries(CALVER_PATTERN_MAP)) {
    pattern = pattern.split(key).join(value);
  }
  return pattern;
}

/**
 * The environment with keys wrapped in `${}`.
 *
 * @returns {object} The prefixed environment.
 */
function prefixedEnviron() {
  const result = {};
  for (const [key, value] of Object.entries(process.env)) result[`$${key}`] = value;
  return result;
}

/** A mapping that looks up keys in a chain of mappings, like Python's `ChainMap`. */
class ChainMap {
  /** @param {Array<object|Map>} maps The mappings, first has priority. */
  constructor(maps) {
    this.maps = maps;
  }

  /** @returns {boolean} Is the key present in any mapping? */
  has(key) {
    for (const map of this.maps) {
      if (map instanceof Map ? map.has(key) : Object.prototype.hasOwnProperty.call(map, key)) return true;
    }
    return false;
  }

  /** @returns {*} The value of the key in the first mapping that has it. */
  get(key) {
    for (const map of this.maps) {
      if (map instanceof Map) {
        if (map.has(key)) return map.get(key);
      } else if (Object.prototype.hasOwnProperty.call(map, key)) {
        return map[key];
      }
    }
    return undefined;
  }

  /** Set a key in the first mapping. */
  set(key, value) {
    const first = this.maps[0];
    if (first instanceof Map) first.set(key, value);
    else first[key] = value;
  }

  /** @returns {ChainMap} A new chain map with an extra mapping in front. */
  newChild(map = {}) {
    return new ChainMap([map, ...this.maps]);
  }

  /** @returns {string[]} All keys of all mappings. */
  keys() {
    const seen = new Set();
    for (const map of this.maps) {
      const keys = map instanceof Map ? map.keys() : Object.keys(map);
      for (const key of keys) seen.add(key);
    }
    return Array.from(seen);
  }

  /** @returns {ChainMap} A shallow copy with a fresh first mapping. */
  copy() {
    return new ChainMap([{ ...(this.maps[0] instanceof Map ? Object.fromEntries(this.maps[0]) : this.maps[0]) }, ...this.maps.slice(1)]);
  }
}

/**
 * The default context for rendering messages and tags.
 *
 * @param {object} config The configuration.
 * @returns {ChainMap} The context.
 */
function baseContext(config) {
  const scm = config.scm_info ? config.scm_info.asDict() : {};
  return new ChainMap([
    { now: PyDateTime.now(), utcnow: PyDateTime.utcnow() },
    prefixedEnviron(),
    scm,
    { "#": "#", ";": ";" },
  ]);
}

/**
 * The context for rendering messages and tags.
 *
 * @param {object} config The configuration.
 * @param {object|null} [currentVersion] The current version.
 * @param {object|null} [newVersion] The new version.
 * @returns {ChainMap} The context.
 */
function getContext(config, currentVersion = null, newVersion = null) {
  let ctx = baseContext(config);
  ctx = ctx.newChild({ current_version: config.current_version });
  if (currentVersion) {
    const values = {};
    for (const part of currentVersion.keys()) values[`current_${part}`] = currentVersion.get(part).value;
    ctx = ctx.newChild(values);
  }
  if (newVersion) {
    const values = {};
    for (const part of newVersion.keys()) values[`new_${part}`] = newVersion.get(part).value;
    ctx = ctx.newChild(values);
  }
  return ctx;
}

/**
 * The full structure of the given datetime for formatting.
 *
 * @param {PyDateTime} currentDt The datetime.
 * @returns {object} The CalVer fields.
 */
function getDatetimeInfo(currentDt) {
  const shortYear = currentDt.year >= 2000 ? currentDt.year - 2000 : currentDt.year % 100;
  const lstrip0 = (text) => text.replace(/^0+/, "");
  return {
    YYYY: currentDt.strftime("%Y"),
    YY: String(shortYear),
    "0Y": String(shortYear).padStart(2, "0"),
    MMM: currentDt.strftime("%b"),
    MM: String(currentDt.month),
    "0M": currentDt.strftime("%m"),
    DD: String(currentDt.day),
    "0D": currentDt.strftime("%d"),
    JJJ: lstrip0(currentDt.strftime("%j")),
    "00J": currentDt.strftime("%j"),
    Q: String(Math.floor((currentDt.month - 1) / 3) + 1),
    WW: lstrip0(currentDt.strftime("%W")) || "0",
    "0W": currentDt.strftime("%W"),
    UU: lstrip0(currentDt.strftime("%U")) || "0",
    "0U": currentDt.strftime("%U"),
    VV: lstrip0(currentDt.strftime("%V")) || "0",
    "0V": currentDt.strftime("%V"),
    GGGG: currentDt.strftime("%G"),
    GG: lstrip0(currentDt.strftime("%G").slice(2)) || "0",
    "0G": currentDt.strftime("%G").slice(2),
  };
}

module.exports = {
  CALVER_PATTERN_MAP,
  MONTH_ABBREVIATIONS,
  calverStringToRegex,
  prefixedEnviron,
  baseContext,
  getContext,
  getDatetimeInfo,
  ChainMap,
};
