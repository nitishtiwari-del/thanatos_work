#!/usr/bin/env python3
"""Merge the empirically classified iso2022 designations into codec-data.json."""
import json

des = json.load(open('/tmp/iso2022_des.json'))
path = 'lib/py/codec-data.json'
data = json.load(open(path))

out = {}
g2_tables = {}
for codec, entries in des['designations'].items():
    result = {}
    amp = False
    for seq_hex, cls in sorted(entries.items()):
        # Drop the '&@'-suffixed misclassifications: those are prefixes of the
        # multi-ESC entry, handled by the collection blocking rule instead.
        if seq_hex.endswith('2640'):
            amp = True
            continue
        if cls == 'g0:?':
            cls = 'g0:null'
        result[seq_hex] = cls
    if amp:
        result['26401b2442'] = 'g0:jisx0208_1978'
    out[codec] = {'designations': result, 'amp_entry': amp}

rename = {}
for name, cells in des['g2_tables'].items():
    newname = 'latin1' if name == 'g2_0' else 'greek'
    rename[name] = newname
    table = {}
    for k, v in cells.items():
        table[k] = None if v is None else ord(v)
    g2_tables[newname] = table

for codec, info in out.items():
    for seq_hex, cls in list(info['designations'].items()):
        if cls.startswith('g2:g2_'):
            info['designations'][seq_hex] = 'g2:' + rename[cls[3:]]

data['iso2022_codecs'] = {k: v for k, v in out.items()}
data['iso2022_codecs']['hz'] = {'designations': {}, 'amp_entry': False}
data['iso2022_g2'] = g2_tables

with open(path, 'w') as f:
    json.dump(data, f, indent=0, sort_keys=False)
print('merged', {k: len(v['designations']) for k, v in out.items()})
print('g2 tables:', list(g2_tables))
