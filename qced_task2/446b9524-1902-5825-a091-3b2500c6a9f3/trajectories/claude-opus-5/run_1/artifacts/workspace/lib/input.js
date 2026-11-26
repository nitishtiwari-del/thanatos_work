'use strict';

const fs = require('node:fs');
const path = require('node:path');

const { AttributeError, PythonError } = require('./errors');
const pyxml = require('./pyxml');

const URL_SCHEMES = ['http://', 'https://', 'file://', 'ftp://', 'ftps://'];

const USER_AGENT =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64)         AppleWebKit/537.36 ' +
  '(KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.36';
const ACCEPT =
  'text/html,        application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8';

/** Raised by parserError(): report the problem and stop with status 0. */
class ParserExit extends Error {
  constructor(message) {
    super(message);
  }
}

function parserError(errmsg) {
  throw new ParserExit(errmsg);
}

/** Read a file the way Python's text mode open() does. */
function readTextFile(file) {
  return fs.readFileSync(file, 'utf8').replace(/\r\n?/g, '\n');
}

/** base64.b64decode(), which ignores characters outside the alphabet. */
function decodeBase64(data) {
  const cleaned = data.replace(/[^A-Za-z0-9+/=]/g, '');
  const dataChars = cleaned.replace(/=+$/, '');
  if (dataChars.length % 4 === 1) {
    throw new PythonError(
      'binascii.Error',
      `Invalid base64-encoded string: number of data characters (${dataChars.length}) ` +
        'cannot be 1 more than a multiple of 4'
    );
  }
  if (cleaned.length % 4 !== 0) {
    throw new PythonError('binascii.Error', 'Incorrect padding');
  }
  return Buffer.from(cleaned, 'base64');
}

/** urllib's unquote(): decode percent escapes, leaving invalid ones alone. */
function unquote(text) {
  return text.replace(/(?:%[0-9A-Fa-f]{2})+/g, (escaped) => {
    try {
      return decodeURIComponent(escaped);
    } catch {
      return escaped;
    }
  });
}

const GLOB_MAGIC = /[*?[]/;

function globToRegExp(pattern) {
  let source = '';
  for (let i = 0; i < pattern.length; i += 1) {
    const char = pattern[i];
    if (char === '*') {
      source += '[\\s\\S]*';
    } else if (char === '?') {
      source += '[\\s\\S]';
    } else if (char === '[') {
      const end = pattern.indexOf(']', i + 1);
      if (end === -1) {
        source += '\\[';
      } else {
        let set = pattern.slice(i + 1, end).replace(/\\/g, '\\\\');
        i = end;
        if (set.startsWith('!')) {
          set = '^' + set.slice(1);
        }
        source += `[${set}]`;
      }
    } else {
      source += char.replace(/[.*+?^${}()|[\]\\]/, '\\$&');
    }
  }
  return new RegExp(`^(?:${source})$`, 'su');
}

/**
 * The names in a directory in the order the filesystem returns them, which
 * is the order Python's glob reports its matches in. Unlike readdir(), which
 * sorts, opendir() keeps that order.
 */
function listDirectory(directory, dirOnly) {
  let dir;
  try {
    dir = fs.opendirSync(directory);
  } catch {
    return [];
  }
  const names = [];
  try {
    for (let entry = dir.readSync(); entry !== null; entry = dir.readSync()) {
      const isDir =
        entry.isDirectory() ||
        (entry.isSymbolicLink() && isDirectory(path.join(directory, entry.name)));
      if (!dirOnly || isDir) {
        names.push(entry.name);
      }
    }
  } finally {
    dir.closeSync();
  }
  return names;
}

function isDirectory(target) {
  try {
    return fs.statSync(target).isDirectory();
  } catch {
    return false;
  }
}

function exists(target) {
  return fs.existsSync(target);
}

/**
 * glob.glob() for an absolute pattern: no recursion into subdirectories,
 * hidden names only matched by a pattern that starts with a dot, and results
 * in directory order rather than sorted.
 */
function glob(pattern) {
  const expand = (pathname, dirOnly) => {
    const dirname = path.dirname(pathname);
    const basename = path.basename(pathname);
    if (!GLOB_MAGIC.test(pathname)) {
      return exists(pathname) ? [pathname] : [];
    }
    const directories =
      dirname !== pathname && GLOB_MAGIC.test(dirname) ? expand(dirname, true) : [dirname];
    const matches = [];
    for (const directory of directories) {
      if (!GLOB_MAGIC.test(basename)) {
        const candidate = path.join(directory, basename);
        if (exists(candidate)) {
          matches.push(candidate);
        }
        continue;
      }
      const regex = globToRegExp(basename);
      for (const name of listDirectory(directory, dirOnly)) {
        if (name.startsWith('.') && !basename.startsWith('.')) {
          continue;
        }
        if (regex.test(name)) {
          matches.push(path.join(directory, name));
        }
      }
    }
    return matches;
  };

  return expand(pattern, false);
}

/** Turn a file:// URL into a filesystem path, decoding percent escapes. */
function fileUrlToPath(url) {
  const withoutScheme = url.slice('file://'.length);
  const hostEnd = withoutScheme.indexOf('/');
  const pathname = hostEnd === -1 ? '' : withoutScheme.slice(hostEnd);
  return unquote(pathname);
}

/**
 * Turn the -i value into the list of inputs to scan: URLs to request, or,
 * for a Burp export, the JavaScript and URL of every saved item.
 */
function parserInput(input, args) {
  // Method 1 - URL
  if (URL_SCHEMES.some((scheme) => input.startsWith(scheme))) {
    return [input];
  }

  // Method 2 - URL Inspector Firefox
  if (input.startsWith('view-source:')) {
    return [input.slice(12)];
  }

  // Method 3 - Burp file
  if (args.burp) {
    const jsfiles = [];
    const items = pyxml.fromString(readTextFile(args.input));
    for (const item of items) {
      const response = item.find('response');
      const url = item.find('url');
      if (response === null || url === null) {
        throw new AttributeError("'NoneType' object has no attribute 'text'");
      }
      if (response.text === null) {
        throw new PythonError(
          'TypeError',
          "argument should be a bytes-like object or ASCII string, not 'NoneType'"
        );
      }
      jsfiles.push({ js: decodeBase64(response.text).toString('utf8'), url: url.text });
    }
    return jsfiles;
  }

  // Method 4 - Folder with a wildcard
  if (input.includes('*')) {
    const filePaths = glob(path.resolve(input))
      .filter((match) => !isDirectory(match))
      .map((match) => `file://${match}`);
    if (filePaths.length === 0) {
      // the run of spaces comes from the line continuation in the original
      parserError('Input with wildcard does         not match any files.');
    }
    return filePaths;
  }

  // Method 5 - Local file
  if (!exists(input)) {
    parserError('file could not be found (maybe you forgot to add http/https).');
  }
  return [`file://${path.resolve(input)}`];
}

/**
 * Fetch a URL, or read it from disk for file:// input. Schemes other than
 * http, https and file are reported the way urlopen reports them.
 */
async function sendRequest(url, args) {
  if (url.startsWith('file://')) {
    return fs.readFileSync(fileUrlToPath(url)).toString('utf8');
  }
  if (!url.startsWith('http://') && !url.startsWith('https://')) {
    throw new Error(`unknown url type: '${url}'`);
  }

  // Compressed responses are decoded by the fetch implementation
  const response = await fetch(url, {
    headers: {
      'User-Agent': USER_AGENT,
      Accept: ACCEPT,
      'Accept-Language': 'en-US,en;q=0.8',
      Cookie: args.cookies,
    },
    signal: AbortSignal.timeout(args.timeout * 1000),
  });
  if (!response.ok) {
    throw new Error(`HTTP Error ${response.status}: ${response.statusText}`);
  }
  return response.text();
}

module.exports = { ParserExit, parserError, parserInput, sendRequest };
