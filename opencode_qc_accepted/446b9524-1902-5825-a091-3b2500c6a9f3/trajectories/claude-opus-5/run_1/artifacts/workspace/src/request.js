'use strict';

/**
 * The part of urllib.request that LinkFinder uses: urlopen() over http(s),
 * file and ftp, with the exceptions CPython raises for the failures.
 */

const fs = require('fs');
const http = require('http');
const https = require('https');
const net = require('net');
const zlib = require('zlib');

const { PyError } = require('./pyerror');
const { bytesRepr } = require('./pyutil');

class URLError extends PyError {
  constructor(reason) {
    super('urllib.error.URLError', `<urlopen error ${reason}>`);
  }
}

class HTTPError extends PyError {
  constructor(code, msg) {
    super('urllib.error.HTTPError', `HTTP Error ${code}: ${msg}`);
    this.code = code;
    this.msg = msg;
  }
}

/** The OSError text CPython would show for a failed socket operation. */
function osErrorText(err) {
  switch (err.code) {
    case 'ENOENT':
      return '[Errno 2] No such file or directory';
    case 'ENOTDIR':
      return '[Errno 20] Not a directory';
    case 'EISDIR':
      return '[Errno 21] Is a directory';
    case 'ENAMETOOLONG':
      return '[Errno 36] File name too long';
    case 'ELOOP':
      return '[Errno 40] Too many levels of symbolic links';
    case 'ECONNREFUSED':
      return '[Errno 111] Connection refused';
    case 'ENOTFOUND':
      return '[Errno -2] Name or service not known';
    case 'EAI_AGAIN':
      return '[Errno -3] Temporary failure in name resolution';
    case 'EHOSTUNREACH':
      return '[Errno 113] No route to host';
    case 'ENETUNREACH':
      return '[Errno 101] Network is unreachable';
    case 'ECONNRESET':
      return '[Errno 104] Connection reset by peer';
    case 'EACCES':
      return '[Errno 13] Permission denied';
    case 'ETIMEDOUT':
      return '[Errno 110] Connection timed out';
    default:
      return `[Errno 5] ${err.message}`;
  }
}

function osErrorRepr(err) {
  switch (err.code) {
    case 'ECONNREFUSED':
      return "ConnectionRefusedError(111, 'Connection refused')";
    case 'ECONNRESET':
      return "ConnectionResetError(104, 'Connection reset by peer')";
    case 'EHOSTUNREACH':
      return "OSError(113, 'No route to host')";
    case 'ETIMEDOUT':
      return "TimeoutError(110, 'Connection timed out')";
    default:
      return `OSError('${err.message}')`;
  }
}

/** urllib.parse.unquote() */
function unquote(text) {
  if (!text.includes('%')) return text;
  const parts = text.split('%');
  const chunks = [Buffer.from(parts[0], 'utf8')];
  for (const part of parts.slice(1)) {
    if (/^[0-9A-Fa-f]{2}/.test(part)) {
      chunks.push(Buffer.from([parseInt(part.slice(0, 2), 16)]));
      chunks.push(Buffer.from(part.slice(2), 'utf8'));
    } else {
      chunks.push(Buffer.from('%' + part, 'utf8'));
    }
  }
  return Buffer.concat(chunks).toString('utf8');
}

/** urllib.parse.quote(url, encoding='iso-8859-1', safe=string.punctuation) */
function quoteRedirect(text) {
  const safe = '!"#$%&\'()*+,-./:;<=>?@[\\]^_`{|}~';
  let out = '';
  for (const ch of text) {
    const code = ch.charCodeAt(0);
    if (safe.includes(ch) || /[A-Za-z0-9]/.test(ch)) out += ch;
    else if (code < 0x100) out += '%' + code.toString(16).toUpperCase().padStart(2, '0');
    else out += ch;
  }
  return out;
}

/** urllib.request.Request */
class Request {
  constructor(url) {
    const hash = url.indexOf('#');
    this.fullUrl = hash >= 0 ? url.slice(0, hash) : url;
    const match = /^([A-Za-z0-9+.\-]+):([\s\S]*)$/.exec(this.fullUrl);
    if (!match) {
      throw new PyError('ValueError', `unknown url type: '${this.fullUrl}'`);
    }
    this.type = match[1].toLowerCase();
    let rest = match[2];
    this.host = '';
    if (rest.startsWith('//')) {
      const end = rest.slice(2).search(/[/?]/);
      if (end < 0) {
        this.host = rest.slice(2);
        rest = '';
      } else {
        this.host = rest.slice(2, 2 + end);
        rest = rest.slice(2 + end);
      }
    }
    this.selector = rest;
    this.headers = new Map();
    this.redirectDict = null;
  }

  addHeader(key, value) {
    this.headers.set(key.charAt(0).toUpperCase() + key.slice(1).toLowerCase(), value);
  }
}

function titleCase(name) {
  return name
    .split('-')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1).toLowerCase())
    .join('-');
}

/** A response, as far as send_request() is concerned. */
class Response {
  constructor(body, headers) {
    this.body = body;
    this.headers = headers;
  }

  /** response.read() */
  read() {
    return typeof this.body.read === 'function' ? this.body.read() : this.body;
  }

  /** response.info().get(name) */
  get(name) {
    const key = name.toLowerCase();
    for (const [header, value] of this.headers) {
      if (header.toLowerCase() === key) return value;
    }
    return null;
  }
}

function openLocalFile(req) {
  const localfile = unquote(req.selector);
  let stats;
  try {
    stats = fs.statSync(localfile);
  } catch (err) {
    throw new URLError(`${osErrorText(err)}: '${localfile}'`);
  }
  if (stats.isDirectory()) {
    throw new URLError(`[Errno 21] Is a directory: '${localfile}'`);
  }
  try {
    return new Response(fs.readFileSync(localfile), new Map([['Content-type', 'text/plain']]));
  } catch (err) {
    throw new URLError(`${osErrorText(err)}: '${localfile}'`);
  }
}

const REDIRECT_CODES = new Set([301, 302, 303, 307]);
const MAX_REPEATS = 4;
const MAX_REDIRECTIONS = 10;

function splitPort(host) {
  const match = /^(.*):([0-9]*)$/.exec(host);
  if (!match) return [host, null];
  if (match[2] === '') return [match[1], null];
  return [match[1], parseInt(match[2], 10)];
}

function headerMap(rawHeaders) {
  const headers = new Map();
  for (let i = 0; i < rawHeaders.length; i += 2) {
    if (!headers.has(rawHeaders[i])) headers.set(rawHeaders[i], rawHeaders[i + 1]);
  }
  return headers;
}

function headerValue(headers, name) {
  const key = name.toLowerCase();
  for (const [header, value] of headers) {
    if (header.toLowerCase() === key) return value;
  }
  return null;
}

/** str.encode('latin-1'), as http.client encodes a header value. */
function latin1Bytes(value) {
  const codes = [];
  const chars = Array.from(value);
  for (let i = 0; i < chars.length; i += 1) {
    const cp = chars[i].codePointAt(0);
    if (cp > 0xff) {
      throw new PyError(
        'UnicodeEncodeError',
        `'latin-1' codec can't encode character '\\u${cp.toString(16).padStart(4, '0')}' ` +
          `in position ${i}: ordinal not in range(256)`
      );
    }
    codes.push(cp);
  }
  return Buffer.from(codes);
}

const ILLEGAL_HEADER_VALUE = /\n(?![ \t])|\r(?![ \t\n])/;

/** http.client.putheader()'s validation of the header values. */
function checkHeaders(headers) {
  for (const value of Object.values(headers)) {
    const bytes = latin1Bytes(value);
    if (ILLEGAL_HEADER_VALUE.test(value)) {
      throw new PyError('ValueError', `Invalid header value ${bytesRepr(bytes)}`);
    }
  }
}

/**
 * The milliseconds a socket timeout stands for. CPython hands the value to
 * poll() as a C int, so it wraps around; 0 then means "give up at once" and a
 * negative value means "wait forever".
 */
function timeoutMilliseconds(timeout) {
  if (timeout === null) return null;
  if (timeout < 0) throw new PyError('ValueError', 'Timeout value out of range');
  if (timeout > 9223372036) {
    throw new PyError('OverflowError', 'timestamp too large to convert to C _PyTime_t');
  }
  return (timeout * 1000) | 0;
}

function requestOnce(req, timeout, headers) {
  checkHeaders(headers);
  const milliseconds = timeoutMilliseconds(timeout);
  if (timeout === 0) {
    // A zero timeout puts the socket in non blocking mode and connect() fails.
    return Promise.reject(new URLError('[Errno 115] Operation now in progress'));
  }
  return new Promise((resolve, reject) => {
    const transport = req.type === 'https' ? https : http;
    const [host, port] = splitPort(req.host);
    const request = transport.request({
      host: unquote(host),
      port: port === null ? (req.type === 'https' ? 443 : 80) : port,
      method: 'GET',
      path: req.selector || '/',
      headers,
      setHost: false,
      agent: false,
    });

    let responded = false;
    let failure = null;
    let bodyReject = null;
    let bytesRead = 0;
    let expectedLength = null;
    const fail = (err) => {
      if (failure) return;
      failure = err;
      request.destroy();
      if (!responded) reject(err);
      else if (bodyReject) bodyReject(err);
    };

    const timedOut = () => fail(new PyError('TimeoutError', 'timed out'));
    if (milliseconds === 0) request.on('finish', timedOut);
    else if (milliseconds > 0) request.setTimeout(milliseconds, timedOut);

    request.on('error', (err) => {
      if (err.code === 'ECONNRESET' && !responded) {
        fail(new PyError(
          'http.client.RemoteDisconnected',
          'Remote end closed connection without response'
        ));
      } else if (err.code && err.code.startsWith('HPE_')) {
        // A malformed body leaves http.client with a partial read.
        fail(responded ? incompleteRead(bytesRead, expectedLength)
          : new PyError('http.client.BadStatusLine', badStatusLine(err)));
      } else if (isTlsError(err)) {
        fail(new URLError(tlsErrorText(err)));
      } else {
        fail(new URLError(osErrorText(err)));
      }
    });

    request.on('response', (response) => {
      responded = true;
      const headerPairs = headerMap(response.rawHeaders);
      const lengthHeader = headerValue(headerPairs, 'content-length');
      expectedLength = lengthHeader === null ? null : parseInt(lengthHeader, 10);
      const chunks = [];
      let complete = false;
      let bodyResolve = null;

      response.on('data', (chunk) => {
        chunks.push(chunk);
        bytesRead += chunk.length;
      });
      response.on('error', (err) => fail(new URLError(osErrorText(err))));
      response.on('aborted', () => fail(incompleteRead(bytesRead, expectedLength)));
      response.on('end', () => {
        complete = true;
        if (bodyResolve) bodyResolve(Buffer.concat(chunks));
      });

      resolve({
        status: response.statusCode,
        reason: response.statusMessage,
        headers: headerPairs,
        // The body is only read once the caller asks for it, just like the
        // file object urlopen() hands back.
        read: () =>
          new Promise((resolveBody, rejectBody2) => {
            if (failure) {
              rejectBody2(failure);
              return;
            }
            if (complete) {
              resolveBody(Buffer.concat(chunks));
              return;
            }
            bodyResolve = resolveBody;
            bodyReject = rejectBody2;
          }),
        close: () => request.destroy(),
      });
    });

    request.end();
  });
}

/** Whether the failure came out of the TLS layer. */
function isTlsError(err) {
  return (
    err.library === 'SSL routines' ||
    err.code === 'EPROTO' ||
    err.code === 'ERR_TLS_CERT_ALTNAME_INVALID' ||
    (typeof err.code === 'string' && err.code.includes('CERT')) ||
    (typeof err.code === 'string' && err.code.startsWith('ERR_SSL'))
  );
}

/**
 * The text of an ssl.SSLError. Its details differ between implementations;
 * only the shape of the line matters.
 */
function tlsErrorText(err) {
  if (typeof err.code === 'string' && err.code.includes('CERT')) {
    return '[SSL: CERTIFICATE_VERIFY_FAILED] certificate verify failed (_ssl.c:1129)';
  }
  const reason = (err.reason || err.message || 'ssl error').split('\n')[0];
  const code = (err.code || 'SSLV3_ALERT_HANDSHAKE_FAILURE').replace(/^ERR_SSL_/, '');
  return `[SSL: ${code}] ${reason} (_ssl.c:992)`;
}

/** The http.client.IncompleteRead raised when a body stops early. */
function incompleteRead(read, expected) {
  const more = expected === null ? '' : `, ${expected - read} more expected`;
  return new PyError('http.client.IncompleteRead', `IncompleteRead(${read} bytes read${more})`);
}

function badStatusLine(err) {
  if (!err.rawPacket) return err.message;
  const line = err.rawPacket.toString('latin1').split('\n')[0];
  return line.endsWith('\r') ? line + '\n' : line;
}

function resolveRedirect(base, location, response) {
  const scheme = /^([A-Za-z0-9+.\-]+):/.exec(location);
  if (scheme && !['http', 'https', 'ftp'].includes(scheme[1].toLowerCase())) {
    throw new HTTPError(
      response.status,
      `${response.reason} - Redirection to url '${location}' is not allowed`
    );
  }
  return new URL(quoteRedirect(location), base).href;
}

async function httpOpen(req, timeout) {
  let current = req;
  for (;;) {
    const headers = { Host: current.host };
    for (const [name, value] of current.headers) headers[titleCase(name)] = value;
    headers.Connection = 'close';

    const response = await requestOnce(current, timeout, headers);
    if (response.status >= 200 && response.status < 300) {
      return new Response(response, response.headers);
    }
    let location = headerValue(response.headers, 'location');
    if (location === null) location = headerValue(response.headers, 'uri');
    if (REDIRECT_CODES.has(response.status) && location !== null) {
      const newurl = resolveRedirect(current.fullUrl, location, response);
      const next = new Request(newurl);
      for (const [name, value] of current.headers) {
        const lower = name.toLowerCase();
        if (lower !== 'content-length' && lower !== 'content-type') next.addHeader(name, value);
      }
      // The visited urls live on the request, so a retry keeps counting.
      if (current.redirectDict === null) {
        current.redirectDict = new Map();
      } else if (
        (current.redirectDict.get(newurl) || 0) >= MAX_REPEATS ||
        current.redirectDict.size >= MAX_REDIRECTIONS
      ) {
        throw new HTTPError(
          response.status,
          'The HTTP server returned a redirect error that would lead to an ' +
            'infinite loop.\nThe last 30x error message was:\n' +
            response.reason
        );
      }
      const visited = current.redirectDict;
      next.redirectDict = visited;
      visited.set(newurl, (visited.get(newurl) || 0) + 1);
      // urllib drains the redirect response before following it.
      await response.read();
      current = next;
      continue;
    }
    response.close();
    throw new HTTPError(response.status, response.reason);
  }
}

/** A minimal ftplib based fetch, the way urllib's FTPHandler performs it. */
function ftpOpen(req, timeout) {
  const [rawHost, rawPort] = splitPort(req.host);
  const host = unquote(rawHost);
  const port = rawPort === null ? 21 : rawPort;
  if (!host) throw new URLError('ftp error: no host given');
  const path = req.selector.split(';')[0];
  const parts = path.split('/').map(unquote);
  if (parts.length && parts[0] === '') parts.shift();
  const file = parts.pop();
  const commands = parts.map((dir) => `CWD ${dir}`);
  commands.push('TYPE I', 'PASV');
  const milliseconds = timeoutMilliseconds(timeout);

  return new Promise((resolve, reject) => {
    const socket = net.createConnection({ host, port });
    const chunks = [];
    let buffer = '';
    let dataSocket = null;
    let stage = 'welcome';
    let index = 0;
    const cleanup = () => {
      socket.destroy();
      if (dataSocket) dataSocket.destroy();
    };
    const fail = (reason) => {
      cleanup();
      reject(new URLError(`ftp error: ${reason}`));
    };
    const send = (command) => socket.write(command + '\r\n');
    const next = () => {
      if (index < commands.length) {
        stage = commands[index];
        send(commands[index]);
        index += 1;
      } else {
        stage = 'retr';
        send(`RETR ${file}`);
      }
    };
    if (milliseconds > 0) {
      socket.setTimeout(milliseconds, () => fail("TimeoutError('timed out')"));
    }
    socket.on('error', (err) => fail(osErrorRepr(err)));
    socket.on('data', (chunk) => {
      buffer += chunk.toString('latin1');
      let newline = buffer.indexOf('\n');
      while (newline >= 0) {
        const line = buffer.slice(0, newline).replace(/\r$/, '');
        buffer = buffer.slice(newline + 1);
        if (/^\d{3} /.test(line)) handleLine(line);
        newline = buffer.indexOf('\n');
      }
    });
    const handleLine = (line) => {
      const code = line[0];
      if (stage === 'welcome') {
        if (code !== '2') return fail(`error_temp('${line}')`);
        stage = 'user';
        send('USER anonymous');
      } else if (stage === 'user') {
        if (code === '3') {
          stage = 'pass';
          send('PASS anonymous@');
        } else if (code === '2') next();
        else fail(`error_perm('${line}')`);
      } else if (stage === 'pass') {
        if (code !== '2') return fail(`error_perm('${line}')`);
        next();
      } else if (stage === 'PASV') {
        if (code !== '2') return fail(`error_perm('${line}')`);
        const match = /\(([^)]*)\)/.exec(line);
        if (!match) return fail(`error_proto('${line}')`);
        const numbers = match[1].split(',').map((value) => parseInt(value, 10));
        dataSocket = net.createConnection({
          host,
          port: numbers[4] * 256 + numbers[5],
        });
        dataSocket.on('data', (part) => chunks.push(part));
        dataSocket.on('error', (err) => fail(osErrorRepr(err)));
        dataSocket.on('end', () => {
          cleanup();
          resolve(new Response(Buffer.concat(chunks), new Map()));
        });
        next();
      } else if (stage === 'retr') {
        if (code !== '1' && code !== '2') fail(`error_perm('${line}')`);
      } else {
        if (code !== '2') return fail(`error_perm('${line}')`);
        next();
      }
    };
  });
}

async function urlopen(req, timeout) {
  if (req.type === 'http' || req.type === 'https') return httpOpen(req, timeout);
  if (req.type === 'file') return openLocalFile(req);
  if (req.type === 'ftp') return ftpOpen(req, timeout);
  throw new URLError(`unknown url type: ${req.type}`);
}

function gzipHeaderLength(data, offset) {
  const flag = data[offset + 3];
  let index = offset + 10;
  if (flag & 4) index += 2 + data[index] + data[index + 1] * 256;
  if (flag & 8) {
    while (index < data.length && data[index] !== 0) index += 1;
    index += 1;
  }
  if (flag & 16) {
    while (index < data.length && data[index] !== 0) index += 1;
    index += 1;
  }
  if (flag & 2) index += 2;
  return index - offset;
}

/** gzip.GzipFile(fileobj=...).read() */
function gzipRead(data) {
  const parts = [];
  let offset = 0;
  const truncated = () =>
    new PyError(
      'EOFError',
      'Compressed file ended before the end-of-stream marker was reached'
    );
  while (offset < data.length) {
    const magic = data.subarray(offset, offset + 2);
    if (magic.length !== 2 || magic[0] !== 0x1f || magic[1] !== 0x8b) {
      throw new PyError('gzip.BadGzipFile', `Not a gzipped file (${bytesRepr(magic)})`);
    }
    if (data.length < offset + 10) throw truncated();
    if (data[offset + 2] !== 8) throw new PyError('gzip.BadGzipFile', 'Unknown compression method');
    const headerLength = gzipHeaderLength(data, offset);
    let result;
    try {
      result = zlib.inflateRawSync(data.subarray(offset + headerLength), { info: true });
    } catch (err) {
      if (err.code === 'Z_BUF_ERROR') throw truncated();
      throw new PyError('zlib.error', err.message);
    }
    const consumed = result.engine.bytesWritten;
    const trailerAt = offset + headerLength + consumed;
    if (data.length < trailerAt + 8) throw truncated();
    const crc = data.readUInt32LE(trailerAt);
    const size = data.readUInt32LE(trailerAt + 4);
    const actual = zlib.crc32 ? zlib.crc32(result.buffer) : crc;
    if (actual !== crc) {
      throw new PyError(
        'gzip.BadGzipFile',
        `CRC check failed 0x${crc.toString(16)} != 0x${actual.toString(16)}`
      );
    }
    if (size !== result.buffer.length % 4294967296) {
      throw new PyError('gzip.BadGzipFile', 'Incorrect length of data produced');
    }
    parts.push(result.buffer);
    offset = trailerAt + 8;
  }
  return Buffer.concat(parts);
}

/** send_request(): fetch the url and decode it as utf-8. */
async function sendRequest(url, options) {
  const q = new Request(url);

  q.addHeader('User-Agent', options.userAgent);
  q.addHeader('Accept', options.accept);
  q.addHeader('Accept-Language', options.acceptLanguage);
  q.addHeader('Accept-Encoding', 'gzip');
  q.addHeader('Cookie', options.cookies);

  let response;
  try {
    response = await urlopen(q, options.timeout);
  } catch (firstAttempt) {
    // The original swallows the first failure and simply tries once more.
    response = await urlopen(q, options.timeout);
  }

  let data;
  const encoding = response.get('Content-Encoding');
  if (encoding === 'gzip') {
    data = gzipRead(await response.read());
  } else if (encoding === 'deflate') {
    // The original calls response.read().read() here, which cannot work.
    await response.read();
    throw new PyError('AttributeError', "'bytes' object has no attribute 'read'");
  } else {
    data = await response.read();
  }

  return data.toString('utf8');
}

module.exports = { sendRequest };
