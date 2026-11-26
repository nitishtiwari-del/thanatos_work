#!/usr/bin/env python3
"""Dump the iso2022-family and hz codecs' escape tables and charsets.

The result feeds the JS port of _codecs_iso2022.c: for each codec we record
which escape sequences designate which charsets (and which prefixes start an
escape at all), plus the decode tables of every charset involved.
"""
import io
import json
import sys

CODECS = ['iso2022_jp', 'iso2022_jp_1', 'iso2022_jp_2', 'iso2022_jp_2004',
          'iso2022_jp_3', 'iso2022_jp_ext', 'iso2022_kr', 'hz']


def tw(b, enc):
    try:
        w = io.TextIOWrapper(io.BytesIO(b), encoding=enc, newline='')
        return ('ok', w.read())
    except Exception as e:
        return ('err', f'{type(e).__name__}: {e}')


def probe_seq(enc, seq):
    """Classify an escape sequence (bytes after ESC)."""
    kind, res = tw(b'\x1b' + seq + b'AB', enc)
    passthrough = '\x1b' + seq.decode('latin1') + 'AB'
    if kind == 'ok' and res == passthrough:
        return 'passthrough', None
    if kind == 'err':
        if 'incomplete' in res:
            return 'incomplete', res
        return 'illegal', res
    # designated: 'AB' in a 1-byte mode, or a char + 'B'/'' in 2-byte mode
    return 'designated', res


# Enumerate escape sequences: intermediates (0x20-0x2F) then final (0x30-0x7E).
SEQS = []
for f in range(0x30, 0x7f):
    SEQS.append(bytes([f]))
for i in range(0x20, 0x30):
    for f in range(0x30, 0x7f):
        SEQS.append(bytes([i, f]))
for i1 in range(0x20, 0x30):
    for i2 in range(0x20, 0x30):
        for f in range(0x30, 0x7f):
            SEQS.append(bytes([i1, i2, f]))

out = {'codecs': {}, 'charsets': {}}

# Charset tables we may need to dump (name -> how to probe).
for enc in CODECS:
    designations = {}
    prefixes = []
    for seq in SEQS:
        cls, res = probe_seq(enc, seq)
        if cls == 'passthrough':
            continue
        prefixes.append(seq.hex())
        if cls == 'designated':
            designations[seq.hex()] = res
        # 'illegal'/'incomplete' mean the prefix is recognized
    out['codecs'][enc] = {'designations': designations, 'recognized_prefixes': prefixes}

# hz: probe the ~ escapes.
hz_seq = {}
for seq in [b'~{', b'~}', b'~~', b'~\n', b'~', b'~ ', b'~a', b'~!']:
    kind, res = tw(seq + b'AB', 'hz')
    hz_seq[seq.hex()] = f'{kind}: {res!r}'
out['hz_probes'] = hz_seq

json.dump(out, open(sys.argv[1], 'w'), ensure_ascii=True)
print('designated escapes per codec:')
for enc in CODECS:
    print(' ', enc, len(out['codecs'][enc]['designations']))
