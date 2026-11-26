"use strict";

const fs = require("node:fs");
const path = require("node:path");

/**
 * A port of the parts of `wcmatch.glob` that bump-my-version uses:
 * `GLOBSTAR | FORCEUNIX | SPLIT | EXTGLOB` with exclude patterns.
 */

const MAGIC_ESCAPE = /([-!~*?()[\]|{}])/g;

/**
 * Escape a path so that it is matched literally, like `wcmatch.glob.escape`.
 *
 * @param {string} pattern The path to escape.
 * @returns {string} The escaped path.
 */
function escape(pattern) {
  return pattern.replace(/\\/g, "\\\\").replace(MAGIC_ESCAPE, "\\$1");
}

/**
 * Split a pattern on top level `|` characters (the `SPLIT` flag).
 *
 * @param {string} pattern The pattern.
 * @returns {string[]} The individual patterns.
 */
function splitPatterns(pattern) {
  const results = [];
  let current = "";
  let depth = 0;
  let inClass = false;
  for (let index = 0; index < pattern.length; index++) {
    const char = pattern[index];
    if (char === "\\") {
      current += char + (pattern[index + 1] ?? "");
      index += 1;
      continue;
    }
    if (inClass) {
      if (char === "]") inClass = false;
      current += char;
      continue;
    }
    if (char === "[") {
      inClass = true;
      current += char;
      continue;
    }
    if (char === "(") depth += 1;
    if (char === ")") depth = Math.max(0, depth - 1);
    if (char === "|" && depth === 0) {
      results.push(current);
      current = "";
      continue;
    }
    current += char;
  }
  results.push(current);
  return results;
}

/**
 * Split a pattern into path segments on unescaped slashes.
 *
 * @param {string} pattern The pattern.
 * @returns {string[]} The segments.
 */
function splitSegments(pattern) {
  const segments = [];
  let current = "";
  let depth = 0;
  let inClass = false;
  for (let index = 0; index < pattern.length; index++) {
    const char = pattern[index];
    if (char === "\\") {
      current += char + (pattern[index + 1] ?? "");
      index += 1;
      continue;
    }
    if (inClass) {
      if (char === "]") inClass = false;
      current += char;
      continue;
    }
    if (char === "[") {
      inClass = true;
      current += char;
      continue;
    }
    if (char === "(") depth += 1;
    if (char === ")") depth = Math.max(0, depth - 1);
    if (char === "/" && depth === 0) {
      segments.push(current);
      current = "";
      continue;
    }
    current += char;
  }
  segments.push(current);
  return segments;
}

/** Escape a literal character for use in a regular expression. */
function escapeRegex(char) {
  return char.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/**
 * Translate a single path segment pattern into regular expression source.
 *
 * @param {string} segment The segment pattern.
 * @param {boolean} [globstarMatchesSlash] Allow `*` to cross slashes.
 * @returns {string} The regex source.
 */
function translateSegment(segment, globstarMatchesSlash = false) {
  let source = "";
  let index = 0;
  const any = globstarMatchesSlash ? "[\\s\\S]" : "[^/]";
  while (index < segment.length) {
    const char = segment[index];
    if (char === "\\") {
      source += escapeRegex(segment[index + 1] ?? "\\");
      index += 2;
      continue;
    }
    if ("?*+@!".includes(char) && segment[index + 1] === "(") {
      const { body, end } = readGroup(segment, index + 1);
      const alternatives = splitAlternatives(body).map((item) => translateSegment(item, globstarMatchesSlash));
      const group = alternatives.join("|");
      if (char === "?") source += `(?:${group})?`;
      else if (char === "*") source += `(?:${group})*`;
      else if (char === "+") source += `(?:${group})+`;
      else if (char === "@") source += `(?:${group})`;
      else source += `(?!(?:${group})$)${any}*`;
      index = end + 1;
      continue;
    }
    if (char === "*") {
      let count = 0;
      while (segment[index] === "*") {
        count += 1;
        index += 1;
      }
      source += count > 1 ? "[\\s\\S]*" : `${any}*`;
      continue;
    }
    if (char === "?") {
      source += any;
      index += 1;
      continue;
    }
    if (char === "[") {
      const close = findClassEnd(segment, index);
      if (close === -1) {
        source += "\\[";
        index += 1;
        continue;
      }
      let body = segment.slice(index + 1, close);
      if (body.startsWith("!")) body = "^" + body.slice(1);
      source += `[${body}]`;
      index = close + 1;
      continue;
    }
    source += escapeRegex(char);
    index += 1;
  }
  return source;
}

/** Read a parenthesised group starting at `start`. */
function readGroup(pattern, start) {
  let depth = 0;
  for (let index = start; index < pattern.length; index++) {
    const char = pattern[index];
    if (char === "\\") {
      index += 1;
      continue;
    }
    if (char === "(") depth += 1;
    else if (char === ")") {
      depth -= 1;
      if (depth === 0) return { body: pattern.slice(start + 1, index), end: index };
    }
  }
  return { body: pattern.slice(start + 1), end: pattern.length - 1 };
}

/** Split the alternatives of an extglob group on top level `|`. */
function splitAlternatives(body) {
  const results = [];
  let current = "";
  let depth = 0;
  for (let index = 0; index < body.length; index++) {
    const char = body[index];
    if (char === "\\") {
      current += char + (body[index + 1] ?? "");
      index += 1;
      continue;
    }
    if (char === "(") depth += 1;
    if (char === ")") depth -= 1;
    if (char === "|" && depth === 0) {
      results.push(current);
      current = "";
      continue;
    }
    current += char;
  }
  results.push(current);
  return results;
}

/** Find the end of a character class. */
function findClassEnd(pattern, start) {
  let index = start + 1;
  if (pattern[index] === "!" || pattern[index] === "^") index += 1;
  if (pattern[index] === "]") index += 1;
  while (index < pattern.length) {
    if (pattern[index] === "\\") index += 2;
    else if (pattern[index] === "]") return index;
    else index += 1;
  }
  return -1;
}

/** Does the segment pattern start with a literal dot? */
function startsWithDot(segment) {
  return segment.startsWith(".") || segment.startsWith("\\.");
}

/** Build a matcher for a single segment pattern. */
function segmentMatcher(segment) {
  const source = translateSegment(segment);
  const prefix = startsWithDot(segment) ? "" : "(?!\\.)";
  const regex = new RegExp(`^${prefix}(?:${source})$`);
  return (name) => regex.test(name);
}

/**
 * Expand a glob pattern, like `wcmatch.glob.glob`.
 *
 * @param {string} pattern The glob pattern.
 * @param {{exclude?: string[], cwd?: string}} [options] Matching options.
 * @returns {string[]} The matching paths.
 */
function glob(pattern, options = {}) {
  const exclude = options.exclude || [];
  const cwd = options.cwd || process.cwd();
  const results = [];
  for (const single of splitPatterns(pattern)) {
    results.push(...globOne(single, cwd));
  }
  if (!exclude.length) return results;
  const excludeMatchers = [];
  for (const excludePattern of exclude) {
    for (const single of splitPatterns(excludePattern)) {
      const negated = single.startsWith("!");
      excludeMatchers.push({ matcher: pathMatcher(negated ? single.slice(1) : single), negated });
    }
  }
  return results.filter((item) => {
    let excluded = false;
    for (const { matcher, negated } of excludeMatchers) {
      if (matcher(item)) excluded = !negated;
    }
    return !excluded;
  });
}

/** Build a matcher for a whole path pattern. */
function pathMatcher(pattern) {
  const segments = splitSegments(pattern);
  const parts = segments.map((segment) => {
    if (segment === "**") return "GLOBSTAR";
    const source = translateSegment(segment);
    const prefix = startsWithDot(segment) ? "" : "(?!\\.)";
    return `${prefix}(?:${source})`;
  });
  let source = "";
  for (let index = 0; index < parts.length; index++) {
    const part = parts[index];
    if (part === "GLOBSTAR") {
      source += index === parts.length - 1 ? "(?:[^/]+(?:/[^/]+)*)?" : "(?:[^/]+/)*";
      if (index !== parts.length - 1) continue;
    } else {
      source += part;
    }
    if (index !== parts.length - 1 && parts[index + 1] !== undefined && part !== "GLOBSTAR") source += "/";
  }
  const regex = new RegExp(`^${source}$`);
  return (candidate) => regex.test(candidate);
}

/** Expand a single (already split) pattern. */
function globOne(pattern, cwd) {
  const isAbsolute = pattern.startsWith("/");
  const segments = splitSegments(pattern);
  if (isAbsolute) segments.shift();
  let dirOnlyLast = false;
  while (segments.length > 1 && segments[segments.length - 1] === "") {
    segments.pop();
    dirOnlyLast = true;
  }
  const parts = segments.map((segment, index) => ({
    pattern: segment,
    isGlobstar: segment === "**",
    dirOnly: index < segments.length - 1 ? true : dirOnlyLast,
  }));
  const context = { cwd, isAbsolute };
  const results = [];
  globParts(isAbsolute ? "/" : "", parts, results, context);
  return results;
}

/** The filesystem path of a display path. */
function realPath(displayPath, context) {
  if (context.isAbsolute) return displayPath || "/";
  return displayPath ? path.join(context.cwd, displayPath) : context.cwd;
}

/** Join a display path with an entry name. */
function joinDisplay(displayPath, name) {
  if (!displayPath) return name;
  if (displayPath === "/") return `/${name}`;
  return `${displayPath}/${name}`;
}

/** Recursively expand the remaining pattern parts, as wcmatch's `_glob` does. */
function globParts(curdir, parts, results, context) {
  if (!parts.length) return;
  const part = parts[0];
  const rest = parts.slice(1);
  if (part.isGlobstar) {
    const target = rest.length ? rest.shift() : null;
    const dirOnly = target ? target.dirOnly : part.dirOnly;
    const after = rest.length ? rest.shift() : null;
    const matcher = target === null ? null : segmentMatcher(target.pattern);
    if (target === null && curdir) results.push(curdir);
    for (const [found] of globDir(curdir, matcher, dirOnly, true, context)) {
      if (after) globParts(found, [after, ...rest], results, context);
      else results.push(found);
    }
    return;
  }
  const matcher = segmentMatcher(part.pattern);
  if (!part.dirOnly) {
    for (const [found] of globDir(curdir, matcher, false, false, context)) results.push(found);
    return;
  }
  const next = rest.length ? rest.shift() : null;
  for (const [found] of globDir(curdir, matcher, true, false, context)) {
    if (next) globParts(found, [next, ...rest], results, context);
    else results.push(found);
  }
}

/** Iterate the entries of a directory, optionally recursing into subdirectories. */
function* globDir(curdir, matcher, dirOnly, deep, context) {
  for (const entry of readDirectory(realPath(curdir, context))) {
    let isDir;
    try {
      isDir = entry.isDirectory() || (entry.isSymbolicLink() && isDirectory(path.join(realPath(curdir, context), entry.name)));
    } catch (error) {
      continue;
    }
    if (dirOnly && !isDir) continue;
    const hidden = entry.name.startsWith(".");
    const found = joinDisplay(curdir, entry.name);
    if ((matcher === null && !hidden) || (matcher !== null && matcher(entry.name))) yield [found, isDir];
    if (deep && !hidden && isDir) yield* globDir(found, matcher, dirOnly, deep, context);
  }
}

/** Does the pattern contain glob magic characters? */
function hasMagic(segment) {
  let index = 0;
  while (index < segment.length) {
    const char = segment[index];
    if (char === "\\") {
      index += 2;
      continue;
    }
    if ("*?[".includes(char)) return true;
    if ("?*+@!".includes(char) && segment[index + 1] === "(") return true;
    index += 1;
  }
  return false;
}

/** Remove escaping backslashes from a literal pattern. */
function unescapePattern(segment) {
  let output = "";
  for (let index = 0; index < segment.length; index++) {
    if (segment[index] === "\\") {
      output += segment[index + 1] ?? "";
      index += 1;
    } else {
      output += segment[index];
    }
  }
  return output;
}

/**
 * Read a directory in the order the operating system reports, as Python's
 * `os.scandir` does (`fs.readdirSync` would sort the entries).
 *
 * @param {string} directory The directory to read.
 * @returns {object[]} The directory entries.
 */
function readDirectory(directory) {
  let dir;
  try {
    dir = fs.opendirSync(directory);
  } catch (error) {
    return [];
  }
  const entries = [];
  try {
    let entry = dir.readSync();
    while (entry !== null) {
      entries.push(entry);
      entry = dir.readSync();
    }
  } catch (error) {
    return entries;
  } finally {
    dir.closeSync();
  }
  return entries;
}

/** Is the path a directory? */
function isDirectory(candidate) {
  try {
    return fs.statSync(candidate).isDirectory();
  } catch (error) {
    return false;
  }
}

module.exports = { glob, escape, splitPatterns, translateSegment, pathMatcher };
