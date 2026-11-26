#!/usr/bin/env python3
"""Exhaustively dump iso2022 designations: sequence -> {kind, table}.

- (absent)  : 'illegal multibyte sequence' (invalid designation)
- g0:<t>    : designates the G0 charset (1-byte or 2-byte table)
- g1:<t>    : designates G1 (activated by SO for kr; inert for jp codecs)
- g2:<t>    : designates the SS2 charset ('crash' where CPython has no table)
- ss        : the single shift (ESC N): the next byte comes from G2
"""
import json
import sys

CODECS = ['iso2022_jp', 'iso2022_jp_1', 'iso2022_jp_2', 'iso2022_jp_2004',
          'iso2022_jp_3', 'iso2022_jp_ext', 'iso2022_kr']
STARTS = [0x24, 0x26, 0x28, 0x29, 0x2E]
FINALS = list(range(0x40, 0x5B))
INTERM = list(range(0x20, 0x30))
PAIRS = [(0x21, 0x21), (0x30, 0x21), (0x21, 0x40), (0x74, 0x21), (0x25, 0x51),
         (0x4a, 0x4a), (0x21, 0x2f), (0x7c, 0x21), (0x21, 0x50), (0x4e, 0x2e),
         (0x22, 0x43), (0x6f, 0x5a), (0x50, 0x21), (0x21, 0x2d), (0x30, 0x30),
         (0x26, 0x4e), (0x54, 0x31), (0x3b, 0x33), (0x77, 0x7c), (0x21, 0x7e)]


def dec(b, enc):
    try:
        return True, b.decode(enc)
    except UnicodeDecodeError as e:
        return False, (e.start, e.end)


def candidates():
    for f in FINALS:
        yield bytes([f])
    for s in STARTS:
        interms = [()] + [(i,) for i in INTERM] + [(i, j) for i in INTERM for j in INTERM]
        for ints in interms:
            for f in FINALS:
                yield bytes([s] + list(ints) + [f])


def match_2byte(enc, prefix_bytes, table):
    for p in PAIRS:
        okt, rt = dec(prefix_bytes + bytes(p), enc)
        expect = table.get('%02x%02x' % p)
        if okt:
            if rt is None or rt != expect:
                return False
        else:
            if expect is not None:
                return False
    return True


G2_TABLES = {}


def dump_g2(enc, esc):
    """Dump the G2 table designated by esc (bytes 0x00-0x7F via SS2)."""
    tbl = {}
    for x in range(0x00, 0x80):
        try:
            okx, rx = dec(esc + b'\x1bN' + bytes([x]), enc)
        except RuntimeError:
            return 'crash'
        if okx and rx is not None and len(rx) == 1:
            tbl['%02x' % x] = rx
        else:
            tbl['%02x' % x] = None
    return tbl


def g2_name(enc, esc):
    tbl = dump_g2(enc, esc)
    if tbl == 'crash':
        return 'crash'
    if all(v is None for v in tbl.values()):
        return None
    if all(v is not None and ord(v) == int(k, 16) for k, v in tbl.items()):
        return 'ascii'
    key = json.dumps(tbl, ensure_ascii=True, sort_keys=True)
    if key not in G2_TABLES:
        G2_TABLES[key] = f'g2_{len(G2_TABLES)}'
    return G2_TABLES[key]


def classify(enc, seq, tables):
    esc = b'\x1b' + seq
    ok3, r3 = dec(esc + b'\x21', enc)
    ok2, r2 = dec(esc + b'\x5c', enc)
    if enc == 'iso2022_kr':
        prefix = b'\x1b$C'
    else:
        prefix = b'\x1b$B'
    ok4a, r4a = dec(prefix + esc + b'\x21\x21', enc)
    ok4b, r4b = dec(prefix + esc + b'\x21\x21\x21', enc)

    if ok2 and r2 == '\xa5':
        return 'g0:roman'
    if ok3 and r3 == '\uff61':
        return 'g0:kana'
    if not ok3:
        # A lone 0x21 is 'incomplete': G0 is a 2-byte charset.
        for tid, table in tables.items():
            if match_2byte(enc, esc, table):
                return f'g0:{tid}'
        return 'g0:?'
    if ok3 and r3 == '!':
        if ok4a and r4a == '!!':
            return 'g0:ascii'
        if ok4b and r4b == '!\u3000':
            return 'ss'
        if ok4a and len(r4a) == 1:
            # G0 unchanged by the sequence: a G1 or G2 designation.
            if enc == 'iso2022_kr':
                okS, rS = dec(esc + b'\x0e\x21', enc)
                if not okS:
                    for tid, table in tables.items():
                        if match_2byte(enc, esc + b'\x0e', table):
                            return f'g1:{tid}'
                    return 'g1:?'
                okT, rT = dec(esc + b'\x0e\x5c', enc)
                if okT and rT == '\\':
                    return 'g1:ascii'
                if okT and rT == '\xa5':
                    return 'g1:roman'
                if okS and rS == '\uff61':
                    return 'g1:kana'
                return 'g1:none'
            # jp codecs: the two '.X' baselines disambiguate a G2 designation
            # from an inert G1 one. Codecs without '.A' have no observable G2.
            try:
                okP, rP = dec(b'\x1b.A' + esc + b'\x1bN\x21', enc)
            except RuntimeError:
                return 'g2:crash'
            if not okP:
                return 'g1:none'
            okP2, rP2 = dec(b'\x1b.F' + esc + b'\x1bN\x21', enc)
            if rP == '\xa1' and rP2 == '\u2018':
                return 'g1:none'
            name = g2_name(enc, esc)
            if name:
                return f'g2:{name}'
            return None
    return None


def main():
    tables = json.load(open(sys.argv[2]))
    out = {}
    for enc in CODECS:
        result = {}
        for seq in candidates():
            ok, r = dec(b'\x1b' + seq + b'\x21\x21', enc)
            if not ok:
                # An invalid designation errors exactly over the escape
                # sequence itself; a valid one may still fail on the probe
                # pair (e.g. an unassigned (0x21, 0x21) cell).
                if r != (0, 1 + len(seq)):
                    cls = classify(enc, seq, tables)
                    if cls:
                        result[seq.hex()] = cls
                continue
            cls = classify(enc, seq, tables)
            if cls:
                result[seq.hex()] = cls
        out[enc] = result
        print(enc, len(result), 'designations', file=sys.stderr)
    tables_out = {}
    for key, name in G2_TABLES.items():
        tables_out[name] = json.loads(key)
    json.dump({'designations': out, 'g2_tables': tables_out},
              open(sys.argv[1], 'w'), indent=1)


if __name__ == '__main__':
    main()
