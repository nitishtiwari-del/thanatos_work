/*
  Licensed to the Apache Software Foundation (ASF) under one or more
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The parts of java.net.URL the library uses: the parsing an absolute URL
 * specification goes through and the text URL.toString() gives, together with
 * the errors the runtime's built in stream handlers report.
 */

import { IllegalArgumentException, NumberFormatException, RuntimeException, MalformedURLException,
    NullPointerException } from './errors.js';
import { digit } from './character.js';
import { CLASS_URL } from './numbers.js';

/** The protocols the runtime has stream handlers for. */
const PROTOCOLS = new Set(['http', 'https', 'file', 'ftp', 'jar', 'mailto', 'jrt']);

/** The control characters, by their code, as the runtime's masks treat them. */
const CONTROL_CODES = new Set([...Array(0x20).keys(), 0x7f]);

/**
 * The characters a host may not contain: the runtime's hostname mask together
 * with the confusable full width forms of the characters that end a host.
 */
const ILLEGAL_HOST_CODES = new Set([
    ...CONTROL_CODES, 0x20, 0x22, 0x23, 0x2f, 0x3a, 0x3c, 0x3e, 0x3f, 0x40, 0x5b, 0x5c, 0x5d, 0x5e, 0x60, 0x7b, 0x7c,
    0x7d, 0x2047, 0x2048, 0x2049, 0x2100, 0x2101, 0x2105, 0x2106, 0x2a74, 0xfe4b, 0xfe4c, 0xfe5f, 0xfe6b, 0xff03,
    0xff0f, 0xff1a, 0xff1f, 0xff20,
]);

/** The characters user information may not contain. */
const ILLEGAL_USERINFO_CODES = new Set([...CONTROL_CODES, 0x23, 0x2f, 0x3f, 0x40, 0x5b, 0x5c, 0x5d]);

/** The characters an authority may not contain. */
const ILLEGAL_AUTHORITY_CODES = new Set([...CONTROL_CODES, 0x23, 0x2f, 0x3f, 0x5c]);

/** The characters the scope of an IPv6 address may not contain. */
const ILLEGAL_SCOPE_CODES = new Set([...CONTROL_CODES, 0x23, 0x2f, 0x3f, 0x5b, 0x5c, 0x5d]);

/** A URL, parsed as the runtime parses an absolute URL specification. */
export class URL {
    /**
     * @param {string} spec the specification
     * @throws {MalformedURLException} when the specification is not a URL the
     *         runtime accepts
     */
    constructor(spec) {
        // The specification is trimmed and may carry a leading "url:".
        if (spec === null || spec === undefined) {
            // The parser dereferences the specification, and the constructor
            // turns the fault the reference's settings leave into this.
            throw new MalformedURLException(null);
        }
        let limit = spec.length;
        let start = 0;
        while (limit > 0 && spec.charCodeAt(limit - 1) <= 0x20) {
            limit--;
        }
        while (start < limit && spec.charCodeAt(start) <= 0x20) {
            start++;
        }
        if (start + 4 <= spec.length && spec.slice(start, start + 4).toLowerCase() === 'url:') {
            start += 4;
        }
        // A specification of only a reference names no protocol.
        const refOnly = start < limit && spec[start] === '#';
        let protocol = null;
        if (!refOnly) {
            for (let i = start; i < limit; i++) {
                const c = spec[i];
                if (c === '/') {
                    break;
                }
                if (c === ':') {
                    const candidate = spec.slice(start, i).toLowerCase();
                    if (isValidProtocol(candidate)) {
                        protocol = candidate;
                        start = i + 1;
                    }
                    break;
                }
            }
        }
        if (protocol === null) {
            throw new MalformedURLException(`no protocol: ${spec}`);
        }
        if (!PROTOCOLS.has(protocol)) {
            throw new MalformedURLException(`unknown protocol: ${protocol}`);
        }
        // The reference is split off before the handler sees the specification.
        let ref = null;
        const hash = spec.indexOf('#', start);
        if (hash >= 0) {
            ref = spec.slice(hash + 1, limit);
            limit = hash;
        }
        this.protocol = protocol;
        this.authority = null;
        this.host = null;
        this.port = -1;
        this.userInfo = null;
        this.path = null;
        this.query = null;
        this.ref = ref;
        // The stream handler parses and stores the parts, and the storing
        // checks them, so every failure it reports is a MalformedURLException.
        let parts;
        try {
            parts = this.protocol === 'jar' ? parseJar(spec, start, limit) : this.protocol === 'mailto'
                ? parseMailto(spec, start, limit)
                : parseUrl(spec, start, limit);
            checkParts(parts);
        } catch (error) {
            if (error instanceof MalformedURLException) {
                throw error;
            }
            throw new MalformedURLException(error.javaMessage);
        }
        setFields(this, parts);
    }

    /** @returns {string} the text URL.toString() gives */
    toString() {
        const authority = this.authority !== null && this.authority.length > 0 ? `//${this.authority}` : '';
        const query = this.query !== null ? `?${this.query}` : '';
        const ref = this.ref !== null ? `#${this.ref}` : '';
        return `${this.protocol}:${authority}${this.path ?? ''}${query}${ref}`;
    }

    getClass() {
        return CLASS_URL;
    }
}

/**
 * Checks the parts a stream handler parsed the way URLStreamHandler.setURL
 * does: the host, the user information and the authority must hold none of the
 * characters the runtime's masks reject.
 * @param {object} parts the parsed parts
 * @param {string} parts.host the host
 * @param {?string} parts.userInfo the user information
 * @param {?string} parts.authority the authority
 */
function checkParts(parts) {
    const message = checkHostString(parts.host);
    if (message !== null) {
        throw new IllegalArgumentException(message);
    }
    const userInfoMessage = parts.userInfo === null ? null
        : checkScan(parts.userInfo, ILLEGAL_USERINFO_CODES, 'user-info');
    if (userInfoMessage !== null) {
        throw new IllegalArgumentException(userInfoMessage);
    }
    const authorityMessage = parts.authority === null ? null
        : checkScan(parts.authority, ILLEGAL_AUTHORITY_CODES, 'authority');
    if (authorityMessage !== null) {
        throw new IllegalArgumentException(authorityMessage);
    }
}

/**
 * Stores the parts a stream handler parsed in the URL.
 * @param {URL} url the URL to store the parts in
 * @param {object} parts the parsed parts
 * @param {string} parts.host the host
 * @param {number} parts.port the port, -1 when none
 * @param {?string} parts.authority the authority
 * @param {?string} parts.userInfo the user information
 * @param {?string} parts.path the path
 * @param {?string} parts.query the query
 * @param {?string} parts.ref the reference, or undefined to keep the one the
 *        constructor found
 */
function setFields(url, parts) {
    url.host = parts.host;
    url.port = parts.port;
    url.authority = parts.authority;
    url.userInfo = parts.userInfo;
    url.path = parts.path === null ? '' : parts.path;
    url.query = parts.query;
    if (parts.ref !== undefined) {
        url.ref = parts.ref;
    }
}

/**
 * Parses a specification for a protocol the default stream handler covers.
 * @param {string} spec the whole specification
 * @param {number} start the index after the protocol
 * @param {number} limit the end of the specification
 * @returns {object} the parsed parts
 */
function parseUrl(spec, start, limit) {
    let query = null;
    if (start < limit) {
        const q = spec.indexOf('?');
        if (q >= 0 && q < limit) {
            query = spec.slice(q + 1, limit);
            limit = q;
        }
    }
    const text = spec.slice(0, limit);
    let authority = null;
    let userInfo = null;
    let host = null;
    let port = -1;
    let path = null;
    const netPath = !(start <= limit - 4 && text.slice(start, start + 4) === '////');
    if (netPath && start <= limit - 2 && text[start] === '/' && text[start + 1] === '/') {
        start += 2;
        let end = text.indexOf('/', start);
        if (end < 0 || end > limit) {
            end = text.indexOf('?', start);
            if (end < 0 || end > limit) {
                end = limit;
            }
        }
        authority = host = text.slice(start, end);
        const at = authority.indexOf('@');
        if (at >= 0) {
            if (at !== authority.lastIndexOf('@')) {
                userInfo = null;
                host = null;
            } else {
                userInfo = authority.slice(0, at);
                host = authority.slice(at + 1);
            }
        }
        if (host !== null) {
            if (host.length > 0 && host[0] === '[') {
                let close = host.indexOf(']');
                if (close <= 2) {
                    throw new IllegalArgumentException(`Invalid authority field: ${authority}`);
                }
                const original = host;
                host = host.slice(0, close + 1);
                if (!isIpv6Literal(host.slice(1, close))) {
                    throw new IllegalArgumentException(`Invalid host: ${host}`);
                }
                port = -1;
                if (original.length > close + 1) {
                    if (original[close + 1] !== ':') {
                        throw new IllegalArgumentException(`Invalid authority field: ${authority}`);
                    }
                    close++;
                    if (original.length > close + 1) {
                        port = parseIntRange(original, close + 1, original.length);
                    }
                }
            } else {
                const colon = host.indexOf(':');
                port = -1;
                if (colon >= 0) {
                    if (host.length > colon + 1) {
                        port = parseIntRange(host, colon + 1, host.length);
                    }
                    host = host.slice(0, colon);
                }
            }
        } else {
            host = '';
        }
        if (port < -1) {
            throw new IllegalArgumentException(`Invalid port number :${port}`);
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
        const rest = text.slice(start, limit);
        if (text[start] === '/') {
            path = rest;
        } else if (path !== null && path.length > 0) {
            // Only a specification relative to a context URL takes this path.
            const slash = path.lastIndexOf('/');
            path = (slash === -1 ? authority !== null ? '/' : '' : path.slice(0, slash + 1)) + rest;
        } else if (authority !== null) {
            path = `/${rest}`;
        } else {
            path = rest;
        }
    }
    return { host, port, authority, userInfo, path, query };
}

/**
 * Parses the specification of the jar protocol, which nests another URL
 * specification before the "!/" separator. The handler reads the reference
 * again, from the point the constructor cut the specification at, so a jar URL
 * keeps the reference the other protocols lose.
 * @param {string} spec the whole specification
 * @param {number} start the index after the protocol
 * @param {number} limit the end of the specification
 * @returns {object} the parsed parts
 */
function parseJar(spec, start, limit) {
    let refOnly = false;
    let ref = null;
    const hash = spec.indexOf('#', limit);
    if (hash >= 0) {
        refOnly = hash === start;
        ref = spec.slice(hash + 1);
    }
    const file = spec.slice(start, limit);
    if (file.length >= 4 && file.slice(0, 4).toLowerCase() === 'jar:') {
        throw new NullPointerException('Nested JAR URLs are not supported');
    }
    const absolute = spec.length >= 4 && spec.slice(0, 4).toLowerCase() === 'jar:';
    if (absolute) {
        const bangSlash = indexOfBangSlash(file);
        if (bangSlash === -1) {
            throw new NullPointerException('no !/ in spec');
        }
        try {
            new URL(file.slice(0, bangSlash - 1));
        } catch (error) {
            throw new NullPointerException('invalid url:');
        }
        return { host: '', port: -1, authority: null, userInfo: null, path: file, query: null, ref };
    }
    if (refOnly) {
        return { host: '', port: -1, authority: null, userInfo: null, path: null, query: null, ref };
    }
    // A specification relative to a context URL cannot be resolved without
    // one, and the runtime fails without a message.
    throw new NullPointerException(null);
}

/**
 * Parses the specification of the mailto protocol, which carries an email
 * address and never a reference.
 * @param {string} spec the whole specification
 * @param {number} start the index after the protocol
 * @param {number} limit the end of the specification
 * @returns {object} the parsed parts
 */
function parseMailto(spec, start, limit) {
    const file = start < limit ? spec.slice(start, limit) : '';
    if (isBlank(file)) {
        throw new RuntimeException('No email address');
    }
    // The six argument setURL splits the file at the last question mark.
    let path = null;
    let query = null;
    const q = file.lastIndexOf('?');
    if (q === -1) {
        path = file;
    } else {
        query = file.slice(q + 1);
        path = file.slice(0, q);
    }
    return { host: '', port: -1, authority: null, userInfo: null, path, query, ref: null };
}

/**
 * Finds the "!/" separator of a jar specification.
 * @param {string} spec the specification
 * @returns {number} the index after the separator, or -1
 */
function indexOfBangSlash(spec) {
    let end = spec.length;
    while (end >= 0) {
        const index = spec.lastIndexOf('!', end);
        if (index === -1) {
            return -1;
        }
        if (index !== spec.length - 1 && spec[index + 1] === '/') {
            return index + 1;
        }
        end = index - 1;
    }
    return -1;
}

/**
 * Tests whether the text is blank, as String.isBlank does.
 * @param {string} text the text
 * @returns {boolean} whether the text is blank
 */
function isBlank(text) {
    for (const c of text) {
        if (!isJavaWhitespace(c)) {
            return false;
        }
    }
    return true;
}

/**
 * Tests whether the character is whitespace, as Character.isWhitespace does.
 * @param {string} c one UTF-16 code unit
 * @returns {boolean} whether the character is whitespace
 */
function isJavaWhitespace(c) {
    const code = c.charCodeAt(0);
    if (code >= 0x1c && code <= 0x1f) {
        return true;
    }
    if (code === 0xa0 || code === 0x2007 || code === 0x202f || code === 0xfeff) {
        return false;
    }
    return /\s/.test(c) && code !== 0x180e;
}

/**
 * Tests whether the text is a valid protocol, as URL.isValidProtocol does: a
 * letter followed by letters, digits, periods, pluses or hyphens.
 * @param {string} text the protocol as written
 * @returns {boolean} whether the protocol is valid
 */
function isValidProtocol(text) {
    if (text.length < 1) {
        return false;
    }
    if (!/\p{L}/u.test(text[0])) {
        return false;
    }
    for (let i = 1; i < text.length; i++) {
        const c = text[i];
        if (!/\p{L}|\p{Nd}/u.test(c) && c !== '.' && c !== '+' && c !== '-') {
            return false;
        }
    }
    return true;
}

/**
 * Checks a host as the runtime does: a bracketed IPv6 literal must be a valid
 * address whose scope holds no illegal character, any other host must hold
 * none of the characters the hostname mask rejects.
 * @param {string} host the host
 * @returns {?string} the error message, or null when the host is acceptable
 */
function checkHostString(host) {
    if (host === null) {
        return null;
    }
    if (host.startsWith('[') && host.endsWith(']')) {
        const inner = host.slice(1, -1);
        if (!isIpv6Literal(inner)) {
            return 'Unrecognized IPv6 address format';
        }
        const percent = inner.indexOf('%');
        if (percent >= 0) {
            const scope = inner.slice(percent);
            const index = scan(scope, ILLEGAL_SCOPE_CODES);
            if (index !== -1) {
                return `Illegal character found in IPv6 scoped address: ${describeChar(scope[index])}`;
            }
        }
        return null;
    }
    const index = scan(host, ILLEGAL_HOST_CODES);
    if (index !== -1) {
        return `Illegal character found in host: ${describeChar(host[index])}`;
    }
    return null;
}

/**
 * Scans the text for the first character whose code is in the set.
 * @param {string} text the text
 * @param {Set<number>} codes the character codes to find
 * @returns {number} the index of the first find, or -1
 */
function scan(text, codes) {
    for (let i = 0; i < text.length; i++) {
        if (codes.has(text.charCodeAt(i))) {
            return i;
        }
    }
    return -1;
}

/**
 * Checks the text for the characters the given set rejects.
 * @param {string} text the text
 * @param {Set<number>} codes the character codes to find
 * @param {string} what the name of the field for the error message
 * @returns {?string} the error message, or null when the text is acceptable
 */
function checkScan(text, codes, what) {
    const index = scan(text, codes);
    return index === -1 ? null : `Illegal character found in ${what}: ${describeChar(text[index])}`;
}

/**
 * Describes a character the way the runtime does in the messages about illegal
 * characters.
 * @param {string} c the character
 * @returns {string} the description
 */
function describeChar(c) {
    const code = c.charCodeAt(0);
    if (code < 0x20 || code === 0x7f) {
        if (code === 10) {
            return 'LF';
        }
        if (code === 13) {
            return 'CR';
        }
        return `control char (code=${code})`;
    }
    if (code === 92) {
        return `'\\'`;
    }
    return `'${c}'`;
}

/**
 * Tests whether the text is an IPv6 literal address, as
 * IPAddressUtil.isIPv6LiteralAddress does, with the address part before any
 * escaped scope.
 * @param {string} text the address without the brackets
 * @returns {boolean} whether the address is valid
 */
function isIpv6Literal(text) {
    const percent = text.indexOf('%');
    if (percent === text.length - 1) {
        return false;
    }
    const len = percent === -1 ? text.length : percent;
    if (len < 2) {
        return false;
    }
    const address = text.slice(0, len);
    let bytes = 0;
    let colon = -1;
    let value = 0;
    let sawDigit = false;
    let groupStart = 0;
    // A leading colon must begin a run of two and is consumed up front.
    let i = 0;
    if (address[0] === ':') {
        if (address[1] !== ':') {
            return false;
        }
        i = 1;
    }
    while (i < len) {
        const c = address[i];
        i++;
        const d = digit(c, 16);
        if (d !== -1) {
            value = (value << 4) | d;
            if (value > 0xffff) {
                return false;
            }
            sawDigit = true;
            continue;
        }
        if (c === ':') {
            groupStart = i;
            if (!sawDigit) {
                if (colon !== -1) {
                    return false;
                }
                colon = bytes;
                continue;
            }
            if (i === len) {
                return false;
            }
            if (bytes + 2 > 16) {
                return false;
            }
            bytes += 2;
            value = 0;
            sawDigit = false;
            continue;
        }
        if (c === '.') {
            if (bytes + 4 > 16) {
                return false;
            }
            const tail = address.slice(groupStart, len);
            let dots = 0;
            for (let j = tail.indexOf('.'); j !== -1; j = tail.indexOf('.', j + 1)) {
                dots++;
            }
            if (dots !== 3 || !isIpv4(tail)) {
                return false;
            }
            bytes += 4;
            return colon === -1 ? bytes === 16 : bytes !== 16;
        }
        return false;
    }
    if (sawDigit) {
        if (bytes + 2 > 16) {
            return false;
        }
        bytes += 2;
    }
    return colon === -1 ? bytes === 16 : bytes !== 16;
}

/**
 * Tests whether the text is an IPv4 address the runtime accepts, with the
 * shortest forms whose last value spans the remaining octets.
 * @param {string} text the address
 * @returns {boolean} whether the address is valid
 */
function isIpv4(text) {
    if (text.length === 0 || text.length > 15) {
        return false;
    }
    let value = 0;
    let octets = 0;
    let needDigit = true;
    for (let i = 0; i < text.length; i++) {
        const c = text[i];
        if (c === '.') {
            if (needDigit || value > 255 || octets === 3) {
                return false;
            }
            octets++;
            value = 0;
            needDigit = true;
            continue;
        }
        const d = digit(c, 10);
        if (d < 0) {
            return false;
        }
        value = value * 10 + d;
        needDigit = false;
    }
    return !needDigit && value >= 0 && value < (1 << ((4 - octets) * 8));
}

/**
 * Parses a decimal int from a range of the text the way
 * Integer.parseInt(CharSequence, int, int, int) does, with the messages that
 * method gives, whose indices count from the start of the range.
 * @param {string} s the text
 * @param {number} begin the index the digits start at
 * @param {number} end the index the digits end at
 * @returns {number} the value
 */
export function parseIntRange(s, begin, end) {
    const text = s.slice(begin, end);
    if (text.length === 0) {
        throw new NumberFormatException(`For input string: "${text}"`);
    }
    let i = 0;
    let negative = false;
    let limit = -0x7fffffff;
    const first = s.charCodeAt(begin);
    if (first === 0x2d || first === 0x2b) {
        if (first === 0x2d) {
            negative = true;
            limit = -0x80000000;
        }
        if (text.length === 1) {
            throw new NumberFormatException(`Error at index 1 in: "${text}"`);
        }
        i = 1;
    }
    const multmin = Math.trunc(limit / 10);
    let result = 0;
    while (i < text.length) {
        const d = digit(text[i], 10);
        if (d < 0 || result < multmin) {
            throw new NumberFormatException(`Error at index ${i} in: "${text}"`);
        }
        result *= 10;
        if (result < limit + d) {
            throw new NumberFormatException(`Error at index ${i} in: "${text}"`);
        }
        result -= d;
        i++;
    }
    return negative ? result : -result;
}
