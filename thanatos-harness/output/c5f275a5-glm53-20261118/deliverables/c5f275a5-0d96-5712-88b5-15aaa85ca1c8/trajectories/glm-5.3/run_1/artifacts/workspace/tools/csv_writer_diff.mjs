// Differential test: compare our csv writer against Python's.
import * as pycsv from '../lib/py/csv.js';
import { readFileSync } from 'node:fs';

const ref = JSON.parse(readFileSync(process.argv[2] || '/tmp/csv_writer_ref.json'));

class Buf {
  constructor() {
    this.s = '';
  }
  write(s) {
    this.s += s;
  }
}

class Dec {
  constructor(s) {
    this.s = s;
    this.__numeric__ = true;
  }
  __str__() {
    return this.s;
  }
}

function decode(f) {
  if (f === null || typeof f === 'string') return f;
  if ('b' in f) return f.b;
  if ('i' in f) return BigInt(f.i);
  if ('f' in f) {
    if (f.f === 'inf') return Infinity;
    if (f.f === '-inf') return -Infinity;
    if (f.f === 'nan') return NaN;
    return parseFloat(f.f);
  }
  if ('d' in f) return new Dec(f.d);
  throw new Error('bad field');
}

let nFail = 0;
let nTotal = 0;
for (const case_ of ref) {
  nTotal++;
  const { fields, dialect, result, err } = case_;
  const jsFields = fields.map(decode);
  const buf = new Buf();
  let gotErr = null;
  try {
    const w = pycsv.writer(buf, 'excel', dialect);
    w.writerow(jsFields);
  } catch (e) {
    gotErr = e instanceof pycsv.Error_ ? `Error: ${e.message}` : `${e.name}: ${e.message}`;
  }
  if (err !== null && err !== undefined) {
    if (gotErr !== err) {
      nFail++;
      console.log(`MISMATCH fields=${JSON.stringify(fields)} dialect=${JSON.stringify(dialect)}`);
      console.log(`  expected error: ${err}`);
      console.log(`  got: ${gotErr === null ? JSON.stringify(buf.s) : gotErr}`);
    }
  } else if (gotErr !== null) {
    nFail++;
    console.log(`MISMATCH fields=${JSON.stringify(fields)} dialect=${JSON.stringify(dialect)}`);
    console.log(`  expected: ${JSON.stringify(result)}`);
    console.log(`  got error: ${gotErr}`);
  } else if (buf.s !== result) {
    nFail++;
    console.log(`MISMATCH fields=${JSON.stringify(fields)} dialect=${JSON.stringify(dialect)}`);
    console.log(`  expected: ${JSON.stringify(result)}`);
    console.log(`  got:      ${JSON.stringify(buf.s)}`);
  }
}
console.log(`writer: ${nTotal - nFail}/${nTotal} passed`);

