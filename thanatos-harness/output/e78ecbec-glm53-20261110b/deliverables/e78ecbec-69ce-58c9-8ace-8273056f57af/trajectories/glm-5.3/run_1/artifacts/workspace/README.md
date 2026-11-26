<!---
 Licensed to the Apache Software Foundation (ASF) under one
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
Apache Commons CLI
===================

[![Node CI](https://github.com/apache/commons-cli/actions/workflows/node.yml/badge.svg)](https://github.com/apache/commons-cli/actions/workflows/node.yml)
[![License](https://img.shields.io/badge/license-Apache%202-blue)](https://www.apache.org/licenses/LICENSE-2.0)

Apache Commons CLI provides a simple API for presenting, processing, and validating a Command Line Interface.

This is the JavaScript edition of the library: the Java packages of Commons CLI
1.11.0 ported to ECMAScript modules, one module per class along the original's
packages, with the four parsers, the option model, the type converters and both
help formatters, and the `commons-cli` command that drives them over JSON lines.

Documentation
-------------

More information can be found on the [Apache Commons CLI homepage](https://commons.apache.org/proper/commons-cli).
Questions related to the usage of Apache Commons CLI should be posted to the [user mailing list](https://commons.apache.org/mail-lists.html).

The package's entry point exports the library along its classes and packages:

```js
import {
    DefaultParser, GnuParser, PosixParser, BasicParser,
    Option, OptionBuilder, OptionGroup, Options, PatternOptionBuilder,
    TypeHandler, Converter,
    HelpFormatter,                     // the deprecated org.apache.commons.cli.HelpFormatter
    NewHelpFormatter,                  // org.apache.commons.cli.help.HelpFormatter
    OptionFormatter, TextStyle, TextHelpAppendable, HelpAppendable,
    createNumber, createURL, createDate, createValue,
} from 'commons-cli';
```

Every class keeps the shape of its Java original: the builders return `this`
and finish with `get()` or `build()`, the option queries keep their overloads
(`getOptionValue(opt)`, `getOptionValueByName(name)`, `getOptionValueChar(c)`,
`getOptionValueOfGroup(group)` and their default-value and `Supplier` variants),
and the exceptions carry their Java class name and message.

Using the commons-cli command
-----------------------------

The package provides the `commons-cli` command. It takes no arguments, reads
one JSON request per line from standard input, and writes one JSON response per
line to standard output:

```
{"op":"parse","parser":"DefaultParser","options":[["addOption(String,String,boolean)","b","bflag",true]],"parses":[{"args":["-b"],"queries":[["hasOption(String)","b"]]}]}
```

```json
{"results":[{"args":[],"options":[{"opt":"b","longOpt":"bflag","values":[]}],"queries":[true]}]}
```

A request's `"op"` names what to build: `parse`, `commandLine`, `option`,
`options`, `group`, `pattern`, `convert`, `helpFormatter`, `help`,
`optionFormatter`, `textHelp` and `textStyle`. Every request reports the
results of the calls it names, and what the library printed to `System.out` and
`System.err` comes back as the response's `stdout` and `stderr` members. The
exit status is 0 when no error was reported and 1 when one was.

Building
--------

Building requires [Node.js 22](https://nodejs.org/) and nothing else; the
package has no dependencies and no build step.

From a command shell, run the test suite with:

```
node --test "src/test/js/**/*.test.mjs"
```

The tests are the original's JUnit tests ported to `node:test`, covering the
parsers, the option model, the type conversion, both help formatters, the
example help appendables and the command.

Contributing
------------

We accept Pull Requests via GitHub. The [developer mailing list](https://commons.apache.org/mail-lists.html) is the main channel of communication for contributors.
There are some guidelines which will make applying PRs easier for us:
+ No tabs! Please use spaces for indentation.
+ Respect the existing code style for each file.
+ Create minimal diffs - disable on save actions like reformat source code or organize imports. If you feel the source code should be reformatted create a separate PR for this change.
+ Provide tests for your changes and make sure your changes don't break any existing tests by running `node --test`.
+ Before you push a PR, run `node --test` (which runs every test).

If you plan to contribute on a regular basis, please consider filing a [contributor license agreement](https://www.apache.org/licenses/#clas).
You can learn more about contributing via GitHub in our [contribution guidelines](CONTRIBUTING.md).

License
-------
This code is licensed under the [Apache License v2](https://www.apache.org/licenses/LICENSE-2.0).

See the `NOTICE.txt` file for required notices and attributions.

Donating
--------
You like Apache Commons CLI? Then [donate back to the ASF](https://www.apache.org/foundation/contributing.html) to support development.

Additional Resources
--------------------

+ [Apache Commons Homepage](https://commons.apache.org/)
+ [Apache Issue Tracker (JIRA)](https://issues.apache.org/jira/browse/CLI)
+ [Apache Commons Slack Channel](https://the-asf.slack.com/archives/C60NVB8AD)
+ [Apache Commons Twitter Account](https://twitter.com/ApacheCommons)

Apache Commons Components
-------------------------

Please see the [list of components](https://commons.apache.org/components.html)
