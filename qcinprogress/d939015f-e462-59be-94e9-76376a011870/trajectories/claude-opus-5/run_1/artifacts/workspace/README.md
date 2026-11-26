# Formula.js for Java

[![Tests](https://github.com/formulajs/formulajs/actions/workflows/unit-tests.yaml/badge.svg)](https://github.com/formulajs/formulajs/actions/workflows/unit-tests.yaml)

Most of the formula functions of Microsoft Excel, in Java. This is a port of
[Formula.js](https://formulajs.info) to Java 21 that keeps the answers of the JavaScript library, down to the last bit
of every number: the functions, their coercions and their error values are the same, and so are the quirks of the
original.

## Build it

The project is one Maven module and needs nothing but the JDK at run time:

```sh
mvn -o -DskipTests package   # builds target/formulajs.jar
mvn -o test                  # runs the tests
```

## Use it as a library

Every function is a static method of the class of its category, in `org.formulajs.lib`:

```java
import org.formulajs.js.JSArray;
import org.formulajs.lib.MathTrig;
import org.formulajs.lib.Statistical;

MathTrig.SUM(JSArray.of(1.0, 2.0, 3.0));                 // 6.0
Statistical.AVERAGE(JSArray.of(1.0, 2.0, 3.0, 4.0));     // 2.5
MathTrig.ABS("invalid");                                 // the #VALUE! error value
```

Values are the values of the JavaScript library: `Double` for a number, `String` for text, `Boolean`, `null`,
`Undefined.VALUE` for an absent value, `JSArray` for a range, `JSDate` for a date and `JSError` for an error value
(`Errors.VALUE`, `Errors.NA` and the rest). Arguments are `Object`, because the functions coerce their arguments the
way the original does, and a function answers either a value or an error value. Errors the functions raise rather than
answer, such as a method call on a value of the wrong type, arrive as a `JSException` carrying the name and message a
JavaScript engine would report.

The functions can also be reached by the name they are exported under, including the dotted names:

```java
import org.formulajs.cli.Registry;

Registry.lookup("CEILING.MATH").call(new Object[] {4.2});      // 5.0
Registry.lookup("T.DIST.2T").call(new Object[] {1.0, 10.0});
```

## Use it as a command

The `formulajs` command reads one JSON request per line on standard input and writes one JSON response per line on
standard output:

```sh
$ echo '{"op":"SUM","args":[[1,2,3],4]}' | java -jar target/formulajs.jar
{"result":10}
```

A request is `{"op":NAME,"args":[VALUE,...],"serial":BOOLEAN}`, where `op` is the name of a function, `args` are its
arguments and `serial`, when true, makes the date functions answer Excel serial numbers instead of dates. A response is
`{"result":VALUE}` or `{"error":{"name":NAME,"message":MESSAGE}}`. The exit status is 0 when every request succeeded, 1
when at least one failed and 2 for a usage error.

Values are written as JSON, with these notations for the values JSON has no syntax for:

| Value           | Notation                                                             |
| --------------- | -------------------------------------------------------------------- |
| not a number    | `{"number":"NaN"}`, `{"number":"Infinity"}`, `{"number":"-Infinity"}` |
| negative zero   | `{"number":"-0"}`                                                    |
| an absent value | `{"undefined":true}`                                                 |
| an error value  | `{"error":"#VALUE!"}`                                                |
| a date          | `{"date":"2020-01-01T00:00:00.000Z"}` or `{"date":1577836800000}`     |

```sh
$ printf '{"op":"DATE","args":[2008,2,29],"serial":true}\n{"op":"ABS","args":["x"]}\n' |
    java -jar target/formulajs.jar
{"result":39507}
{"result":{"error":"#VALUE!"}}
```

## Differences between Excel functions and Formula.js

### Date

The functions `DATE, DATEVALUE, EDATE, EOMONTH, NOW, TODAY` answer a date rather than the serial Excel number, unless
the serial numbers are turned on with `DateUtil.useSerial()`.

Copying a composite formula directly from Excel will not work out of the box:

```
DATE(2020,5,9) - DATE(2020,5,8) // Formula.js: 86400000 / Excel: 1
```

It is not recommended to use `DATEVALUE` to parse a string representing a date: it reads the string the way a
JavaScript engine reads it, which accepts a great deal more than Excel does.

## How the port is laid out

- `org.formulajs.js` is the JavaScript runtime the library rests on: its values, its coercions and operators, the way
  it writes and reads numbers and dates, its sort, its collation and its JSON.
- `org.formulajs.lib` is the library, one class per category, with the utilities of the original (`Common`,
  `CriteriaEval`, `DateUtil`, `Symbols`, `Errors`) and the ports of jStat and bessel.js it depends on.
- `org.formulajs.cli` is the command: the registry of the functions by name and the front end that answers requests.

## Historic

The original Formula.js project was developed and maintained by Ismael Chang Ghalimi, with support from Sutoiku and
help from the following contributors: Ilmari Karonen, Sébastien Loisel, Trevor Norris, Roönaän, Hannes Stiebitzhofer.

It was then forked and extended by the [handsontable/formula.js](https://github.com/handsontable/formula.js) mainly
contributed by [@budnix](https://github.com/budnix).

As of September 2023, the repo is officially detached from its Handsontable and Sutoiku origins. The statistics of this
port come from [jStat](https://github.com/jstat/jstat) and its Bessel functions from
[bessel.js](https://github.com/SheetJS/bessel), both of which the JavaScript library depends on; their notices are on
the files ported from them.
