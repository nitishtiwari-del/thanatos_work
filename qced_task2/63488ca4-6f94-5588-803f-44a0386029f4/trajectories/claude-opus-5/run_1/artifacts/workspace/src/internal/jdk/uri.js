/**
 * A port of `java.net.URI`'s parser (RFC 2396 with the JDK's deviations).
 *
 * Only parsing is needed: `DotenvReader` hands a location starting with `file:`,
 * `android.resource:` or `jimfs:` to `URI.create`, so the reasons and indices of
 * the `URISyntaxException`s it raises, and the components it exposes, must match.
 */

import {
  IllegalArgumentException,
  NumberFormatException,
  URISyntaxException,
} from "./exceptions.js";
import { isISOControl, isSpaceChar, parseInt10 } from "./strings.js";

const inSet = (c, chars) => chars.indexOf(c) >= 0;

const isAlpha = (c) => (c >= "a" && c <= "z") || (c >= "A" && c <= "Z");
const isDigit = (c) => c >= "0" && c <= "9";
const isAlphanum = (c) => isAlpha(c) || isDigit(c);
const isHex = (c) => isDigit(c) || (c >= "a" && c <= "f") || (c >= "A" && c <= "F");

const MARK = "-_.!~*'()";
const isUnreserved = (c) => isAlphanum(c) || inSet(c, MARK);
const RESERVED = ";/?:@&=+$,[]";

// Each class below pairs a predicate with whether escape pairs (and visible
// non-US-ASCII characters) are allowed, which is the JDK's L_ESCAPED bit.
const SCHEME = { match: (c) => isAlphanum(c) || inSet(c, "+-."), escaped: false };
const ALPHA = { match: isAlpha, escaped: false };
const DIGIT = { match: isDigit, escaped: false };
const HEX = { match: isHex, escaped: false };
const ALPHANUM = { match: isAlphanum, escaped: false };
const ALPHANUM_DASH = { match: (c) => isAlphanum(c) || c === "-", escaped: false };
const DIGIT_DOT = { match: (c) => isDigit(c) || c === ".", escaped: false };
const SCOPE_ID = { match: (c) => isAlphanum(c) || inSet(c, "_."), escaped: false };
const URIC = {
  match: (c) => inSet(c, RESERVED) || isUnreserved(c),
  escaped: true,
};
const PATH = {
  match: (c) => isUnreserved(c) || inSet(c, ":@&=+$,;/"),
  escaped: true,
};
const USERINFO = {
  match: (c) => isUnreserved(c) || inSet(c, ";:&=+$,"),
  escaped: true,
};
const REG_NAME = {
  match: (c) => isUnreserved(c) || inSet(c, "$,;:@&=+"),
  escaped: true,
};
const SERVER = {
  match: (c) => isUnreserved(c) || inSet(c, ";:&=+$,") || isAlphanum(c) || inSet(c, "-.:@[]"),
  escaped: true,
};
const SERVER_PERCENT = {
  match: (c) => SERVER.match(c) || c === "%",
  escaped: true,
};

/** The result of parsing, mirroring the fields `java.net.URI` exposes. */
class Uri {
  scheme = null;
  authority = null;
  userInfo = null;
  host = null;
  port = -1;
  path = null;
  query = null;
  fragment = null;
  schemeSpecificPart = null;

  constructor(input) {
    this.input = input;
  }

  isAbsolute() {
    return this.scheme !== null;
  }

  isOpaque() {
    return this.path === null;
  }

  getScheme() {
    return this.scheme;
  }

  getRawAuthority() {
    return this.authority;
  }

  getRawPath() {
    return this.path;
  }

  getRawQuery() {
    return this.query;
  }

  getRawFragment() {
    return this.fragment;
  }
}

class Parser {
  constructor(input) {
    this.input = input;
    this.uri = new Uri(input);
    this.ipv6byteCount = 0;
    this.requireServerAuthority = false;
  }

  fail(reason, index = -1) {
    throw new URISyntaxException(this.input, reason, index);
  }

  failExpecting(expected, index) {
    this.fail(`Expected ${expected}`, index);
  }

  charAt(p) {
    return this.input.charAt(p);
  }

  at(start, end, text) {
    if (text.length > end - start) {
      return false;
    }
    for (let i = 0; i < text.length; i++) {
      if (this.charAt(start + i) !== text.charAt(i)) {
        return false;
      }
    }
    return true;
  }

  /** `scan(start, n, err, stop)`: -1 when a forbidden character comes first. */
  scanUntil(start, n, err, stop) {
    let p = start;
    while (p < n) {
      const c = this.charAt(p);
      if (inSet(c, err)) {
        return -1;
      }
      if (inSet(c, stop)) {
        break;
      }
      p++;
    }
    return p;
  }

  /** `scan(start, n, c)`: steps over a single expected character. */
  scanChar(start, n, c) {
    return start < n && this.charAt(start) === c ? start + 1 : start;
  }

  scanEscape(start, n, first) {
    const p = start;
    if (first === "%") {
      if (p + 3 <= n && isHex(this.charAt(p + 1)) && isHex(this.charAt(p + 2))) {
        return p + 3;
      }
      this.fail("Malformed escape pair", p);
    } else {
      const code = first.charCodeAt(0);
      if (code > 128 && !isSpaceChar(code) && !isISOControl(code)) {
        return p + 1;
      }
    }
    return p;
  }

  /** `scan(start, n, lowMask, highMask)`. */
  scan(start, n, cls) {
    let p = start;
    while (p < n) {
      const c = this.charAt(p);
      if (cls.match(c)) {
        p++;
        continue;
      }
      if (cls.escaped) {
        const q = this.scanEscape(p, n, c);
        if (q > p) {
          p = q;
          continue;
        }
      }
      break;
    }
    return p;
  }

  checkChars(start, end, cls, what) {
    const p = this.scan(start, end, cls);
    if (p < end) {
      this.fail(`Illegal character in ${what}`, p);
    }
  }

  checkChar(p, cls, what) {
    this.checkChars(p, p + 1, cls, what);
  }

  parse(requireServerAuthority) {
    this.requireServerAuthority = requireServerAuthority;
    const input = this.input;
    const uri = this.uri;
    const n = input.length;
    let ssp;
    let p = this.scanUntil(0, n, "/?#", ":");
    if (p >= 0 && this.at(p, n, ":")) {
      if (p === 0) {
        this.failExpecting("scheme name", 0);
      }
      this.checkChar(0, ALPHA, "scheme name");
      this.checkChars(1, p, SCHEME, "scheme name");
      uri.scheme = input.substring(0, p);
      p++;
      ssp = p;
      if (this.at(p, n, "/")) {
        p = this.parseHierarchical(p, n);
      } else {
        const q = this.scanUntil(p, n, "", "#");
        if (q <= p) {
          this.failExpecting("scheme-specific part", p);
        }
        this.checkChars(p, q, URIC, "opaque part");
        p = q;
      }
      uri.schemeSpecificPart = input.substring(ssp, p);
    } else {
      ssp = 0;
      p = this.parseHierarchical(0, n);
      uri.schemeSpecificPart = input.substring(0, p);
    }
    if (this.at(p, n, "#")) {
      this.checkChars(p + 1, n, URIC, "fragment");
      uri.fragment = input.substring(p + 1, n);
      p = n;
    }
    if (p < n) {
      this.fail("end of URI", p);
    }
    return uri;
  }

  parseHierarchical(start, n) {
    const input = this.input;
    const uri = this.uri;
    let p = start;
    if (this.at(p, n, "//")) {
      p += 2;
      const q = this.scanUntil(p, n, "", "/?#");
      if (q > p) {
        p = this.parseAuthority(p, q);
      } else if (q >= n) {
        // DEVIATION: Allow empty authority prior to non-empty path, query
        // component or fragment identifier
        this.failExpecting("authority", p);
      }
    }
    let q = this.scanUntil(p, n, "", "?#"); // DEVIATION: May be empty
    this.checkChars(p, q, PATH, "path");
    uri.path = input.substring(p, q);
    p = q;
    if (this.at(p, n, "?")) {
      p++;
      q = this.scanUntil(p, n, "", "#");
      this.checkChars(p, q, URIC, "query");
      uri.query = input.substring(p, q);
      p = q;
    }
    return p;
  }

  parseAuthority(start, n) {
    const input = this.input;
    const uri = this.uri;
    const p = start;
    let q = p;
    let ex = null;

    const serverChars =
      this.scanUntil(p, n, "", "]") > p
        ? this.scan(p, n, SERVER_PERCENT) === n
        : this.scan(p, n, SERVER) === n;
    const regChars = this.scan(p, n, REG_NAME) === n;

    if (regChars && !serverChars) {
      uri.authority = input.substring(p, n);
      return n;
    }

    if (serverChars) {
      try {
        q = this.parseServer(p, n);
        if (q < n) {
          this.failExpecting("end of authority", q);
        }
        uri.authority = input.substring(p, n);
      } catch (x) {
        if (!(x instanceof URISyntaxException)) {
          throw x;
        }
        uri.userInfo = null;
        uri.host = null;
        uri.port = -1;
        if (this.requireServerAuthority) {
          throw x;
        }
        ex = x;
        q = p;
      }
    }

    if (q < n) {
      if (regChars) {
        uri.authority = input.substring(p, n);
      } else if (ex !== null) {
        throw ex;
      } else {
        this.fail("Illegal character in authority", q);
      }
    }

    return n;
  }

  parseServer(start, n) {
    const input = this.input;
    const uri = this.uri;
    let p = start;
    let q;

    q = this.scanUntil(p, n, "/?#", "@");
    if (q >= p && this.at(q, n, "@")) {
      this.checkChars(p, q, USERINFO, "user info");
      uri.userInfo = input.substring(p, q);
      p = q + 1;
    }

    if (this.at(p, n, "[")) {
      // DEVIATION from RFC2396: Support IPv6 addresses, per RFC2732
      p++;
      q = this.scanUntil(p, n, "/?#", "]");
      if (q > p && this.at(q, n, "]")) {
        const r = this.scanUntil(p, q, "", "%");
        if (r > p) {
          this.parseIPv6Reference(p, r);
          if (r + 1 === q) {
            this.fail("scope id expected");
          }
          this.checkChars(r + 1, q, SCOPE_ID, "scope id");
        } else {
          this.parseIPv6Reference(p, q);
        }
        uri.host = input.substring(p - 1, q + 1);
        p = q + 1;
      } else {
        this.failExpecting("closing bracket for IPv6 address", q);
      }
    } else {
      q = this.parseIPv4Address(p, n);
      if (q <= p) {
        q = this.parseHostname(p, n);
      }
      p = q;
    }

    if (this.at(p, n, ":")) {
      p++;
      q = this.scanUntil(p, n, "", "/");
      if (q > p) {
        this.checkChars(p, q, DIGIT, "port number");
        try {
          uri.port = parseInt10(input, p, q);
        } catch (x) {
          if (!(x instanceof NumberFormatException)) {
            throw x;
          }
          this.fail("Malformed port number", p);
        }
        p = q;
      }
    }
    if (p < n) {
      this.failExpecting("port number", p);
    }

    return p;
  }

  scanByte(start, n) {
    const p = start;
    const q = this.scan(p, n, DIGIT);
    if (q <= p) {
      return q;
    }
    return parseInt10(this.input, p, q) > 255 ? p : q;
  }

  scanIPv4Address(start, n, strict) {
    let p = start;
    let q;
    const m = this.scan(p, n, DIGIT_DOT);
    if (m <= p || (strict && m !== n)) {
      return -1;
    }
    for (;;) {
      // Per RFC2732: At most three digits per byte
      if ((q = this.scanByte(p, m)) <= p) break;
      p = q;
      if ((q = this.scanChar(p, m, ".")) <= p) break;
      p = q;
      if ((q = this.scanByte(p, m)) <= p) break;
      p = q;
      if ((q = this.scanChar(p, m, ".")) <= p) break;
      p = q;
      if ((q = this.scanByte(p, m)) <= p) break;
      p = q;
      if ((q = this.scanChar(p, m, ".")) <= p) break;
      p = q;
      if ((q = this.scanByte(p, m)) <= p) break;
      p = q;
      if (q < m) break;
      return q;
    }
    this.fail("Malformed IPv4 address", q);
    return -1;
  }

  takeIPv4Address(start, n, expected) {
    const p = this.scanIPv4Address(start, n, true);
    if (p <= start) {
      this.failExpecting(expected, start);
    }
    return p;
  }

  parseIPv4Address(start, n) {
    let p;
    try {
      p = this.scanIPv4Address(start, n, false);
    } catch (x) {
      if (x instanceof URISyntaxException || x instanceof NumberFormatException) {
        return -1;
      }
      throw x;
    }
    if (p > start && p < n) {
      // IPv4 address is followed by something - check that it's a ":" as this
      // is the only valid character to follow an address.
      if (this.charAt(p) !== ":") {
        p = -1;
      }
    }
    if (p > start) {
      this.uri.host = this.input.substring(start, p);
    }
    return p;
  }

  parseHostname(start, n) {
    let p = start;
    let q;
    let l = -1; // Start of last parsed label

    do {
      // domainlabel = alphanum [ *( alphanum | "-" ) alphanum ]
      q = this.scan(p, n, ALPHANUM);
      if (q <= p) break;
      l = p;
      if (q > p) {
        p = q;
        q = this.scan(p, n, ALPHANUM_DASH);
        if (q > p) {
          if (this.charAt(q - 1) === "-") {
            this.fail("Illegal character in hostname", q - 1);
          }
          p = q;
        }
      }
      q = this.scanChar(p, n, ".");
      if (q <= p) break;
      p = q;
    } while (p < n);

    if (p < n && !this.at(p, n, ":")) {
      this.fail("Illegal character in hostname", p);
    }

    if (l < 0) {
      this.failExpecting("hostname", start);
    }

    // for a fully qualified hostname check that the rightmost label starts with
    // an alpha character.
    if (l > start && !isAlpha(this.charAt(l))) {
      this.fail("Illegal character in hostname", l);
    }

    this.uri.host = this.input.substring(start, p);
    return p;
  }

  parseIPv6Reference(start, n) {
    let p = start;
    let q;
    let compressedZeros = false;

    q = this.scanHexSeq(p, n);

    if (q > p) {
      p = q;
      if (this.at(p, n, "::")) {
        compressedZeros = true;
        p = this.scanHexPost(p + 2, n);
      } else if (this.at(p, n, ":")) {
        p = this.takeIPv4Address(p + 1, n, "IPv4 address");
        this.ipv6byteCount += 4;
      }
    } else if (this.at(p, n, "::")) {
      compressedZeros = true;
      p = this.scanHexPost(p + 2, n);
    }

    if (p < n) {
      this.fail("Malformed IPv6 address", start);
    }
    if (this.ipv6byteCount > 16) {
      this.fail("IPv6 address too long", start);
    }
    if (!compressedZeros && this.ipv6byteCount < 16) {
      this.fail("IPv6 address too short", start);
    }
    if (compressedZeros && this.ipv6byteCount === 16) {
      this.fail("Malformed IPv6 address", start);
    }

    return p;
  }

  scanHexPost(start, n) {
    let p = start;
    let q;

    if (p === n) {
      return p;
    }

    q = this.scanHexSeq(p, n);
    if (q > p) {
      p = q;
      if (this.at(p, n, ":")) {
        p++;
        p = this.takeIPv4Address(p, n, "hex digits or IPv4 address");
        this.ipv6byteCount += 4;
      }
    } else {
      p = this.takeIPv4Address(p, n, "hex digits or IPv4 address");
      this.ipv6byteCount += 4;
    }
    return p;
  }

  scanHexSeq(start, n) {
    let p = start;
    let q;

    q = this.scan(p, n, HEX);
    if (q <= p) {
      return -1;
    }
    if (this.at(q, n, ".")) {
      // Beginning of IPv4 address
      return -1;
    }
    if (q > p + 4) {
      this.fail("IPv6 hexadecimal digit sequence too long", p);
    }
    this.ipv6byteCount += 2;
    p = q;
    while (p < n) {
      if (!this.at(p, n, ":")) break;
      if (this.at(p + 1, n, ":")) break; // "::"
      p++;
      q = this.scan(p, n, HEX);
      if (q <= p) {
        this.failExpecting("digit for IPv6 address", p);
      }
      if (this.at(q, n, ".")) {
        // Beginning of IPv4 address
        p--; // Backup to ':'
        break;
      }
      if (q > p + 4) {
        this.fail("IPv6 hexadecimal digit sequence too long", p);
      }
      this.ipv6byteCount += 2;
      p = q;
    }

    return p;
  }
}

/** `new URI(String)`. */
export function newUri(str) {
  return new Parser(str).parse(false);
}

/** `URI.create(String)`. */
export function uriCreate(str) {
  try {
    return newUri(str);
  } catch (x) {
    if (x instanceof URISyntaxException) {
      throw new IllegalArgumentException(x.getMessage());
    }
    throw x;
  }
}
