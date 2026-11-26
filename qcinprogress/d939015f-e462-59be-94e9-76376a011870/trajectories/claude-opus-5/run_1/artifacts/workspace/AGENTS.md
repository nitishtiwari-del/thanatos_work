# Formula.js for Java

This repository is a Java 21 port of the JavaScript library [Formula.js](https://formulajs.info) (version 4.6.1): the
Excel formula functions, plus a `formulajs` command that answers JSON requests. The port has to answer exactly what the
JavaScript library answers, down to the last bit of every number, so everything the library leans on — JavaScript's
values, coercions, number and date formats, sort, collation and JSON — is ported with it.

## Layout

| Package              | What is in it                                                                          |
| -------------------- | -------------------------------------------------------------------------------------- |
| `org.formulajs.js`   | the JavaScript runtime the library rests on                                            |
| `org.formulajs.lib`  | the library, one class per category, with its utilities and the jStat and bessel ports  |
| `org.formulajs.cli`  | the command: the registry of the functions by name and the front end                    |

- `JS` holds the coercions and operators (`toNumber`, `toStr`, `add`, `strictEquals`, `looseEquals`, `lt`, `truthy`)
  and the methods the library calls on values whose type is only known at run time (`stringReceiver`, `arrayReceiver`,
  `index`, `property`, `spread`). Those helpers take the source expression as text so that a `TypeError` reads as V8
  writes it, for example `unit.toUpperCase is not a function`.
- `JSNumber` writes and reads numbers as ECMAScript does, `JSDate` and `DateParser` are the `Date` object and
  `Date.parse`, `JSSort` is V8's TimSort, `Collate` is the root collation of `localeCompare`, `Json` is `JSON.parse`
  and `JSON.stringify` with V8's `SyntaxError` messages, and `CurrencyFormat` is the dollar formatting DOLLAR uses.
- Values are Java objects: `Double`, `String`, `Boolean`, `null` for JavaScript's null, `Undefined.VALUE` for its
  undefined, `JSArray`, `JSDate` and `JSError` (the ten error values are the singletons of `Errors`, compared by
  identity as `===` compares them).
- The library functions take `Object` arguments and answer a value or an error value. Functions that read
  `arguments.length` or take a variable number of arguments are `Object...`; the others have fixed parameters and the
  registry fills missing arguments with `Undefined.VALUE`, as a call with too few arguments does in JavaScript.

## Keeping the port faithful

- The original's defects are part of the contract: AGGREGATE parses its second argument from the first, SUBSTITUTE
  answers a comma separated list when its replacement is undefined, FACT recurses until its argument is no longer a
  number, and so on. Where a line of the port looks wrong, check the JavaScript before correcting it.
- Where the original raises rather than answers an error, the port raises a `JSException` with the same name and
  message. `Main` turns those into responses; it also catches `StackOverflowError` as the `RangeError` V8 reports for
  runaway recursion.
- The reference command at `/opt/reference/bin/formulajs` (the JavaScript library behind the same front end) is the
  specification. The way to work on this port is to generate streams of requests and compare the two commands'
  bytes; the differences point straight at the line to fix.

## What does not match

Node's `Math.exp`, `Math.pow`, `Math.sin`, `Math.cos`, `Math.tan`, `Math.asin` and `Math.acos` are not quite Java's
`StrictMath`, and the port has no way to reach them. They are of the FDLIBM family — on 1700 random arguments
`StrictMath` answers what Node answers all but three times for `exp`, and the same holds for the others at about one
in a hundred — but they are not FDLIBM itself: a port of FDLIBM 5.3 and of FreeBSD's msun written for this work
answered exactly what `StrictMath` answers, so it was dropped. The alternatives are worse rather than better:

- glibc, which Python exposes, differs from Node four times as often as `StrictMath` does;
- a correctly rounded answer, computed to 60 digits, would agree with Node in 6 further cases of `exp` and disagree
  in 145 where `StrictMath` agrees today, because Node makes FDLIBM's rounding errors.

So the port calls `StrictMath` for these functions and a few answers differ from the JavaScript library in the last
bit; `exp(1)` is the one that shows most, through `EXP`, `COSH`, `SINH`, `SECH`, `CSCH` and the complex functions on
an argument with real part 1. `Math.log`, `Math.log10`, `Math.sqrt` and `Math.atan2` agree exactly, and so does
everything else that was compared: of some 29,000 requests compared with the reference command, the only differences
left are these last bits. Three assertions of the ported tests carry a note where this shows (`EXP(1)`, `IMCSC` and
`IMCSCH`).

## Tests

`mvn -o test` runs 445 tests offline. Most are the upstream mocha tests ported one assertion at a time, one class per
category; they call the functions by the name they are exported under through `Values.call`, so missing arguments are
undefined as they are in JavaScript. `RuntimeTest` covers the JavaScript runtime, `CommandTest` the command,
`DatabaseTest` and `CriteriaEvalTest` the two categories whose upstream tests are written around shared data.
