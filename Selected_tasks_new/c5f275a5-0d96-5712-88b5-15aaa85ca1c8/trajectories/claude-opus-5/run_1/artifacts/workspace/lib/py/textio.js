'use strict';
// Reading files the way Python's io module does: lazy opening, decompression,
// universal newlines and character-oriented reads.

const fs = require('node:fs');
const zlib = require('node:zlib');

const codecs = require('./codecs.js');
const { FileNotFoundError, IsADirectoryError, PermissionError, OSError, PyError } = require('./errors.js');

function readFileBytes(path) {
    try {
        return fs.readFileSync(path);
    } catch (err) {
        if (err.code === 'ENOENT') {
            throw new FileNotFoundError(`[Errno 2] No such file or directory: '${path}'`);
        }
        if (err.code === 'EISDIR') {
            throw new IsADirectoryError(`[Errno 21] Is a directory: '${path}'`);
        }
        if (err.code === 'EACCES') {
            throw new PermissionError(`[Errno 13] Permission denied: '${path}'`);
        }
        throw new OSError(String(err.message));
    }
}

let STDIN_BYTES = null;

// Used by the tests to provide standard input.
function setStdinBytes(bytes) {
    STDIN_BYTES = bytes;
}

function readStdinBytes() {
    if (STDIN_BYTES === null) {
        try {
            STDIN_BYTES = fs.readFileSync(0);
        } catch {
            STDIN_BYTES = Buffer.alloc(0);
        }
    }
    return STDIN_BYTES;
}

function decompress(bytes, kind, path) {
    if (kind === 'gz') {
        try {
            return zlib.gunzipSync(bytes);
        } catch (err) {
            if (bytes.length < 2 || bytes[0] !== 0x1f || bytes[1] !== 0x8b) {
                throw new PyError(`Not a gzipped file (${pyBytesRepr(bytes.slice(0, 2))})`, 'BadGzipFile');
            }
            throw new PyError(String(err.message), 'EOFError');
        }
    }
    if (kind === 'bz2') {
        return require('./bz2.js').decompress(bytes);
    }
    if (kind === 'xz') {
        return require('./xz.js').decompress(bytes);
    }
    return bytes;
}

function pyBytesRepr(buf) {
    let out = "b'";
    for (const b of buf) {
        if (b === 0x5c) out += '\\\\';
        else if (b === 0x27) out += "\\'";
        else if (b === 0x0a) out += '\\n';
        else if (b === 0x0d) out += '\\r';
        else if (b === 0x09) out += '\\t';
        else if (b >= 0x20 && b < 0x7f) out += String.fromCharCode(b);
        else out += '\\x' + b.toString(16).padStart(2, '0');
    }
    return out + "'";
}

// Applies Python's universal newline translation.
function translateNewlines(text) {
    if (!text.includes('\r')) return text;
    return text.split('\r\n').join('\n').split('\r').join('\n');
}

class TextFile {
    constructor({ path = null, encoding = 'utf-8', compression = null, isStdin = false }) {
        this.name = isStdin ? '<stdin>' : path;
        this.path = path;
        this.encoding = encoding;
        this.compression = compression;
        this.isStdin = isStdin;
        this._text = null;
        this._pos = 0;
        this.closed = false;
    }

    // Checks that the file can be opened, without decoding it.
    open() {
        if (this._text !== null || this.isStdin) return;
        try {
            fs.closeSync(fs.openSync(this.path, 'r'));
        } catch (err) {
            readFileBytes(this.path);
        }
    }

    get text() {
        if (this._text === null) {
            const raw = this.isStdin ? readStdinBytes() : readFileBytes(this.path);
            const bytes = decompress(raw, this.compression, this.path);
            const text = codecs.decode(bytes, this.encoding);
            // Files are opened with universal newlines, but standard input is
            // not: CPython creates it with newline='\n'.
            this._text = this.isStdin ? text : translateNewlines(text);
        }
        return this._text;
    }

    // Raw (undecoded) bytes, used for sniffing standard input.
    rawBytes() {
        const raw = this.isStdin ? readStdinBytes() : readFileBytes(this.path);
        return decompress(raw, this.compression, this.path);
    }

    read(size = null) {
        const text = this.text;
        if (size === null || size === undefined || size < 0) {
            const out = text.slice(this._pos);
            this._pos = text.length;
            return out;
        }
        const out = text.slice(this._pos, this._pos + size);
        this._pos += out.length;
        return out;
    }

    readline() {
        const text = this.text;
        if (this._pos >= text.length) return '';
        const i = text.indexOf('\n', this._pos);
        const end = i === -1 ? text.length : i + 1;
        const out = text.slice(this._pos, end);
        this._pos = end;
        return out;
    }

    tell() {
        return this._pos;
    }

    seek(pos) {
        this._pos = pos;
    }

    nextLine() {
        const line = this.readline();
        return line === '' ? null : line;
    }

    [Symbol.iterator]() {
        return {
            next: () => {
                const line = this.readline();
                if (line === '') return { done: true, value: undefined };
                return { done: false, value: line };
            },
            [Symbol.iterator]() {
                return this;
            },
        };
    }

    close() {
        this.closed = true;
    }
}

// Mirrors csvkit's LazyFile: NUL characters are dropped while iterating lines.
class LazyFile {
    constructor(file) {
        this.file = file;
    }

    get name() {
        if (this.file.isStdin) return '<stdin>';
        // Accessing an attribute opens the file, which can fail.
        this.file.open();
        return this.file.name;
    }

    get isStdin() {
        return this.file.isStdin;
    }

    get encoding() {
        return this.file.encoding;
    }

    read(size) {
        return this.file.read(size);
    }

    readline() {
        return this.file.readline();
    }

    tell() {
        return this.file.tell();
    }

    seek(pos) {
        return this.file.seek(pos);
    }

    rawBytes() {
        return this.file.rawBytes();
    }

    close() {
        this.file.close();
    }

    [Symbol.iterator]() {
        return {
            next: () => {
                const line = this.file.readline();
                if (line === '') return { done: true, value: undefined };
                return { done: false, value: line.split('\0').join('') };
            },
            [Symbol.iterator]() {
                return this;
            },
        };
    }
}

function compressionFor(path) {
    const dot = path.lastIndexOf('.');
    if (dot === -1) return null;
    const ext = path.slice(dot + 1);
    if (ext === 'gz') return 'gz';
    if (ext === 'bz2') return 'bz2';
    if (ext === 'xz') return 'xz';
    return null;
}

function openTextFile(path, encoding) {
    if (!path || path === '-') {
        return new TextFile({ encoding, isStdin: true });
    }
    return new TextFile({ path, encoding, compression: compressionFor(path) });
}

// A string-backed file, used where Python wraps data in io.StringIO.
class StringFile {
    constructor(text, name = '<string>') {
        this._text = text;
        this._pos = 0;
        this.name = name;
        this.isStdin = false;
    }

    get text() {
        return this._text;
    }

    read(size = null) {
        return TextFile.prototype.read.call(this, size);
    }

    readline() {
        return TextFile.prototype.readline.call(this);
    }

    tell() {
        return this._pos;
    }

    seek(pos) {
        this._pos = pos;
    }

    close() {}

    [Symbol.iterator]() {
        return TextFile.prototype[Symbol.iterator].call(this);
    }
}

module.exports = {
    TextFile,
    LazyFile,
    StringFile,
    openTextFile,
    setStdinBytes,
    readStdinBytes,
    readFileBytes,
    translateNewlines,
    compressionFor,
};
