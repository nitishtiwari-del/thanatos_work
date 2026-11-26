// Port of Rust's `std::ffi::OsStr::to_string_lossy` (byte strings on Unix).

// One U+FFFD per maximal invalid subsequence: a lead byte that cannot start a
// well-formed sequence, a partial sequence cut short by a byte that cannot
// continue it (or by the end of the input), or a complete sequence whose
// value is out of range (surrogates, overlong forms, > U+10FFFF).
export function lossyString(bytes) {
  let out = '';
  let i = 0;
  const len = bytes.length;
  while (i < len) {
    const b = bytes[i];
    if (b < 0x80) {
      out += String.fromCharCode(b);
      i += 1;
      continue;
    }
    const width = utf8LeadWidth(b);
    if (width === 0) {
      out += '\u{FFFD}';
      i += 1;
      continue;
    }
    let complete = true;
    let consumed = width;
    for (let k = 1; k < width; k += 1) {
      if (i + k >= len || (bytes[i + k] & 0xc0) !== 0x80) {
        complete = false;
        consumed = k;
        break;
      }
    }
    if (!complete) {
      out += '\u{FFFD}';
      i += consumed;
      continue;
    }
    const value = decodeBytes(bytes, i, width);
    if (value === null || value > 0x10ffff || (value >= 0xd800 && value <= 0xdfff) ||
        value < utf8MinValue(b)) {
      out += '\u{FFFD}';
      i += width;
      continue;
    }
    out += String.fromCodePoint(value);
    i += width;
  }
  return out;
}

function utf8LeadWidth(b) {
  if (b >= 0xc2 && b <= 0xdf) {
    return 2;
  }
  if (b >= 0xe0 && b <= 0xef) {
    return 3;
  }
  if (b >= 0xf0 && b <= 0xf4) {
    return 4;
  }
  return 0;
}

function utf8MinValue(b) {
  if (b >= 0xe0 && b <= 0xef) {
    return 0x800;
  }
  if (b >= 0xf0 && b <= 0xf4) {
    return 0x10000;
  }
  return 0x80;
}

function decodeBytes(bytes, i, width) {
  let value = bytes[i] & (width === 2 ? 0x1f : (width === 3 ? 0x0f : 0x07));
  for (let k = 1; k < width; k += 1) {
    value = (value << 6) | (bytes[i + k] & 0x3f);
  }
  return value;
}

// Whether the bytes are valid UTF-8 (Rust's `str::from_utf8`).
export function isValidUtf8(bytes) {
  let i = 0;
  const len = bytes.length;
  while (i < len) {
    const b = bytes[i];
    if (b < 0x80) {
      i += 1;
      continue;
    }
    const width = utf8LeadWidth(b);
    if (width === 0) {
      return false;
    }
    for (let k = 1; k < width; k += 1) {
      if (i + k >= len || (bytes[i + k] & 0xc0) !== 0x80) {
        return false;
      }
    }
    const value = decodeBytes(bytes, i, width);
    if (value === null || value > 0x10ffff || (value >= 0xd800 && value <= 0xdfff) ||
        value < utf8MinValue(b)) {
      return false;
    }
    i += width;
  }
  return true;
}

// Rust's `str::from_utf8` -> `&str` (null on invalid input).
export function decodeUtf8(bytes) {
  if (!isValidUtf8(bytes)) {
    return null;
  }
  return Buffer.from(bytes).toString('utf8');
}

// The length in bytes of the longest valid UTF-8 prefix, following
// `clap_lex`'s `split_nonutf8_once` (which is based on `str::from_utf8`'s
// `valid_up_to`).
export function validUtf8PrefixLength(bytes) {
  let i = 0;
  const len = bytes.length;
  while (i < len) {
    const b = bytes[i];
    if (b < 0x80) {
      i += 1;
      continue;
    }
    const width = utf8LeadWidth(b);
    if (width === 0) {
      return i;
    }
    let ok = true;
    for (let k = 1; k < width; k += 1) {
      if (i + k >= len || (bytes[i + k] & 0xc0) !== 0x80) {
        ok = false;
        break;
      }
    }
    if (!ok) {
      return i;
    }
    const value = decodeBytes(bytes, i, width);
    if (value === null || value > 0x10ffff || (value >= 0xd800 && value <= 0xdfff) ||
        value < utf8MinValue(b)) {
      return i;
    }
    i += width;
  }
  return i;
}
