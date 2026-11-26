/**
 * `java.nio.file.Paths` and `sun.nio.fs.UnixPath` on the default (file) provider.
 *
 * A path is a byte sequence, as it is on the JVM: a string is normalized (dropping
 * duplicate and trailing slashes) and encoded with the jnu encoding (UTF-8), while
 * a URI's raw path is percent decoded byte by byte. `toString()` decodes those
 * bytes again, so bytes that are not valid UTF-8 show up as U+FFFD.
 */

import { decodeReplacing, encodeOrNull } from "./charset.js";
import {
  FileSystemNotFoundException,
  IllegalArgumentException,
  InvalidPathException,
} from "./exceptions.js";

const SLASH = 0x2f;

/** A path on the default file system. */
export class UnixPath {
  constructor(bytes) {
    this.bytes = bytes;
  }

  isAbsolute() {
    return this.bytes.length > 0 && this.bytes[0] === SLASH;
  }

  /**
   * The bytes a system call receives, as `getByteArrayForSysCalls` builds them:
   * an empty path reads the current directory, and because the bytes become a C
   * string they stop at the first NUL, which a URI escape can introduce.
   */
  forSysCalls() {
    if (this.bytes.length === 0) {
      return Buffer.from(".");
    }
    const nul = this.bytes.indexOf(0);
    return nul < 0 ? this.bytes : this.bytes.subarray(0, nul);
  }

  toString() {
    return decodeReplacing(this.bytes);
  }
}

function checkNotNul(input, c) {
  if (c === 0) {
    throw new InvalidPathException(input, "Nul character not allowed");
  }
}

/** `UnixPath.normalize(input, len, off)`. */
function normalize(input, len, off) {
  if (len === 0) {
    return input;
  }
  let n = len;
  while (n > 0 && input.charCodeAt(n - 1) === SLASH) {
    n--;
  }
  if (n === 0) {
    return "/";
  }
  let out = off > 0 ? input.slice(0, off) : "";
  let prevChar = 0;
  for (let i = off; i < n; i++) {
    const c = input.charCodeAt(i);
    if (c === SLASH && prevChar === SLASH) {
      continue;
    }
    checkNotNul(input, c);
    out += input.charAt(i);
    prevChar = c;
  }
  return out;
}

/** `UnixPath.normalizeAndCheck(input)`. */
function normalizeAndCheck(input) {
  const n = input.length;
  let prevChar = 0;
  for (let i = 0; i < n; i++) {
    const c = input.charCodeAt(i);
    if (c === SLASH && prevChar === SLASH) {
      return normalize(input, n, i - 1);
    }
    checkNotNul(input, c);
    prevChar = c;
  }
  return prevChar === SLASH ? normalize(input, n, n - 1) : input;
}

/** `Paths.get(String)`. */
export function pathsGet(input) {
  const normalized = normalizeAndCheck(input);
  const bytes = encodeOrNull(normalized);
  if (bytes === null) {
    throw new InvalidPathException(
      normalized,
      "Malformed input or input contains unmappable characters",
    );
  }
  return new UnixPath(bytes);
}

const hexValue = (c) => {
  if (c >= "0" && c <= "9") return c.charCodeAt(0) - 0x30;
  if (c >= "a" && c <= "f") return c.charCodeAt(0) - 0x61 + 10;
  return c.charCodeAt(0) - 0x41 + 10;
};

/** `sun.nio.fs.UnixUriUtils.fromUri(URI)`. */
function fromUri(uri) {
  if (!uri.isAbsolute()) {
    throw new IllegalArgumentException("URI is not absolute");
  }
  if (uri.isOpaque()) {
    throw new IllegalArgumentException("URI is not hierarchical");
  }
  const scheme = uri.getScheme();
  if (scheme === null || scheme.toLowerCase() !== "file") {
    throw new IllegalArgumentException('URI scheme is not "file"');
  }
  if (uri.getRawAuthority() !== null) {
    throw new IllegalArgumentException("URI has an authority component");
  }
  if (uri.getRawFragment() !== null) {
    throw new IllegalArgumentException("URI has a fragment component");
  }
  if (uri.getRawQuery() !== null) {
    throw new IllegalArgumentException("URI has a query component");
  }

  const p = uri.getRawPath();
  let len = p.length;
  if (len === 0) {
    throw new IllegalArgumentException("URI path component is empty");
  }
  if (len > 1 && p.endsWith("/")) {
    // "/foo/" --> "/foo", but "/" --> "/"
    len--;
  }

  const result = [];
  let pos = 0;
  while (pos < len) {
    const c = p.charAt(pos++);
    let b;
    if (c === "%") {
      const c1 = p.charAt(pos++);
      const c2 = p.charAt(pos++);
      b = ((hexValue(c1) << 4) | hexValue(c2)) & 0xff;
      if (b === 0) {
        throw new IllegalArgumentException("Nul character not allowed");
      }
    } else {
      b = c.charCodeAt(0) & 0xff;
    }
    result.push(b);
  }

  return new UnixPath(Buffer.from(result));
}

/** `Paths.get(URI)`, with only the default provider installed. */
export function pathsGetUri(uri) {
  const scheme = uri.getScheme();
  if (scheme === null) {
    throw new IllegalArgumentException("Missing scheme");
  }
  if (scheme.toLowerCase() === "file") {
    return fromUri(uri);
  }
  throw new FileSystemNotFoundException(`Provider "${scheme}" not installed`);
}
