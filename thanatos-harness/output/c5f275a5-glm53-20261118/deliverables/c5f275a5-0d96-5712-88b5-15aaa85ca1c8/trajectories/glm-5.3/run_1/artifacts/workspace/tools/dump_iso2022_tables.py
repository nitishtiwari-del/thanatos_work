#!/usr/bin/env python3
"""Dump the decode tables of every charset used by the iso2022 family and hz.

Each 2-byte charset maps (b1, b2) in 0x20-0x7F to a character; we record the
valid cells and, for error reporting, nothing else (invalid cells are implied).
1-byte charsets map 0x20-0x7F.
"""
import io
import json
import sys

TWO_BYTE = {
    # (codec, escape) -> charset name
    ('iso2022_jp', b'\x1b$@'): 'jisx0208_1978',
    ('iso2022_jp', b'\x1b$B'): 'jisx0208_1983',
    ('iso2022_jp_1', b'\x1b$D'): 'jisx0208_1990',
    ('iso2022_jp_1', b'\x1b$B'): 'jisx0208_1983',
    ('iso2022_jp_1', b'\x1b$@'): 'jisx0208_1978',
    ('iso2022_jp_2', b'\x1b$A'): 'jisx0212_1990',
    ('iso2022_jp_2', b'\x1b$C'): 'ksx1001',
    ('iso2022_jp_3', b'\x1b$O'): 'jisx0213_1_2000',
    ('iso2022_jp_3', b'\x1b$P'): 'jisx0213_2',
    ('iso2022_jp_3', b'\x1b$B'): 'jisx0208_1983',
    ('iso2022_jp_2004', b'\x1b$Q'): 'jisx0213_1_2004',
    ('iso2022_jp_2004', b'\x1b$B'): 'jisx0208_1983',
    ('iso2022_kr', b'\x1b$)C\x0e'): 'ksx1001',
    ('hz', b'~{'): 'gb2312',
}
ONE_BYTE = {
    ('iso2022_jp', b'\x1b(B'): 'ascii',
    ('iso2022_jp', b'\x1b(J'): 'jisx0201_roman',
    ('iso2022_jp_ext', b'\x1b(I'): 'jisx0201_kana',
    ('iso2022_jp_ext', b'\x1b(J'): 'jisx0201_roman',
}


def tw(b, enc):
    try:
        w = io.TextIOWrapper(io.BytesIO(b), encoding=enc, newline='')
        return ('ok', w.read())
    except Exception as e:
        return ('err', f'{e}')


out = {'two_byte': {}, 'one_byte': {}}
for (enc, esc), csname in TWO_BYTE.items():
    cells = {}
    for b1 in range(0x20, 0x80):
        # decode all pairs at once is impossible (errors abort); go per pair
        for b2 in range(0x20, 0x80):
            kind, res = tw(esc + bytes([b1, b2]), enc)
            if kind == 'ok' and len(res) == 1:
                cells[f'{b1:02x}{b2:02x}'] = ord(res)
    out['two_byte'][csname] = cells
    print(csname, len(cells), file=sys.stderr)

for (enc, esc), csname in ONE_BYTE.items():
    cells = {}
    for b in range(0x20, 0x80):
        kind, res = tw(esc + bytes([b]), enc)
        if kind == 'ok' and len(res) == 1:
            cells[f'{b:02x}'] = ord(res)
    out['one_byte'][csname] = cells
    print(csname, len(cells), file=sys.stderr)

json.dump(out, open(sys.argv[1], 'w'), ensure_ascii=True)
print('written', file=sys.stderr)
