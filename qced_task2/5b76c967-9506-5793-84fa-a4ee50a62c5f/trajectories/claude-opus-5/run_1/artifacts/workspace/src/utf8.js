// UTF-8 handling the way Rust's `str`, `OsStr` and `String::from_utf8_lossy` do it.

/** The length of the longest prefix of `bytes` that is valid UTF-8. */
export function validUpTo(bytes) {
  let i = 0;
  while (i < bytes.length) {
    const byte = bytes[i];
    let length;
    let min;
    if (byte < 0x80) {
      i += 1;
      continue;
    } else if (byte >= 0xc2 && byte <= 0xdf) {
      length = 2;
      min = 0x80;
    } else if (byte >= 0xe0 && byte <= 0xef) {
      length = 3;
      min = 0x800;
    } else if (byte >= 0xf0 && byte <= 0xf4) {
      length = 4;
      min = 0x10000;
    } else {
      return i;
    }

    if (i + length > bytes.length) return i;
    let code = byte & (0xff >> (length + 1));
    for (let k = 1; k < length; k += 1) {
      const continuation = bytes[i + k];
      if ((continuation & 0xc0) !== 0x80) return i;
      code = (code << 6) | (continuation & 0x3f);
    }
    if (code < min || code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff)) return i;
    i += length;
  }
  return i;
}

/** The text of `bytes` if they are valid UTF-8, else null. */
export function toStr(bytes) {
  return validUpTo(bytes) === bytes.length ? bytes.toString('utf8') : null;
}

/** `String::from_utf8_lossy()`: invalid sequences become the replacement character. */
export function toStringLossy(bytes) {
  return bytes.toString('utf8');
}
