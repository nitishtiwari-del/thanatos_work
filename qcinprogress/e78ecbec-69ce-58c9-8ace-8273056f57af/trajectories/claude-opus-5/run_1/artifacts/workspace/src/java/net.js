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
 * {@code java.net.URL}: the constructor that parses a spec, with the stream handlers of the protocols the runtime
 * knows, and the external form that prints a URL back.
 *
 * @module
 */

import {
    IllegalArgumentException,
    MalformedURLException,
    NullPointerException,
    NumberFormatException,
    nullPointer,
} from './errors.js';
import { digit } from './lang.js';

/** The protocols the Java runtime has a stream handler for. */
const PROTOCOLS = new Set(['http', 'https', 'file', 'ftp', 'jar', 'mailto', 'jrt', 'jmod']);

/**
 * Tests whether a string may be a protocol, as {@code URL.isValidProtocol} does.
 *
 * @param {string} protocol the candidate.
 * @return {boolean} whether it is a letter followed by letters, digits, '.', '+' and '-'.
 */
function isValidProtocol(protocol) {
    return /^\p{L}[\p{L}\p{Nd}.+-]*$/u.test(protocol);
}

/**
 * Parses a port number, as {@code Integer.parseInt(CharSequence, int, int, int)} does within the URL handler, whose
 * message names the index of the character at fault.
 *
 * @param {string} text the whole host, of which the port is a part.
 * @param {number} begin the index of the first character of the port.
 * @return {number} the port.
 */
function parsePort(text, begin) {
    const end = text.length;
    const fail = at => new NumberFormatException(
        `Error at index ${at - begin} in: "${text.substring(begin, end)}"`);
    let at = begin;
    let negative = false;
    let limit = -2147483647;
    if (text.charAt(at) < '0') {
        if (text.charAt(at) === '-') {
            negative = true;
            limit = -2147483648;
        } else if (text.charAt(at) !== '+') {
            throw fail(at);
        }
        at++;
        if (at === end) {
            throw fail(at);
        }
    }
    let result = 0;
    while (at < end) {
        const value = digit(text.charAt(at), 10);
        if (value < 0 || result < Math.trunc(limit / 10)) {
            throw fail(at);
        }
        result *= 10;
        if (result < limit + value) {
            throw fail(at);
        }
        result -= value;
        at++;
    }
    return negative ? result : -result;
}

/** The characters a host may not hold, which the URL parser names in the exception it raises for one. */
const ILLEGAL_HOST_CHARS = ' "<>[\\]^`{|}';

/**
 * Checks that a host holds no character a host may not, as the URL parser does.
 *
 * @param {string} host the host to check.
 */
function checkHost(host) {
    for (let at = 0; at < host.length; at++) {
        const character = host.charAt(at);
        const code = host.charCodeAt(at);
        if (code < 0x20 || code === 0x7f || ILLEGAL_HOST_CHARS.includes(character)) {
            throw new MalformedURLException(`Illegal character found in host: ${code < 0x20 || code === 0x7f
                ? `control char (code=${code})` : `'${character}'`}`);
        }
    }
}

/**
 * {@code java.net.URL}.
 */
export class JavaUrl {
    /**
     * Parses a URL, as {@code new URL(String)} does.
     *
     * @param {?string} spec the URL to parse.
     */
    constructor(spec) {
        this.javaClass = 'java.net.URL';
        this.protocol = null;
        this.authority = null;
        this.host = '';
        this.port = -1;
        this.path = '';
        this.query = null;
        this.ref = null;
        try {
            if (spec === null) {
                // Java reads the characters of the spec within its own try, so a null spec ends up as a malformed
                // URL without a message of its own.
                nullPointer();
            }
            this.parse(spec);
        } catch (error) {
            if (error instanceof MalformedURLException) {
                throw error;
            }
            throw new MalformedURLException(error.getMessage());
        }
    }

    /**
     * Parses the spec, finding the protocol and then letting its handler read the rest.
     *
     * @param {string} spec the URL to parse.
     */
    parse(spec) {
        let limit = spec.length;
        let start = 0;
        while (limit > 0 && spec.charAt(limit - 1) <= ' ') {
            limit--;
        }
        while (start < limit && spec.charAt(start) <= ' ') {
            start++;
        }
        if (spec.substring(start, start + 4).toLowerCase() === 'url:') {
            start += 4;
        }
        const isRef = start < spec.length && spec.charAt(start) === '#';
        for (let i = start; !isRef && i < limit && spec.charAt(i) !== '/'; i++) {
            if (spec.charAt(i) === ':') {
                const candidate = spec.substring(start, i).toLowerCase();
                if (isValidProtocol(candidate)) {
                    this.protocol = candidate;
                    start = i + 1;
                }
                break;
            }
        }
        if (this.protocol === null) {
            throw new MalformedURLException(`no protocol: ${spec}`);
        }
        if (!PROTOCOLS.has(this.protocol)) {
            throw new MalformedURLException(`unknown protocol: ${this.protocol}`);
        }
        const hash = spec.indexOf('#', start);
        if (hash >= 0) {
            this.ref = spec.substring(hash + 1, limit);
            limit = hash;
        }
        if (this.protocol === 'jar') {
            this.parseJar(spec, start, limit);
        } else if (this.protocol === 'mailto') {
            this.parseMailto(spec, start, limit);
        } else {
            this.parseGeneric(spec, start, limit);
        }
    }

    /**
     * Reads the authority, path and query of a URL, as {@code URLStreamHandler.parseURL} does without a context.
     *
     * @param {string} spec the URL to parse.
     * @param {number} start the index after the protocol.
     * @param {number} limit the index at which the fragment begins.
     */
    parseGeneric(spec, start, limit) {
        let path = null;
        if (start < limit) {
            const queryStart = spec.indexOf('?');
            if (queryStart !== -1 && queryStart < limit) {
                this.query = spec.substring(queryStart + 1, limit);
                limit = queryStart;
                spec = spec.substring(0, queryStart);
            }
        }
        const isUnc = start <= limit - 4 && spec.startsWith('////', start);
        if (!isUnc && start <= limit - 2 && spec.startsWith('//', start)) {
            start += 2;
            let i = spec.indexOf('/', start);
            if (i < 0 || i > limit) {
                i = spec.indexOf('?', start);
                if (i < 0 || i > limit) {
                    i = limit;
                }
            }
            this.authority = spec.substring(start, i);
            this.host = this.authority;
            const at = this.authority.indexOf('@');
            if (at !== -1) {
                this.host = at === this.authority.lastIndexOf('@') ? this.authority.substring(at + 1) : null;
            }
            if (this.host !== null) {
                this.parseHost();
            } else {
                this.host = '';
            }
            if (this.port < -1) {
                throw new IllegalArgumentException(`Invalid port number :${this.port}`);
            }
            start = i;
            if (this.authority !== null && this.authority.length > 0) {
                path = '';
            }
        }
        if (start < limit) {
            if (spec.charAt(start) === '/') {
                path = spec.substring(start, limit);
            } else {
                // Without a context there is no path to resolve against, so the spec is the whole path.
                path = (this.authority === null ? '' : '/') + spec.substring(start, limit);
            }
        }
        this.path = path === null ? '' : path;
    }

    /**
     * Splits the port from the host, which may be an IPv6 literal in brackets.
     */
    parseHost() {
        const host = this.host;
        if (host.length > 0 && host.charAt(0) === '[') {
            const close = host.indexOf(']');
            if (close <= 2) {
                throw new IllegalArgumentException(`Invalid authority field: ${this.authority}`);
            }
            this.host = host.substring(0, close + 1);
            this.port = -1;
            if (host.length > close + 1) {
                if (host.charAt(close + 1) !== ':') {
                    throw new IllegalArgumentException(`Invalid authority field: ${this.authority}`);
                }
                if (host.length > close + 2) {
                    this.port = parsePort(host, close + 2);
                }
            }
            return;
        }
        const colon = host.indexOf(':');
        this.port = -1;
        if (colon >= 0) {
            if (host.length > colon + 1) {
                this.port = parsePort(host, colon + 1);
            }
            this.host = host.substring(0, colon);
        }
        checkHost(this.host);
    }

    /**
     * Reads a jar URL, as the jar stream handler does: the spec must name the entry with "!/" and its inner URL must
     * itself be well formed.
     *
     * @param {string} spec the URL to parse.
     * @param {number} start the index after the protocol.
     * @param {number} limit the index at which the fragment begins.
     */
    parseJar(spec, start, limit) {
        const file = spec.substring(start, limit);
        const bang = file.indexOf('!/');
        if (bang === -1) {
            throw new NullPointerException('no !/ in spec');
        }
        try {
            new JavaUrl(file.substring(0, bang));
        } catch (error) {
            throw new NullPointerException(`invalid url: ${file} (${error})`);
        }
        this.setFile(file);
    }

    /**
     * Reads a mailto URL, as the mailto stream handler does, which insists on an address.
     *
     * @param {string} spec the URL to parse.
     * @param {number} start the index after the protocol.
     * @param {number} limit the index at which the fragment begins.
     */
    parseMailto(spec, start, limit) {
        const file = start < limit ? spec.substring(start, limit) : '';
        if (file.length === 0) {
            throw new NullPointerException('No email address');
        }
        this.setFile(file);
    }

    /**
     * Sets the path and query from a file, as the five-argument {@code URL.set} does, which leaves the authority
     * undefined.
     *
     * @param {string} file the path, with the query when there is one.
     */
    setFile(file) {
        const query = file.lastIndexOf('?');
        if (query !== -1) {
            this.query = file.substring(query + 1);
            this.path = file.substring(0, query);
        } else {
            this.path = file;
        }
    }

    /**
     * Prints the URL, as {@code URLStreamHandler.toExternalForm} does.
     *
     * @return {string} the external form.
     */
    toString() {
        let result = `${this.protocol}:`;
        if (this.authority !== null && this.authority.length > 0) {
            result += `//${this.authority}`;
        }
        result += this.path;
        if (this.query !== null) {
            result += `?${this.query}`;
        }
        if (this.ref !== null) {
            result += `#${this.ref}`;
        }
        return result;
    }
}
