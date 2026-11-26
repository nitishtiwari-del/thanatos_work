#!/usr/bin/env python3
"""Generate reference outputs for Python's csv module for differential testing."""
import csv, io, json, sys, itertools, random

def gen_cases():
    cases = []
    # interesting line sequences
    seqs = [
        '', 'a', 'a,', 'a,,', ',a', ',', ',,', 'a,b', 'a,b\n', 'a,b\nc,d\n', 'a\rb\n', 'a\r\rb\n',
        '"a"', '"a",b', 'a,"b"', '"a\nb"', '"a\nb",c\n', '"a,b"', '"a""b"', '"a"b,c', "a,'b'", "'a',b",
        'a\\,b\n', 'a\\\\\n', '\\"a\\"', '""', '"""', '""""', '"a""b"c', 'a\x00b\n', '\x00', 'a\n\x00\n',
        'a\rb\nc\r\n', 'x"y\n', '"x\n', 'a"b"c\n', ' , a , b\n', 'a," b"\n', 'a, "b"\n', ' ,\n',
        'a,"b\n', 'a,"b\n"\n', 'a,"b\n"\nc,d\n', '"a\n"b\n', '"\n', '\n\n', '\n a\n', 'ab,cd,ef\ngh,ij\n',
        '  a  ,  b  \n', 'a,b\r\nc,d\r\n', 'a\rb\rc\n', '1,2\n3,4', 'x,y\n', 'y"z\n', '"",\n', ',""\n',
    ]
    dialects = [
        {}, {'delimiter': '\t'}, {'delimiter': ';'}, {'delimiter': ' '}, {'quotechar': "'"},
        {'doublequote': False}, {'escapechar': '\\'}, {'escapechar': '\\', 'doublequote': False},
        {'escapechar': '\\', 'quoting': csv.QUOTE_NONE}, {'skipinitialspace': True},
        {'quoting': csv.QUOTE_NONE}, {'strict': True}, {'delimiter': ':'},
        {'escapechar': ','}, {'quotechar': 'a'}, {'delimiter': '"', 'quotechar': ','},
        {'doublequote': False, 'quotechar': None}, {'quotechar': None},
        {'escapechar': '"', 'doublequote': False},
    ]
    for s in seqs:
        for d in dialects:
            cases.append(('lines', s, d))
    return cases

def run():
    out = []
    for kind, text, dialect in gen_cases():
        lines = text.split('\n')
        if lines and lines[-1] == '':
            lines = lines[:-1]
            # preserve trailing empty line as its own record
            records = [l + '\n' for l in lines]
            if text:
                records = [l + '\n' for l in lines]
        else:
            records = [l + '\n' for l in lines]
        try:
            r = csv.reader(records, **dialect)
            res = list(r)
            out.append({'text': text, 'dialect': dialect, 'result': res, 'err': None, 'line_num': r.line_num})
        except Exception as e:
            out.append({'text': text, 'dialect': dialect, 'result': None, 'err': f'{type(e).__name__}: {e}', 'line_num': None})
    json.dump(out, open(sys.argv[1] if len(sys.argv) > 1 else '/tmp/csv_ref.json', 'w'), indent=0)

run()
