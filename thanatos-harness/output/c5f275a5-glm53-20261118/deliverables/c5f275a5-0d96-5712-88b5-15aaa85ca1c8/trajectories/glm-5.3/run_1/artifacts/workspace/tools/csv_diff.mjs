// Differential test: compare our csv reader/writer/sniffer against Python's.
import * as pycsv from '../lib/py/csv.js';
import { readFileSync } from 'node:fs';

const ref = JSON.parse(readFileSync(process.argv[2] || '/tmp/csv_ref.json'));

// Rebuild the same "lines with trailing \n" inputs as csv_ref.py.
function textToLines(text) {
  const lines = text.split('\n');
  const out = [];
  // csv_ref.py: records = [l + '\n' for l in lines] (after removing the final empty)
  let ls = lines.slice();
  if (ls.length && ls[ls.length - 1] === '') ls = ls.slice(0, -1);
  for (const l of ls) out.push(l + '\n');
  return out;
}

let nFail = 0;
let nTotal = 0;
for (const case_ of ref) {
  const { text, dialect, result, err } = case_;
  nTotal++;
  const lines = textToLines(text);
  const d = {};
  for (const [k, v] of Object.entries(dialect)) {
    if (k === 'delimiter' || k === 'quotechar' || k === 'escapechar') {
      d[k] = v === null ? null : v;
    } else if (k === 'quoting') {
      d[k] = v;
    } else {
      d[k] = v;
    }
  }
  let got;
  let gotErr = null;
  let lineNum = 0;
  try {
    const r = pycsv.reader(lines, 'excel', d);
    got = [];
    for (;;) {
      const res = r.next();
      if (res.done) break;
      got.push(res.value);
    }
    lineNum = r.line_num;
  } catch (e) {
    got = null;
    gotErr = e.message;
    if (e instanceof pycsv.Error_) gotErr = `Error: ${e.message}`;
  }
  if (err !== null) {
    if (gotErr === null) {
      nFail++;
      console.log(`MISMATCH text=${JSON.stringify(text)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected error: ${err}`);
      console.log(`  got result: ${JSON.stringify(got)}`);
    } else if (gotErr !== err) {
      nFail++;
      console.log(`MISMATCH text=${JSON.stringify(text)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected error: ${err}`);
      console.log(`  got error: ${gotErr}`);
    }
  } else {
    if (gotErr !== null) {
      nFail++;
      console.log(`MISMATCH text=${JSON.stringify(text)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected: ${JSON.stringify(result)}`);
      console.log(`  got error: ${gotErr}`);
    } else if (JSON.stringify(got) !== JSON.stringify(result)) {
      nFail++;
      console.log(`MISMATCH text=${JSON.stringify(text)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected: ${JSON.stringify(result)}`);
      console.log(`  got:      ${JSON.stringify(got)}`);
    } else if (lineNum !== case_.line_num) {
      nFail++;
      console.log(`LINE_NUM MISMATCH text=${JSON.stringify(text)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected: ${case_.line_num} got: ${lineNum}`);
    }
  }
}
console.log(`reader: ${nTotal - nFail}/${nTotal} passed`);
