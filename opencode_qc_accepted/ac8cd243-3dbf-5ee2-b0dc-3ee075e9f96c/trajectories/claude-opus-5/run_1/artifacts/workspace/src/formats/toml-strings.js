/**
 * TOML string and key encoding.
 *
 * `encodeTomlString` and `encodeTomlKey` follow the `toml_writer` rules the
 * `toml` crate uses; `encodeBasicTomlString` and `encodeBasicTomlKey` follow the
 * simpler rules of `basic-toml`.
 */

const UNQUOTED_KEY = /^[A-Za-z0-9_-]+$/;

function isControl(char) {
  const code = char.codePointAt(0);
  return (code <= 0x1f && char !== '\t' && char !== '\n') || code === 0x7f;
}

function metrics(text) {
  let maxSingleQuotes = 0;
  let maxDoubleQuotes = 0;
  let singleRun = 0;
  let doubleRun = 0;
  let escapeCodes = false;
  let escape = false;
  let newline = false;
  for (const char of text) {
    singleRun = char === "'" ? singleRun + 1 : 0;
    doubleRun = char === '"' ? doubleRun + 1 : 0;
    maxSingleQuotes = Math.max(maxSingleQuotes, singleRun);
    maxDoubleQuotes = Math.max(maxDoubleQuotes, doubleRun);
    if (char === '\\') {
      escape = true;
    } else if (char === '\n') {
      newline = true;
    } else if (isControl(char)) {
      escapeCodes = true;
    }
  }
  return { maxSingleQuotes, maxDoubleQuotes, escapeCodes, escape, newline };
}

function writeEscaped(text, multiline) {
  const maxDoubleQuotes = multiline ? 2 : 0;
  let out = '';
  let doubleRun = 0;
  for (const char of text) {
    if (char === '"') {
      doubleRun += 1;
      if (doubleRun > maxDoubleQuotes) {
        out += '\\"';
        doubleRun = 0;
        continue;
      }
      out += char;
      continue;
    }
    doubleRun = 0;
    if (char === '\b') {
      out += '\\b';
    } else if (char === '\t') {
      out += '\\t';
    } else if (char === '\n') {
      out += multiline ? '\n' : '\\n';
    } else if (char === '\f') {
      out += '\\f';
    } else if (char === '\r') {
      out += '\\r';
    } else if (char === '\\') {
      out += '\\\\';
    } else if (isControl(char)) {
      out += `\\u${char.codePointAt(0).toString(16).toUpperCase().padStart(4, '0')}`;
    } else {
      out += char;
    }
  }
  return out;
}

function quoted(text, encoding, newline) {
  const delimiters = {
    literal: "'",
    basic: '"',
    mlLiteral: "'''",
    mlBasic: '"""',
  };
  const multiline = encoding === 'mlLiteral' || encoding === 'mlBasic';
  const escaped = encoding === 'basic' || encoding === 'mlBasic';
  const delimiter = delimiters[encoding];
  const prefix = newline && multiline ? '\n' : '';
  const body = escaped ? writeEscaped(text, multiline) : text;
  return `${delimiter}${prefix}${body}${delimiter}`;
}

/** Encode a string the way the `toml` crate writes values. */
export function encodeTomlString(text) {
  const info = metrics(text);
  if (!info.escapeCodes && !info.escape && info.maxDoubleQuotes === 0 && !info.newline) {
    return quoted(text, 'basic', info.newline);
  }
  if (!info.escapeCodes && info.maxSingleQuotes === 0 && !info.newline) {
    return quoted(text, 'literal', info.newline);
  }
  if (!info.escapeCodes && !info.escape && info.maxDoubleQuotes <= 2) {
    return quoted(text, 'mlBasic', info.newline);
  }
  if (!info.escapeCodes && info.maxSingleQuotes <= 2) {
    return quoted(text, 'mlLiteral', info.newline);
  }
  return quoted(text, info.newline ? 'mlBasic' : 'basic', info.newline);
}

/** Encode a key the way the `toml` crate writes keys. */
export function encodeTomlKey(text) {
  if (UNQUOTED_KEY.test(text)) {
    return text;
  }
  const info = metrics(text);
  if (!info.escapeCodes && !info.escape && info.maxDoubleQuotes === 0) {
    return quoted(text, 'basic', false);
  }
  if (!info.escapeCodes && info.maxSingleQuotes === 0) {
    return quoted(text, 'literal', false);
  }
  return quoted(text, 'basic', false);
}

/** Encode a string the way `basic-toml` writes values: always a basic string. */
export function encodeBasicTomlString(text) {
  let out = '"';
  for (const char of text) {
    if (char === '\b') {
      out += '\\b';
    } else if (char === '\t') {
      out += '\\t';
    } else if (char === '\n') {
      out += '\\n';
    } else if (char === '\f') {
      out += '\\f';
    } else if (char === '\r') {
      out += '\\r';
    } else if (char === '"') {
      out += '\\"';
    } else if (char === '\\') {
      out += '\\\\';
    } else if (char.codePointAt(0) <= 0x1f || char.codePointAt(0) === 0x7f) {
      out += `\\u${char.codePointAt(0).toString(16).toUpperCase().padStart(4, '0')}`;
    } else {
      out += char;
    }
  }
  return `${out}"`;
}

/** Encode a key the way `basic-toml` writes keys. */
export function encodeBasicTomlKey(text) {
  return UNQUOTED_KEY.test(text) ? text : encodeBasicTomlString(text);
}
