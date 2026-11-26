#!/usr/bin/env python3
"""Dump Python 3.11 codec information to a compact JSON file for the JS port."""
import codecs
import encodings.aliases
import json
import sys
import pkgutil
import encodings


def norm(name):
    """Python's encodings.normalize_encoding."""
    return name.lower().replace(' ', '_').replace('-', '_')


mods = set(m.name for m in pkgutil.iter_modules(encodings.__path__))
mods.discard('aliases')
names = set()
for m in mods:
    try:
        names.add(codecs.lookup(m).name)
    except Exception:
        pass
names = sorted(names)
canon = {n: norm(n) for n in names}

# Codecs implemented by hand in JS (their names as Python reports them).
HAND_CODED = {
    'ascii', 'utf-8', 'utf-8-sig', 'utf-16', 'utf-16-be', 'utf-16-le',
    'utf-32', 'utf-32-le', 'utf-32-be', 'utf-7', 'unicode-escape',
    'raw-unicode-escape', 'idna', 'punycode', 'undefined', 'hz',
    'iso2022_jp', 'iso2022_jp_1', 'iso2022_jp_2', 'iso2022_jp_2004',
    'iso2022_jp_3', 'iso2022_jp_ext', 'iso2022_kr',
}

nontext = set()
for name in names:
    if not codecs.lookup(name)._is_text_encoding:
        nontext.add(name)

single_byte = {}
multibyte = {}


def dec1(b, name):
    """Return (char, None) or (None, error-kind) for a single byte."""
    try:
        r = bytes([b]).decode(name)
        return (ord(r), None) if len(r) == 1 else (None, 'multi')
    except UnicodeDecodeError as e:
        kind = 'incomplete' if 'incomplete' in str(e) else 'illegal'
        return (None, kind)
    except Exception:
        return (None, 'other')


for name in names:
    if name in nontext or name in HAND_CODED:
        continue
    # Single-byte probe: every byte decodes to exactly one character.
    table = []
    is_single = True
    kinds = []
    for i in range(256):
        ch, kind = dec1(i, name)
        table.append(ch)
        kinds.append(kind)
        if ch is None:
            is_single = False
    if is_single:
        single_byte[canon[name]] = table
        continue
    # Single-byte codec with undefined bytes: no byte requires a second byte
    # (no 'incomplete' errors) and no pair decodes to exactly one character.
    has_incomplete = any(k == 'incomplete' for k in kinds)
    if not has_incomplete:
        maybe_pair = False
        for hi in range(256):
            for lo in (0x41, 0x5B, 0x7F, 0x80, 0xA1, 0xBF, 0xC0, 0xFD, 0xFE, 0xFF):
                try:
                    r = bytes([hi, lo]).decode(name)
                except Exception:
                    continue
                if len(r) == 1:
                    maybe_pair = True
                    break
            if maybe_pair:
                break
        if not maybe_pair:
            single_byte[canon[name]] = table
            continue
    # Multibyte: enumerate 2-byte sequences.
    t2 = {}
    for hi in range(256):
        for lo in range(256):
            try:
                r = bytes([hi, lo]).decode(name)
            except Exception:
                continue
            if len(r) == 1:
                t2[f'{hi:02x}{lo:02x}'] = ord(r[0])
    # 3-byte sequences (euc family SS3 lead 0x8f).
    t3 = {}
    for b2 in range(256):
        for b3 in range(256):
            try:
                r = bytes([0x8F, b2, b3]).decode(name)
            except Exception:
                continue
            if len(r) == 1:
                t3[f'{b2:02x}{b3:02x}'] = ord(r[0])
    byteclass = []
    for i in range(256):
        ch, kind = dec1(i, name)
        if ch is not None:
            byteclass.append('S')
        elif kind == 'incomplete':
            byteclass.append('L')
        elif kind == 'illegal':
            byteclass.append('I')
        else:
            byteclass.append('X')
    # single-byte characters within this multibyte codec
    single = {b: table[b] for b in range(256) if table[b] is not None}
    multibyte[canon[name]] = {
        't2': t2, 't3': t3, 'byteclass': ''.join(byteclass), 'single': single}

# gb18030 4-byte linear segments: row -> [[col, codepoint], ...]
gb_rows = {}
try:
    gb_rows = json.load(open('/tmp/gb18030.json'))
except Exception:
    pass

# Error names: for every codec, find how the codec names itself in error
# messages (e.g. cp1252 -> charmap).
errname = {}
for name in names:
    if name in nontext or name in HAND_CODED or name.startswith('iso2022') or name == 'hz':
        continue
    probes = [[b] for b in range(256)] + [
        [0x81, 0x20], [0x81, 0x41], [0x8f, 0xa1], [0x81, 0x30],
        [0x81, 0x30, 0x81], [0x84, 0x32, 0xa4, 0x39], [0x20, 0x81]]
    for probe in probes:
        try:
            bytes(probe).decode(name)
            continue
        except UnicodeDecodeError as e:
            msg = str(e)
            if "codec can't decode" in msg:
                errname[canon[name]] = msg.split("'")[1]
                break
        except Exception:
            continue

# Aliases: normalized alias -> normalized canonical module name.
aliases = {}
for alias in encodings.aliases.aliases:
    try:
        aliases[norm(alias)] = canon[codecs.lookup(alias).name]
    except Exception:
        pass
# Module names are also valid (e.g. latin_1), plus every codec's own name.
for m in mods:
    try:
        info = codecs.lookup(m)
        if info.name in canon:
            aliases.setdefault(norm(m), canon[info.name])
    except Exception:
        pass
for name in names:
    if name in nontext:
        continue
    c = canon[name]
    for spelling in {c, norm(name), name.lower()}:
        aliases.setdefault(spelling, c)

# Every normalized spelling of a non-text codec, for the stream-path error.
nontext_names = set()
for name in nontext:
    nontext_names.add(norm(name))
for alias, target in encodings.aliases.aliases.items():
    try:
        if codecs.lookup(target).name in nontext:
            nontext_names.add(norm(alias))
            nontext_names.add(norm(target))
    except Exception:
        pass
for m in mods:
    try:
        if codecs.lookup(m).name in nontext:
            nontext_names.add(norm(m))
    except Exception:
        pass

out = {
    'aliases': aliases,
    'nontext': sorted(nontext_names),
    'display': {canon[name]: name for name in names},
    'single_byte': single_byte,
    'multibyte': multibyte,
    'errname': errname,
    'gb18030': gb_rows,
}
json.dump(out, open(sys.argv[1], 'w'), separators=(',', ':'))
print('nontext:', sorted(nontext))
print('single_byte:', sorted(single_byte))
print('multibyte:', sorted(multibyte))
print('errname count:', len(errname))
print('gb18030 rows:', len(gb_rows))
