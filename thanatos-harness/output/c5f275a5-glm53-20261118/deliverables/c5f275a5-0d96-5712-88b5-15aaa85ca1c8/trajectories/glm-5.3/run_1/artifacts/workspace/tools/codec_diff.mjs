// Differential test: compare our codec decoders against Python's.
import * as pycodecs from '../lib/py/codecs.js';
import { readFileSync } from 'node:fs';

const ref = JSON.parse(readFileSync(process.argv[2] || '/tmp/codec_ref.json'));
let nFail = 0;
let nTotal = 0;
const failGroups = new Map();
for (const c of ref) {
  nTotal++;
  const { bytes, encoding, result, err } = c;
  let got;
  let gotErr = null;
  try {
    got = pycodecs.decodeStream(Buffer.from(bytes, 'latin1'), encoding);
  } catch (e) {
    gotErr = `${e.name}: ${e.message}`;
  }
  const expected = err !== undefined ? err : result;
  const actual = gotErr !== null ? gotErr : got;
  if (expected !== actual) {
    nFail++;
    const key = `${encoding} | ${String(expected).slice(0, 80)}`;
    failGroups.set(key, (failGroups.get(key) || 0) + 1);
    if (process.env.VERBOSE) {
      console.log(`MISMATCH bytes=${JSON.stringify(bytes)} encoding=${JSON.stringify(encoding)}`);
      console.log(`  expected: ${JSON.stringify(expected)}`);
      console.log(`  got:      ${JSON.stringify(actual)}`);
    }
  }
}
for (const [k, v] of [...failGroups.entries()].sort()) {
  console.log(`${v}\t${k}`);
}
console.log(`codecs: ${nTotal - nFail}/${nTotal} passed`);
