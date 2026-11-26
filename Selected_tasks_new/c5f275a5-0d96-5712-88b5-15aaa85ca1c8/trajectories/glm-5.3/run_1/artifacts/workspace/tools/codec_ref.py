"""Generate reference decode results for a sample of bytes across codecs.

Decodes through io.TextIOWrapper, matching how csvkit reads files.
"""
import json
import sys
import random
import encodings.aliases
import codecs
import pkgutil
import encodings
import io

mods = set(m.name for m in pkgutil.iter_modules(encodings.__path__))
mods.discard('aliases')
names = set()
for m in mods:
    try:
        names.add(codecs.lookup(m).name)
    except Exception:
        pass
for alias in encodings.aliases.aliases:
    try:
        names.add(codecs.lookup(alias).name)
    except Exception:
        pass


def tw_decode(b, enc):
    """Decode as a text stream does (io.TextIOWrapper)."""
    w = io.TextIOWrapper(io.BytesIO(b), encoding=enc, newline='')
    return w.read()


byte_samples = [
    b'a', b'\xc3\xa9', b'\xff', b'\x81', b'\x80', b'\x00', b'ab',
    b'\x81\x20', b'\x81\xa1', b'\x81A', b'\xc3', b'\xed\xa0\x80',
    b'\x8f\xa1\xa1', b'\x8f\xa1', b'\x81\x30\x81\x30', b'\x81\x30',
    b'\x81\x30\x81', b'\x84\x32\xa4\x39', b'\x84\x32\xa4', b'abc\xffdef',
    b'\x1b$B$"$5B', b'\x1b', b'~{abc~}', b'\xff\xfe\x00\x00a',
    b'\x00\x00\x00\x00', b'\xff\xff\xff\xff', b'A\x00\xd8\x00\x00',
    b'caf\xc3\xa9,1\n', b'\xc2\x80', b'\xf0\x9f\x98\x80', b'\xf5\x80\x80\x80',
    b'\xe0\x80\x80', b'\xc1\xbf', b'\xed\xbf\xbf', b'\xf4\x8f\xbf\xbf',
    b'\xf2&e', b'\xee}', b'\xf0\x9f', b'\xe6\x80', b'\xf0\x9f\x98',
]
alias_samples = ['UTF-8', 'u8', 'utf8', 'LATIN-1', 'latin1', 'Latin1', 'utf_16',
                 'ascii', 'us_ascii', '646', 'bogus', 'rot13', 'base64', 'mbcs',
                 'oem', 'windows-1252', 'cp1252', 'BIG5', 'hz-gb-2312',
                 'ISO-2022-JP', 'shifty_jis', 'random', 'latin_1', 'hp-roman8',
                 'UTF-8-SIG', 'u16', 'utf_8_sig', 'ISO8859-15', 'us-ascii']

out = []
random.seed(7)
encodings_to_test = sorted(names)
for enc in encodings_to_test:
    for b in byte_samples:
        try:
            r = tw_decode(b, enc)
            out.append({'bytes': b.decode('latin1'), 'encoding': enc, 'result': r})
        except Exception as e:
            out.append({'bytes': b.decode('latin1'), 'encoding': enc,
                        'err': f'{type(e).__name__}: {e}'})

for a in alias_samples:
    try:
        r = tw_decode(b'caf\xc3\xa9', a)
        out.append({'bytes': b'caf\xc3\xa9'.decode('latin1'), 'encoding': a, 'result': r})
    except Exception as e:
        out.append({'bytes': b'caf\xc3\xa9'.decode('latin1'), 'encoding': a,
                    'err': f'{type(e).__name__}: {e}'})

fuzz_encs = ['utf-8', 'utf-16', 'utf-16-le', 'utf-32', 'cp1252', 'gbk', 'big5',
             'shift_jis', 'euc_jp', 'johab', 'cp949', 'gb18030', 'iso8859-7',
             'tis-620', 'ascii', 'latin-1', 'utf-8-sig', 'koi8-r', 'cp437']
for enc in fuzz_encs:
    for _ in range(200):
        n = random.randint(1, 6)
        b = bytes(random.getrandbits(8) for _ in range(n))
        try:
            r = tw_decode(b, enc)
            out.append({'bytes': b.decode('latin1'), 'encoding': enc, 'result': r})
        except Exception as e:
            out.append({'bytes': b.decode('latin1'), 'encoding': enc,
                        'err': f'{type(e).__name__}: {e}'})
json.dump(out, open(sys.argv[1], 'w'), ensure_ascii=True)
print('cases:', len(out))

# Extra fuzz: exotic codecs with structured bad input.
extra = {}
import random as _r
_r.seed(99)
extra_cases = []
for enc in ['utf-7', 'idna', 'punycode', 'hz', 'iso2022_jp', 'iso2022_kr',
            'iso2022_jp_2', 'iso2022_jp_3', 'iso2022_jp_ext', 'gb18030',
            'unicode_escape', 'raw_unicode_escape']:
    for _ in range(60):
        n = _r.randint(1, 8)
        pool = [0x1b, 0x24, 0x28, 0x29, 0x2b, 0x2d, 0x7e, 0x7b, 0x7d, 0x21,
                0x41, 0x42, 0x30, 0x39, 0x2f, 0x4e, 0x80, 0x81, 0xa1, 0xff,
                0x0a, 0x08]
        b = bytes(_r.choice(pool) for _ in range(n))
        extra_cases.append((b, enc))
for b, enc in extra_cases:
    try:
        r = tw_decode(b, enc)
        out.append({'bytes': b.decode('latin1'), 'encoding': enc, 'result': r})
    except Exception as e:
        out.append({'bytes': b.decode('latin1'), 'encoding': enc,
                    'err': f'{type(e).__name__}: {e}'})
json.dump(out, open(sys.argv[1], 'w'), ensure_ascii=True)
print('cases:', len(out))
