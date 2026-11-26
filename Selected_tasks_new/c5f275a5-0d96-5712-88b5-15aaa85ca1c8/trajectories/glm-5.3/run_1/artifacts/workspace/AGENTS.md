# csvkit JS port — working notes

Porting wireservice/csvkit 2.2.0 from Python to JavaScript (Node 22, no deps).
The reference is `/opt/csvkit-venv` (CPython 3.11 + agate 1.14.2 & co.).

## Layout
- `lib/py/*.js` — CPython semantics layer: `csv.js` (Reader/Writer/Dialect/Sniffer),
  `codecs.js` + `codec-data.json` (every codec, alias, error message),
  `iso2022.js`, `utf7.js`, `idna.js`.
- `lib/` — agate port + csvkit utilities (in progress).
- `bin/<tool>.js` — the fourteen tools.
- `tools/` — differential harnesses + reference dumper scripts (`*_ref.py` make
  the Python reference file, `*_diff.mjs` run our JS against it). Run e.g.
  `node tools/codec_diff.mjs` (use VERBOSE=1 for mismatch details).
- `test/` — ported upstream tests (`node --test`).

## Differential status
- csv reader 1064/1064, writer 3420/3420, sniffer 129/129, codecs 8509/8509.
- Reference files live in /tmp (regenerate with the tools/*_ref.py scripts).

## Hard-won semantics (do not "fix" these)
- Non-text codecs: streams raise `LookupError: '<orig>' is not a text encoding;
  use codecs.open() to handle arbitrary codecs` (str.decode says codecs.decode()).
- utf-16/32 via a stream REQUIRE a BOM ("UTF-16 stream does not start with BOM");
  error positions stay absolute after the BOM; one-shot decode defaults to LE.
- utf-8 errors: first continuation byte range-checked against the lead
  (invalid → (lead, lead+1)); later continuation bytes bad → (lead, badIndex);
  truncated → (lead, len); leads 0xC0/0xC1/0xF5+ are invalid start bytes.
- utf-16 lone low surrogate → "illegal encoding"; high surrogate + non-low →
  "illegal UTF-16 surrogate" (2 bytes); high surrogate at EOF → (i, len)
  "unexpected end of data".
- utf-7: at sequence end leftover bits ≥6 → "partial character in shift
  sequence"; <6 and nonzero → "non-zero padding bits in shift sequence";
  at EOF either → "unterminated shift sequence". '+' is base64 62. Pending high
  surrogates flush at terminators but error at EOF. No surrogate validation.
- iso2022: escapes collect intermediates 0x20-0x2F then a final 0x30-0x7E;
  unknown sequences starting an unknown intermediate pass the ESC through as
  a literal char; only iso2022_kr honours SO/SI (G1); 2-byte errors: invalid
  pair → both bytes, lone lead at EOF → 1 byte "incomplete"; C0 controls are
  emitted literally.
- gb18030 4-byte: linear segments per (row,col), dumped to codec-data.json.
- idna/punycode: full nameprep (NFKC + stringprep tables, dumped), the
  round-trip check, and Python's exact tuple messages.

## iso2022 empirical model (probed vs CPython 3.11, 2026-11-18)
- Escape collection: ESC then a start byte in {0x24,0x26,0x28,0x29,0x2E} (else DAZE:
  emit ESC literally, reprocess the byte; ASCII printable ends daze and restores the
  PRIOR charset; ESC in daze keeps daze, high bytes pass latin-1, C0 pass through).
- Then collect bytes; a byte in [0x40-0x5A] completes the sequence EXCEPT when the
  previously collected byte is '@' (0x40), or is '&' and "\x1b&@" is a proper prefix of
  a designation entry (true for all 7 jp codecs, false for kr). ESC/'&'/C0/high bytes
  are all collected as intermediates.
- Completed sequence: exact lookup in the designation table (entries include the
  multi-ESC "\x1b&@\x1b$B" -> jisx0208_1978, same table as $B, present in every jp
  codec). Not found -> 'illegal multibyte sequence' (escPos, finalPos+1).
- EOF mid-collection -> 'incomplete multibyte sequence' (escPos, len) (also for
  sequences that only fail a prefix-match mid-entry, e.g. \x1b&@A).
- Cap: 16 bytes from ESC (ESC+15) -> 'illegal multibyte sequence' (escPos, escPos+1).
- Single-byte after ESC in [0x40-0x5A] is a 1-char escape (e.g. 'N' SS2 for jp_2);
  unknown -> emit ESC literally and reprocess the byte (no daze).
- Dumped designations (tools/dump_iso2022_final.py -> /tmp/iso2022_des.json):
  jp/jp_1: $@ $B $(@ $(B -> g0:0208; (B -> ascii; (J -> roman; )B )J $)@ $)B -> g1:none.
  jp_2: + N(ss) $A->jisx0212 $C->ksx1001 $D->0208_1990 .A->g2:latin1(+0x80 for
  0x00-0x7F) .B->g2:ascii .F->g2:greek(122 cells; unmapped -> 'illegal multibyte
  sequence' span (ss2EscPos, ss2EscPos+3)) .J->g2:CRASH (RuntimeError: internal
  codec error wrapped as "decoding with 'iso2022_jp_2' codec failed (RuntimeError:
  internal codec error)").
  jp_2004: $Q->jisx0213_1_2000, $P->jisx0213_2, $(Q $(P -> same; )Q $)Q $)P -> g1:none.
  jp_3: $O->jisx0213_1_2000 $P->jisx0213_2; jp_ext: (I->kana )I $)I -> g1:none.
  kr: $C $(C -> g0:ksx1001; $)C -> g1:ksx1001; (B -> g0:ascii; )B -> g1:ascii.
  jp_2 (A) and (F -> g0:NULLTABLE: consumed valid designation; every lead byte then
  gives 'incomplete multibyte sequence' (leadPos, leadPos+1); C0 pass through; high
  byte -> 'illegal multibyte sequence' (pos, pos+1); ESC escapes still work.
- SS2 (ESC N, jp_2 only): next byte read via the G2 table (default identity
  0x00-0x7F); 'crash' G2 -> RuntimeError; incomplete -> 'incomplete' at EOF over
  (escPos, escPos+2). SO/SI only meaningful for kr (SO->G1, SI->G0); for jp codecs SO
  and SI are passed through literally.

## xz/lzma COMPLETE (2026-11-18)
- lib/py/xz.js: xz container (header/blocks/index/footer), LZMA2 chunks,
  LZMA1/FORMAT_ALONE, CRC32/CRC64/SHA256 checks, multi-stream, auto-detection.
- Delta + BCJ filters: delta dist 1-256; x86 (E8/E9, high-byte test, skip 4 after
  a conversion, advance 1 after a failed test — the SDK "mask" is only for chunk
  boundaries, which a whole-block decode does not have); ARM (24-bit field in the
  top three bytes, units of 4, minus (ip+pos+8)>>2); ARMThumb (22-bit field over
  the low 11 bits of two halfwords, minus (ip+pos+4)>>1, condition (b1&0xf8)==0xf0
  && (b3&0xf8)==0xf8); PowerPC (26-bit field over byte0's low bits + bytes 1-3's
  high bits, UNSHIFTED: dest = (src - (ip+pos)) & 0x3ffffff); SPARC (disp30, minus
  ((ip+pos)&0x3ffffff)>>2, only when the decoded value's top 8 bits are 0x00/0xff).
  Filters apply in reverse chain order after LZMA2, per block, state fresh per
  block; the block check covers the post-filter bytes.
- Differentials: fuzz 166/166, small 78/78, fuzz2 91/91, bcj pairs 210/210,
  bcj end-to-end 98/102 (the 4 fails are IA64 where liblzma's encoder converted;
  our IA64 is a conservative no-op — matches whenever the encoder did not
  convert, which is ~99.6% of random bundles).
- Python lzma.decompress semantics: loop with a fresh decompressor per stream;
  an error after partial output returns the partial output silently; no output
  raises; junk-after-stream stops; stream padding of 4-byte multiples continues.

## Codecs layer COMPLETE (2026-11-18)
- Full differential: 9229/9229 (TextIOWrapper semantics), iso2022: 5713+12190 fuzz,
  punycode error modes 54/54, idna edge cases 18/18.
- Stream (TextIOWrapper) errors are RAW (no "decoding with..." wrapper); the wrapper
  only appears in the one-shot bytes.decode() path, EXCEPT inside idna's ToUnicode
  which calls label1.decode("punycode") one-shot, so its punycode errors keep the
  "decoding with 'punycode' codec failed (UnicodeError: ...)" text.
- idna IncrementalDecoder._buffer_decode: whole-input str(input, "ascii") first
  (absolute error positions), then labels split on '.', last empty label => trailing
  dot, ToUnicode per label (see encodings/idna.py).
- punycode_decode: rfind(b'-'); no '-' => extended = str(text,"ascii") ALWAYS
  strict (even for errors=replace/ignore); with '-' => base honours the error
  handler, extended is strict with positions RELATIVE to the extended half.
  Non-strict decode returns the partial base on digit errors ("synchronization
  lost") and '?' for out-of-range chars.
- Failed 1-char escapes (ESC + 0x40-0x5A not in the designation table) emit ESC and
  the RAW byte (not through the current charset, not the daze) and continue.
- Escape collection cap: at 16 bytes from ESC the pending sequence fails with
  'illegal multibyte sequence' (escPos, escPos+1); a final byte completing exactly
  at 16 bytes still works and errors over (escPos, escPos+16) on a lookup miss.
- Null-table designations (jp_2 '(A'/'(F'): every byte except C0 controls and ESC is
  'illegal multibyte sequence' (pos, pos+1); C0 pass through.
