#!/usr/bin/env python3
"""Exhaustively dump the iso2022 escape-sequence designations per codec.

A sequence is either a single final byte (0x40-0x5A) or start byte
(0x24 0x26 0x28 0x29 0x2E) + intermediates (0x20-0x2F) + final (0x40-0x5A).
For each, probes classify the designated charset.
"""
import json
import sys

CODECS = ['iso2022_jp', 'iso2022_jp_1', 'iso2022_jp_2', 'iso2022_jp_2004',
          'iso2022_jp_3', 'iso2022_jp_ext', 'iso2022_kr']
STARTS = [0x24, 0x26, 0x28, 0x29, 0x2E]
FINALS = list(range(0x40, 0x5B))
INTERM = list(range(0x20, 0x30))


def dec(b, enc):
    """One-shot decode; returns (ok, text) or (ok, None) on error."""
    try:
        return True, b.decode(enc)
    except UnicodeDecodeError:
        return False, None


# Probe byte pairs used to fingerprint 2-byte tables.
PAIRS = [(0x21, 0x21), (0x30, 0x21), (0x21, 0x40), (0x74, 0x21), (0x25, 0x51),
         (0x4a, 0x4a), (0x21, 0x2f), (0x7c, 0x21), (0x21, 0x50), (0x4e, 0x2e)]


def pair_bytes(p):
    return bytes(p)


def classify(enc, seq, tables):
    """Classify what the escape sequence designates, or None."""
    esc = b'\x1b' + seq
    # A prefix that puts the codec in a 2-byte mode (for SS2 detection).
    if enc == 'iso2022_kr':
        prefix = b'\x1b$)C\x0e'
    else:
        prefix = b'\x1b$B'

    ok2, r2 = dec(esc + b'\x5c', enc)
    ok3, r3 = dec(esc + b'\x21', enc)
    ok4, r4 = dec(prefix + esc + b'\x21\x21', enc)

    if ok2 and r2 == '\xa5':
        return 'g0:roman'
    if ok3 and r3 == '\uff61':
        return 'g0:kana'
    # single shift: SS2/SS3 consumes exactly one byte and reverts.
    if ok3 and r3 == '!':
        if ok4 and r4 == '!\u3000':
            return 'ss:ascii'
        if ok4 and r4 == '!!':
            return 'g0:ascii'
    # 2-byte designation of G0: a lone 0x21 errors 'incomplete'.
    if (not ok3) and ok4 and len(r4) == 1:
        for tid, table in tables.items():
            match = True
            for p in PAIRS:
                pb = bytes(p)
                okt, rt = dec(esc + pb, enc)
                expect = table.get('%02x%02x' % p)
                if okt:
                    if rt is None or rt != expect:
                        match = False
                        break
                else:
                    if expect is not None:
                        match = False
                        break
            if match:
                return f'g0:{tid}'
        return 'g0:?'
    # G1 designation: SO after the sequence switches to a 2-byte table.
    ok5, r5 = dec(esc + b'\x0e\x21\x21', enc)
    if ok5 and r5 is not None and len(r5) <= 2:
        for tid, table in tables.items():
            match = True
            for p in PAIRS:
                pb = bytes(p)
                okt, rt = dec(esc + b'\x0e' + pb, enc)
                expect = table.get('%02x%02x' % p)
                if okt:
                    if rt is None or rt != expect:
                        match = False
                        break
                else:
                    if expect is not None:
                        match = False
                        break
            if match:
                return f'g1:{tid}'
        return 'g1:?'
    # G1 with a 1-byte charset? SO then 0x5c
    ok6, r6 = dec(esc + b'\x0e\x5c', enc)
    if ok6 and r6 == '\xa5':
        return 'g1:roman'
    if ok6 and r6 == '\\':
        return 'g1:ascii'
    ok7, r7 = dec(esc + b'\x0e\x21', enc)
    if ok7 and r7 == '\uff61':
        return 'g1:kana'
    return None


def main():
    tables = json.load(open(sys.argv[2])) if len(sys.argv) > 2 else {}
    out = {}
    for enc in CODECS:
        result = {}
        for f in FINALS:
            seq = bytes([f])
            cls = classify(enc, seq, tables)
            if cls and cls != 'unknown':
                result[seq.hex()] = cls
        for s in STARTS:
            for n in range(0, 3):
                interms = [()]
                interms += [(i,) for i in INTERM]
                interms += [(i, j) for i in INTERM for j in INTERM]
                for ints in interms:
                    for f in FINALS:
                        seq = bytes([s] + list(ints) + [f])
                        cls = classify(enc, seq, tables)
                        if cls and cls != 'unknown':
                            result[seq.hex()] = cls
        out[enc] = result
        print(enc, len(result), 'designations', file=sys.stderr)
    json.dump(out, open(sys.argv[1], 'w'))
    print(json.dumps(out, indent=1))


if __name__ == '__main__':
    main()
