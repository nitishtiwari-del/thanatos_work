/**
 * `java.net.URI`'s parser and the JDK's file-system handling of a URI, as used
 * by the original's `DotenvReader`:
 *
 *   Path path = (lowerLocation.startsWith("file:")
 *                || lowerLocation.startsWith("android.resource:")
 *                || lowerLocation.startsWith("jimfs:"))
 *       ? Paths.get(URI.create(location))
 *       : Paths.get(location);
 *
 * `URI.create` throws `IllegalArgumentException` whose message is the
 * `URISyntaxException` message: the reason, then the index (when one is known),
 * then the input. `Paths.get(URI)` routes a `file` URI to the default file
 * system provider, and any other scheme to `FileSystemNotFoundException`, since
 * only the default provider is installed.
 */

import {
  IllegalArgumentException,
  FileSystemNotFoundException,
} from "./jdk-exceptions.js";
import { getPath } from "./jdk-path.js";
import { decodeUtf8Replacing } from "./jdk-utf8.js";

// The RFC 2396 character classes that java.net.URI's masks implement. They are
// ASCII only: every other character is illegal in every component.
const isAlpha = (c) => (c >= 0x41 && c <= 0x5a) || (c >= 0x61 && c <= 0x7a);
const isDigit = (c) => c >= 0x30 && c <= 0x39;
const isAlnum = (c) => isAlpha(c) || isDigit(c);
const isHexDigit = (c) =>
  isDigit(c) || (c >= 0x41 && c <= 0x46) || (c >= 0x61 && c <= 0x66);
const inSet = (chars, c) => chars.indexOf(String.fromCharCode(c)) >= 0;

/** mark = "-" | "_" | "." | "!" | "~" | "*" | "'" | "(" | ")" */
const isMark = (c) => inSet("-_.!~*'()", c);

/** reserved = ";" | "/" | "?" | ":" | "@" | "&" | "=" | "+" | "$" | "," */
const isReserved = (c) => inSet(";/?:@&=+$,", c);

/** uric = reserved | unreserved | escaped */
const isUric = (c) => isAlnum(c) || isMark(c) || isReserved(c) || c === 0x25;

/** pchar = unreserved | escaped | ":" | "@" | "&" | "=" | "+" | "$" | "," */
const isPchar = (c) => isAlnum(c) || isMark(c) || inSet(":@&=+$,", c) || c === 0x25;

/** reg_name = 1*( unreserved | escaped | "$" | "," | ";" | ":" | "@" | "&" | "=" | "+" ) */
const isRegNameChar = (c) => isAlnum(c) || isMark(c) || inSet("$,;:@&=+", c) || c === 0x25;

/** userinfo = *( unreserved | escaped | ";" | ":" | "&" | "=" | "+" | "$" | "," ) */
const isUserinfoChar = (c) => isAlnum(c) || isMark(c) || inSet(";:&=+$,", c) || c === 0x25;

/** hostname characters: alphanumerics, "-" and "." */
const isHostnameChar = (c) => isAlnum(c) || c === 0x2d || c === 0x2e;

/** scheme characters: alpha | digit | "+" | "-" | "." */
const isSchemeChar = (c) => isAlnum(c) || c === 0x2b || c === 0x2d || c === 0x2e;

/**
 * A parsed URI, holding the components the way `java.net.URI` exposes them. The
 * path is kept in its raw form, and decoded the way `getPath()` does.
 */
class Uri {
  constructor() {
    this.scheme = null;
    this.schemeSpecificPart = null;
    this.authority = null;
    this.userInfo = null;
    this.host = null;
    this.port = -1;
    this.rawPath = null;
    this.query = null;
    this.fragment = null;
  }

  /** `URI.isOpaque()`: a scheme is present and the ssp does not begin with "/". */
  isOpaque() {
    return this.scheme !== null && !this.schemeSpecificPart.startsWith("/");
  }
}

/** The internal `URISyntaxException`. */
class UriSyntaxError extends Error {
  constructor(reason, index) {
    super(reason);
    this.reason = reason;
    this.index = index;
  }
}

function fail(reason, index) {
  throw new UriSyntaxError(reason, index);
}

/**
 * `URISyntaxException.getMessage()`: the reason, the index (when one is known)
 * and the input.
 */
function uriSyntaxMessage(reason, index, input) {
  let out = reason;
  if (index > -1) out += " at index " + index;
  if (input != null) out += ": " + input;
  return out;
}

/**
 * `URI.create(String)`: parses the URI, or throws the `IllegalArgumentException`
 * that the JDK throws for it, with the `URISyntaxException`'s message.
 *
 * @param {string} s
 * @returns {Uri}
 * @throws {IllegalArgumentException}
 */
export function createUri(s) {
  try {
    return parse(s);
  } catch (e) {
    if (e instanceof UriSyntaxError) {
      throw new IllegalArgumentException(uriSyntaxMessage(e.reason, e.index, s));
    }
    throw e;
  }
}

/**
 * `java.net.URI`'s `Parser.parse`: components are validated in the order the
 * JDK scans them, so that a string with several defects reports the first one
 * the JDK would report.
 *
 * @param {string} s
 * @returns {Uri}
 */
function parse(s) {
  const uri = new Uri();
  const n = s.length;

  // Parse scheme, if any
  //
  //     scheme = alpha *( alpha | digit | "+" | "-" | "." )
  //
  let p = 0;
  let ssp = 0;
  if (n > 0 && isAlpha(s.charCodeAt(0))) {
    p = 1;
    while (p < n && isSchemeChar(s.charCodeAt(p))) p++;
    if (p < n && s.charCodeAt(p) === 0x3a) {
      uri.scheme = s.substring(0, p);
      p++;
      ssp = p;
    } else {
      p = 0;
    }
  }

  // Find the fragment, if any, and the query, if any
  const fragmentStart = indexOf(s, ssp, n, 0x23);
  const fragmentEnd = fragmentStart < 0 ? n : fragmentStart;
  const queryStart = indexOf(s, ssp, fragmentEnd, 0x3f);
  const queryEnd = queryStart < 0 ? fragmentEnd : queryStart;

  if (uri.scheme !== null && !at(s, ssp, "/")) {
    // An opaque URI: the scheme-specific part is an opaque part, whose first
    // character is any uric but "/" (checked by the opaque test above). The
    // path, the query and the user information are undefined; the fragment is.
    uri.schemeSpecificPart = s.substring(ssp, fragmentEnd);
    checkComponent(s, ssp, fragmentEnd, "opaque part", isUric);
    if (fragmentStart >= 0) {
      uri.fragment = checkComponent(s, fragmentStart + 1, n, "fragment", isUric);
    }
    return uri;
  }

  uri.schemeSpecificPart = s.substring(ssp, fragmentEnd);

  // Parse authority, if any
  let pathStart = ssp;
  if (at(s, ssp, "//")) {
    p = ssp + 2;
    let q = p;
    while (q < queryEnd && s[q] !== "/" && s[q] !== "?" && s[q] !== "#") q++;
    if (q > p) {
      uri.authority = s.substring(p, q);
      parseAuthority(uri.authority, p, uri);
    }
    pathStart = q;
  }

  // Parse path, if any
  if (pathStart < queryEnd) {
    uri.rawPath = s.substring(pathStart, queryEnd);
    checkComponent(s, pathStart, queryEnd, "path", (c) => isPchar(c) || c === 0x3b || c === 0x2f);
  } else if (uri.authority !== null) {
    uri.rawPath = "";
  }

  // Parse query, if any
  if (queryStart >= 0) {
    uri.query = checkComponent(s, queryStart + 1, fragmentEnd, "query", isUric);
  }

  // Parse fragment, if any
  if (fragmentStart >= 0) {
    uri.fragment = checkComponent(s, fragmentStart + 1, n, "fragment", isUric);
  }

  return uri;
}

/** The index of `c` in `s` within `[from, to)`, or -1. */
function indexOf(s, from, to, c) {
  for (let i = from; i < to; i++) {
    if (s.charCodeAt(i) === c) return i;
  }
  return -1;
}

/** Does `s` begin with `prefix` at `pos`? */
function at(s, pos, prefix) {
  if (pos + prefix.length > s.length) return false;
  for (let i = 0; i < prefix.length; i++) {
    if (s.charCodeAt(pos + i) !== prefix.charCodeAt(i)) return false;
  }
  return true;
}

/**
 * Checks the characters of `s` in `[start, end)` and every escape pair in it,
 * the way the JDK's `checkChars` and `checkHex` do, and returns the substring.
 */
function checkComponent(s, start, end, what, isLegal) {
  for (let i = start; i < end; i++) {
    const c = s.charCodeAt(i);
    if (c === 0x25) {
      if (i + 2 >= end || !isHexDigit(s.charCodeAt(i + 1)) || !isHexDigit(s.charCodeAt(i + 2))) {
        fail("Malformed escape pair", i);
      }
      i += 2;
      continue;
    }
    if (!isLegal(c)) {
      fail("Illegal character in " + what, i);
    }
  }
  return s.substring(start, end);
}

/**
 * Parses the authority of a hierarchical URI into user information, host and
 * port. The JDK first attempts a server-based authority; when that fails it
 * falls back to a registry-based authority, whose characters are checked
 * against reg_name, which is the only failure this fallback reports.
 *
 * @param {string} a the authority component
 * @param {number} base the index of the authority in the full URI string
 * @param {Uri} uri
 */
function parseAuthority(a, base, uri) {
  if (tryParseServerAuthority(a, uri)) {
    return;
  }
  uri.userInfo = null;
  uri.host = null;
  uri.port = -1;
  for (let i = 0; i < a.length; i++) {
    const c = a.charCodeAt(i);
    if (c === 0x25) {
      if (i + 2 >= a.length || !isHexDigit(a.charCodeAt(i + 1)) || !isHexDigit(a.charCodeAt(i + 2))) {
        fail("Malformed escape pair", base + i);
      }
      i += 2;
      continue;
    }
    if (!isRegNameChar(c)) {
      fail("Illegal character in authority", base + i);
    }
  }
}

/**
 * Attempts to parse the authority as `server = [ userinfo "@" ] hostport`,
 * setting `userInfo`, `host` and `port` in `uri` and returning true on success.
 * Any failure leaves those components untouched and returns false, which makes
 * the JDK treat the authority as registry-based.
 *
 * @param {string} a
 * @param {Uri} uri
 * @returns {boolean}
 */
function tryParseServerAuthority(a, uri) {
  const n = a.length;
  let p = 0;
  let userInfo = null;

  // user information, if any: up to the first "@"
  const atSign = a.indexOf("@");
  if (atSign >= 0) {
    for (let i = 0; i < atSign; i++) {
      const c = a.charCodeAt(i);
      if (c === 0x25) {
        if (i + 2 >= atSign || !isHexDigit(a.charCodeAt(i + 1)) || !isHexDigit(a.charCodeAt(i + 2))) {
          return false;
        }
        i += 2;
        continue;
      }
      if (!isUserinfoChar(c)) return false;
    }
    userInfo = a.substring(0, atSign);
    p = atSign + 1;
  }

  if (p >= n) return false; // the host is missing

  let host;
  if (a.charCodeAt(p) === 0x5b) {
    // An IPv6 reference: "[" IPv6address "]"
    const close = a.indexOf("]", p);
    if (close < 0) return false;
    if (!isValidIpv6(a.substring(p + 1, close))) return false;
    host = a.substring(p, close + 1);
    p = close + 1;
  } else {
    const colon = indexOf(a, p, n, 0x3a);
    const hostEnd = colon < 0 ? n : colon;
    const hostPart = a.substring(p, hostEnd);
    for (let i = 0; i < hostPart.length; i++) {
      if (!isHostnameChar(hostPart.charCodeAt(i))) return false;
    }
    if (hostPart.length === 0) return false;
    if (isDigitOrDot(hostPart)) {
      // A host name of digits and dots can only be an IPv4 address
      if (!isValidIpv4(hostPart)) return false;
    }
    host = hostPart;
    p = hostEnd;
  }

  let port = -1;
  if (p < n) {
    if (a.charCodeAt(p) !== 0x3a) return false;
    p++;
    const portPart = a.substring(p);
    if (portPart.length > 0) {
      if (!/^[0-9]+$/.test(portPart)) return false;
      port = parseInt(portPart, 10);
      if (port > 65535) return false; // the port is out of range
    }
  }

  uri.userInfo = userInfo;
  uri.host = host;
  uri.port = port;
  return true;
}

/** Does the string consist only of digits and dots? */
function isDigitOrDot(s) {
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (!(isDigit(c) || c === 0x2e)) return false;
  }
  return true;
}

/** A dotted-quad IPv4 address. */
function isValidIpv4(s) {
  const parts = s.split(".");
  if (parts.length !== 4) return false;
  for (const part of parts) {
    if (part.length === 0 || part.length > 3) return false;
    if (!/^[0-9]+$/.test(part)) return false;
    if (parseInt(part, 10) > 255) return false;
  }
  return true;
}

/**
 * An IPv6 address as `java.net.URI` accepts it inside brackets: up to eight
 * groups of one to four hex digits separated by colons, with at most one "::",
 * and an optional IPv4 address as the last group.
 */
function isValidIpv6(s) {
  if (s.length === 0) return false;
  let main = s;
  const dot = s.lastIndexOf(".");
  if (dot !== -1) {
    const lastColon = s.lastIndexOf(":");
    if (lastColon === -1 || lastColon > dot) return false;
    if (!isValidIpv4(s.substring(lastColon + 1))) return false;
    main = s.substring(0, lastColon + 1);
  }

  const groups = main.split(":");
  let real = 0;
  let emptyRun = -1; // index of the (single) run of empty groups, or -1
  let prevEmpty = false;
  for (let i = 0; i < groups.length; i++) {
    const g = groups[i];
    if (g === "") {
      if (!prevEmpty && emptyRun !== -1 && i !== groups.length - 1) return false;
      if (!prevEmpty) emptyRun = i;
      prevEmpty = true;
      continue;
    }
    prevEmpty = false;
    if (!/^[0-9A-Fa-f]{1,4}$/.test(g)) return false;
    real++;
  }

  // An empty group is only legal as the single run that "::" produces: in the
  // middle it is one group, at an edge it must be two.
  const runLength = countRun(groups, emptyRun);
  if (emptyRun !== -1) {
    if (emptyRun === 0 || emptyRun + runLength === groups.length) {
      if (runLength !== 2) return false;
    } else if (runLength !== 1) {
      return false;
    }
  }

  const total = real + (dot !== -1 ? 1 : 0); // an IPv4 tail counts as two groups
  if (emptyRun !== -1) return total <= 6;
  return total === 8 || (dot !== -1 && total === 7);
}

/** The length of the run of empty groups that contains `start`. */
function countRun(groups, start) {
  if (start < 0) return 0;
  let end = start;
  while (end < groups.length && groups[end] === "") end++;
  return end - start;
}

/**
 * `java.net.URI`'s decoding of a component, as `getPath()` returns it: the
 * escape pairs decode to bytes, which then decode as UTF-8, with the
 * replacement character for byte sequences that are not valid UTF-8.
 *
 * @param {string} raw the raw component
 * @returns {string}
 */
function decodeComponent(raw) {
  if (raw === null || raw.indexOf("%") < 0) return raw;
  const bytes = [];
  for (let i = 0; i < raw.length; ) {
    const c = raw.charCodeAt(i);
    if (c === 0x25) {
      bytes.push(parseInt(raw.substring(i + 1, i + 3), 16));
      i += 3;
    } else {
      bytes.push(c);
      i += 1;
    }
  }
  return decodeUtf8Replacing(new Uint8Array(bytes));
}

/** The decoded path component, as `URI.getPath()` returns it. */
export function getPathComponent(uri) {
  return decodeComponent(uri.rawPath);
}

/**
 * `Paths.get(URI)`: routes a `file` URI to the default file system provider
 * (the only provider installed) and returns the path text; throws the JDK's
 * `FileSystemNotFoundException` for any other scheme.
 *
 * @param {Uri} uri
 * @returns {string} the path text
 */
export function pathsGetUri(uri) {
  const scheme = uri.scheme;
  if (scheme === null) {
    throw new IllegalArgumentException("Missing scheme");
  }
  if (/^file$/i.test(scheme)) {
    return fromUri(uri);
  }
  throw new FileSystemNotFoundException('Provider "' + scheme + '" not installed');
}

/**
 * `sun.nio.fs.UnixUriUtils.fromUri`: the default (Unix) file system provider's
 * conversion of a `file` URI into a path. An empty authority component is
 * parsed as absent, but any other authority component is refused.
 *
 * @param {Uri} uri
 * @returns {string} the path text
 */
function fromUri(uri) {
  if (!/^file$/i.test(uri.scheme)) {
    throw new IllegalArgumentException('URI scheme is not "file"');
  }
  if (uri.isOpaque()) {
    throw new IllegalArgumentException("URI is not hierarchical");
  }
  if (uri.fragment !== null) {
    throw new IllegalArgumentException("URI has a fragment component");
  }
  if (uri.query !== null) {
    throw new IllegalArgumentException("URI has a query component");
  }
  if (uri.authority !== null) {
    throw new IllegalArgumentException("URI has an authority component");
  }
  const path = getPathComponent(uri);
  if (path === null || path.length === 0) {
    throw new IllegalArgumentException("URI path component is missing");
  }
  if (!path.startsWith("/")) {
    throw new IllegalArgumentException("URI path component is relative");
  }
  // The path text is validated when it is turned into a Path, exactly as
  // `Paths.get(String)` does
  return getPath(path);
}
