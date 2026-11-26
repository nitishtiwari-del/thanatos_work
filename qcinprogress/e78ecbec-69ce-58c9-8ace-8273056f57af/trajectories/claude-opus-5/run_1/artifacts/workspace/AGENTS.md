<!---
 Licensed to the Apache Software Foundation (ASF) under one or more
 contributor license agreements.  See the NOTICE file distributed with
 this work for additional information regarding copyright ownership.
 The ASF licenses this file to You under the Apache License, Version 2.0
 (the "License"); you may not use this file except in compliance with
 the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

 Unless required by applicable law or agreed to in writing, software
 distributed under the License is distributed on an "AS IS" BASIS,
 WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 See the License for the specific language governing permissions and
 limitations under the License.
-->
Notes on this repository
========================

Apache Commons CLI as a JavaScript package: ES modules for Node.js 22, no dependencies, no build step. The package
is a port of the Java library of the same name (version 1.11.0) and keeps its behaviour, including its defects.

Layout
------

| Path         | What lives there                                                                              |
|--------------|-----------------------------------------------------------------------------------------------|
| `src/cli`    | The classes of `org.apache.commons.cli`, one module each, with the names of the Java API.     |
| `src/help`   | The classes of `org.apache.commons.cli.help`.                                                 |
| `src/java`   | The behaviour of the Java runtime the library relies on, which has no counterpart in JavaScript. |
| `src/tool`   | The front end of the `commons-cli` command: its JSON, its requests and its operations.        |
| `src/index.js` | The entry point of the package; `src/help/index.js` is the `commons-cli/help` entry point.   |
| `bin/commons-cli.js` | The command, which the package names in its `bin` entry.                              |
| `test`       | The tests, which `node --test` finds and runs.                                                |
| `src/site`, `src/media`, `src/changes`, `RELEASE-NOTES.txt` | The material of the ASF project, kept as it was. |

What the Java runtime layer holds
---------------------------------

`src/java` is where the port keeps what Java gives the library for free, and where most of the care went:

* `errors.js` — the Java exceptions as `Error` subclasses that carry the binary class name and the Java message.
  `asJavaThrowable` turns a `TypeError` of a null dereference into the `NullPointerException` without a message that
  the runtime raises for one (the reference runs with `-XX:-ShowCodeDetailsInExceptionMessages`).
* `numbers.js`, `bignum.js` — `Integer.parseInt` and its siblings with the messages of their exceptions,
  `Double.toString` and `Float.toString` (the shortest decimal that reads back, of at least two digits), and
  `BigInteger` and `BigDecimal`, whose parse messages differ by the length of the value.
* `format.js` — `java.util.Formatter`. A floating-point value is rounded from the digits of its shortest decimal, not
  from its exact value, so `%.20f` of 0.1 ends in zeros.
* `collections.js` — `java.util.Properties`. The order of the properties a parser sees is the order of the
  `Hashtable` that `propertyNames` builds (buckets from the last to the first, chains from the head, and a rehash
  that walks the old buckets from the last to the first), while `toString` follows the buckets of the
  `ConcurrentHashMap` that holds them. Both are modelled, and the parsers pass that order on to the options of their
  command line. The one shape that is not modelled is a map with eight keys in one bucket, which Java turns into a
  tree and grows further than the load factor asks.
* `time.js` — `java.util.Date` and the one date format of `Converter.DATE`. The zone names are a table; the parser
  skips the blanks before a field but a field of text reads from where the field began, so a second space before a
  month name makes a date unreadable.
* `net.js`, `io.js`, `classes.js`, `system.js`, `lang.js`, `values.js` — `java.net.URL`, file names, the
  `java.lang.Class` objects an option carries as its type, the standard streams and the odds and ends of
  `java.lang`.

Rules the port follows
----------------------

* A Java `String` is a JavaScript string, a `char` is a string of one code unit, an `int` is a number, and `null`
  stays `null`. `undefined` never stands for a value: a missing argument means the overload that takes fewer.
* Overloads collapse into one method that looks at what it was given. The two `parse` families of `DefaultParser`
  keep their own names: `parse` for the four of `CommandLineParser`, `parseArguments` for the one that takes an
  action for the arguments that are not options.
* Where Java overflows an `int`, the port writes `| 0` so that it overflows the same way.
* The streams of `src/java/system.js` write out what the library prints unless a caller asks them to collect it; the
  command collects it for every request and reports it as `stdout` and `stderr`.

Working on the behaviour
------------------------

The `commons-cli` command is the graded surface, and `/opt/reference/bin/commons-cli` is the same front end over the
Java library. Compare the two over a file of requests, one JSON text per line, and look only at the lines that
differ. Cases the contract leaves out: conversions to `Class`, `Object` and `FileInputStream`, paths whose name is
not ASCII, dates before 1583, the three-letter time zone names Java deprecates, widths that leave a wrapped line one
column (they never finish, in Java as here), and orders that come from identity hash codes.
