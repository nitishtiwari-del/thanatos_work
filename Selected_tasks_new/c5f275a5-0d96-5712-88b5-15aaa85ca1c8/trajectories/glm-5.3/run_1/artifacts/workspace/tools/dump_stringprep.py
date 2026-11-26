#!/usr/bin/env python3
"""Dump the stringprep tables idna's nameprep needs, as codepoint ranges."""
import json
import stringprep
import sys
import unicodedata

MAXCP = 0x110000

out = {}


def ranges_of(fn):
    """Group the codepoints for which fn(chr(cp)) is true into ranges."""
    ranges = []
    start = None
    for cp in range(MAXCP):
        try:
            v = fn(chr(cp))
        except Exception:
            v = False
        if v:
            if start is None:
                start = cp
        else:
            if start is not None:
                ranges.append([start, cp - 1])
                start = None
    if start is not None:
        ranges.append([start, MAXCP - 1])
    return ranges


for name in ['in_table_b1', 'in_table_c12', 'in_table_c22', 'in_table_c3',
             'in_table_c4', 'in_table_c5', 'in_table_c6', 'in_table_c7',
             'in_table_c8', 'in_table_c9', 'in_table_d1', 'in_table_d2']:
    out[name.replace('in_table_', '')] = ranges_of(getattr(stringprep, name))

# map_table_b2: the mapping for each mapped codepoint.
b2 = {}
for cp in range(MAXCP):
    try:
        mapped = stringprep.map_table_b2(chr(cp))
    except Exception:
        continue
    if mapped != chr(cp):
        b2[cp] = mapped
out['b2'] = b2

json.dump(out, open(sys.argv[1], 'w'), ensure_ascii=True)
print({k: (len(v) if isinstance(v, list) else len(v)) for k, v in out.items()})
