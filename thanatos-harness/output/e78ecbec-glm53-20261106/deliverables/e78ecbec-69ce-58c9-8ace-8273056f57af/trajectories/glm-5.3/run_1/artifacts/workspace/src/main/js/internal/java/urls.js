/**
 * The behaviour of {@code java.net.URL} that the library's URL converter relies on: the way the constructor parses a
 * URL string, the errors it raises for the strings it does not accept, and the string it writes back out, for the
 * handlers the runtime defines for the protocols http, https, ftp, file, jar and mailto.
 */

import { MalformedURLException, IllegalArgumentException } from './exceptions.js';
import { toLowerCaseRoot } from './chars.js';

/** The handlers the runtime defines, so any other protocol is unknown. */
const KNOWN_PROTOCOLS = ['http', 'https', 'ftp', 'file', 'jar', 'mailto'];

/** The characters a host may not hold: the control characters, the delimiters of the URL grammar and the characters a
 * host name may not hold, which are the space, the quotes, the angle brackets and the braces with their companions. */
const HOST_ILLEGAL = new Set(('" #/:<>?@[\\]^`{|}\u007f"').split('').map(c => c.charCodeAt(0))
  .concat(range(0, 32)));

/** The characters the user information of an authority may not hold. */
const USERINFO_ILLEGAL = new Set(('#/?@[\\]\u007f').split('').map(c => c.charCodeAt(0))
  .concat(range(0, 32)));

/**
 * The codes of the characters from one code up to, but not including, another.
 *
 * @param {number} from the first code
 * @param {number} to the code after the last
 * @returns {number[]} the codes
 */
function range(from, to) {
  const codes = [];
  for (let c = from; c < to; c++) {
    codes.push(c);
  }
  return codes;
}

/**
 * Parses a URL string as {@code new java.net.URL(String)} does, and answers the string the URL writes back out.
 *
 * @param {string} spec the URL string
 * @returns {string} the external form of the URL
 * @throws {MalformedURLException} when the string is not an absolute URL the runtime accepts
 */
export function parseURL(spec) {
  const schemeEnd = schemeEndOf(spec);
  if (schemeEnd < 0) {
    throw new MalformedURLException(`no protocol: ${spec}`);
  }
  const protocol = toLowerCaseRoot(spec.substring(0, schemeEnd));
  if (!KNOWN_PROTOCOLS.includes(protocol)) {
    throw new MalformedURLException(`unknown protocol: ${protocol}`);
  }
  const rest = spec.substring(schemeEnd + 1);
  const hash = rest.indexOf('#');
  const withoutRef = hash === -1 ? rest : rest.substring(0, hash);
  const ref = hash === -1 ? null : rest.substring(hash + 1);
  if (protocol === 'jar') {
    return parseJar(withoutRef, ref);
  }
  const url = parseURLParts(withoutRef);
  if (protocol === 'mailto' && withoutRef.length === 0) {
    throw new MalformedURLException('No email address');
  }
  checkUserInfo(url.userInfo);
  checkHost(url.host);
  return externalForm(protocol, url.authority, url.path, url.query, ref);
}

/**
 * The index of the colon that ends the scheme, or -1 when the string does not start with a scheme: a scheme starts
 * with a letter and then holds letters, digits, plus, hyphen and dot up to the colon.
 */
function schemeEndOf(spec) {
  if (spec.length === 0 || !isLetter(spec.charAt(0))) {
    return -1;
  }
  for (let i = 1; i < spec.length; i++) {
    const c = spec.charAt(i);
    if (isLetterOrDigit(c) || c === '+' || c === '-' || c === '.') {
      continue;
    }
    return c === ':' ? i : -1;
  }
  return -1;
}

/**
 * Parses the part of a URL after its scheme and colon as the handlers of the http, https, ftp, file and mailto
 * protocols do: an authority between two slashes, then a path and a query. Four slashes are the mark of a universal
 * naming convention path, which the handlers leave to the path with no authority.
 *
 * @param {string} spec the part of the URL after the colon, without the fragment
 * @returns {{authority: string|null, path: string|null, query: string|null, userInfo: string|null, host: string}}
 *        the parts of the URL
 */
function parseURLParts(spec) {
  let query = null;
  const question = spec.indexOf('?');
  if (question !== -1) {
    query = spec.substring(question + 1);
    spec = spec.substring(0, question);
  }
  const limit = spec.length;
  let start = 0;
  let authority = null;
  let userInfo = null;
  let host = null;
  let path = null;
  const universal = limit - start >= 4 && spec.startsWith('////');
  if (!universal && limit - start >= 2 && spec.startsWith('//')) {
    start = 2;
    let end = spec.indexOf('/', start);
    if (end === -1 || end > limit) {
      end = spec.indexOf('?', start);
      if (end === -1 || end > limit) {
        end = limit;
      }
    }
    authority = spec.substring(start, end);
    host = authority;
    const at = authority.indexOf('@');
    if (at !== -1) {
      if (at !== authority.lastIndexOf('@')) {
        userInfo = null;
        host = null;
      } else {
        userInfo = authority.substring(0, at);
        host = authority.substring(at + 1);
      }
    }
    if (host !== null) {
      const parsed = parseHost(host, authority);
      if (parsed.port < -1) {
        throw new MalformedURLException(`Invalid port number : ${parsed.port}`);
      }
      host = parsed.host;
    }
    start = end;
    if (authority.length > 0) {
      path = '';
    }
  }
  if (host === null) {
    host = '';
  }
  if (start < limit) {
    const rest = spec.substring(start);
    if (spec.charAt(start) === '/') {
      path = rest;
    } else if (path === null || path.length === 0) {
      path = authority !== null ? `/${rest}` : rest;
    }
  }
  return { authority, path, query, userInfo, host };
}

/**
 * Parses the host of an authority, which may be an IPv6 address between brackets, and its port, which follows a
 * colon. The host the URL keeps is without the port, so this answers the port of the authority and throws for a host
 * or a port that is not valid.
 *
 * @param {string} hostPort the host of the authority with the port
 * @param {string} authority the authority of the URL
 * @returns {number} the port of the authority, -1 when it has none
 * @throws {MalformedURLException} when the host or the port is not valid
 */
function parseHost(hostPort, authority) {
  if (hostPort.length > 0 && hostPort.startsWith('[')) {
    const end = hostPort.indexOf(']');
    if (end <= 2) {
      throw new MalformedURLException(`Invalid authority field: ${authority}`);
    }
    const host = hostPort.substring(0, end + 1);
    if (!isIPv6LiteralAddress(hostPort.substring(1, end))) {
      throw new MalformedURLException(`Invalid host: ${host}`);
    }
    if (hostPort.length > end + 1) {
      if (hostPort.charAt(end + 1) !== ':') {
        throw new MalformedURLException(`Invalid authority field: ${authority}`);
      }
      if (hostPort.length > end + 2) {
        return { host, port: parseIntRange(hostPort, end + 2, hostPort.length) };
      }
    }
    return { host, port: -1 };
  }
  const colon = hostPort.indexOf(':');
  if (colon === -1) {
    return { host: hostPort, port: -1 };
  }
  if (hostPort.length <= colon + 1) {
    return { host: hostPort.substring(0, colon), port: -1 };
  }
  return { host: hostPort.substring(0, colon), port: parseIntRange(hostPort, colon + 1, hostPort.length) };
}

/**
 * Parses a port as the runtime does, which reports the position of the first character that is not a digit of a
 * number that does not fit an {@code int}.
 *
 * @param {string} string the string that holds the port
 * @param {number} begin the index the port starts at
 * @param {number} end the index the port ends at
 * @returns {number} the port
 * @throws {MalformedURLException} when the port is not a number the runtime accepts
 */
function parseIntRange(string, begin, end) {
  const digits = string.substring(begin, end);
  let value = 0;
  let i = 0;
  const first = digits.charAt(i);
  if (first === '+' || first === '-') {
    i = 1;
  } else if (first < '0' || first > '9') {
    throw new MalformedURLException(`Error at index 0 in: "${digits}"`);
  }
  if (i === digits.length) {
    throw new MalformedURLException(`Error at index ${i} in: "${digits}"`);
  }
  const negative = first === '-';
  const limit = negative ? -2147483648 : -2147483647;
  const multmin = Math.trunc(limit / 10);
  for (; i < digits.length; i++) {
    const c = digits.charAt(i);
    if (c < '0' || c > '9') {
      throw new MalformedURLException(`Error at index ${i} in: "${digits}"`);
    }
    const digit = c.charCodeAt(0) - 48;
    if (value < multmin) {
      throw new MalformedURLException(`Error at index ${i} in: "${digits}"`);
    }
    value *= 10;
    if (value < limit + digit) {
      throw new MalformedURLException(`Error at index ${i} in: "${digits}"`);
    }
    value -= digit;
  }
  return negative ? value : -value;
}

/**
 * Rejects the user information of an authority when it holds a character it may not hold.
 *
 * @param {string|null} userInfo the user information of the authority
 * @throws {MalformedURLException} when it holds an illegal character
 */
function checkUserInfo(userInfo) {
  if (userInfo === null) {
    return;
  }
  for (let i = 0; i < userInfo.length; i++) {
    if (USERINFO_ILLEGAL.has(userInfo.charCodeAt(i))) {
      throw new MalformedURLException(`Illegal character found in user-info: ${describeChar(userInfo.charAt(i))}`);
    }
  }
}

/**
 * Rejects the host of a URL when it holds a character it may not hold, or when it is an IPv6 address between
 * brackets that is not one.
 *
 * @param {string} host the host of the URL
 * @throws {MalformedURLException} when the host holds an illegal character
 */
function checkHost(host) {
  if (host.length > 0 && host.startsWith('[') && host.endsWith(']')) {
    if (!isIPv6LiteralAddress(host.substring(1, host.length - 1))) {
      throw new MalformedURLException('Unrecognized IPv6 address format');
    }
    return;
  }
  for (let i = 0; i < host.length; i++) {
    if (HOST_ILLEGAL.has(host.charCodeAt(i))) {
      throw new MalformedURLException(`Illegal character found in host: ${describeChar(host.charAt(i))}`);
    }
  }
}

/**
 * The way the runtime describes a character in the errors it raises for a character that is not allowed: the two
 * line ends by name, every control character by its code, and every other character between apostrophes.
 */
function describeChar(c) {
  const code = c.charCodeAt(0);
  if (c === '\n') {
    return 'LF';
  }
  if (c === '\r') {
    return 'CR';
  }
  if (code < 32 || code === 127) {
    return `control char (code=${code})`;
  }
  if (c === '\\') {
    return "'\\'";
  }
  return `'${c}'`;
}

/**
 * Parses a jar URL, which holds a complete URL before the entry that follows the separator.
 *
 * @param {string} spec the part of the URL after the colon, without the fragment
 * @param {string|null} ref the fragment of the URL
 * @returns {string} the external form of the jar URL
 * @throws {MalformedURLException} when the URL does not hold the separator or the URL before it is not valid
 */
function parseJar(spec, ref) {
  const separator = spec.indexOf('!/');
  if (separator === -1) {
    throw new MalformedURLException('no !/ in spec');
  }
  const inner = spec.substring(0, separator);
  try {
    parseURL(inner);
  } catch (error) {
    if (!(error instanceof MalformedURLException) && !(error instanceof IllegalArgumentException)) {
      throw error;
    }
    throw new MalformedURLException('invalid url:');
  }
  return `jar:${inner}!/${spec.substring(separator + 2)}${ref === null ? '' : `#${ref}`}`;
}

/**
 * The string a URL writes back out: its scheme, then its authority between two slashes when it has one, then its
 * path, its query after a question mark and its fragment after a hash.
 */
function externalForm(protocol, authority, path, query, ref) {
  let result = `${protocol}:`;
  if (authority !== null && authority.length > 0) {
    result += `//${authority}`;
  }
  if (path !== null && path.length > 0) {
    result += path;
  }
  if (query !== null) {
    result += `?${query}`;
  }
  if (ref !== null) {
    result += `#${ref}`;
  }
  return result;
}

/**
 * Answers whether the string is an IPv6 address as the runtime accepts one: groups of up to four hexadecimal digits
 * separated by colons, with at most one run of empty groups and at most one IPv4 address at its end.
 *
 * @param {string} address the address between the brackets of the host
 * @returns {boolean} whether it is an IPv6 address
 */
function isIPv6LiteralAddress(address) {
  let s = address;
  const percent = s.indexOf('%');
  if (percent !== -1) {
    return isIPv6LiteralAddress(s.substring(0, percent));
  }
  if (s.length === 0) {
    return false;
  }
  if (s.startsWith(':') && !s.startsWith('::')) {
    return false;
  }
  if (s.endsWith(':') && !s.endsWith('::')) {
    return false;
  }
  const doubleColon = s.indexOf('::');
  if (doubleColon !== -1 && s.indexOf('::', doubleColon + 1) !== -1) {
    return false;
  }
  const lastDot = s.lastIndexOf('.');
  if (lastDot !== -1) {
    const colon = s.lastIndexOf(':');
    if (colon === -1) {
      return false;
    }
    if (!isIPv4LiteralAddress(s.substring(colon + 1))) {
      return false;
    }
    s = `${s.substring(0, colon)}:0:0`;
  }
  const groups = s.split(':');
  if (groups.filter(group => group.length === 0).length > 1) {
    return true;
  }
  const count = s.includes('::') ? groups.length - 1 : groups.length;
  if (count > 8) {
    return false;
  }
  return groups.every(group => group.length === 0 || /^[0-9a-fA-F]{1,4}$/.test(group));
}

/**
 * Answers whether the string is an IPv4 address: four numbers between 0 and 255 separated by dots.
 */
function isIPv4LiteralAddress(address) {
  const parts = address.split('.');
  if (parts.length !== 4) {
    return false;
  }
  return parts.every(part => /^[0-9]{1,3}$/.test(part) && Number(part) <= 255);
}

function isLetter(c) {
  return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
}

function isLetterOrDigit(c) {
  return isLetter(c) || (c >= '0' && c <= '9');
}
