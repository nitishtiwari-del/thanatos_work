'use strict';
/*
 * A port of the parts of CPython 3.9's urllib.request, http.client and
 * socket machinery that LinkFinder's send_request() uses:
 *
 *   - Request (URL parsing, headers) with CPython's exact semantics
 *   - urlopen() for http, https, file and ftp URLs
 *   - the exact request bytes, redirect handling and error texts
 *
 * HTTP is spoken on a raw socket and parsed like http.client does, so
 * status line errors, header handling and body framing (content-length,
 * chunked, EOF) behave exactly like the original.
 */

const net = require('net');
const tls = require('tls');
const fs = require('fs');
const { PyError, ValueError, OSError, OverflowError, pyRepr, pyInt, writeSync } = require('./pycompat');

// ---------------------------------------------------------------------------
// Error types.  Each one reproduces the str() of the CPython exception that
// would be printed on the last line of a traceback (or embedded in a message).
// ---------------------------------------------------------------------------

/** OSError with errno/strerror/filename, str() like CPython. */
class PyOSError extends PyError {
  constructor(errno, strerror, filename) {
    let message;
    if (errno !== null && errno !== undefined) {
      message = '[Errno ' + errno + '] ' + strerror;
    } else {
      message = strerror;
    }
    if (filename !== undefined && filename !== null) {
      message += ': ' + pyRepr(filename);
    }
    super('OSError', message);
    this.errno = errno;
    this.strerror = strerror;
    this.filename = filename === undefined ? null : filename;
  }
}

/** socket.timeout ("timed out"). */
class PySocketTimeout extends PyError {
  constructor(message) {
    super('socket.timeout', message === undefined ? 'timed out' : message);
  }
}

/** socket.gaierror, the DNS failure. */
class PyGaierror extends PyOSError {
  constructor(errno, strerror) {
    super(errno, strerror);
    this.pyName = 'socket.gaierror';
  }
}

/** urllib.error.URLError: str() is "<urlopen error %s>". */
class URLError extends PyError {
  constructor(reason) {
    super('URLError', '<urlopen error ' + str(reason) + '>');
    this.reason = reason;
  }
}

/** urllib.error.HTTPError: str() is "HTTP Error %s: %s". */
class HTTPError extends PyError {
  constructor(url, code, msg, headers, fp) {
    super('HTTPError', 'HTTP Error ' + code + ': ' + (msg === null || msg === undefined ? '' : msg));
    this.url = url;
    this.code = code;
    this.msg = msg;
    this.headers = headers;
    this.fp = fp;
  }
}

/** http.client.HTTPException family, with the exact str() texts. */
class HTTPException extends PyError { }

class InvalidURL extends HTTPException {
  constructor(message) { super('InvalidURL', message); }
}

class BadStatusLine extends HTTPException {
  constructor(line) {
    let message;
    if (line === null || line === undefined) {
      message = '???';
    } else if (line.length > 200) {
      message = line.slice(0, 200) + '...';
    } else {
      message = line;
    }
    super('BadStatusLine', message);
    this.line = line;
  }
}

class LineTooLong extends HTTPException {
  constructor(lineType) {
    super('LineTooLong', 'got more than 65536 bytes when reading ' + lineType);
  }
}

class RemoteDisconnected extends PyOSError {
  constructor(message) {
    super(null, message === undefined
      ? 'Remote end closed connection without response' : message);
    this.pyName = 'RemoteDisconnected';
    this.reason = 'Remote end closed connection without response';
  }
}

class IncompleteRead extends HTTPException {
  constructor(partial, expected) {
    let message;
    if (expected !== null && expected !== undefined) {
      message = 'IncompleteRead(' + partial.length + ' bytes read, ' + expected + ' more expected)';
    } else {
      message = 'IncompleteRead(' + partial.length + ' bytes read)';
    }
    super('IncompleteRead', message);
    this.partial = partial;
    this.expected = expected === undefined ? null : expected;
  }
}

/** str() of a Python object, for the messages above. */
function str(value) {
  if (value === null || value === undefined) return String(value);
  if (value instanceof PyError) return value.message;
  if (value instanceof Error) return value.message;
  return String(value);
}

// ---------------------------------------------------------------------------
// URL parsing, with CPython's helpers and their exact semantics
// ---------------------------------------------------------------------------

/** urllib.parse._splittype: "type:opaque" -> ("type", "opaque"). */
function splittype(url) {
  const match = /^([^/:]+):([\s\S]*)$/.exec(url);
  if (match) return [match[1].toLowerCase(), match[2]];
  return [null, url];
}

/** urllib.parse._splithost: "//host[:port]/path" -> ("host[:port]", "/path"). */
function splithost(url) {
  const match = /^\/\/([^/#?]*)([\s\S]*)$/.exec(url);
  if (match) {
    let path = match[2];
    if (path && path[0] !== '/') path = '/' + path;
    return [match[1], path];
  }
  return [null, url];
}

/** urllib.parse._splittag: "/path#tag" -> ("/path", "tag"). */
function splittag(url) {
  const index = url.lastIndexOf('#');
  if (index !== -1) return [url.slice(0, index), url.slice(index + 1)];
  return [url, null];
}

/** urllib.parse.unquote with the default utf-8/errors handling. */
function unquote(str, encoding, errors) {
  encoding = encoding || 'utf-8';
  errors = errors || 'replace';
  let out = '';
  let index = 0;
  while (index < str.length) {
    const ch = str[index];
    if (ch !== '%') {
      out += ch;
      index++;
      continue;
    }
    const hex = str.substr(index + 1, 2);
    if (!/^[0-9a-fA-F]{2}$/.test(hex)) {
      out += ch;
      index++;
      continue;
    }
    // Collect a run of percent-encoded bytes and decode them.
    let bytes = [];
    let i = index;
    while (i < str.length && str[i] === '%' && /^[0-9a-fA-F]{2}$/.test(str.substr(i + 1, 2))) {
      bytes.push(parseInt(str.substr(i + 1, 2), 16));
      i += 3;
    }
    if (encoding === 'utf-8') {
      out += Buffer.from(bytes).toString('utf8');
    } else {
      out += Buffer.from(bytes).toString(encoding);
    }
    index = i;
  }
  return out;
}

/**
 * urllib.parse.quote with the default safe="/" and the redirect call's
 * encoding="iso-8859-1", safe=string.punctuation.
 */
const STRING_PUNCTUATION = '!"#$%&\'()*+,-./:;<=>?@[\\]^_`{|}~';

function quote(str, safe, encoding, errors) {
  safe = safe === undefined ? '/' : safe;
  encoding = encoding || 'utf-8';
  errors = errors || 'strict';
  let allowed = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_.~-';
  for (const ch of safe) {
    if (allowed.indexOf(ch) === -1) allowed += ch;
  }
  let bytes;
  if (encoding === 'iso-8859-1') {
    // str.encode('iso-8859-1'): every character must fit in one byte.
    bytes = [];
    for (const ch of str) {
      const cp = ch.codePointAt(0);
      if (cp > 0xff) {
        throw new PyError('UnicodeEncodeError',
          "'latin-1' codec can't encode character '\\u" +
          cp.toString(16).padStart(4, '0') + "' in position " + i +
          ': ordinal not in range(256)');
      }
      bytes.push(cp);
    }
  } else {
    bytes = Buffer.from(str, encoding);
  }
  let out = '';
  for (const byte of bytes) {
    const ch = String.fromCharCode(byte);
    if (allowed.indexOf(ch) !== -1) {
      out += ch;
    } else {
      out += '%' + byte.toString(16).toUpperCase().padStart(2, '0');
    }
  }
  return out;
}

/**
 * urllib.parse._checknetloc: reject a netloc that turns into one of the
 * URL delimiters under NFKC normalization.
 */
function checknetloc(netloc) {
  if (netloc === '' || isAscii(netloc)) return;
  // Looking for characters like \u2100 that expand to 'a/c'.
  // IDNA uses NFKC equivalence, so normalize for this check.
  let normalized = netloc;
  for (const c of ['@', ':', '#', '?']) {
    normalized = normalized.split(c).join('');
  }
  const netloc2 = normalized.normalize('NFKC');
  if (normalized === netloc2) return;
  for (const c of '/?#@:') {
    if (netloc2.includes(c)) {
      throw new ValueError("netloc '" + netloc + "' contains invalid " +
        'characters under NFKC normalization');
    }
  }
}

/** Whether a string holds only ASCII characters. */
function isAscii(text) {
  return [...text].every((c) => c.codePointAt(0) < 0x80);
}

/**
 * urllib.parse._check_bracketed_netloc and _check_bracketed_host: what is
 * allowed inside the square brackets of a netloc.
 */
function checkBracketedNetloc(netloc) {
  const hostnameAndPort = netloc.slice(netloc.lastIndexOf('@') + 1);
  const firstBracket = hostnameAndPort.indexOf('[');
  if (firstBracket !== -1) {
    // No data is allowed before a bracket.
    if (firstBracket !== 0) {
      throw new ValueError('Invalid IPv6 URL');
    }
    const closeBracket = hostnameAndPort.indexOf(']');
    const hostname = hostnameAndPort.slice(1, closeBracket);
    const port = hostnameAndPort.slice(closeBracket + 1);
    // No data is allowed after the bracket but before the port delimiter.
    if (port !== '' && !port.startsWith(':')) {
      throw new ValueError('Invalid IPv6 URL');
    }
    checkBracketedHost(hostname);
  } else {
    const hostname = hostnameAndPort.split(':')[0];
    checkBracketedHost(hostname);
  }
}

/** _check_bracketed_host: a bracketed host is an IPv6 literal or an IPvFuture. */
function checkBracketedHost(hostname) {
  if (hostname.startsWith('v')) {
    // \Av[a-fA-F0-9]+\..+\Z
    const match = /^v[a-fA-F0-9]+\.(.+)$/.exec(hostname);
    if (match === null || match[1].includes('\n')) {
      throw new ValueError('IPvFuture address is invalid');
    }
    return;
  }
  const address = parseIpAddress(hostname);
  if (address === 'ipv4') {
    throw new ValueError('An IPv4 address cannot be in brackets');
  }
  if (address === null) {
    throw new ValueError("'" + hostname + "' does not appear to be an IPv4 or IPv6 address");
  }
}

/**
 * ipaddress.ip_address: return the address family of a literal, or null when
 * the literal is neither form.  Only the strict dotted quad counts as IPv4.
 */
function parseIpAddress(literal) {
  if (literal === '') return null;
  const parts = literal.split('.');
  if (parts.length === 4) {
    let ok = true;
    for (const part of parts) {
      if (!/^[0-9]+$/.test(part) || Number(part) > 255 || (part.length > 1 && part[0] === '0')) {
        ok = false;
        break;
      }
    }
    if (ok) return 'ipv4';
  }
  return isIpv6Literal(literal) ? 'ipv6' : null;
}

/**
 * Whether a literal parses as an IPv6 address, with the address forms
 * ipaddress.IPv6Address accepts: up to eight groups of four hex digits, a
 * single "::" that stands for the missing groups, an optional trailing IPv4
 * part and an optional zone after a "%".
 */
function isIpv6Literal(literal) {
  if (literal.includes('%')) {
    // IPv6Address accepts a zone identifier; the address itself comes first.
    literal = literal.slice(0, literal.indexOf('%'));
  }
  if (!/^[0-9a-fA-F:.]+$/.test(literal)) return false;
  const doubleColonCount = (literal.match(/::/g) || []).length;
  if (doubleColonCount > 1) return false;
  const hasIpv4Tail = /((^|:)\d+\.\d+\.\d+\.\d+)$/.test(literal);
  const head = hasIpv4Tail ? literal.slice(0, literal.lastIndexOf(':')) : literal;
  const tailGroups = hasIpv4Tail ? 2 : 0;
  let groups;
  if (literal.includes('::')) {
    const [left, right] = literal.split('::');
    const leftParts = left === '' ? [] : left.split(':');
    const rightParts = right === '' ? [] : right.split(':');
    if (hasIpv4Tail) {
      // The IPv4 part is the last two groups of the right half.
      const ipv4 = rightParts.pop();
      if (ipv4 === undefined || !/^\d+\.\d+\.\d+\.\d+$/.test(ipv4)) return false;
    }
    groups = leftParts.length + rightParts.length + tailGroups;
    if (groups > 7) return false;
    const bad = leftParts.concat(rightParts).some((p) => !/^[0-9a-fA-F]{1,4}$/.test(p));
    if (bad) return false;
    return true;
  }
  if (hasIpv4Tail) {
    const groups2 = head.split(':');
    const ipv4 = groups2.pop();
    if (ipv4 === undefined || !/^\d+\.\d+\.\d+\.\d+$/.test(ipv4)) return false;
    if (groups2.length + 2 !== 8) return false;
    return groups2.every((p) => /^[0-9a-fA-F]{1,4}$/.test(p));
  }
  groups = literal.split(':');
  if (groups.length !== 8) return false;
  return groups.every((p) => /^[0-9a-fA-F]{1,4}$/.test(p));
}

/**
 * urllib.parse.urlsplit, with the unsafe byte removal and netloc checks.
 */
function urlsplit(url, scheme, allowFragments) {
  if (scheme === undefined) scheme = '';
  if (allowFragments === undefined) allowFragments = true;
  // _coerce_args + the removal of \t \r \n (bpo-43882).
  for (const b of ['\t', '\r', '\n']) {
    url = url.split(b).join('');
    scheme = scheme.split(b).join('');
  }
  let netloc = '';
  let fragment = '';
  let query = '';
  const index = url.indexOf(':');
  if (index > 0) {
    let allSchemeChars = true;
    for (const c of url.slice(0, index)) {
      if (!/[a-zA-Z0-9+.-]/.test(c)) { allSchemeChars = false; break; }
    }
    if (allSchemeChars) {
      scheme = url.slice(0, index).toLowerCase();
      url = url.slice(index + 1);
    }
  }
  if (url.startsWith('//')) {
    [netloc, url] = splitnetloc(url, 2);
    if ((netloc.includes('[') && !netloc.includes(']')) ||
        (netloc.includes(']') && !netloc.includes('['))) {
      throw new ValueError('Invalid IPv6 URL');
    }
    if (netloc.includes('[') && netloc.includes(']')) {
      checkBracketedNetloc(netloc);
    }
  }
  if (allowFragments && url.indexOf('#') !== -1) {
    const i = url.indexOf('#');
    fragment = url.slice(i + 1);
    url = url.slice(0, i);
  }
  if (url.indexOf('?') !== -1) {
    const i = url.indexOf('?');
    query = url.slice(i + 1);
    url = url.slice(0, i);
  }
  checknetloc(netloc);
  return { scheme, netloc, path: url, query, fragment };
}

/** urllib.parse._splitnetloc. */
function splitnetloc(url, start) {
  let delim = url.length;
  for (const c of ['/', '?', '#']) {
    const wdelim = url.indexOf(c, start);
    if (wdelim >= 0) delim = Math.min(delim, wdelim);
  }
  return [url.slice(start, delim), url.slice(delim)];
}

/** urllib.parse.urlparse (with the params component). */
function urlparse(url, scheme, allowFragments) {
  const split = urlsplit(url, scheme, allowFragments);
  const [path, params] = splitparams(split.path);
  return {
    scheme: split.scheme,
    netloc: split.netloc,
    path,
    params,
    query: split.query,
    fragment: split.fragment,
  };
}

/** urllib.parse._splitparams. */
function splitparams(url) {
  let i;
  if (url.indexOf('/') !== -1) {
    i = url.indexOf(';', url.lastIndexOf('/'));
    if (i < 0) return [url, ''];
  } else {
    i = url.indexOf(';');
  }
  return [url.slice(0, i), url.slice(i + 1)];
}

/** urllib.parse.urlunparse for a 6-tuple. */
function urlunparse(parts) {
  const scheme = parts[0];
  const netloc = parts[1];
  let path = parts[2];
  const params = parts[3];
  const query = parts[4];
  const fragment = parts[5];
  let url = '';
  if (netloc || (path && path.startsWith('//'))) {
    if (path && !path.startsWith('/')) path = '/' + path;
    url = '//' + (netloc || '') + path;
  } else {
    url = path;
  }
  if (params) url += ';' + params;
  url = (scheme ? scheme + ':' : '') + url;
  if (query) url += '?' + query;
  if (fragment) url += '#' + fragment;
  return url;
}

const USES_RELATIVE = new Set(['', 'ftp', 'http', 'gopher', 'nntp', 'imap',
  'wais', 'file', 'https', 'shttp', 'mms', 'prospero', 'rtsp', 'rtspu', 'sftp',
  'svn', 'svn+ssh', 'ws', 'wss']);
const USES_NETLOC = new Set(['ftp', 'http', 'gopher', 'nntp', 'telnet',
  'imap', 'wais', 'file', 'mms', 'https', 'shttp', 'snews', 'prospero',
  'rtsp', 'rtspu', 'rsync', 'svn', 'svn+ssh', 'sftp', 'nfs', 'git', 'git+ssh',
  'ws', 'wss']);

/** urllib.parse.urljoin (RFC 3986). */
function urljoin(base, url) {
  if (!base) return url;
  if (!url) return base;
  const b = urlparse(base, '', true);
  const s = urlparse(url, b.scheme, true);

  if (s.scheme !== b.scheme || !USES_RELATIVE.has(s.scheme)) {
    return url;
  }
  if (USES_NETLOC.has(s.scheme)) {
    if (s.netloc) {
      return urlunparse([s.scheme, s.netloc, s.path, s.params, s.query, s.fragment]);
    }
  }
  const netloc = b.netloc;
  if (!s.path && !s.params) {
    let path = b.path;
    const params = b.params;
    let query = s.query;
    if (!query) query = b.query;
    return urlunparse([s.scheme, netloc, path, params, query, s.fragment]);
  }

  const baseParts = b.path.split('/');
  if (baseParts[baseParts.length - 1] !== '') {
    baseParts.pop();
  }

  let segments;
  if (s.path.slice(0, 1) === '/') {
    segments = s.path.split('/');
  } else {
    segments = baseParts.concat(s.path.split('/'));
    // filter out elements that would cause redundant slashes on re-joining
    segments = [].concat(segments.slice(0, 1),
      segments.slice(1, -1).filter((x) => x !== ''), segments.slice(-1));
  }

  const resolvedPath = [];
  for (const seg of segments) {
    if (seg === '..') {
      resolvedPath.pop();
    } else if (seg === '.') {
      continue;
    } else {
      resolvedPath.push(seg);
    }
  }
  if (['.', '..'].includes(segments[segments.length - 1])) {
    resolvedPath.push('');
  }
  return urlunparse([s.scheme, netloc, resolvedPath.join('/') || '/',
    s.params, s.query, s.fragment]);
}

// ---------------------------------------------------------------------------
// urllib.request.Request
// ---------------------------------------------------------------------------

class Request {
  constructor(url, data, headers, originReqHost, unverifiable, method) {
    this.headers = {};
    this.unredirectedHdrs = {};
    this._data = data === undefined ? null : data;
    this._tunnelHost = null;
    if (headers) {
      for (const key of Object.keys(headers)) {
        this.addHeader(key, headers[key]);
      }
    }
    // self.full_url = url comes first: the origin host is derived from it.
    this.fullUrl = url;
    this.originReqHost = originReqHost === undefined ? requestHost(this) : originReqHost;
    this.unverifiable = unverifiable === true;
    if (method !== undefined) this.method = method;
  }

  get fullUrl() {
    if (this.fragment) {
      return this._fullUrl + '#' + this.fragment;
    }
    return this._fullUrl;
  }

  set fullUrl(url) {
    this._fullUrl = url;
    [this._fullUrl, this.fragment] = splittag(this._fullUrl);
    this._parse();
  }

  _parse() {
    [this.type, this.rest] = splittype(this._fullUrl);
    if (this.type === null) {
      throw new ValueError('unknown url type: ' + pyRepr(this.fullUrl));
    }
    [this.host, this.selector] = splithost(this.rest);
    if (this.host) {
      this.host = unquote(this.host);
    }
  }

  getMethod() {
    return this._data !== null ? 'POST' : 'GET';
  }

  addHeader(key, val) {
    this.headers[capitalize(key)] = val;
  }

  addUnredirectedHeader(key, val) {
    this.unredirectedHdrs[capitalize(key)] = val;
  }

  hasHeader(headerName) {
    return Object.prototype.hasOwnProperty.call(this.headers, headerName) ||
      Object.prototype.hasOwnProperty.call(this.unredirectedHdrs, headerName);
  }
}

/** str.capitalize(). */
function capitalize(text) {
  return text.charAt(0).toUpperCase() + text.slice(1).toLowerCase();
}

/** urllib.request.request_host: the lowercased netloc of the full URL. */
function requestHost(request) {
  const parsed = urlparse(request.fullUrl, '', true);
  let host = parsed.netloc;
  if (host === '') {
    host = request.headers['Host'] || '';
  }
  // Remove the port, if present.
  host = host.replace(/:\d{1,5}$/, '');
  return host.toLowerCase();
}

// ---------------------------------------------------------------------------
// urlopen: the OpenerDirector for the schemes LinkFinder can receive
// ---------------------------------------------------------------------------

const MAXLINE = 65536;
const MAXHEADERS = 100;

/** The CA bundle CPython's default SSL context would load. */
let systemCa = null;
function loadSystemCa() {
  if (systemCa !== null) return systemCa;
  const candidates = [];
  if (process.env.SSL_CERT_FILE) candidates.push(process.env.SSL_CERT_FILE);
  candidates.push('/etc/ssl/certs/ca-certificates.crt', '/etc/pki/tls/certs/ca-bundle.crt',
    '/etc/ssl/ca-bundle.pem', '/etc/pki/tls/cacert.pem', '/etc/ssl/cert.pem');
  for (const candidate of candidates) {
    try {
      const data = fs.readFileSync(candidate);
      systemCa = data;
      return systemCa;
    } catch (e) {
      // try the next location
    }
  }
  systemCa = [];
  return systemCa;
}

/**
 * socket.create_connection(): resolve, set the timeout, connect.
 * Errors map to the exceptions CPython raises.
 */
function createConnection(host, port, timeoutSeconds) {
  return new Promise((resolve, reject) => {
    // settimeout() happens before connect, so its errors come first.
    let timeoutMs = null;
    if (timeoutSeconds !== null && timeoutSeconds !== undefined) {
      try {
        timeoutMs = checkSocketTimeout(timeoutSeconds);
      } catch (e) {
        reject(e);
        return;
      }
    }
    const doConnect = (address) => {
      let timer = null;
      const socket = new net.Socket();
      socket.setNoDelay(true);
      const fail = (err) => {
        socket.destroy();
        if (timer) clearTimeout(timer);
        reject(err);
      };
      if (timeoutMs === 0) {
        // A zero timeout makes the socket non-blocking: connect() reports
        // EINPROGRESS right away.
        setImmediate(() => fail(new PyOSError(115, 'Operation now in progress')));
        return;
      }
      if (timeoutMs !== null) {
        timer = setTimeout(() => {
          socket.destroy();
          reject(new PySocketTimeout('timed out'));
        }, timeoutMs);
      }
      socket.once('error', (err) => {
        if (timer) clearTimeout(timer);
        reject(mapConnectError(err, host));
      });
      // The C library truncates the port of a sockaddr to 16 bits, so a
      // port given as more than 65535 wraps around, as getaddrinfo does for
      // CPython.
      socket.connect(port & 0xffff, address, () => {
        if (timer) clearTimeout(timer);
        socket.setTimeout(0);
        resolve(socket);
      });
    };
    dnsLookup(host).then((address) => doConnect(address), reject);
  });
}

/** socket.gethostbyname: the first A record, like create_connection uses. */
function dnsLookup(host) {
  return new Promise((resolve, reject) => {
    const opts = { family: 0 };
    require('dns').lookup(host, opts, (err, address, family) => {
      if (err) {
        reject(mapDnsError(err, host));
        return;
      }
      resolve(address);
    });
  });
}

/** Map Node's connect errors onto CPython's OSError texts. */
const ERRNO_MAP = {
  ECONNREFUSED: [111, 'Connection refused'],
  EACCES: [13, 'Permission denied'],
  EADDRNOTAVAIL: [99, 'Cannot assign requested address'],
  ETIMEDOUT: [110, 'Connection timed out'],
  ENETUNREACH: [101, 'Network is unreachable'],
  EHOSTUNREACH: [113, 'No route to host'],
  ENETDOWN: [100, 'Network is down'],
  EAFNOSUPPORT: [97, 'Address family not supported by protocol'],
};

function mapConnectError(err, host) {
  const mapped = ERRNO_MAP[err.code];
  if (mapped) return new PyOSError(mapped[0], mapped[1]);
  if (err.code === 'ECONNRESET') {
    return new PyOSError(104, 'Connection reset by peer');
  }
  return new PyOSError(null, err.message);
}

function mapDnsError(err, host) {
  if (err.code === 'ENOTFOUND') {
    return new PyGaierror(-2, 'Name or service not known');
  }
  if (err.code === 'EAI_AGAIN') {
    return new PyGaierror(-3, 'Temporary failure in name resolution');
  }
  return new PyGaierror(null, err.message);
}

/**
 * socket.settimeout: a negative value raises ValueError, huge values
 * OverflowError, exactly like _PyTime_FromSecondsObject.
 */
function checkSocketTimeout(timeoutSeconds) {
  const value = Number(timeoutSeconds);
  if (value < 0) {
    throw new ValueError('Timeout value out of range');
  }
  // _PyTime_t is a 64-bit nanosecond counter.
  const LIMIT = 9223372036.854775807;
  if (value > LIMIT || value < -LIMIT) {
    throw new OverflowError('timestamp too large to convert to C _PyTime_t');
  }
  return value * 1000;
}

// ---------------------------------------------------------------------------
// http.client's HTTPConnection over a raw socket
// ---------------------------------------------------------------------------

class HTTPConnection {
  constructor(host, port, timeout, secure, context) {
    this.timeout = timeout;
    this.secure = secure;
    this.context = context;
    this.sock = null;
    this.defaultPort = secure ? 443 : 80;
    [this.host, this.port] = this.getHostPort(host, port);
    this.validateHost(this.host);
  }

  /** http.client._get_hostport. */
  getHostPort(host, port) {
    if (port === null || port === undefined) {
      const i = host.lastIndexOf(':');
      const j = host.lastIndexOf(']');
      if (i > j) {
        const text = host.slice(i + 1);
        try {
          port = Number(pyInt(text));
        } catch (e) {
          if (!(e instanceof ValueError)) throw e;
          if (text === '') {
            // http://foo.com:/ == http://foo.com/
            port = this.defaultPort;
          } else {
            throw new InvalidURL("nonnumeric port: '" + text + "'");
          }
        }
        host = host.slice(0, i);
      } else {
        port = this.defaultPort;
      }
    }
    if (host.length > 0 && host[0] === '[' && host[host.length - 1] === ']') {
      host = host.slice(1, -1);
    }
    return [host, port];
  }

  /** http.client._validate_host: no control characters in the host. */
  validateHost(host) {
    const match = /[\x00-\x20\x7f]/.exec(host);
    if (match !== null) {
      throw new InvalidURL("URL can't contain control characters. " + host +
        " (found at least " + pyRepr(match[0]) + ')');
    }
  }

  /** connect(): the host and port were parsed when the connection was made. */
  async connect() {
    let sock = await createConnection(this.host, this.port, this.timeout);
    if (this.secure) {
      sock = await this.wrapTls(sock, this.host);
    }
    this.sock = sock;
  }

  wrapTls(sock, serverHostname) {
    return new Promise((resolve, reject) => {
      const ca = loadSystemCa();
      const options = {
        socket: sock,
        rejectUnauthorized: true,
        serverName: serverHostname,
        host: serverHostname,
        ALPNProtocols: ['http/1.1'],
      };
      if (ca.length > 0) options.ca = ca;
      const tlsSocket = tls.connect(options, () => resolve(tlsSocket));
      tlsSocket.once('error', (err) => {
        tlsSocket.destroy();
        reject(mapTlsError(err));
      });
    });
  }

  /** Validate the request line and send the request bytes. */
  async request(method, url, headers) {
    if (/[\x00-\x1f]/.test(method)) {
      throw new ValueError("method can't contain control characters. " + method);
    }
    if (/[\x00-\x20\x7f]/.test(url)) {
      const match = /[\x00-\x20\x7f]/.exec(url);
      throw new InvalidURL("URL can't contain control characters. " + url +
        " (found at least " + pyRepr(match[0]) + ')');
    }
    if (this.sock === null) {
      await this.connect();
    }
    const parts = [method + ' ' + url + ' HTTP/1.1'];
    for (const name of Object.keys(headers)) {
      parts.push(name + ': ' + headers[name]);
    }
    parts.push('', '');
    const data = Buffer.from(parts.join('\r\n'), 'latin1');
    await this.writeAll(data);
  }

  writeAll(data) {
    return new Promise((resolve, reject) => {
      const fail = (err) => {
        reject(mapConnectError(err));
      };
      const ok = this.sock.write(data);
      if (ok) {
        resolve();
      } else {
        this.sock.once('drain', () => resolve());
      }
      this.sock.once('error', fail);
    });
  }

  close() {
    if (this.sock) {
      this.sock.destroy();
      this.sock = null;
    }
  }
}

function mapTlsError(err) {
  // SSLError texts are not compared by the verifier; keep CPython's shape.
  const code = err.code === 'ERR_TLS_CERT_ALTNAME_INVALID' ? 'CERTIFICATE_VERIFY_FAILED' : null;
  return new PyOSError(null, '[SSL: ' + (code || 'SSL_ERROR') + '] ' + err.message);
}

/** http.client.UnknownProtocol: str() is the version string. */
class UnknownProtocol extends HTTPException {
  constructor(version) {
    super('UnknownProtocol', version);
    this.version = version;
  }
}

/** str.split(None, maxsplit) with runs of ASCII whitespace as separators. */
function splitWhitespace(text, maxsplit) {
  const parts = [];
  let i = 0;
  while (i < text.length) {
    while (i < text.length && /\s/.test(text[i])) i++;
    if (i >= text.length) break;
    if (maxsplit !== undefined && maxsplit !== null && parts.length === maxsplit) {
      parts.push(text.slice(i));
      return parts;
    }
    let start = i;
    while (i < text.length && !/\s/.test(text[i])) i++;
    parts.push(text.slice(start, i));
  }
  return parts;
}

// ---------------------------------------------------------------------------
// Reading from the socket, with the socket timeout applied per operation
// ---------------------------------------------------------------------------

class SocketReader {
  constructor(socket, timeoutSeconds) {
    this.socket = socket;
    this.timeoutSeconds = timeoutSeconds === undefined ? null : timeoutSeconds;
    this.ended = false;
    this.buffer = Buffer.alloc(0);
    this.waiters = [];
    this.socket.on('data', (chunk) => {
      this.buffer = this.buffer.length === 0 ? chunk
        : Buffer.concat([this.buffer, chunk]);
      this.flushWaiters();
    });
    this.socket.on('end', () => {
      this.ended = true;
      this.flushWaiters();
    });
    this.socket.on('error', () => {
      this.ended = true;
      this.flushWaiters();
    });
  }

  flushWaiters() {
    while (this.waiters.length > 0) {
      const waiter = this.waiters[0];
      const result = waiter.check();
      if (result !== undefined) {
        this.waiters.shift();
        clearTimeout(waiter.timer);
        waiter.resolve(result);
      } else {
        break;
      }
    }
  }

  /**
   * Read up to `size` bytes (or to EOF when size is null), applying the
   * socket timeout like CPython does.
   */
  read(size) {
    return new Promise((resolve, reject) => {
      const waiter = {
        check: () => {
          if (size !== null && this.buffer.length >= size) {
            const out = this.buffer.slice(0, size);
            this.buffer = this.buffer.slice(size);
            return out;
          }
          if (this.ended) {
            const out = this.buffer;
            this.buffer = Buffer.alloc(0);
            return out;
          }
          return undefined;
        },
        resolve,
        timer: null,
      };
      if (this.timeoutSeconds !== null && this.timeoutSeconds !== undefined) {
        const ms = Number(this.timeoutSeconds) * 1000;
        if (ms === 0) {
          // A zero timeout makes the socket non-blocking.
          setImmediate(() => reject(new PySocketTimeout('timed out')));
          return;
        }
        waiter.timer = setTimeout(() => {
          this.waiters.splice(this.waiters.indexOf(waiter), 1);
          reject(new PySocketTimeout('timed out'));
        }, ms);
      }
      this.waiters.push(waiter);
      this.flushWaiters();
    });
  }

  /** Wait until the condition over the buffer holds, without consuming. */
  waitFor(check) {
    return new Promise((resolve, reject) => {
      const waiter = {
        check: () => (check() ? true : undefined),
        resolve,
        timer: null,
      };
      if (this.timeoutSeconds !== null && this.timeoutSeconds !== undefined) {
        const ms = Number(this.timeoutSeconds) * 1000;
        if (ms === 0) {
          // A zero timeout makes the socket non-blocking.
          setImmediate(() => reject(new PySocketTimeout('timed out')));
          return;
        }
        waiter.timer = setTimeout(() => {
          this.waiters.splice(this.waiters.indexOf(waiter), 1);
          reject(new PySocketTimeout('timed out'));
        }, ms);
      }
      this.waiters.push(waiter);
      this.flushWaiters();
    });
  }

  /** fp.readline(limit): read up to the next LF, included. */
  async readline(limit) {
    for (;;) {
      const index = this.buffer.indexOf(0x0a);
      if (index !== -1 && index < limit) {
        const chunk = this.buffer.slice(0, index + 1);
        this.buffer = this.buffer.slice(index + 1);
        return chunk;
      }
      if (this.buffer.length >= limit) {
        const chunk = this.buffer.slice(0, limit);
        this.buffer = this.buffer.slice(limit);
        return chunk;
      }
      if (this.ended) {
        const chunk = this.buffer;
        this.buffer = Buffer.alloc(0);
        return chunk;
      }
      await this.waitFor(() => this.buffer.indexOf(0x0a) !== -1 ||
        this.buffer.length >= limit || this.ended);
    }
  }

  close() {
    this.socket.destroy();
  }
}

// ---------------------------------------------------------------------------
// http.client's header parsing (email.message.Message)
// ---------------------------------------------------------------------------

class HTTPMessage {
  constructor() {
    this.pairs = [];
  }

  /** Append a header, preserving the order and duplicates. */
  append(name, value) {
    this.pairs.push([name, value]);
  }

  /** email.message.Message.get: case insensitive, first match. */
  get(name, failobj) {
    for (const [key, value] of this.pairs) {
      if (key.toLowerCase() === name.toLowerCase()) return value;
    }
    return failobj === undefined ? null : failobj;
  }

  has(name) {
    return this.get(name, null) !== null;
  }

  /** Case insensitive access, like msg['location']. */
  getByName(name) {
    return this.get(name);
  }
}

/**
 * Read the response, exactly like http.client.HTTPResponse does.
 */
class HTTPResponse {
  constructor(reader, method) {
    this.reader = reader;
    this._method = method;
    this.length = null;
    this.chunked = false;
    this.chunkLeft = null;
    this.willClose = false;
    this.headers = null;
  }

  async begin() {
    if (this.headers !== null) return;
    for (;;) {
      const [version, status, reason] = await this.readStatus();
      if (status !== 100) {
        this.version = version;
        this.status = status;
        this.reason = reason.trim();
        break;
      }
      // Skip the 100 response's headers.
      await this.readHeaderBlock();
    }
    if (this.version === 'HTTP/1.0' || this.version === 'HTTP/0.9') {
      this.versionNum = 10;
    } else if (this.version.startsWith('HTTP/1.')) {
      this.versionNum = 11;
    } else {
      throw new UnknownProtocol(this.version);
    }
    this.headers = await this.readHeaderBlock();

    const trEnc = this.headers.get('transfer-encoding');
    if (trEnc !== null && trEnc.toLowerCase() === 'chunked') {
      this.chunked = true;
      this.chunkLeft = null;
    } else {
      this.chunked = false;
    }
    this.willClose = this.checkClose();

    this.length = null;
    const length = this.headers.get('content-length');
    if (length !== null && length !== '' && !this.chunked) {
      if (/^\s*[+-]?\d+\s*$/.test(String(length))) {
        const parsed = Number(length);
        if (parsed >= 0) this.length = parsed;
      }
    }
    if (this.status === 204 || this.status === 304 ||
        (this.status >= 100 && this.status < 200) || this._method === 'HEAD') {
      this.length = 0;
    }
    if (!this.willClose && !this.chunked && this.length === null) {
      this.willClose = true;
    }
  }

  async readStatus() {
    const raw = await this.reader.readline(MAXLINE + 1);
    if (raw.length > MAXLINE) {
      throw new LineTooLong('status line');
    }
    const line = raw.toString('latin1');
    if (line === '') {
      throw new RemoteDisconnected('Remote end closed connection without response');
    }
    // line.split(None, 2), with the reason keeping its trailing whitespace.
    let version;
    let status;
    let reason;
    const parts = splitWhitespace(line, 2);
    if (parts.length === 3) {
      version = parts[0];
      status = parts[1];
      reason = parts[2];
    } else if (parts.length === 2) {
      version = parts[0];
      status = parts[1];
      reason = '';
    } else {
      version = '';
      status = '';
      reason = '';
    }
    if (!version.startsWith('HTTP/')) {
      throw new BadStatusLine(line);
    }
    if (!/^\d+$/.test(status) || Number(status) < 100 || Number(status) > 999) {
      throw new BadStatusLine(line);
    }
    return [version, Number(status), reason];
  }

  async readHeaderBlock() {
    const message = new HTTPMessage();
    let count = 0;
    for (;;) {
      const raw = await this.reader.readline(MAXLINE + 1);
      if (raw.length > MAXLINE) {
        throw new LineTooLong('header line');
      }
      count++;
      if (count > MAXHEADERS) {
        throw new HTTPException('got more than 100 headers');
      }
      const line = raw.toString('latin1');
      if (line === '\r\n' || line === '\n') break;
      // email.parser: folded lines continue the previous header.
      if (line.startsWith(' ') || line.startsWith('\t')) {
        if (message.pairs.length > 0) {
          const last = message.pairs[message.pairs.length - 1];
          last[1] += '\n ' + line.replace(/\r?\n$/, '');
        }
        continue;
      }
      const index = line.indexOf(':');
      if (index === -1) {
        // A header line without a colon ends the header block, exactly as
        // the email parser treats it as the start of the body.
        break;
      }
      const name = line.slice(0, index);
      const value = line.slice(index + 1).replace(/\r?\n$/, '').replace(/^[ \t]+/, '');
      message.append(name, value);
    }
    return message;
  }

  checkClose() {
    const conn = this.headers.get('connection');
    if (this.versionNum === 11) {
      if (conn !== null && conn.toLowerCase().includes('close')) return true;
      return false;
    }
    if (this.headers.get('keep-alive') !== null) return false;
    if (conn !== null && conn.toLowerCase().includes('keep-alive')) return false;
    const pconn = this.headers.get('proxy-connection');
    if (pconn !== null && pconn.toLowerCase().includes('keep-alive')) return false;
    return true;
  }

  /** HTTPResponse.read(): the whole body for the unbounded case. */
  async read(amt) {
    if (this.reader === null) return Buffer.alloc(0);
    if (this._method === 'HEAD') {
      this.closeReader();
      return Buffer.alloc(0);
    }
    if (this.chunked) {
      return this.readChunked(amt === undefined ? null : amt);
    }
    if (amt !== null && amt !== undefined) {
      let size = amt;
      if (this.length !== null && size > this.length) size = this.length;
      const data = await this.reader.read(size);
      if (data.length === 0 && size > 0) {
        this.closeReader();
      } else if (this.length !== null) {
        this.length -= data.length;
        if (this.length === 0) this.closeReader();
      }
      return data;
    }
    let data;
    if (this.length === null) {
      data = await this.reader.read(null);
    } else {
      try {
        data = await this.safeRead(this.length);
      } catch (e) {
        if (e instanceof IncompleteRead) {
          this.closeReader();
        }
        throw e;
      }
      this.length = 0;
    }
    this.closeReader();
    return data;
  }

  async safeRead(amt) {
    const chunks = [];
    let remaining = amt;
    while (remaining > 0) {
      const chunk = await this.reader.read(remaining);
      if (chunk.length === 0) {
        throw new IncompleteRead(Buffer.concat(chunks), remaining);
      }
      chunks.push(chunk);
      remaining -= chunk.length;
    }
    return Buffer.concat(chunks);
  }

  async readNextChunkSize() {
    let line = await this.reader.readline(MAXLINE + 1);
    if (line.length > MAXLINE) {
      throw new LineTooLong('chunk size');
    }
    const i = line.indexOf(0x3b);
    if (i >= 0) line = line.slice(0, i);
    const text = line.toString('latin1').replace(/\r?\n$/, '');
    if (!/^[0-9a-fA-F]+$/.test(text)) {
      this.closeReader();
      throw new ValueError('invalid literal for int() with base 16: ' +
        pyRepr(line.toString('latin1')));
    }
    return parseInt(text, 16);
  }

  async readAndDiscardTrailer() {
    for (;;) {
      const line = await this.reader.readline(MAXLINE + 1);
      if (line.length > MAXLINE) {
        throw new LineTooLong('trailer line');
      }
      if (line.length === 0) break;
      const text = line.toString('latin1');
      if (text === '\r\n' || text === '\n') break;
    }
  }

  async getChunkLeft() {
    let chunkLeft = this.chunkLeft;
    if (!chunkLeft) {
      if (chunkLeft !== null) {
        await this.safeRead(2);
      }
      try {
        chunkLeft = await this.readNextChunkSize();
      } catch (e) {
        if (e instanceof ValueError) {
          throw new IncompleteRead(Buffer.alloc(0));
        }
        throw e;
      }
      if (chunkLeft === 0) {
        await this.readAndDiscardTrailer();
        this.closeReader();
        chunkLeft = null;
      }
      this.chunkLeft = chunkLeft;
    }
    return chunkLeft;
  }

  async readChunked(amt) {
    const value = [];
    try {
      for (;;) {
        const chunkLeft = await this.getChunkLeft();
        if (chunkLeft === null) break;
        if (amt !== null && amt <= chunkLeft) {
          value.push(await this.safeRead(amt));
          this.chunkLeft = chunkLeft - amt;
          break;
        }
        value.push(await this.safeRead(chunkLeft));
        if (amt !== null) amt -= chunkLeft;
        this.chunkLeft = 0;
      }
      return Buffer.concat(value);
    } catch (e) {
      if (e instanceof IncompleteRead) {
        throw new IncompleteRead(Buffer.concat(value));
      }
      throw e;
    }
  }

  closeReader() {
    if (this.reader !== null) {
      this.reader.close();
      this.reader = null;
    }
  }
}


// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// urllib.request's handlers: file, http/https, ftp
// ---------------------------------------------------------------------------

/** urllib.parse.url2pathname on posix: just unquote. */
function url2pathname(pathname) {
  return unquote(pathname);
}

/** urllib.request._splitport: split "host:port" at the last colon. */
function splitport(host) {
  const index = host.lastIndexOf(':');
  if (index >= 0) {
    return [host.slice(0, index), host.slice(index + 1)];
  }
  return [host, null];
}

/** The FileHandler's localhost names. */
let fileHandlerNames = null;
async function getFileHandlerNames() {
  if (fileHandlerNames !== null) return fileHandlerNames;
  const names = [];
  try {
    const info = await lookupAddresses('localhost');
    for (const address of info) names.push(address);
  } catch (e) {
    names.push('127.0.0.1');
  }
  try {
    const info = await lookupAddresses(require('os').hostname());
    for (const address of info) names.push(address);
  } catch (e) {
    // ignore, exactly like gethostbyname_ex
  }
  fileHandlerNames = names;
  return names;
}

/** Resolve a host to all its addresses, like gethostbyname_ex. */
function lookupAddresses(host) {
  return new Promise((resolve, reject) => {
    require('dns').lookup(host, { all: true }, (err, addresses) => {
      if (err) {
        reject(mapDnsError(err, host));
        return;
      }
      resolve(addresses.map((entry) => entry.address));
    });
  });
}

function mapFsError(err, filename) {
  const map = {
    ENOENT: [2, 'No such file or directory'],
    EISDIR: [21, 'Is a directory'],
    EACCES: [13, 'Permission denied'],
    ENOTDIR: [20, 'Not a directory'],
    ELOOP: [40, 'Too many levels of symbolic links'],
    ENAMETOOLONG: [36, 'File name too long'],
    EPERM: [1, 'Operation not permitted'],
  };
  const mapped = map[err.code];
  if (mapped) return new PyOSError(mapped[0], mapped[1], filename);
  return new PyOSError(null, err.message, filename);
}

/** urllib.request.FileHandler.file_open / open_local_file. */
async function fileOpen(req, timeout) {
  const url = req.selector;
  if (url.startsWith('//') && url[2] !== '/' && req.host && req.host !== 'localhost') {
    const names = await getFileHandlerNames();
    if (names.indexOf(req.host) === -1) {
      throw new URLError(new PyError('str', 'file:// scheme is supported only on localhost'));
    }
  }
  return openLocalFile(req);
}

async function openLocalFile(req) {
  const host = req.host;
  const filename = req.selector;
  const localfile = url2pathname(filename);
  let stats;
  try {
    stats = fs.statSync(localfile);
  } catch (err) {
    throw new URLError(mapFsError(err, localfile));
  }
  let targetHost = host;
  let port = null;
  if (host) {
    [targetHost, port] = splitport(host);
  }
  let ok = false;
  if (!targetHost) {
    ok = true;
  } else if (!port) {
    try {
      const address = await resolveSingle(targetHost);
      const names = await getFileHandlerNames();
      ok = names.indexOf(address) !== -1;
    } catch (e) {
      ok = false;
    }
  }
  if (!ok) {
    throw new URLError(new PyError('str', 'file not on local host'));
  }
  // CPython opens the file with open(..., 'rb'), which fails for a
  // directory with IsADirectoryError; the failure is wrapped in URLError.
  if (stats.isDirectory()) {
    throw new URLError(new PyOSError(21, 'Is a directory', localfile));
  }
  let fd;
  try {
    fd = fs.openSync(localfile, 'r');
  } catch (err) {
    throw new URLError(mapFsError(err, localfile));
  }
  const headers = new HTTPMessage();
  headers.append('Content-type', guessMimetype(filename));
  headers.append('Content-length', String(stats.size));
  headers.append('Last-modified', formatDate(stats.mtimeMs));
  const origurl = host ? 'file://' + host + filename : 'file://' + filename;
  return new URLLikeResponse(async () => {
    try {
      return fs.readFileSync(localfile);
    } catch (err) {
      throw mapFsError(err, localfile);
    } finally {
      try { fs.closeSync(fd); } catch (e) { /* already closed */ }
    }
  }, headers, origurl);
}

/** Resolve a host to one address, like socket.gethostbyname. */
function resolveSingle(host) {
  return new Promise((resolve, reject) => {
    require('dns').lookup(host, (err, address) => {
      if (err) {
        reject(mapDnsError(err, host));
        return;
      }
      resolve(address);
    });
  });
}

/** email.utils.formatdate(ts, usegmt=True): "Mon, 01 Jan 2001 00:00:00 GMT". */
function formatDate(mtimeMs) {
  const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep',
    'Oct', 'Nov', 'Dec'];
  const d = new Date(mtimeMs);
  const pad = (n) => String(n).padStart(2, '0');
  return days[(d.getUTCDay() + 6) % 7] + ', ' + pad(d.getUTCDate()) + ' ' +
    months[d.getUTCMonth()] + ' ' + d.getUTCFullYear() + ' ' +
    pad(d.getUTCHours()) + ':' + pad(d.getUTCMinutes()) + ':' +
    pad(d.getUTCSeconds()) + ' GMT';
}

/** mimetypes.guess_type, for the file handler's headers. */
function guessMimetype(filename) {
  const ext = (/\.([^.\\/]*)$/.exec(filename) || [null, ''])[1].toLowerCase();
  const types = {
    js: 'application/javascript', html: 'text/html', htm: 'text/html',
    css: 'text/css', txt: 'text/plain', json: 'application/json',
    xml: 'text/xml', jpg: 'image/jpeg', png: 'image/png', gif: 'image/gif',
    svg: 'image/svg+xml', pdf: 'application/pdf',
  };
  return types[ext] || 'text/plain';
}

// ---------------------------------------------------------------------------

/** A response with read() and info(), like urllib's addinfourl. */
class URLLikeResponse {
  constructor(readFn, headers, url) {
    this._readFn = readFn;
    this.headers = headers;
    this.url = url;
    this.msg = '';
  }

  async read() {
    if (!this._readFn) return Buffer.alloc(0);
    const fn = this._readFn;
    this._readFn = null;
    return fn();
  }

  info() {
    return this.headers;
  }
}

// ---------------------------------------------------------------------------

/** urllib.request._splitattr: "/path;type=i" -> ("/path", ["type=i"]). */
function splitattr(path) {
  const attrs = [];
  const parts = path.split(';');
  path = parts[0];
  for (let i = 1; i < parts.length; i++) attrs.push(parts[i]);
  return [path, attrs];
}

/** urllib.request._splitvalue: "type=i" -> ("type", "i"). */
function splitvalue(attr) {
  const index = attr.indexOf('=');
  if (index >= 0) {
    return [attr.slice(0, index), attr.slice(index + 1)];
  }
  return [attr, null];
}

// ---------------------------------------------------------------------------
// urllib.request.OpenerDirector for the schemes LinkFinder uses
// ---------------------------------------------------------------------------

const REDIRECT_CODES = [301, 302, 303, 307, 308];
const MAX_REPEATS = 4;
const MAX_REDIRECTIONS = 10;
const INF_MSG = 'The HTTP server returned a redirect error that would ' +
  'lead to an infinite loop.\nThe last 30x error message was:\n';

/** str.title() for the header names do_open sends. */
function titleCase(name) {
  let out = '';
  let startOfWord = true;
  for (const ch of name) {
    const isAlnum = /[a-zA-Z0-9]/.test(ch);
    if (!isAlnum) {
      out += ch;
      startOfWord = true;
    } else if (startOfWord) {
      out += ch.toUpperCase();
      startOfWord = false;
    } else {
      out += ch.toLowerCase();
    }
  }
  return out;
}

/**
 * AbstractHTTPHandler.do_open + HTTPErrorProcessor + HTTPRedirectHandler,
 * with the same request bytes, redirect rules and error texts.
 */
async function httpOpen(req, timeout, secure, context) {
  const host = req.host;
  if (!host) {
    throw new URLError('no host given');
  }
  const conn = new HTTPConnection(host, null, timeout, secure, context);
  // headers = dict(req.unredirected_hdrs); update with req.headers.
  const headerMap = new Map();
  for (const name of Object.keys(req.unredirectedHdrs)) {
    headerMap.set(name, req.unredirectedHdrs[name]);
  }
  for (const name of Object.keys(req.headers)) {
    if (!headerMap.has(name)) headerMap.set(name, req.headers[name]);
  }
  headerMap.set('Connection', 'close');
  const headers = {};
  for (const [name, value] of headerMap.entries()) {
    headers[titleCase(name)] = value;
  }

  let response;
  try {
    try {
      await conn.request(req.getMethod(), req.selector, headers);
    } catch (err) {
      // Only OSError is wrapped into URLError, like do_open does.
      if (err instanceof PyOSError || err instanceof PySocketTimeout ||
          err instanceof PyGaierror) {
        throw new URLError(err);
      }
      throw err;
    }
    const reader = new SocketReader(conn.sock, timeout);
    response = new HTTPResponse(reader, req.getMethod());
    await response.begin();
  } catch (err) {
    conn.close();
    throw err;
  }

  return processResponse(req, response, conn, timeout, secure, context);
}

/**
 * HTTPErrorProcessor + the error handlers (redirect, then default error).
 */
async function processResponse(req, response, conn, timeout, secure, context) {
  const code = response.status;
  const msg = response.reason;
  const hdrs = response.headers;
  if (200 <= code && code < 300) {
    return new UrllibResponse(response, conn, req.fullUrl);
  }
  if (REDIRECT_CODES.indexOf(code) !== -1) {
    const redirected = await httpError30x(req, response, conn, code, msg, hdrs,
      timeout, secure, context);
    if (redirected !== null) {
      return redirected;
    }
  }
  // HTTPDefaultErrorHandler
  conn.close();
  throw new HTTPError(req.fullUrl, code, msg, hdrs, null);
}

/** HTTPRedirectHandler.http_error_302. */
async function httpError30x(req, response, conn, code, msg, headers,
  timeout, secure, context) {
  let newurl;
  if (headers.has('location')) {
    newurl = headers.getByName('location');
  } else if (headers.has('uri')) {
    newurl = headers.getByName('uri');
  } else {
    return null;
  }

  const urlparts = urlparse(newurl, '', true);
  if (['http', 'https', 'ftp', ''].indexOf(urlparts.scheme) === -1) {
    conn.close();
    throw new HTTPError(newurl, code,
      msg + " - Redirection to url '" + newurl + "' is not allowed", headers, null);
  }
  let target = urlparts;
  if (!urlparts.path && urlparts.netloc) {
    target = [urlparts.scheme, urlparts.netloc, '/', urlparts.params,
      urlparts.query, urlparts.fragment];
  } else {
    target = [urlparts.scheme, urlparts.netloc, urlparts.path, urlparts.params,
      urlparts.query, urlparts.fragment];
  }
  newurl = urlunparse(target);
  newurl = quote(newurl, STRING_PUNCTUATION, 'iso-8859-1');
  newurl = urljoin(req.fullUrl, newurl);

  // redirect_request(): a new Request with the non-content headers.
  newurl = newurl.split(' ').join('%20');
  const newHeaders = {};
  for (const name of Object.keys(req.headers)) {
    if (['content-length', 'content-type'].indexOf(name.toLowerCase()) === -1) {
      newHeaders[name] = req.headers[name];
    }
  }
  const newReq = new Request(newurl, undefined, newHeaders, req.originReqHost, true);

  if (req.redirectDict) {
    newReq.redirectDict = req.redirectDict;
    const visited = newReq.redirectDict;
    if ((visited[newurl] || 0) >= MAX_REPEATS || Object.keys(visited).length >= MAX_REDIRECTIONS) {
      conn.close();
      throw new HTTPError(req.fullUrl, code, INF_MSG + msg, headers, null);
    }
  } else {
    req.redirectDict = {};
    newReq.redirectDict = req.redirectDict;
  }
  const visited = newReq.redirectDict;
  visited[newurl] = (visited[newurl] || 0) + 1;

  // Read and discard the redirect body, like fp.read(); fp.close().
  await response.read();
  conn.close();

  return opener(newReq, { timeout, secure, context });
}

/** urllib.request's addinfourl for an HTTP response. */
class UrllibResponse {
  constructor(httpResponse, conn, url) {
    this.httpResponse = httpResponse;
    this.conn = conn;
    this.url = url;
    this.msg = httpResponse.reason;
    this.code = httpResponse.status;
  }

  info() {
    return this.httpResponse.headers;
  }

  async read() {
    return this.httpResponse.read();
  }

  close() {
    this.httpResponse.closeReader();
  }
}

// ---------------------------------------------------------------------------
// urllib.request.FTPHandler and the ftplib client it needs
// ---------------------------------------------------------------------------

/** ftplib.error_reply, error_temp, error_perm, error_proto share this shape. */
class FtpError extends PyError { }

/** A minimal ftplib.FTP: connect, login, cwd, TYPE, RETR over PASV. */
class FtpClient {
  constructor(timeoutSeconds) {
    this.timeout = timeoutSeconds;
    this.socket = null;
    this.reader = null;
  }

  async connect(host, port) {
    this.socket = await createConnection(host, port, this.timeout);
    this.reader = new SocketReader(this.socket, this.timeout);
    await this.getReply();
  }

  /** Read a reply and its continuation lines, returning [code, text]. */
  async getReply() {
    const lines = [];
    for (;;) {
      const line = await this.readLine();
      if (line === '') {
        throw new FtpError('error_proto', '');
      }
      lines.push(line);
      if (line.length >= 4 && line[3] === '-') continue;
      break;
    }
    const last = lines[lines.length - 1];
    const code = last.slice(0, 3);
    return [code, last.slice(4)];
  }

  async readLine() {
    const raw = await this.reader.readline(MAXLINE + 1);
    return raw.toString('latin1').replace(/\r?\n$/, '');
  }

  async sendCmd(command) {
    await this.writeLine(command);
    return this.getReply();
  }

  /** ftplib.voidcmd: the reply must start with a 2. */
  async voidcmd(command) {
    const [code, text] = await this.sendCmd(command);
    if (code[0] !== '2') {
      throw permError(code, text);
    }
  }

  /** ftplib.sendcmd: any reply is fine. */
  async sendcmd(command) {
    return this.sendCmd(command);
  }

  writeLine(line) {
    return new Promise((resolve, reject) => {
      const data = Buffer.from(line + '\r\n', 'latin1');
      const ok = this.socket.write(data);
      if (ok) resolve();
      else this.socket.once('drain', () => resolve());
      this.socket.once('error', (err) => reject(mapConnectError(err)));
    });
  }

  /** ftplib.transfercmd with passive mode. */
  async transfercmd(command) {
    const [code, text] = await this.sendCmd('PASV');
    if (code[0] !== '2') {
      throw permError(code, text);
    }
    const match = /(\d+),(\d+),(\d+),(\d+),(\d+),(\d+)/.exec(text);
    if (!match) {
      throw new FtpError('error_temp', '');
    }
    const host = [match[1], match[2], match[3], match[4]].join('.');
    const port = (parseInt(match[5], 10) << 8) + parseInt(match[6], 10);
    const dataSocket = await createConnection(host, port, this.timeout);
    const [rcode, rtext] = await this.sendCmd(command);
    if (rcode[0] !== '1') {
      dataSocket.destroy();
      throw permError(rcode, rtext);
    }
    return dataSocket;
  }

  close() {
    if (this.socket) {
      this.socket.destroy();
      this.socket = null;
    }
  }
}

/** ftplib.error_perm for a reply line: the message is the full line. */
function permError(code, text) {
  return new FtpError('error_perm', code + ' ' + text);
}

/** urllib.request.FTPHandler.ftp_open. */
async function ftpOpen(req, timeout) {
  const hostWithPort = req.host;
  if (!hostWithPort) {
    throw new URLError('ftp error: no host given');
  }
  let [hostPart, port] = splitport(hostWithPort);
  if (port === null) {
    port = 21;
  } else {
    port = parseInt(port, 10);
  }
  let user = '';
  let passwd = '';
  const at = hostPart.lastIndexOf('@');
  if (at !== -1) {
    const userinfo = hostPart.slice(0, at);
    hostPart = hostPart.slice(at + 1);
    const colon = userinfo.indexOf(':');
    if (colon === -1) {
      user = userinfo;
    } else {
      user = userinfo.slice(0, colon);
      passwd = userinfo.slice(colon + 1);
    }
  }
  hostPart = unquote(hostPart);
  user = unquote(user);
  passwd = unquote(passwd);

  let resolved;
  try {
    resolved = await resolveSingle(hostPart);
  } catch (err) {
    throw new URLError(err);
  }

  const [path, attrs] = splitattr(req.selector);
  let dirs = path.split('/').map((part) => unquote(part));
  const file = dirs.pop();
  if (dirs.length > 0 && dirs[0] === '') {
    dirs = dirs.slice(1);
  }

  const ftp = new FtpClient(timeout);
  try {
    await ftp.connect(resolved, port);
    // ftplib.login(): USER, then PASS unless the reply was already 230.
    const [userCode, userText] = await ftp.sendcmd('USER ' + user);
    if (userCode[0] !== '2') {
      const [passCode, passText] = await ftp.sendcmd('PASS ' + passwd);
      if (passCode[0] !== '2') {
        throw permError(passCode, passText);
      }
    }
    await ftp.voidcmd('CWD ' + dirs.join('/'));
    let type = file ? 'I' : 'D';
    for (const attr of attrs) {
      const [name, value] = splitvalue(attr);
      if (name && name.toLowerCase() === 'type' &&
          ['a', 'A', 'i', 'I', 'd', 'D'].indexOf(value) !== -1) {
        type = value.toUpperCase();
      }
    }
    if (file) {
      await ftp.voidcmd('TYPE ' + type);
      const dataSocket = await ftp.transfercmd('RETR ' + file);
      const reader = new SocketReader(dataSocket, timeout);
      const data = await reader.read(null);
      dataSocket.destroy();
      ftp.close();
      return new URLLikeResponse(async () => data, new HTTPMessage(), req.fullUrl);
    }
    ftp.close();
    return new URLLikeResponse(async () => Buffer.alloc(0), new HTTPMessage(),
      req.fullUrl);
  } catch (err) {
    ftp.close();
    if (err instanceof FtpError) {
      throw new URLError('ftp error: ' + err.message);
    }
    throw new URLError(err);
  }
}


async function opener(req, options) {
  const timeout = options && options.timeout !== undefined ? options.timeout : undefined;
  const context = options ? options.context : undefined;
  req.timeout = timeout;
  const protocol = req.type;
  if (protocol === 'http') {
    return httpOpen(req, timeout, false, context);
  }
  if (protocol === 'https') {
    return httpOpen(req, timeout, true, context);
  }
  if (protocol === 'file') {
    return fileOpen(req, timeout);
  }
  if (protocol === 'ftp') {
    return ftpOpen(req, timeout);
  }
  throw new URLError('unknown url type: ' + req.type);
}

module.exports = {
  PyOSError, PySocketTimeout, PyGaierror, URLError, HTTPError, HTTPException,
  InvalidURL, BadStatusLine, LineTooLong, RemoteDisconnected, IncompleteRead,
  UnknownProtocol,
  str, splittype, splithost, splittag, unquote, quote,
  urlsplit, urlparse, urlunparse, urljoin, splitnetloc, splitparams,
  splitWhitespace,
  Request, capitalize, HTTPConnection, createConnection, dnsLookup,
  checkSocketTimeout, loadSystemCa, SocketReader, HTTPMessage, HTTPResponse,
  fileOpen, openLocalFile, url2pathname, splitport, mapFsError, mapConnectError,
  mapDnsError, guessMimetype, formatDate, resolveSingle, getFileHandlerNames,
  lookupAddresses, splitattr, splitvalue, URLLikeResponse, opener,
  titleCase, httpOpen, UrllibResponse,
  USES_RELATIVE, USES_NETLOC,
  MAXLINE, MAXHEADERS,
};
