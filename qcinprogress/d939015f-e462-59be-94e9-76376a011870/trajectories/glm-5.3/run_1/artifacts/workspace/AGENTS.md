# formulajs Java port — working notes

Repository: Java port of formulajs (Excel formulas) behind a JSON-lines CLI.
Build: `mvn -o -q -DskipTests package` -> `target/formulajs.jar`; `java -jar target/formulajs.jar`.
Reference: `/opt/reference/bin/formulajs` (spec), `/opt/reference/cli.js`, node at `/opt/node/bin/node`.
Always compare with `TZ=UTC` (the grader uses TZ=UTC, LANG=C).

## Layout
- `src/main/java/org/formulajs/js/`: the JavaScript runtime semantics layer (Js, Num, Str, Json, JsDate,
  V8Math, Utf8, JsArray, ...).
- `src/main/java/org/formulajs/formula/`: one class per category (MathTrig, Statistical, Text, ...),
  ported from `src/*.js`; JStat and Bessel carry the jstat/bessel notices.
- `src/main/java/org/formulajs/cli/`: the command (Main, Ops, Registry).
- The old JS sources live at `/opt/reference/formulajs/src` for comparison (the workspace copies are
  deleted at the end of the task).

## Probe/compare infrastructure (in /tmp/dt, scratch, not part of the repo)
- `cmp2.py FILE` / `cmp3.py < FILE`: compare ref vs java on DATEVALUE of the strings given.
- `dump_diffs.py CORPUS OUT`: dump + classify corpus diffs (CHUNK/TIMEOUT env).
- `corpus.txt` (98k realistic strings), `corpus_small.txt` (20k), `corpus_new.txt` (60k adversarial).
- `compare_ops2.py` + `summarise.py`: broad per-operation comparison (ARG_SETS of odd argument
  shapes); last summary in `sum7.txt`.
- node probes: `p5x.mjs` files, run with `TZ=UTC /opt/node/bin/node pXX.mjs`.
- Caveat: heredoc output is sometimes lost — create files with file_editor, run with the terminal.

## V8 Date.parse model (verified by probes; implemented in JsDate.java)
- Whole-string ISO first: 4-digit year (or signed 6-digit), no space as the date-time separator
  (a space sends the string to the legacy parser, where the two-digit year rule applies: a year
  value in [0,100) becomes +2000 if <50 else +1900). Legacy default year when absent: 2001.
- Legacy: number followed by ':' is the hour unless a 4-digit year at the start (or signed 6-digit);
  time fields: min, sec, ms via ':', then any further ':' or '.' field's value becomes a date
  number; a value out of range for its field becomes a date number and the field stays to be filled.
- '.' after the seconds = the ms as a fraction of the second; '.' after a ':'-read ms = a fraction of
  the ms value (floor); after that the slot stays so a further field is a date number.
- Zone offsets: no colon: 1-2 digits hour, 3-4 digits HHMM (minutes may exceed 59), 5+ invalid;
  with a colon: hour = all digits (any length), minutes = the 1-2 digits after the colon, consumed
  only when <= 59 (3+ digits after the colon, or >59, leave the digits as a date number).
- Only GMT/UT/UTC/Z read a following offset (across spaces and separators) that replaces them; the
  US zone names do not. An offset without a time is invalid in the main loop, but allowed when read
  after those keywords.
- A '-' separates when: before any number/time; right after a month name; right after a number that
  ends no ISO date; after a '.' that directly follows such a number; after a field a value out of
  range left empty. A '+' only before any number/time (otherwise it starts an offset).
- A '.' directly after a number is transparent for the sign test (the ISO check uses the number's
  end) but the state after it makes a following ':' a separator, not fatal.
- Extra numbers beyond the day and the year are ignored with a month name; the 4th number is fatal.
- The ISO zone offset is ±HHMM or ±HH:MM with hours <= 23 and minutes <= 59, two digits each.
- A '.' field that fills a skipped field must be followed by one of the field endings, but a fraction
  (of the second or of the milliseconds) may be followed by anything.
- A number that fills a skipped field but fits no field becomes a date number (the field stays
  skipped, no field ending is required); a number that fills it must end properly.

## Status of the date work
All corpora clean (98,166 + 20,000 + 59,953 strings, 0 diffs) and 44 probe files (t1-t46) plus
p52-p63 pass. Remaining known deviations: pathological huge zone offsets such as "+12345:67" (V8
integer behaviour), not worth chasing.
