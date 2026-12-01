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
Apache Commons CLI
===================

[![Node.js CI](https://github.com/apache/commons-cli/actions/workflows/node.yml/badge.svg)](https://github.com/apache/commons-cli/actions/workflows/node.yml)
[![CodeQL](https://github.com/apache/commons-cli/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/apache/commons-cli/actions/workflows/codeql-analysis.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/apache/commons-cli/badge)](https://api.securityscorecards.dev/projects/github.com/apache/commons-cli)

Apache Commons CLI provides a simple API for presenting, processing, and validating a Command Line Interface.

This is the JavaScript edition of the library: a package of ES modules for Node.js 22 and later, with no
dependencies.

Using the library
-----------------

The package exports the classes of `org.apache.commons.cli` from its entry point and those of
`org.apache.commons.cli.help` from `commons-cli/help`:

```js
import { DefaultParser, Option, Options } from 'commons-cli';
import { HelpFormatter } from 'commons-cli/help';

const options = new Options()
    .addOption('h', 'help', false, 'print this message')
    .addOption(Option.builder('f').longOpt('file').hasArg().argName('FILE').desc('the file to read').get());

const line = new DefaultParser().parse(options, process.argv.slice(2));
if (line.hasOption('help')) {
    HelpFormatter.builder().get().printHelp('app', null, options, null, true);
} else {
    console.log(line.getOptionValue('file', '-'));
}
```

An option may carry the type of its value, and the command line converts a value to it:

```js
import { DefaultParser, Option, Options, types } from 'commons-cli';

const options = new Options().addOption(Option.builder('n').hasArg().type(types.INTEGER).get());
const count = new DefaultParser().parse(options, ['-n', '42']).getParsedOptionValue('n');
```

The `commons-cli` command
-------------------------

The package also installs a `commons-cli` command, which drives the library over a line protocol: it reads one JSON
request per line on standard input and writes one JSON response per line on standard output. A request names an
operation, the objects to build and the calls to make on them:

```console
$ echo '{"op":"option","option":{"new":["f","the file"]},"calls":[["getKey()"],["toString()"]]}' | commons-cli
{"results":["f","[ Option f :: the file :: class java.lang.String ]"]}
```

The operations are `parse`, `commandLine`, `option`, `options`, `group`, `pattern`, `convert`, `helpFormatter`,
`help`, `optionFormatter`, `textHelp` and `textStyle`. The command takes no arguments; any argument makes it print
its usage on standard error and exit with the status 2. It exits with 1 when a response reported an error and with 0
otherwise.

Documentation
-------------

More information can be found on the [Apache Commons CLI homepage](https://commons.apache.org/proper/commons-cli).
Every module, class and method of the package carries the documentation of the Java class it was ported from.
Questions related to the usage of Apache Commons CLI should be posted to the
[user mailing list](https://commons.apache.org/mail-lists.html).

Getting the latest release
--------------------------

You can download source and binaries from our
[download page](https://commons.apache.org/proper/commons-cli/download_cli.cgi), or install the package with npm:

```console
npm install commons-cli
```

Building
--------

The package needs no build step: it is plain ES modules that Node.js 22 and later run as they are.

From a command shell, run `node --test` to run every test of the suite.

Contributing
------------

We accept Pull Requests via GitHub. The [developer mailing list](https://commons.apache.org/mail-lists.html) is the
main channel of communication for contributors.
There are some guidelines which will make applying PRs easier for us:
+ No tabs! Please use four spaces for indentation.
+ Respect the existing code style for each file.
+ Create minimal diffs - disable on save actions like reformat source code or organize imports. If you feel the source code should be reformatted create a separate PR for this change.
+ Provide tests for your changes and make sure your changes don't break any existing tests by running `node --test`.
+ Add no dependencies: the package imports only the modules of Node.js and its own files.

If you plan to contribute on a regular basis, please consider filing a
[contributor license agreement](https://www.apache.org/licenses/#clas).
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
