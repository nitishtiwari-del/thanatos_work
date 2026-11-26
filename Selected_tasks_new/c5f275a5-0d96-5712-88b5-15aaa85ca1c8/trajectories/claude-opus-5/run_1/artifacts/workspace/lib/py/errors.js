'use strict';
// Exceptions that carry a Python class name and message, so that csvkit's
// exception handler can print them the way CPython's does.

class PyError extends Error {
    constructor(msg, pyName = 'Exception') {
        super(msg);
        this.pyMessage = msg;
        this.pyName = pyName;
    }

    // What str(exception) returns in Python.
    pyStr() {
        return this.pyMessage;
    }
}

function defineError(name, parent = PyError) {
    const cls = class extends parent {
        constructor(msg) {
            super(msg);
            this.pyName = name;
        }
    };
    Object.defineProperty(cls, 'name', { value: name });
    return cls;
}

const ValueError = defineError('ValueError');
const TypeError_ = defineError('TypeError');
const LookupError = defineError('LookupError');
const IndexError = defineError('IndexError');
const NotImplementedError = defineError('NotImplementedError');
const OSError = defineError('OSError');
const FileNotFoundError = defineError('FileNotFoundError', OSError);
const IsADirectoryError = defineError('IsADirectoryError', OSError);
const PermissionError = defineError('PermissionError', OSError);
const StopIteration_ = defineError('StopIteration');
const RuntimeError_ = defineError('RuntimeError');
const OverflowError = defineError('OverflowError');
const ZeroDivisionError = defineError('ZeroDivisionError');

class KeyError extends PyError {
    constructor(key) {
        super(key);
        this.pyName = 'KeyError';
        this.key = key;
    }

    pyStr() {
        return pyRepr(this.key);
    }
}

class UnicodeDecodeError extends PyError {
    constructor(encoding, object, start, end, reason) {
        // CPython lists the byte only when a single byte is at fault.
        const multiple = end - start > 1;
        super(
            `'${encoding}' codec can't decode byte${multiple ? 's' : ''}` +
                `${multiple ? '' : ' ' + formatBytes(object, start, end)} in position ` +
                `${start}${multiple ? '-' + (end - 1) : ''}: ${reason}`
        );
        this.pyName = 'UnicodeDecodeError';
        this.encoding = encoding;
        this.start = start;
        this.end = end;
        this.reason = reason;
    }
}

class UnicodeEncodeError extends PyError {
    constructor(encoding, object, start, end, reason) {
        super(
            `'${encoding}' codec can't encode character${end - start > 1 ? 's' : ''} ` +
                `in position ${start}: ${reason}`
        );
        this.pyName = 'UnicodeEncodeError';
    }
}

function formatBytes(buffer, start, end) {
    const parts = [];
    for (let i = start; i < end; i++) {
        parts.push('0x' + buffer[i].toString(16).padStart(2, '0'));
    }
    return parts.join(' ');
}

// Python's repr() for the values csvkit puts into exception messages.
function pyRepr(value) {
    if (typeof value === 'string') {
        const hasSingle = value.includes("'");
        const hasDouble = value.includes('"');
        const quote = hasSingle && !hasDouble ? '"' : "'";
        let out = quote;
        for (const ch of value) {
            const cp = ch.codePointAt(0);
            if (ch === '\\') out += '\\\\';
            else if (ch === quote) out += '\\' + ch;
            else if (ch === '\n') out += '\\n';
            else if (ch === '\r') out += '\\r';
            else if (ch === '\t') out += '\\t';
            else if (cp < 0x20 || cp === 0x7f) out += '\\x' + cp.toString(16).padStart(2, '0');
            else out += ch;
        }
        return out + quote;
    }
    if (value === null) return 'None';
    if (Array.isArray(value)) return '[' + value.map(pyRepr).join(', ') + ']';
    return String(value);
}

module.exports = {
    PyError,
    ValueError,
    TypeError_,
    LookupError,
    IndexError,
    KeyError,
    NotImplementedError,
    OSError,
    FileNotFoundError,
    IsADirectoryError,
    PermissionError,
    StopIteration_,
    RuntimeError_,
    OverflowError,
    ZeroDivisionError,
    UnicodeDecodeError,
    UnicodeEncodeError,
    pyRepr,
};
