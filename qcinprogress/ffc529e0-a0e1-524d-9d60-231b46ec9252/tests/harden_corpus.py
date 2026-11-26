#!/usr/bin/env python3
"""Repeatable generator of the cases the hardening rounds added to config.json.

Not used at grading time: test_outputs.py reads the finished corpus from config.json.

    harden_corpus.py generate OUT.jsonl [GROUP ...]      every candidate request (of those groups), one {"group","line"}
    harden_corpus.py select CANDIDATES REFERENCE JAR OUT keeps what the reference and the gold jar agree on
    harden_corpus.py merge CONFIG KEPT.jsonl             appends the kept requests to CONFIG as new runs

The candidates are matrices over what the instruction leaves open: "options keep their JavaScript values ... any JSON
value may be given", "revived at any depth", "values are JavaScript values", "errors keep their names and messages" and
"the cli operation prints what console.log prints". A matrix crosses behaviours with values and has no knowledge of any delivery. The
selection of KEPT looks only at the reference and the gold: a candidate stays when two runs of the reference and two
runs of the gold, each its own process, write the same bytes, and when its response depends on nothing the instruction
leaves ungraded (is_ungraded below). Each kept request is one run, as in the rest of these groups.
"""
import base64
import concurrent.futures
import gzip
import json
import re
import subprocess
import sys
import tempfile

# Every JSON type, the shapes the front end revives, and names objects inherit from Object.prototype.
VALUES = [
    None, True, False, 0, 1, -1, 1.5, 1e21, '', 'x', '$', 'constructor', 'toString', 'hasOwnProperty', '__proto__',
    [], ['a'], ['a', 'b'], [[]], [None], {}, {'a': 1}, {'length': 1}, {'toString': 1}, {'toString': None},
    {'valueOf': 1}, {'toString': 1, 'valueOf': 1}, {'$regex': 'a'}, {'$regex': 'a', '$flags': 'gi'},
    {'$expression': 'a'}, {'$decoder': {}},
]

UNGRADED = re.compile(r'\bfunction\s*[\w$]*\s*\(|native code|=>|Maximum call stack')


def is_ungraded(response):
    """The string form of a function and how deep recursion goes are not graded (instruction, Not graded)."""
    return bool(UNGRADED.search(response))


def number_parsing():
    doc = ("<r a='0x1F' b='012'><c>0x1f</c><d>012</d><e>1e3</e><f>١٢</f><g>Infinity</g><h>-Infinity</h>"
           "<i>0b11</i><j>0o7</j><k> 7 </k><l>+1</l><m>.5</m><n>5.</n><o>1e400</o></r>")
    for key in ('hex', 'leadingZeros', 'eNotation', 'unicode', 'skipLike', 'infinity', 'octal', 'binary'):
        for value in VALUES:
            yield {'op': 'parse', 'xml': doc,
                   'options': {'ignoreAttributes': False, 'parseAttributeValue': True,
                               'numberParseOptions': {key: value}}}


def attributes():
    docs = ("<r a='1' b='x'/>", "<r a='1'><s c='2' __proto__='p' constructor='q' 1='i'>t</s><s/></r>")
    for key in ('attributeNamePrefix', 'attributesGroupName'):
        for value in VALUES:
            for doc in docs:
                for extra in ({}, {'preserveOrder': True}):
                    yield {'op': 'parse', 'xml': doc, 'options': {'ignoreAttributes': False, **extra, key: value}}


def document_structure():
    docs = ("<r>t</r>", "<r a='1'>t<c>1</c><c>2</c><!--m--><![CDATA[n]]><?p q?><e/></r>")
    for key in ('textNodeName', 'cdataPropName', 'commentPropName', 'maxNestedTags'):
        for value in VALUES:
            for doc in docs:
                yield {'op': 'parse', 'xml': doc, 'options': {'ignoreAttributes': False, key: value}}
    # Node metadata next to callback results of every type.
    results = ([], [1], ['a', None], [[1]], {}, {'k': 1}, 1, 'x', True, None)
    for name in ('tagValueProcessor', 'attributeValueProcessor', 'updateTag'):
        for result in results:
            for doc in docs:
                yield {'op': 'parse', 'xml': doc,
                       'options': {'ignoreAttributes': False, 'captureMetaData': True,
                                   name: {'$fn': {'else': result}}}}


CALLBACKS = ('tagValueProcessor', 'attributeValueProcessor', 'isArray', 'updateTag', 'transformTagName',
             'transformAttributeName', 'ignoreAttributes', 'onDangerousProperty')
RESULTS = [
    {'$set': {'z': 1}}, {'$set': {'z': {'$arg': 0}}, '$return': {'$arg': 0}}, {'$set': {'z': 1}, '$on': 0},
    {'$set': {'z': 1}, '$on': 1}, {'$set': {'z': 1}, '$on': 9}, {'$set': {'0': 'q'}, '$on': 0},
    {'$set': {'length': 1}, '$on': 0}, {'$set': {'__proto__': {'q': 1}}},
    {'$set': {'__proto__': {'q': 1}}, '$on': 0}, {'$set': {'__proto__': {'q': 1}}, '$on': 1},
    {'$set': {'__proto__': None}, '$return': {'$arg': 0}}, {'$set': {'constructor': 1}}, {'$set': {'toString': 1}},
    {'$set': {'1': 'x', '0': 'y', 'b': 'z', '-1': 'm', '01': 'n'}, '$return': 'w'}, {'$set': 5}, {'$set': 'ab'},
    {'$set': [1, 2]}, {'$set': None}, {'$delete': ['c']}, {'$delete': ['c', 'a'], '$return': {'$arg': 0}},
    {'$delete': ['0'], '$on': 0}, {'$delete': ['length'], '$on': 0}, {'$delete': ['z'], '$on': 9}, {'$delete': 'ab'},
    {'$delete': 5}, {'$delete': {}}, {'$delete': [None, 1, True]}, {'$arg': 9}, {'$arg': '0'}, {'$arg': 'length'},
    {'$concat': 'abc'}, {'$concat': 5}, {'$concat': {}}, {'$concat': [None, True, 1, 0.1, 1e21, [], [1, [2]], {}]},
    {'$lower': 9}, {'$upper': 9}, {'$throw': 5}, {'$throw': None}, {'$throw': {}}, {'$undefined': 1},
]


def callbacks():
    doc = ("<?xml version='1.0'?><r a='1' xmlns:n='u'><n:b c='2'>t<e/>u</n:b><b>3</b><__proto__>6</__proto__>"
           "<constructor x='1'>7</constructor></r>")
    for name in CALLBACKS:
        for result in RESULTS:
            yield {'op': 'parse', 'xml': doc,
                   'options': {'ignoreAttributes': False, name: {'$fn': {'log': True, 'else': result}}}}
    # Names that are not strings, and the jPath strings and path matchers built from them.
    names = (None, 0, 1, 1.5, True, False, '', [], ['a'], ['a', 'b'], [None], {}, {'$undefined': 1}, {'$arg': 9})
    log = {'$fn': {'log': True, 'else': {'$arg': 1}}}
    for name in names:
        for path in (True, False):
            yield {'op': 'parse', 'xml': '<a><b>1</b><c d="2">3</c></a>',
                   'options': {'ignoreAttributes': False, 'jPath': path, 'tagValueProcessor': log,
                               'attributeValueProcessor': log, 'transformTagName': {'$fn': {'else': name}}}}
            yield {'op': 'parse', 'xml': '<a x="1">t</a>',
                   'options': {'ignoreAttributes': False, 'jPath': path, 'attributeValueProcessor': log,
                               'transformTagName': {'$fn': {'else': name}}}}


def builder():
    data = ({'r': {'@_a': 1, '#text': 't', 'c': [1, {'d': 'e'}], 'e': ''}}, {'r': {'#text': 't'}})
    for key in ('attributeNamePrefix', 'attributesGroupName', 'textNodeName', 'cdataPropName', 'commentPropName',
                'indentBy', 'arrayNodeName', 'maxNestedTags'):
        for value in VALUES:
            for item in data:
                yield {'op': 'build', 'data': item, 'options': {'ignoreAttributes': False, 'format': True, key: value}}


def ordered_roundtrip():
    def text(value):
        return {'#text': value}
    for value in VALUES:
        for data in ([{'a': [text(value)]}], [{'a': [], ':@': {'@_x': value}}], [{'a': [{'#comment': [text(value)]}]}],
                     [{'a': [{'#cdata': [text(value)]}]}], [{'?p': [], ':@': {'@_x': value}}], [{'a': value}],
                     [{'a': [], ':@': value}]):
            yield {'op': 'build', 'data': data,
                   'options': {'preserveOrder': True, 'ignoreAttributes': False, 'commentPropName': '#comment',
                               'cdataPropName': '#cdata'}}
    data = [{'r': [text('t'), {'c': [text('1')], ':@': {'@_d': 'e'}}, {'#comment': [text('m')]},
                   {'#cdata': [text('n')]}, {'?p': [], ':@': {'@_q': '1'}}, {'e': []}], ':@': {'@_a': '1'}}]
    for key in ('attributeNamePrefix', 'textNodeName', 'commentPropName', 'cdataPropName', 'indentBy'):
        for value in VALUES:
            yield {'op': 'build', 'data': data,
                   'options': {'preserveOrder': True, 'ignoreAttributes': False, 'format': True, key: value}}


def fxparser_cli():
    # The validation output is util.inspect of the error object: its escapes for every control character and lone
    # surrogate, its choice of quotes, and its line breaks.
    chars = [*range(0x00, 0x20), *range(0x7f, 0xa2), 0x22, 0x27, 0x5c, 0x60, 0xad, 0x2028, 0x2029, 0xd83d, 0xde00,
             0xfeff, 0xfffd, 0x1f600]
    for code in chars:
        char = chr(code)
        for doc in (f'<a{char}>', f'<a b{char}=1/>', f'<a {char}/>'):
            yield {'op': 'cli', 'args': ['-V'], 'input': doc}
    for size in range(40, 91):
        name = 'n' * size
        yield {'op': 'cli', 'args': ['-V'], 'input': f'<{name}'}
        yield {'op': 'cli', 'args': ['-V'], 'input': f'<a {name}=1/>'}
    for name in ("a'b", 'a"b', 'a`b', 'a${b}', "a'\"b", "a'\"`b", "a'\"${b}", 'a\\b'):
        yield {'op': 'cli', 'args': ['-V'], 'input': f'<{name}>'}
        yield {'op': 'cli', 'args': ['-V'], 'input': f'<a {name}=1/>'}


def callable_member(result, log=False):
    """A revived function returning RESULT, for the member of an option object the library or JavaScript calls."""
    return {'$fn': {'log': True, 'else': result} if log else {'else': result}}


# validator.js calls options.unpairedTags.indexOf(tagName) on whatever the option holds, and tests
# options.allowBooleanAttributes for truthiness.
UNPAIRED = [
    [], ['br'], ['a', 'br'], [None], [1], [['br']], '', 'br', 'a,br', None, True, False, 0, 1, {}, {'length': 1},
    {'0': 'br', 'length': 1}, {'indexOf': None}, {'indexOf': 1}, {'indexOf': 'x'}, {'indexOf': {}}, {'indexOf': []},
    {'$regex': 'br'}, {'$expression': 'br'}, {'$decoder': {}}, callable_member(-1),
    {'indexOf': callable_member(-1)}, {'indexOf': callable_member(-1, log=True)},
    {'indexOf': callable_member(0)}, {'indexOf': callable_member(1)}, {'indexOf': callable_member(None)},
    {'indexOf': callable_member({'$arg': 0})}, {'indexOf': callable_member({'$undefined': 1})},
    {'indexOf': callable_member({'$throw': 'called'})},
    {'indexOf': {'$fn': {'byName': {'a': {'$throw': 'a'}, 'br': {'$throw': 'br'}, 'b': {'$throw': 'b'}}, 'else': -1}}},
    {'indexOf': {'$fn': {'byName': {'br': {'$throw': 'br'}}, 'else': -1}}},
    {'indexOf': {'$fn': {'byName': {'zz': 0}, 'else': -1}}},
]
VALIDATED = (
    '<a/>', '<a><br></a>', '<br/><br>', '<br>', '<a><b></a>', '<a></b>', '<a><br><br/></a>', '<a>t<br>u</a>',
    '<a>\n  <b>\n    <br>\n  </b>\n</a>', '<?xml version="1.0"?><a><br c="1"></a>', '<a b>\n<br c></a>', '<a b="1" b="2"/>',
    '<a/><br>', '<br></br>', '</br>', '<a', 'x', '',
)
BOOLEAN_FLAGS = (True, False, 1, 0, '', 'x', [], {}, None, callable_member(-1))


def validator():
    for doc in VALIDATED:
        for value in UNPAIRED:
            yield {'op': 'validate', 'xml': doc, 'options': {'unpairedTags': value}}
        for flag in BOOLEAN_FLAGS:
            yield {'op': 'validate', 'xml': doc,
                   'options': {'allowBooleanAttributes': flag, 'unpairedTags': {'indexOf': callable_member(-1)}}}


# OptionsBuilder.js normalises the DOCTYPE limits with Math.max(1, value ?? default), which converts VALUE as JavaScript
# converts it: an object through its own valueOf, then its own toString, an array through join.
def limit_values():
    results = (3, '3', 1, 1.5, 0, -2, None, True, False, '', 'x', ' 2 ', '0x2', '1e1', {}, [], [2], {'$undefined': 1},
               {'$throw': 'converted'})
    for result in results:
        yield {'valueOf': callable_member(result)}
        yield {'toString': callable_member(result)}
        yield [{'toString': callable_member(result)}]
    yield {'valueOf': callable_member(3, log=True)}
    yield {'toString': callable_member(3, log=True)}
    yield {'valueOf': callable_member({}), 'toString': callable_member(3)}
    yield {'valueOf': callable_member(2), 'toString': callable_member(3)}
    yield {'valueOf': callable_member({}), 'toString': callable_member({})}
    yield {'valueOf': 1, 'toString': callable_member(3)}
    yield {'valueOf': callable_member(3), 'toString': 1}
    yield {'toString': 1}
    yield {'toString': None}
    yield {'valueOf': 1}
    yield {'valueOf': None}
    yield {'toString': 1, 'valueOf': 1}
    yield [{'toString': 1}]
    yield [[{'toString': callable_member(3)}]]
    yield [{'valueOf': callable_member(3)}]
    yield [callable_member(3)]
    yield [2, {'toString': callable_member(3)}]


LIMITED = (
    '<!DOCTYPE a [<!ENTITY e "vvvvv">]><a>&e;</a>',
    '<!DOCTYPE a [<!ENTITY e "v"><!ENTITY f "ww"><!ENTITY g "xxx"><!ENTITY h "yyyy">]><a>&e;&f;&g;&h;</a>',
    '<!DOCTYPE a [<!ENTITY e "v&w;"><!ENTITY f "www"><!ENTITY g "x">]><a>&f;</a>',
    '<!DOCTYPE a [<!ELEMENT b (c)><!ENTITY e "vvv"><!NOTATION n SYSTEM "s"><!ENTITY f "w">]><a>&e;</a>',
    '<!DOCTYPE a [<!ENTITY 1 "vvvvv">]><a/>',
    '<!DOCTYPE a [<!ENTITY e SYSTEM "s">]><a/>',
    '<a/>',
)


def doctype():
    for doc in LIMITED:
        for value in limit_values():
            yield {'op': 'parse', 'xml': doc, 'options': {'processEntities': {'maxEntitySize': value}}}
            yield {'op': 'parse', 'xml': doc, 'options': {'processEntities': {'maxEntityCount': value}}}
    for value in limit_values():
        yield {'op': 'parse', 'xml': LIMITED[1], 'options': {'processEntities': {'maxEntitySize': value,
                                                                                 'maxEntityCount': value}}}
        yield {'op': 'parse', 'xml': LIMITED[1], 'options': {'processEntities': {'enabled': False, 'maxEntityCount': value}}}


MATRICES = {'number_parsing': number_parsing, 'attributes': attributes, 'document_structure': document_structure,
            'callbacks': callbacks, 'builder': builder, 'ordered_roundtrip': ordered_roundtrip,
            'fxparser_cli': fxparser_cli, 'validator': validator, 'doctype': doctype}

DESCRIPTIONS = {
    'number_parsing': ' Every numberParseOptions member takes any JSON value.',
    'attributes': ' attributeNamePrefix and attributesGroupName take any JSON value.',
    'document_structure': ' Name options take any JSON value; metadata sits next to callback results of every type.',
    'callbacks': ' $set, $delete, $arg and $concat act as JavaScript acts on each argument; names need not be strings.',
    'builder': ' Name and format options take any JSON value.',
    'ordered_roundtrip': ' Node values, attribute values and name options take any JSON value.',
    'fxparser_cli': ' The validation output is what console.log prints: its escapes, quotes and line breaks.',
    'validator': ' unpairedTags and allowBooleanAttributes take any JSON value; an object answers indexOf through its own'
                 ' function.',
    'doctype': ' maxEntitySize and maxEntityCount take any JSON value and convert to numbers as JavaScript converts them,'
               ' through an object\'s own toString function.',
}


def generate(path, groups=()):
    seen = set()
    with open(path, 'w', encoding='utf-8', errors='surrogatepass') as out:
        for group, matrix in MATRICES.items():
            if groups and group not in groups:
                continue
            for request in matrix():
                line = json.dumps(request)
                if line not in seen:
                    seen.add(line)
                    out.write(json.dumps({'group': group, 'line': line}) + '\n')


def run_once(command, line):
    """Exit status, stdout and stderr of one request in a process and a directory of its own."""
    with tempfile.TemporaryDirectory() as scratch:
        proc = subprocess.run(command, cwd=scratch, input=line.encode('utf-8', 'surrogatepass') + b'\n',
                              capture_output=True, timeout=60, env={'LANG': 'C', 'TZ': 'UTC'})
    return proc.returncode, proc.stdout, proc.stderr


def select(candidates, reference, jar, path, jobs=12):
    java = ['/opt/java/openjdk/bin/java', '-Xss16m', '-Xmx1g', '-XX:+UseSerialGC', '-XX:TieredStopAtLevel=1', '-jar', jar]

    def keep(row):
        first = run_once([reference], row['line'])
        same = all(run == first for run in (run_once([reference], row['line']), run_once(java, row['line']),
                                            run_once(java, row['line'])))
        return same and not is_ungraded(first[1].decode('utf-8', 'surrogateescape'))

    with open(candidates, encoding='utf-8', errors='surrogatepass') as source:
        rows = [json.loads(line) for line in source]
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        verdicts = list(pool.map(keep, rows))
    with open(path, 'w', encoding='utf-8', errors='surrogatepass') as out:
        for row, kept in zip(rows, verdicts):
            if kept:
                out.write(json.dumps(row) + '\n')


def merge(config_path, kept_path):
    with open(config_path, encoding='utf-8') as source:
        config = json.load(source)
    raw = gzip.decompress(base64.b64decode(config['source_files']['corpus.jsonl.gz.b64']))
    cases = [line for line in raw.decode().split('\n') if line]
    known = {json.loads(line)['stdin'] for line in cases}
    with open(kept_path, encoding='utf-8', errors='surrogatepass') as source:
        kept = [json.loads(line) for line in source]
    added = {}
    for row in kept:
        stdin = row['line'] + '\n'
        if stdin in known:
            continue
        known.add(stdin)
        group = config['groups'][row['group']]
        case_id = f"{row['group']}-{len(group['tests']) + 1:04d}"
        group['tests'].append(case_id)
        config['test_ids'].append(case_id)
        cases.append(json.dumps({'id': case_id, 'args': [], 'stdin': stdin}))
        added[row['group']] = added.get(row['group'], 0) + 1
    for group, text in DESCRIPTIONS.items():
        if added.get(group) and not config['groups'][group]['description'].endswith(text):
            config['groups'][group]['description'] += text
    config['test_ids'].sort()
    blob = gzip.compress(('\n'.join(cases) + '\n').encode(), 9, mtime=0)
    config['source_files']['corpus.jsonl.gz.b64'] = base64.b64encode(blob).decode()
    for provenance in (' Hardening round 1 added matrices of option values, callback results and validation output'
                       ' (harden_corpus.py), kept where the reference and the gold agreed on two runs each.',
                       ' Hardening round 2 added, in the same way, matrices of unpairedTags with an indexOf of its own'
                       ' and of the DOCTYPE limits converted through an object\'s own toString.'):
        if added and provenance not in config['source_provenance']:
            config['source_provenance'] += provenance
    with open(config_path, 'w', encoding='utf-8') as out:
        json.dump(config, out, indent=2)
        out.write('\n')
    print(json.dumps(added))


if __name__ == '__main__':
    if len(sys.argv) >= 3 and sys.argv[1] == 'generate':
        generate(sys.argv[2], sys.argv[3:])
    elif len(sys.argv) == 6 and sys.argv[1] == 'select':
        select(*sys.argv[2:])
    elif len(sys.argv) == 4 and sys.argv[1] == 'merge':
        merge(sys.argv[2], sys.argv[3])
    else:
        sys.exit('usage: harden_corpus.py generate OUT.jsonl [GROUP ...] | select CANDIDATES REFERENCE JAR OUT '
                 '| merge CONFIG KEPT.jsonl')
