// Differential test: compare our csv Sniffer against Python's.
import * as pycsv from '../lib/py/csv.js';
import { readFileSync } from 'node:fs';

const ref = JSON.parse(readFileSync(process.argv[2] || '/tmp/sniff_ref.json'));
let nFail = 0;
let nTotal = 0;
for (const case_ of ref) {
  nTotal++;
  const { sample, delims, result, err } = case_;
  let got;
  let gotErr = null;
  try {
    const d = new pycsv.Sniffer().sniff(sample, delims);
    got = [d.delimiter, d.quotechar, d.doublequote, d.skipinitialspace, d.quoting, d.lineterminator];
  } catch (e) {
    gotErr = e.message;
  }
  const exp = err !== undefined ? err : JSON.stringify(result);
  const act = gotErr !== null ? gotErr : JSON.stringify(got);
  if (exp !== act) {
    nFail++;
    console.log(`MISMATCH sample=${JSON.stringify(sample)} delims=${JSON.stringify(delims)}`);
    console.log(`  expected: ${exp}`);
    console.log(`  got:      ${act}`);
  }
}
console.log(`sniffer: ${nTotal - nFail}/${nTotal} passed`);
