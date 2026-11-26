#!/usr/bin/env python3
"""Generate reference sniffs."""
import csv, json, sys, random

samples = [
    'a,b,c\n1,2,3\n4,5,6\n',
    'a\tb\tc\n1\t2\t3\n',
    'a;b;c\n1;2;3\n',
    'a b c\n1 2 3\n',
    'a:b:c\n1:2:3\n',
    'a|b|c\n1|2|3\n',
    '"a","b","c"\n"1","2","3"\n',
    "'a','b','c'\n",
    'a,b\n"1""x",2\n',
    'a,b\n"1""x",2\n"c"d,3\n',
    'a,b\n"1",2\n',
    'a,b\n 1, 2\n',
    'a,b\n1,2\n"c","d"\n',
    'a,b\n"quoted, field",2\n',
    'a,b\n"quoted\nfield",2\n',
    'a,b\n"quoted""field",2\n',
    'a,b\n"quoted""field",2\nc,d\n',
    'justonecolumn\nwithvalues\nhere\n',
    'a,b\n',
    'a\nb\nc\n',
    'a,b\n1,2\n3,4\n5,6\n7,8\n9,10\n11,12\n13,14\n',
    'a,b,c,d,e,f,g,h,i,j\n1,2,3,4,5,6,7,8,9,10\n',
    'a,b\n1,2,3,4,5\n6,7,8,9,10\n11,12\n',
    '"a,b",c\n"x,y",z\n',
    ',a,b\n,1,2\n',
    'a  b\n1  2\n',
    'a,b\r\nc,d\r\n',
    'name,age\nalice,30\nbob,25\n',
    '1,2,3\n4,5,6\n7,8,9\n',
    'a,b\n"hello ""world""",1\n',
    'a|b\n"hello|world",1\n',
    'x y\nfoo bar\nbaz quux\n',
    'a,b,c,d\n1,2,3,4\n1,2,3,4,5\n',
    'a,,b\n1,,2\n',
    'a,b\n"1"x,2\n',
    '"a"\n"b"\n',
    '"a","b"\n',
    'a,"b"\n',
    '"a",b\n',
    'a,b,c\n1,2\n3,4,5\n',
    'date,time\n2020-01-01 12:00:00,2020-01-01\n',
    'a;b;c\n1;2;3\n4;5;6\n7;8;9\n10;11;12\n',
    'a;b;c\n1;2;3\n4;5;6\n7;8;9\n10;11;12\n13;14;15\n',
]
delims_list = [None, [','], [',', '\t', ';', ' ', ':', '|']]
out = []
for s in samples:
    for delims in delims_list:
        try:
            d = csv.Sniffer().sniff(s, delims)
            out.append({'sample': s, 'delims': delims,
                        'result': [d.delimiter, d.quotechar, d.doublequote, d.skipinitialspace, d.quoting, d.lineterminator]})
        except Exception as e:
            out.append({'sample': s, 'delims': delims, 'err': str(e)})
json.dump(out, open(sys.argv[1], 'w'), indent=0)
print('done', len(out))
