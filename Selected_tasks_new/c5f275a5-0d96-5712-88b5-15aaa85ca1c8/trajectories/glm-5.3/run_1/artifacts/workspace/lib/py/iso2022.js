import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
const DATA = JSON.parse(readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'codec-data.json'), 'utf8'));
import { UnicodeDecodeError, RuntimeError } from './codecs.js';
// ---------------------------------------------------------------------------
// iso2022 family (iso2022_jp, _1, _2, _3, _2004, _ext, _kr) and hz.
//
// The model below was derived empirically from CPython 3.11's
// _codecs_iso2022.c decoder (see AGENTS.md for the probe results):
//
// - ESC starts an escape collection; the byte after ESC must be one of
//   "$&()." (else a 1-char escape for 0x40-0x5A, else the "daze").
// - Bytes are collected (any byte is an intermediate) until one in
//   0x40-0x5A completes the sequence, unless the previous collected byte was
//   '@', or this byte is '@' after '&' and the codec has an "&@" entry.
// - The completed sequence is looked up in the designation table (entries may
//   contain embedded ESCs, e.g. "&@\x1b$B").  A miss is an 'illegal multibyte
//   sequence' error spanning ESC..final.  EOF mid-collection is 'incomplete
//   multibyte sequence' over ESC..end.  16 bytes from ESC is the cap, giving
//   'illegal multibyte sequence' over just the ESC byte.
// - The daze (unrecognized escape start) emits every byte as latin-1 and ends
//   at a 0x40-0x5A byte, which is emitted and restores the previous charset.
// - iso2022_kr has SO/SI shifting between G0 and G1 (live-updated), the jp
//   codecs pass them through as C0 controls.
// - iso2022_jp_2 additionally has SS2 (ESC N) which reads one byte through the
//   G2 table (designated by ".A" latin-1, ".B" ascii, ".F" greek, ".J" crash).

const STARTS = new Set([0x24, 0x26, 0x28, 0x29, 0x2e]);
const ESC = 0x1b;
const SO = 0x0e;
const SI = 0x0f;
const MAX_SEQ = 16; // bytes from ESC; a 16th pending byte fails at the ESC

let _isoTwo = null;
let _isoOne = null;
let _g2 = null;
let _desig = null;
let _amp = null;

function load() {
  if (_isoTwo !== null) return;
  _isoTwo = {};
  for (const [name, cells] of Object.entries(DATA.iso2022_two)) {
    const m = new Map();
    for (const [k, cp] of Object.entries(cells)) m.set(parseInt(k, 16), cp);
    _isoTwo[name] = m;
  }
  _isoOne = {};
  for (const [name, cells] of Object.entries(DATA.iso2022_one)) {
    const m = new Map();
    for (const [k, cp] of Object.entries(cells)) m.set(parseInt(k, 16), cp);
    _isoOne[name] = m;
  }
  _g2 = {};
  for (const [name, cells] of Object.entries(DATA.iso2022_g2)) {
    const m = new Map();
    for (const [k, cp] of Object.entries(cells)) {
      if (cp !== null) m.set(parseInt(k, 16), cp);
    }
    _g2[name] = m;
  }
  _desig = {};
  _amp = {};
  for (const [encName, info] of Object.entries(DATA.iso2022_codecs)) {
    const table = new Map();
    for (const [seqHex, cls] of Object.entries(info.designations)) {
      table.set(seqHex, cls);
    }
    _desig[encName] = table;
    _amp[encName] = !!info.amp_entry;
  }
}

function isFinalByte(b) {
  return b >= 0x40 && b <= 0x5a;
}

export function decodeIso2022(bytes, codec) {
  load();
  const name = codec.display;
  const enc = codec.name;
  const err = (start, end, reason) =>
    new UnicodeDecodeError(name, bytes, start, end, reason);
  const isKr = enc === 'iso2022_kr';

  // Charset state. g0/g1 hold a charset name; 'ascii' is the initial state.
  // 'null' is a charset with no table: every non-C0 byte is illegal.
  let g0 = 'ascii';
  let g1 = null; // kr only; null means ascii
  let g2 = null; // jp_2 SS2 table; null means identity
  let shifted = false; // kr SO
  let dazed = false;

  let out = '';
  const len = bytes.length;
  let i = 0;

  const effective = () => {
    if (isKr && shifted) return g1 || 'ascii';
    return g0;
  };

  const crash = () => {
    throw new RuntimeError(
      `decoding with '${name}' codec failed (RuntimeError: internal codec error)`
    );
  };

  while (i < len) {
    const b = bytes[i];

    if (dazed) {
      if (isFinalByte(b)) {
        out += String.fromCharCode(b);
        dazed = false;
      } else {
        out += String.fromCharCode(b); // identity for <0x80, latin-1 above
      }
      i++;
      continue;
    }

    if (b === ESC) {
      const res = processEscape(i);
      if (res !== undefined) out += res;
      continue;
    }

    if (isKr && b === SO) {
      shifted = true;
      i++;
      continue;
    }
    if (isKr && b === SI) {
      shifted = false;
      i++;
      continue;
    }

    if (b < 0x20) {
      out += String.fromCharCode(b);
      i++;
      continue;
    }

    const cs = effective();
    if (cs === 'null') {
      throw err(i, i + 1, 'illegal multibyte sequence');
    }
    if (cs === 'ascii') {
      if (b < 0x80) {
        out += String.fromCharCode(b);
        i++;
      } else {
        throw err(i, i + 1, 'illegal multibyte sequence');
      }
      continue;
    }
    const one = _isoOne[cs];
    if (one !== undefined) {
      const cp = b < 0x80 ? one.get(b) : undefined;
      if (cp === undefined) throw err(i, i + 1, 'illegal multibyte sequence');
      out += String.fromCodePoint(cp);
      i++;
      continue;
    }
    // Two-byte charset.
    if (b >= 0x80) throw err(i, i + 1, 'illegal multibyte sequence');
    if (i + 1 >= len) throw err(i, i + 1, 'incomplete multibyte sequence');
    const cp = _isoTwo[cs].get((b << 8) | bytes[i + 1]);
    if (cp === undefined) throw err(i, i + 2, 'illegal multibyte sequence');
    out += String.fromCodePoint(cp);
    i += 2;
    continue;
  }
  return out;

  // Returns output text to append (or ''), advancing i. Throws on errors.
  function processEscape(escPos) {
    if (escPos + 1 >= len) {
      throw err(escPos, escPos + 1, 'incomplete multibyte sequence');
    }
    const first = bytes[escPos + 1];
    const amp = _amp[enc];

    if (isFinalByte(first)) {
      // One-character escape (e.g. SS2 'N').
      const cls = _desig[enc].get(first.toString(16).padStart(2, '0'));
      if (cls === undefined) {
        // Not a known escape: ESC and the byte are emitted literally and the
        // current charset is left untouched (probed: even kana mode emits the
        // raw byte rather than the table cell).
        i = escPos + 2;
        return '\x1b' + String.fromCharCode(first);
      }
      if (cls === 'ss') {
        // SS2: read the next byte through the G2 table.
        if (escPos + 2 >= len) {
          throw err(escPos, escPos + 2, 'incomplete multibyte sequence');
        }
        const b2 = bytes[escPos + 2];
        if (g2 === 'crash') crash();
        if (g2 === null || g2 === 'ascii') {
          if (b2 >= 0x80) {
            throw err(escPos, escPos + 3, 'illegal multibyte sequence');
          }
          i = escPos + 3;
          return String.fromCharCode(b2);
        }
        const cp = b2 < 0x80 ? _g2[g2].get(b2) : undefined;
        if (cp === undefined) {
          throw err(escPos, escPos + 3, 'illegal multibyte sequence');
        }
        i = escPos + 3;
        return String.fromCodePoint(cp);
      }
      // Other one-char designations are not known to exist.
      i = escPos + 2;
      return '';
    }

    if (!STARTS.has(first)) {
      // Unrecognized escape start: the daze.
      dazed = true;
      i = escPos + 1; // reprocess the byte in the daze
      return '\x1b';
    }

    // Collect the escape sequence.
    let j = escPos + 1;
    const seq = [];
    let last = -1;
    for (;;) {
      // A pending sequence of 16 bytes from the ESC fails at the ESC itself.
      if (j - escPos >= MAX_SEQ) {
        throw err(escPos, escPos + 1, 'illegal multibyte sequence');
      }
      if (j >= len) throw err(escPos, len, 'incomplete multibyte sequence');
      const c = bytes[j];
      let blocked = last === 0x40;
      if (!blocked && c === 0x40 && last === 0x26 && amp) blocked = true;
      if (isFinalByte(c) && !blocked) {
        seq.push(c);
        j++;
        break;
      }
      seq.push(c);
      last = c;
      j++;
    }
    const seqHex = Buffer.from(seq).toString('hex');
    const cls = _desig[enc].get(seqHex);
    if (cls === undefined) {
      throw err(escPos, j, 'illegal multibyte sequence');
    }
    apply(cls);
    i = j;
    return '';
  }

  function apply(cls) {
    const sep = cls.indexOf(':');
    const kind = sep === -1 ? cls : cls.slice(0, sep);
    const arg = sep === -1 ? null : cls.slice(sep + 1);
    if (kind === 'g0') {
      g0 = arg === 'roman' ? 'jisx0201_roman' : arg === 'kana' ? 'jisx0201_kana' : arg;
    } else if (kind === 'g1') {
      if (arg === 'none') return; // inert designation
      g1 = arg === 'roman' ? 'jisx0201_roman' : arg === 'kana' ? 'jisx0201_kana' : arg;
    } else if (kind === 'g2') {
      g2 = arg;
    }
  }
}

export function decodeHz(bytes) {
  const name = 'hz';
  const err = (start, end, reason) =>
    new UnicodeDecodeError(name, bytes, start, end, reason);
  load();
  const table = _isoTwo.gb2312;
  let out = '';
  let inGb = false;
  const len = bytes.length;
  let i = 0;
  while (i < len) {
    const b = bytes[i];
    if (!inGb) {
      if (b === 0x7e) {
        if (i + 1 >= len) {
          throw err(i, i + 1, 'incomplete multibyte sequence');
        }
        const n = bytes[i + 1];
        if (n === 0x7b) {
          inGb = true;
          i += 2;
          continue;
        }
        if (n === 0x7e) {
          out += '~';
          i += 2;
          continue;
        }
        if (n === 0x0a) {
          i += 2;
          continue;
        }
        throw err(i, i + 1, 'illegal multibyte sequence');
      }
      if (b < 0x80) {
        out += String.fromCharCode(b);
        i++;
        continue;
      }
      throw err(i, i + 1, 'illegal multibyte sequence');
    }
    // GB2312 mode.
    if (b === 0x7e) {
      if (i + 1 >= len) {
        throw err(i, i + 1, 'incomplete multibyte sequence');
      }
      if (bytes[i + 1] === 0x7d) {
        inGb = false;
        i += 2;
        continue;
      }
      throw err(i, i + 1, 'illegal multibyte sequence');
    }
    if (b < 0x21 || b > 0x7e) {
      throw err(i, i + 1, 'illegal multibyte sequence');
    }
    if (i + 1 >= len) {
      throw err(i, i + 1, 'incomplete multibyte sequence');
    }
    const cp = table.get((b << 8) | bytes[i + 1]);
    if (cp === undefined) {
      throw err(i, i + 1, 'illegal multibyte sequence');
    }
    out += String.fromCodePoint(cp);
    i += 2;
  }
  return out;
}
