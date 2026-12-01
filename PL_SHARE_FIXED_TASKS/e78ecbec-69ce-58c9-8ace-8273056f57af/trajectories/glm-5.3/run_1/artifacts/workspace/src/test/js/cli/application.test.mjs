/*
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
 */

/**
 * The tests of the command lines of real applications, ported from
 * ApplicationTest: ant, groovy, ls, man and NLT.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { GnuParser, HelpFormatter, Option, OptionBuilder, Options, PosixParser,
    DEFAULT_LEFT_PAD, DEFAULT_DESC_PAD } from '../../../main/js/index.js';
import { PrintWriter, StringWriter } from '../../../main/js/java/io.js';

test('testAnt', () => {
    // use the GNU parser
    const parser = new GnuParser();
    const options = new Options();
    options.addOption('help', false, 'print this message');
    options.addOption('projecthelp', false, 'print project help information');
    options.addOption('version', false, 'print the version information and exit');
    options.addOption('quiet', false, 'be extra quiet');
    options.addOption('verbose', false, 'be extra verbose');
    options.addOption('debug', false, 'print debug information');
    options.addOption('logfile', true, 'use given file for log');
    options.addOption('logger', true, 'the class which is to perform the logging');
    options.addOption('listener', true, 'add an instance of a class as a project listener');
    options.addOption('buildfile', true, 'use given buildfile');
    options.addOption(OptionBuilder.withDescription('use value for given property')
        .hasArgs()
        .withValueSeparator()
        .create('D'));
    options.addOption('find', true, 'search for buildfile towards the root of the filesystem and use it');
    const args = ['-buildfile', 'mybuild.xml', '-Dproperty=value', '-Dproperty1=value1', '-projecthelp'];
    const line = parser.parse(options, args);
    // check multiple values
    const opts = line.getOptionValuesByName('D');
    assert.equal(opts[0], 'property');
    assert.equal(opts[1], 'value');
    assert.equal(opts[2], 'property1');
    assert.equal(opts[3], 'value1');
    // check single value
    assert.equal(line.getOptionValueByName('buildfile'), 'mybuild.xml');
    // check option
    assert.ok(line.hasOptionByName('projecthelp'));
});

test('testGroovy', () => {
    const options = new Options();
    options.addOption(OptionBuilder.withLongOpt('define')
        .withDescription('define a system property')
        .hasArg(true)
        .withArgName('name=value')
        .create('D'));
    options.addOption(OptionBuilder.hasArg(false)
        .withDescription('usage information')
        .withLongOpt('help')
        .create('h'));
    options.addOption(OptionBuilder.hasArg(false)
        .withDescription('debug mode will print out full stack traces')
        .withLongOpt('debug')
        .create('d'));
    options.addOption(OptionBuilder.hasArg(false)
        .withDescription('display the Groovy and JVM versions')
        .withLongOpt('version')
        .create('v'));
    options.addOption(OptionBuilder.withArgName('charset')
        .hasArg()
        .withDescription('specify the encoding of the files')
        .withLongOpt('encoding')
        .create('c'));
    options.addOption(OptionBuilder.withArgName('script')
        .hasArg()
        .withDescription('specify a command line script')
        .create('e'));
    options.addOption(OptionBuilder.withArgName('extension')
        .hasOptionalArg()
        .withDescription('modify files in place; create backup if extension is given (for example \'.bak\')')
        .create('i'));
    options.addOption(OptionBuilder.hasArg(false)
        .withDescription('process files line by line using implicit \'line\' variable')
        .create('n'));
    options.addOption(OptionBuilder.hasArg(false)
        .withDescription('process files line by line and print result (see also -n)')
        .create('p'));
    options.addOption(OptionBuilder.withArgName('port')
        .hasOptionalArg()
        .withDescription('listen on a port and process inbound lines')
        .create('l'));
    options.addOption(OptionBuilder.withArgName('splitPattern')
        .hasOptionalArg()
        .withDescription('split lines using splitPattern (default \'\\s\') using implicit \'split\' variable')
        .withLongOpt('autosplit')
        .create('a'));
    const parser = new PosixParser();
    const line = parser.parseWithStop(options, ['-e', "println 'hello'"], true);
    assert.ok(line.hasOptionChar('e'));
    assert.equal(line.getOptionValueChar('e'), "println 'hello'");
});

test('testLs', () => {
    // create the command line parser
    const parser = new PosixParser();
    const options = new Options();
    options.addOption('a', 'all', false, 'do not hide entries starting with .');
    options.addOption('A', 'almost-all', false, 'do not list implied . and ..');
    options.addOption('b', 'escape', false, 'print octal escapes for nongraphic characters');
    options.addOption(OptionBuilder.withLongOpt('block-size')
        .withDescription('use SIZE-byte blocks')
        .hasArg()
        .withArgName('SIZE')
        .create());
    options.addOption('B', 'ignore-backups', false, 'do not list implied entried ending with ~');
    options.addOption('c', false, 'with -lt: sort by, and show, ctime (time of last modification of file status information) with '
        + '-l:show ctime and sort by name otherwise: sort by ctime');
    options.addOption('C', false, 'list entries by columns');
    const args = ['--block-size=10'];
    const line = parser.parse(options, args);
    assert.ok(line.hasOptionByName('block-size'));
    assert.equal(line.getOptionValueByName('block-size'), '10');
});

test('testMan', () => {
    const cmdLine = 'man [-c|-f|-k|-w|-tZT device] [-adlhu7V] [-Mpath] [-Ppager] [-Slist] [-msystem] [-pstring] [-Llocale] [-eextension] [section]'
        + ' page ...';
    const options = new Options()
        .addOption('a', 'all', false, 'find all matching manual pages.')
        .addOption('d', 'debug', false, 'emit debugging messages.')
        .addOption('e', 'extension', false, "limit search to extension type 'extension'.")
        .addOption('f', 'whatis', false, 'equivalent to whatis.')
        .addOption('k', 'apropos', false, 'equivalent to apropos.')
        .addOption('w', 'location', false, 'print physical location of man page(s).')
        .addOption('l', 'local-file', false, "interpret 'page' argument(s) as local file name(s)")
        .addOption('u', 'update', false, 'force a cache consistency check.')
        .addOption('r', 'prompt', true, "provide 'less' pager with prompt.")
        .addOption('c', 'catman', false, 'used by catman to reformat out of date cat pages.')
        .addOption('7', 'ascii', false, 'display ASCII translation or certain latin1 chars.')
        .addOption('t', 'troff', false, 'use troff format pages.')
        .addOption('T', 'troff-device', true, 'use groff with selected device.')
        .addOption('Z', 'ditroff', false, 'use groff with selected device.')
        .addOption('D', 'default', false, 'reset all options to their default values.')
        .addOption('M', 'manpath', true, "set search path for manual pages to 'path'.")
        .addOption('P', 'pager', true, "use program 'pager' to display output.")
        .addOption('S', 'sections', true, 'use colon separated section list.')
        .addOption('m', 'systems', true, 'search for man pages from other Unix system(s).')
        .addOption('L', 'locale', true, 'define the locale for this particular man search.')
        .addOption('p', 'preprocessor', true, 'string indicates which preprocessor to run.\n'
            + ' e - [n]eqn  p - pic     t - tbl\n'
            + ' g - grap    r - refer   v - vgrind')
        .addOption('V', 'version', false, 'show version.')
        .addOption('h', 'help', false, 'show this usage message.');
    const hf = new HelpFormatter();
    const eol = '\n';
    const out = new StringWriter();
    hf.printHelpPads(new PrintWriter(out), 60, cmdLine, null, options, DEFAULT_LEFT_PAD, DEFAULT_DESC_PAD,
        null, false);
    const expected = 'usage: man [-c|-f|-k|-w|-tZT device] [-adlhu7V] [-Mpath]' + eol
        + '           [-Ppager] [-Slist] [-msystem] [-pstring]' + eol
        + '           [-Llocale] [-eextension] [section] page ...' + eol
        + ' -7,--ascii                display ASCII translation or' + eol
        + '                           certain latin1 chars.' + eol
        + ' -a,--all                  find all matching manual pages.' + eol
        + ' -c,--catman               used by catman to reformat out of' + eol
        + '                           date cat pages.' + eol
        + ' -d,--debug                emit debugging messages.' + eol
        + ' -D,--default              reset all options to their' + eol
        + '                           default values.' + eol
        + ' -e,--extension            limit search to extension type' + eol
        + "                           'extension'." + eol
        + ' -f,--whatis               equivalent to whatis.' + eol
        + ' -h,--help                 show this usage message.' + eol
        + ' -k,--apropos              equivalent to apropos.' + eol
        + " -l,--local-file           interpret 'page' argument(s) as" + eol
        + '                           local file name(s)' + eol
        + ' -L,--locale <arg>         define the locale for this' + eol
        + '                           particular man search.' + eol
        + ' -M,--manpath <arg>        set search path for manual pages' + eol
        + "                           to 'path'." + eol
        + ' -m,--systems <arg>        search for man pages from other' + eol
        + '                           Unix system(s).' + eol
        + ' -P,--pager <arg>          use program \'pager\' to display' + eol
        + '                           output.' + eol
        + ' -p,--preprocessor <arg>   string indicates which' + eol
        + '                           preprocessor to run.' + eol
        + '                           e - [n]eqn  p - pic     t - tbl' + eol
        + '                           g - grap    r - refer   v -' + eol
        + '                           vgrind' + eol
        + " -r,--prompt <arg>         provide 'less' pager with prompt." + eol
        + ' -S,--sections <arg>       use colon separated section list.' + eol
        + ' -t,--troff                use troff format pages.' + eol
        + ' -T,--troff-device <arg>   use groff with selected device.' + eol
        + ' -u,--update               force a cache consistency check.' + eol
        + ' -V,--version              show version.' + eol
        + ' -w,--location             print physical location of man' + eol
        + '                           page(s).' + eol
        + ' -Z,--ditroff              use groff with selected device.' + eol;
    assert.equal(out.toString(), expected);
});

test('testNLT', () => {
    const help = new Option('h', 'help', false, 'print this message');
    const version = new Option('v', 'version', false, 'print version information');
    const newRun = new Option('n', 'new', false, 'Create NLT cache entries only for new items');
    const trackerRun = new Option('t', 'tracker', false, 'Create NLT cache entries only for tracker items');
    const timeLimit = OptionBuilder.withLongOpt('limit').hasArg()
        .withValueSeparator()
        .withDescription('Set time limit for execution, in minutes')
        .create('l');
    const age = OptionBuilder.withLongOpt('age').hasArg()
        .withValueSeparator()
        .withDescription('Age (in days) of cache item before being recomputed')
        .create('a');
    const server = OptionBuilder.withLongOpt('server').hasArg()
        .withValueSeparator()
        .withDescription('The NLT server address')
        .create('s');
    const numResults = OptionBuilder.withLongOpt('results').hasArg()
        .withValueSeparator()
        .withDescription('Number of results per item')
        .create('r');
    const configFile = OptionBuilder.withLongOpt('file').hasArg()
        .withValueSeparator()
        .withDescription('Use the specified configuration file')
        .create();
    const options = new Options();
    options.addOption(help);
    options.addOption(version);
    options.addOption(newRun);
    options.addOption(trackerRun);
    options.addOption(timeLimit);
    options.addOption(age);
    options.addOption(server);
    options.addOption(numResults);
    options.addOption(configFile);
    // create the command line parser
    const parser = new PosixParser();
    const args = ['-v', '-l', '10', '-age', '5', '-file', 'filename'];
    const line = parser.parse(options, args);
    assert.ok(line.hasOptionByName('v'));
    assert.equal(line.getOptionValueByName('l'), '10');
    assert.equal(line.getOptionValueByName('limit'), '10');
    assert.equal(line.getOptionValueByName('a'), '5');
    assert.equal(line.getOptionValueByName('age'), '5');
    assert.equal(line.getOptionValueByName('file'), 'filename');
});
