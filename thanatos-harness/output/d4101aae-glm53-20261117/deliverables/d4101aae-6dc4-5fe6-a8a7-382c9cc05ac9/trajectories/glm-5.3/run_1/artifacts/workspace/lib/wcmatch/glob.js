/**
 * A port of wcmatch's `glob` module for the flags bump-my-version uses:
 * `GLOBSTAR | FORCEUNIX | SPLIT | EXTGLOB` with an `exclude` list.
 */

const fs = require("node:fs");
const path = require("node:path");
const wc = require("./wcparse.js");

const {
  DOTMATCH,
  EXTMATCH,
  FORCEUNIX,
  GLOBSTAR,
  NODOTDIR,
  NOUNIQUE,
  PATHNAME,
  REALPATH,
  SPLIT,
  isNegative,
  isUnixStyle,
  noNegateFlags,
  WcParse,
  escapePattern,
  expand,
  getCase,
  isMagic,
} = wc;

/** A file glob part, like wcmatch's `_GlobPart`. */
class GlobPart {
  /**
   * @param {object|string} pattern The pattern or compiled matcher.
   * @param {boolean} isMagic Whether the part is magic.
   * @param {boolean} isGlobstar Whether the part is a globstar.
   * @param {boolean} isGlobstarlong Whether the part is a long globstar.
   * @param {boolean} dirOnly Whether the part must be a directory.
   * @param {boolean} isDrive Whether the part is a drive.
   */
  constructor(pattern, isMagic, isGlobstar, isGlobstarlong, dirOnly, isDrive) {
    this.pattern = pattern;
    this.isMagic = isMagic;
    this.isGlobstar = isGlobstar;
    this.isGlobstarlong = isGlobstarlong;
    this.dirOnly = dirOnly;
    this.isDrive = isDrive;
  }
}

/**
 * Transform flags to glob defaults, like `_flag_transform`.
 *
 * @param {number} flags The flags.
 * @returns {number} The transformed flags.
 */
function flagTransform(flags) {
  let out = flags;
  if ((out & wc.FORCEUNIX) !== 0 && (out & wc.FORCEWIN) !== 0) {
    out ^= wc.FORCEWIN | wc.FORCEUNIX;
  }
  return (out & GLOB_FLAG_MASK) | PATHNAME;
}

/** The flag mask accepted by the glob interface. */
const GLOB_FLAG_MASK =
  wc.CASE |
  wc.IGNORECASE |
  wc.RAWCHARS |
  DOTMATCH |
  EXTMATCH |
  GLOBSTAR |
  wc.GLOBSTARLONG |
  wc.NEGATE |
  wc.MINUSNEGATE |
  wc.BRACE |
  REALPATH |
  wc.FOLLOW |
  SPLIT |
  wc.MATCHBASE |
  wc.NODIR |
  wc.NEGATEALL |
  wc.FORCEWIN |
  FORCEUNIX |
  wc.GLOBTILDE |
  NOUNIQUE |
  NODOTDIR |
  wc.NUMRANGE |
  wc.CAPTURE;

/**
 * Split a glob pattern on magic file and directory boundaries, like `_GlobSplit`.
 */
class GlobSplit {
  /**
   * @param {string} pattern The pattern.
   * @param {number} flags The flags.
   */
  constructor(pattern, flags) {
    this.pattern = pattern;
    this.unix = isUnixStyle(flags);
    this.flags = flags;
    this.noAbs = (flags & wc.NOABSOLUTE) !== 0;
    this.globstarlong = (flags & wc.GLOBSTARLONG) !== 0;
    this.globstar = this.globstarlong || (flags & GLOBSTAR) !== 0;
    this.follow = (flags & wc.FOLLOW) !== 0;
    this.matchbase = (flags & wc.MATCHBASE) !== 0;
    this.extmatchbase = (flags & wc.EXTMATCHBASE) !== 0;
    this.tilde = (flags & wc.GLOBTILDE) !== 0;
    this.badSequence = -1;
    if (isNegative(this.pattern, flags)) {
      this.pattern = this.pattern[0];
    }
    if ((flags & wc.NEGATE) !== 0) {
      this.flags = flags ^ wc.NEGATE;
    } else {
      this.flags = flags;
    }
    this.extend = (this.flags & EXTMATCH) !== 0;
    this.sep = "/";
    this.magicSymbols = wc.getMagicSymbols(this.pattern, this.unix, this.flags)[0];
  }

  /**
   * Check if a name contains magic characters.
   *
   * @param {string} name The name.
   * @returns {boolean} Whether it is magic.
   */
  isMagic(name) {
    for (const c of this.magicSymbols) {
      if (name.includes(c)) return true;
    }
    return false;
  }

  /**
   * Handle a character group.
   *
   * @param {wc.StringIter} i The iterator.
   */
  sequence(i) {
    let c = i.next();
    if (c === "!" || c === "^") c = i.next();
    if (c === "-" || c === "]") c = i.next();
    while (c !== "]" && c !== null) {
      if (c === "\\") {
        this.references(i, true);
      } else if (c === "/") {
        throw new wc.StopIteration();
      } else if (c === "[") {
        const m = i.match(wc.RE_POSIX);
        if (m !== null) {
          // The iterator advanced past the class.
        }
      }
      c = i.next();
    }
    if (c === null) throw new wc.StopIteration();
  }

  /**
   * Handle references.
   *
   * @param {wc.StringIter} i The iterator.
   * @param {boolean} [sequence] Whether inside a character group.
   */
  references(i, sequence = false) {
    const c = i.next();
    if (c === "\\") {
      if (sequence) throw new wc.PathNameException();
    } else if (c === "/") {
      if (sequence) throw new wc.PathNameException();
    }
  }

  /**
   * Parse an extended pattern list.
   *
   * @param {string} c The opening character.
   * @param {wc.StringIter} i The iterator.
   * @returns {boolean} Whether the list was parsed.
   */
  parseExtend(c, i) {
    const index = i.index;
    if (i.match(wc.RE_EXT_GROUP) === null) {
      i.rewind(i.index - index);
      return false;
    }
    const badSequence = this.badSequence;
    let success = true;
    try {
      let cur = c;
      while (cur !== ")") {
        cur = i.next();
        if (cur === null) throw new wc.StopIteration();
        if (!this.extend) throw new wc.StopIteration();
        if (wc.EXT_TYPES.includes(cur)) {
          if (this.parseExtend(cur, i)) continue;
        }
        if (cur === "\\") {
          try {
            this.references(i);
          } catch (e) {
            if (!(e instanceof wc.StopIteration)) throw e;
          }
        } else if (cur === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
          const index2 = i.index;
          try {
            this.sequence(i);
          } catch (e) {
            if (!(e instanceof wc.StopIteration)) throw e;
            this.badSequence = i.index;
            i.rewind(i.index - index2);
          }
        }
      }
    } catch (e) {
      if (!(e instanceof wc.StopIteration)) throw e;
      success = false;
      i.rewind(i.index - index);
      this.badSequence = badSequence;
      this.extend = false;
    }
    return success;
  }

  /**
   * Group patterns by literals and potential magic patterns, like `store`.
   *
   * @param {string} value The value.
   * @param {GlobPart[]} l The parts.
   * @param {boolean} dirOnly Whether the part is a directory part.
   */
  store(value, l, dirOnly) {
    if (l.length > 0 && value === "") return;
    const globstarlong = this.globstarlong && value === "***";
    const globstar = globstarlong || (this.globstar && value === "**");
    const magic = this.isMagic(value);
    let v;
    if (magic) {
      v = compilePart(value, this.flags);
    } else {
      v = value;
    }
    if (globstar && l.length > 0 && l[l.length - 1].isGlobstar) {
      l[l.length - 1] = new GlobPart(v, magic, globstar, globstarlong, dirOnly, false);
    } else {
      l.push(new GlobPart(v, magic, globstar, globstarlong, dirOnly, false));
    }
  }

  /**
   * Start parsing the pattern, like `split`.
   *
   * @returns {GlobPart[]} The parts.
   */
  split() {
    const splitIndex = [];
    const parts = [];
    let start = -1;
    const pattern = this.pattern;
    const i = new wc.StringIter(pattern);

    if (!this.unix && pattern.startsWith("/")) {
      parts.push(new GlobPart("/", false, false, false, true, true));
      start = 0;
      i.advance(1);
    } else if (this.unix && pattern.startsWith("/")) {
      parts.push(new GlobPart("/", false, false, false, true, true));
      start = 0;
      i.advance(1);
    }

    let c = i.next();
    while (c !== null) {
      if (this.extend && wc.EXT_TYPES.includes(c) && this.parseExtend(c, i)) {
        c = i.next();
        continue;
      }
      if (c === "\\") {
        const index = i.index;
        try {
          const value = this.references(i);
          if (value === "/") splitIndex.push([i.index - 2, 1]);
        } catch (e) {
          if (!(e instanceof wc.StopIteration)) throw e;
          i.rewind(i.index - index);
        }
      } else if (c === "/") {
        splitIndex.push([i.index - 1, 0]);
      } else if (c === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
        const index = i.index;
        try {
          this.sequence(i);
        } catch (e) {
          if (!(e instanceof wc.StopIteration)) throw e;
          this.badSequence = i.index;
          i.rewind(i.index - index);
        }
      }
      c = i.next();
    }

    for (const [split, offset] of splitIndex) {
      const value = pattern.slice(start + 1, split);
      this.store(value, parts, true);
      start = split + offset;
    }

    if (start < pattern.length) {
      const value = pattern.slice(start + 1);
      if (value) this.store(value, parts, false);
    }

    if (pattern.length === 0) {
      parts.push(new GlobPart(pattern, false, false, false, false, false));
    }

    if (
      (this.extmatchbase && !parts[0].isDrive && !parts[0].isGlobstar) ||
      (this.matchbase && parts.length === 1 && !parts[0].dirOnly)
    ) {
      const gstar = this.globstarlong && this.follow ? "***" : "**";
      const isGlobstarlong = this.globstarlong && this.follow;
      parts.unshift(new GlobPart(gstar, true, true, isGlobstarlong, true, false));
    }

    if (this.noAbs && parts.length > 0 && parts[0].isDrive) {
      throw new Error("The pattern must be a relative path pattern");
    }

    return parts;
  }
}

/** The cache of compiled part matchers. */
const partCache = new Map();

/**
 * Compile a glob part to a matcher, like `_wcparse._compile`.
 *
 * @param {string} pattern The part pattern.
 * @param {number} flags The flags.
 * @returns {object} The compiled pattern.
 */
function compilePart(pattern, flags) {
  const key = `${flags}:${pattern}`;
  let compiled = partCache.get(key);
  if (compiled === undefined) {
    const { compile: reCompile } = require("../py/regex.js");
    const source = new WcParse(pattern, flags & wc.FLAG_MASK).parse();
    compiled = reCompile(source, "s");
    partCache.set(key, compiled);
  }
  return compiled;
}

/**
 * A compiled pattern with the metadata wcmatch's `WcRegexp` tracks.
 */
class WcRegexp {
  /**
   * @param {object[]} positive The positive patterns.
   * @param {object[]} negative The negative patterns.
   */
  constructor(positive, negative) {
    this.positive = positive;
    this.negative = negative;
  }

  /**
   * Match a full path against the patterns.
   *
   * @param {string} filename The file name.
   * @returns {boolean} Whether it matches.
   */
  match(filename) {
    let matched = false;
    for (const p of this.positive) {
      if (p.fullmatch(filename)) {
        matched = true;
        break;
      }
    }
    if (!matched) return false;
    for (const n of this.negative) {
      if (n.fullmatch(filename)) return false;
    }
    return true;
  }
}

/**
 * Compile a list of patterns with excludes, like `compile_pattern`.
 *
 * @param {string|string[]} patterns The patterns.
 * @param {number} flags The flags.
 * @param {string|string[]|null} exclude The exclude patterns.
 * @returns {WcRegexp} The compiled matcher.
 */
function compilePatterns(patterns, flags, exclude = null) {
  const positive = [];
  const negative = [];
  let effectiveFlags = flags;
  if (exclude !== null) {
    effectiveFlags = noNegateFlags(flags);
    const sub = compilePatterns(exclude, effectiveFlags | DOTMATCH | wc.NO_GLOBSTAR_CAPTURE, null);
    negative.push(...sub.positive);
  }
  const seen = new Set();
  const pats = typeof patterns === "string" ? [patterns] : patterns;
  for (const pattern of pats) {
    for (const expanded of expand(pattern, effectiveFlags)) {
      if (!seen.has(expanded)) {
        seen.add(expanded);
        if (isNegative(expanded, effectiveFlags)) {
          negative.push(compilePart(expanded.slice(1), effectiveFlags | wc.NO_GLOBSTAR_CAPTURE | DOTMATCH));
        } else {
          positive.push(compilePart(expanded, effectiveFlags));
        }
      }
    }
  }
  return new WcRegexp(positive, negative);
}

/**
 * A glob walker, mirroring wcmatch's `Glob`.
 */
class Glob {
  /**
   * @param {string|string[]} pattern The patterns.
   * @param {object} [options] The options.
   * @param {number} [options.flags] The flags.
   * @param {string} [options.rootDir] The root directory.
   * @param {string|string[]|null} [options.exclude] The exclude patterns.
   */
  constructor(pattern, { flags = 0, rootDir = null, exclude = null } = {}) {
    const pats = typeof pattern === "string" ? [pattern] : pattern;
    const epats = exclude === null || exclude === undefined ? null : typeof exclude === "string" ? [exclude] : exclude;

    let effectiveFlags = flags;
    if (epats !== null) {
      effectiveFlags = noNegateFlags(effectiveFlags);
    }
    this.pattern = [];
    if (!Array.isArray(pats) || pats.length === 0) return;
    this.npatterns = [];
    this.seen = new Set();
    this.nounique = (effectiveFlags & NOUNIQUE) !== 0;
    this.mark = false;
    this.scandotdir = false;
    this.negateall = (effectiveFlags & wc.NEGATEALL) !== 0;
    this.nodir = (effectiveFlags & wc.NODIR) !== 0;
    this.flags = flagTransform(effectiveFlags | REALPATH);
    this.negateFlags = this.flags | DOTMATCH | wc.NO_GLOBSTAR_CAPTURE;
    if (!this.scandotdir && (this.flags & NODOTDIR) === 0) {
      this.flags |= NODOTDIR;
    }
    this.dot = (this.flags & DOTMATCH) !== 0;
    this.unix = (this.flags & wc.FORCEWIN) === 0;
    this.globstarlong = (this.flags & wc.GLOBSTARLONG) !== 0;
    this.globstar = this.globstarlong || (this.flags & GLOBSTAR) !== 0;
    this.followLinks = (this.flags & wc.FOLLOW) !== 0 && !this.globstarlong;
    this.braces = (this.flags & wc.BRACE) !== 0;
    this.matchbase = (this.flags & wc.MATCHBASE) !== 0;
    this.caseSensitive = getCase(this.flags);
    this.current = ".";
    this.specials = [".", ".."];
    this.empty = "";
    this.stars = "**";
    this.sep = "/";
    this.rootDir = rootDir === null || rootDir === undefined ? this.current : rootDir;
    this.isAbsPattern = false;
    this.nouniqueSetFalse = false;

    this.parsePatterns(pats);
    if (epats !== null) {
      this.parsePatterns(epats, true);
    }
    if (this.nodir) {
      const { compile: reCompile } = require("../py/regex.js");
      this.npatterns.push(reCompile("^(?:.*?(?:/\\.{1,2}/*|/)|\\.{1,2}/*)$", ""));
    }
  }

  /**
   * Parse the patterns into the include and exclude lists, like `_parse_patterns`.
   *
   * @param {string[]} patterns The patterns.
   * @param {boolean} [forceNegate] Whether the patterns are excludes.
   */
  parsePatterns(patterns, forceNegate = false) {
    const seen = new Set();
    for (const p of patterns) {
      for (const expanded of expand(p, this.flags)) {
        const isNeg = forceNegate || isNegative(expanded, this.flags);
        if (!this.nounique || isNeg) {
          if (seen.has(expanded)) continue;
          seen.add(expanded);
        }
        const piece = isNeg && !forceNegate ? expanded.slice(1) : expanded;
        if (isNeg) {
          this.npatterns.push(compilePart(piece, this.negateFlags));
        } else {
          this.pattern.push(new GlobSplit(piece, this.flags).split());
        }
      }
    }

    if (this.pattern.length === 0 && this.npatterns.length > 0) {
      if (this.negateall) {
        this.pattern.push(new GlobSplit(this.stars, this.flags | GLOBSTAR).split());
      }
    }

    if (
      !forceNegate &&
      this.pattern.length <= 1 &&
      (this.flags & NODOTDIR) === 0 &&
      !this.nounique
    ) {
      this.nounique = true;
    }
  }

  /**
   * Check if a file is hidden.
   *
   * @param {string} name The name.
   * @returns {boolean} Whether it is hidden.
   */
  isHidden(name) {
    return !this.dot && name.slice(0, 1) === this.specials[0];
  }

  /**
   * Check whether the name is the current directory.
   *
   * @param {string} name The name.
   * @returns {boolean} Whether it is `.`.
   */
  isThis(name) {
    return name === this.specials[0] || name === this.sep;
  }

  /**
   * Check whether the name is the parent directory.
   *
   * @param {string} name The name.
   * @returns {boolean} Whether it is `..`.
   */
  isParent(name) {
    return name === this.specials[1];
  }

  /**
   * Check if a file should be excluded, like `_match_excluded`.
   *
   * @param {string} filename The file name.
   * @param {boolean} isDir Whether it is a directory.
   * @returns {boolean} Whether it is excluded.
   */
  matchExcluded(filename, isDir) {
    let name = filename;
    if (isDir && !name.endsWith(this.sep)) name += this.sep;
    for (const pattern of this.npatterns) {
      if (pattern.fullmatch(name)) return true;
    }
    return false;
  }

  /**
   * Check if a file is excluded.
   *
   * @param {string} path The path.
   * @param {boolean} isDir Whether it is a directory.
   * @returns {boolean} Whether it is excluded.
   */
  isExcluded(path, isDir) {
    return this.npatterns.length > 0 && this.matchExcluded(path, isDir);
  }

  /**
   * Match two names literally.
   *
   * @param {string} a The first name.
   * @param {string} b The second name.
   * @returns {boolean} Whether they match.
   */
  matchLiteral(a, b) {
    return this.caseSensitive ? a === b : a.toLowerCase() === b;
  }

  /**
   * Get the matcher for a target, like `_get_matcher`.
   *
   * @param {string|object|null} target The target.
   * @returns {Function|null} The matcher.
   */
  getMatcher(target) {
    if (target === null || target === undefined) return null;
    if (typeof target === "string") {
      const match = this.caseSensitive ? target : target.toLowerCase();
      return (name) => this.matchLiteral(name, match);
    }
    return (name) => target.match(name) !== null;
  }

  /**
   * Check whether a file exists without following links.
   *
   * @param {string} path The path.
   * @returns {boolean} Whether it exists.
   */
  lexists(path) {
    try {
      fs.lstatSync(this.prependBase(path));
      return true;
    } catch {
      return false;
    }
  }

  /**
   * Join the path to the base if the pattern is not absolute.
   *
   * @param {string} path The path.
   * @returns {string} The full path.
   */
  prependBase(path) {
    if (this.isAbsPattern) return path;
    return this.rootDir === "." ? path : pathModuleJoin(this.rootDir, path);
  }

  /**
   * Iterate a directory, like `_iter`.
   *
   * @param {string|null} curdir The current directory.
   * @param {boolean} dirOnly Whether only directories are returned.
   * @param {boolean} deep Whether it is a deep search.
   * @returns {Array<[string, boolean, boolean, boolean]>} The entries.
   */
  iter(curdir, dirOnly, deep) {
    const results = [];
    try {
      const scandirPath = this.isAbsPattern && curdir ? curdir : curdir ? joinPath(this.rootDir, curdir) : this.rootDir;
      for (const special of this.specials) {
        results.push([special, true, true, false]);
      }
      let dir = null;
      try {
        dir = fs.opendirSync(scandirPath);
      } catch {
        return results;
      }
      try {
        let f = dir.readSync();
        while (f !== null) {
          try {
            const hidden = this.isHidden(f.name);
            let isDir = false;
            let isLink = false;
            const full = joinPath(scandirPath, f.name);
            const lstat = fs.lstatSync(full);
            isLink = lstat.isSymbolicLink();
            if (isLink) {
              try {
                const stat = fs.statSync(full);
                isDir = stat.isDirectory();
              } catch {
                isDir = false;
              }
            } else {
              isDir = lstat.isDirectory();
            }
            if (!dirOnly || isDir) {
              results.push([f.name, isDir, hidden, isLink]);
            }
          } catch {
            // Ignore entries we cannot inspect.
          }
          f = dir.readSync();
        }
      } finally {
        dir.closeSync();
      }
    } catch {
      // Ignore directories we cannot read.
    }
    return results;
  }

  /**
   * Recursive directory glob, like `_glob_dir`.
   *
   * @param {string} curdir The current directory.
   * @param {Function|null} matcher The matcher.
   * @param {boolean} [dirOnly] Whether only directories match.
   * @param {boolean} [deep] Whether it is a deep search.
   * @param {boolean} [globstarFollow] Whether globstar follows links.
   * @returns {Array<[string, boolean]>} The matches.
   */
  globDir(curdir, matcher, dirOnly = false, deep = false, globstarFollow = false) {
    const results = [];
    const files = this.iter(curdir, dirOnly, deep);
    for (const [file, isDir, hidden, isLink] of files) {
      if (this.isThis(file) || this.isParent(file)) {
        if (matcher !== null && matcher(file)) {
          results.push([joinPath(curdir, file), true]);
        }
        continue;
      }
      const path2 = joinPath(curdir, file);
      if ((matcher === null && !hidden) || (matcher && matcher(file))) {
        results.push([path2, isDir]);
      }
      const follow = !isLink || this.followLinks || globstarFollow;
      if (deep && !hidden && isDir && follow) {
        results.push(...this.globDir(path2, matcher, dirOnly, deep, globstarFollow));
      }
    }
    return results;
  }

  /**
   * Handle glob flow, like `_glob`.
   *
   * @param {string} curdir The current directory.
   * @param {GlobPart} part The current part.
   * @param {GlobPart[]} rest The remaining parts.
   * @returns {Array<[string, boolean]>} The matches.
   */
  globPart(curdir, part, rest) {
    const results = [];
    const isMagic = part.isMagic;
    let dirOnly = part.dirOnly;
    let target = part.pattern;
    const isGlobstar = part.isGlobstar;
    const isGlobstarlong = part.isGlobstarlong;

    if (isMagic && isGlobstar) {
      let this2 = rest.length > 0 ? rest.shift() : null;
      const globstarEnd = this2 === null;
      if (this2) {
        dirOnly = this2.dirOnly;
        target = this2.pattern;
      }
      if (globstarEnd) {
        target = null;
      }
      const this3 = rest.length > 0 ? rest.shift() : null;
      const matcher = this.getMatcher(target);

      if (globstarEnd && curdir) {
        results.push([joinPath(curdir, this.empty), true]);
      }

      for (const [path2, isDir] of this.globDir(curdir, matcher, dirOnly, true, isGlobstarlong)) {
        if (this3) {
          results.push(...this.globPart(path2, this3, [...rest]));
        } else {
          results.push([path2, isDir]);
        }
      }
    } else if (!dirOnly) {
      const matcher = this.getMatcher(target);
      results.push(...this.globDir(curdir, matcher));
    } else {
      const this2 = rest.length > 0 ? rest.shift() : null;
      const matcher = this.getMatcher(target);
      for (const [path2, isDir] of this.globDir(curdir, matcher, true)) {
        if (this2) {
          results.push(...this.globPart(path2, this2, [...rest]));
        } else {
          results.push([path2, isDir]);
        }
      }
    }
    return results;
  }

  /**
   * Get the starting location, like `_get_starting_paths`.
   *
   * @param {string} curdir The current directory.
   * @param {boolean} dirOnly Whether only directories.
   * @returns {Array<[string, boolean]>} The starting paths.
   */
  getStartingPaths(curdir, dirOnly) {
    if (!this.isAbsPattern && !this.isParent(curdir) && !this.isThis(curdir)) {
      const results = [];
      const matcher = this.getMatcher(curdir);
      const files = this.iter(null, dirOnly, false);
      for (const [file, isDir] of files) {
        if (!this.isThis(file) && !this.isParent(file) && (matcher === null || matcher(file))) {
          results.push([file, isDir]);
        }
      }
      return results;
    }
    return [[curdir, true]];
  }

  /**
   * Test if a path is unique, like `_is_unique`.
   *
   * @param {string} path The path.
   * @returns {boolean} Whether it is unique.
   */
  isUnique(path) {
    if (this.nounique) return true;
    if (!this.seen.has(path)) {
      this.seen.add(path);
      return true;
    }
    return false;
  }

  /**
   * Format a path, like `_format_path`.
   *
   * @param {string} path The path.
   * @param {boolean} isDir Whether it is a directory.
   * @param {boolean} dirOnly Whether the pattern ends with a slash.
   * @returns {string[]} The formatted paths.
   */
  formatPath(path, isDir, dirOnly) {
    const out = dirOnly ? joinPath(path, this.empty) : path;
    if (this.isUnique(out)) return [out];
    return [];
  }

  /**
   * Start the glob iterator, like `glob`.
   *
   * @returns {string[]} The matches.
   */
  glob() {
    const results = [];
    for (const pattern of this.pattern) {
      let curdir = this.current;
      const dirOnly = pattern.length > 0 ? pattern[pattern.length - 1].dirOnly : false;
      this.isAbsPattern = pattern.length > 0 ? pattern[0].isDrive : false;

      if (pattern.length === 0) continue;

      if (!pattern[0].isMagic) {
        const thisPart = pattern[0];
        curdir = thisPart.pattern;
        if (!curdir || (this.isAbsPattern && !this.lexists(this.prependBase(curdir)))) {
          continue;
        }
        const results2 = this.getStartingPaths(curdir, dirOnly);
        if (results2.length === 0) continue;

        if (thisPart.dirOnly) {
          for (const [start, isDir] of results2) {
            const rest = pattern.slice(1);
            if (rest.length > 0) {
              const next = rest.shift();
              for (const [match, isDir2] of this.globPart(start, next, rest)) {
                if (!this.isExcluded(match, isDir2)) {
                  results.push(...this.formatPath(match, isDir2, dirOnly));
                }
              }
            } else if (!this.isExcluded(start, isDir)) {
              results.push(...this.formatPath(start, isDir, dirOnly));
            }
          }
        } else {
          for (const [match, isDir] of results2) {
            if (this.lexists(match) && !this.isExcluded(match, isDir)) {
              results.push(...this.formatPath(match, isDir, dirOnly));
            }
          }
        }
      } else {
        const rest = [...pattern];
        const first = rest.shift();
        const start = curdir === this.current ? this.empty : curdir;
        for (const [match, isDir] of this.globPart(start, first, rest)) {
          if (!this.isExcluded(match, isDir)) {
            results.push(...this.formatPath(match, isDir, dirOnly));
          }
        }
      }
    }
    return results;
  }
}

/**
 * Join two path components like `os.path.join`.
 *
 * @param {string} a The first component.
 * @param {string} b The second component.
 * @returns {string} The joined path.
 */
function joinPath(a, b) {
  if (a === "") return b;
  if (a.endsWith("/")) return `${a}${b}`;
  return `${a}/${b}`;
}

/**
 * Join the root directory to a path, like `os.path.join`.
 *
 * @param {string} root The root.
 * @param {string} p The path.
 * @returns {string} The joined path.
 */
function pathModuleJoin(root, p) {
  return path.join(root, p);
}

/**
 * Glob, like `wcmatch.glob.glob`.
 *
 * @param {string|string[]} patterns The patterns.
 * @param {object} [options] The options.
 * @param {number} [options.flags] The flags.
 * @param {string} [options.rootDir] The root directory.
 * @param {string|string[]|null} [options.exclude] The exclude patterns.
 * @returns {string[]} The matches.
 */
function glob(patterns, { flags = 0, rootDir = null, exclude = null } = {}) {
  return new Glob(patterns, { flags, rootDir, exclude }).glob();
}

/**
 * Escape a pattern, like `wcmatch.glob.escape` for Unix paths.
 *
 * @param {string} pattern The pattern.
 * @returns {string} The escaped pattern.
 */
function escape(pattern) {
  return escapePattern(pattern);
}

module.exports = {
  Glob,
  GlobSplit,
  compilePatterns,
  escape,
  glob,
  flagTransform,
};
