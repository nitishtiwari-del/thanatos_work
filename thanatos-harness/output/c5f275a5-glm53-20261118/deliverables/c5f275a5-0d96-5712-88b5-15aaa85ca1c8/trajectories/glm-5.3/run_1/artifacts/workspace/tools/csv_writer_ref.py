#!/usr/bin/env python3
"""Generate reference outputs for Python's csv writer (type-tagged)."""
import csv, io, json, sys, decimal, random

def encode(f):
    if isinstance(f, str):
        return f
    if f is None:
        return None
    if isinstance(f, bool):
        return {'b': f}
    if isinstance(f, int):
        return {'i': str(f)}
    if isinstance(f, float):
        return {'f': repr(f)}
    if isinstance(f, decimal.Decimal):
        return {'d': str(f)}
    raise TypeError(f)

fields_pool = [
    'a', 'a,b', '"', 'a"b', '', None, 'a\nb', 'a\rb', 'a\\b', "a'b", 'a b', 'a\tb',
    decimal.Decimal('1.10'), decimal.Decimal('1E+2'), 1, 1.5, True, False, -0.0, 1e-7,
    1e20, 1e300, '1', ' x ', '\n', '\r\n', ';', ':', ' ', 12345678901234567890, -0,
    0.1, 100.0, 1e16, 1e15, 12345.6789, float('inf'), -float('inf'), float('nan'),
]
dialects = [
    {}, {'delimiter': '\t'}, {'delimiter': ';'}, {'quotechar': "'"},
    {'doublequote': False}, {'doublequote': False, 'escapechar': '\\'},
    {'escapechar': '\\'}, {'quoting': csv.QUOTE_NONE}, {'quoting': csv.QUOTE_NONE, 'escapechar': '\\'},
    {'quoting': csv.QUOTE_ALL}, {'quoting': csv.QUOTE_NONNUMERIC},
    {'lineterminator': '\n'}, {'lineterminator': ';'}, {'lineterminator': '\r\n\r\n'},
    {'delimiter': ' '}, {'delimiter': ':'}, {'delimiter': '\t', 'quoting': csv.QUOTE_NONE, 'escapechar': '\\'},
    {'quoting': csv.QUOTE_NONE, 'escapechar': ';'}, {'escapechar': None},
]

out = []
random.seed(42)
for d in dialects:
    for n in (1, 2, 3):
        for trial in range(60):
            fields = [random.choice(fields_pool) for _ in range(n)]
            buf = io.StringIO()
            rec = {'fields': [encode(f) for f in fields], 'dialect': d}
            try:
                w = csv.writer(buf, **d)
                w.writerow(fields)
                rec['result'] = buf.getvalue()
            except Exception as e:
                rec['err'] = f'{type(e).__name__}: {e}'
            out.append(rec)
json.dump(out, open(sys.argv[1], 'w'), indent=0)
