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
 * The tests of the bugs the original's issue tracker reported, ported from
 * the bug package: BugCLI13Test, BugCLI18Test, BugCLI71Test, BugCLI133Test,
 * BugCLI148Test, BugCLI162Test, BugCLI252Test, BugCLI265Test, BugCLI266Test,
 * BugCLI312Test, BugCLI325Test and BugsTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { AmbiguousOptionException, BasicParser, DefaultParser, GnuParser, HelpFormatter, Option,
    OptionBuilder, OptionGroup, Options, ParseException, PosixParser, Properties,
    helpFormatterBuilder, deprecatedHelpFormatterBuilder, defaultParserBuilder, DEFAULT_LEFT_PAD, DEFAULT_DESC_PAD, DEFAULT_WIDTH } from '../../../main/js/index.js';
import { PrintWriter, StringWriter } from '../../../main/js/java/io.js';
import { PrintStream, setStreams, out as systemOut } from '../../../main/js/java/system.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';
import { MissingArgumentException, MissingOptionException } from '../../../main/js/cli/parse-exception.js';

/**
 * Runs the function and returns the exception it throws, asserting its class
 * the way the original's assertThrows does.
 */
function assertThrows(fn, errorClass) {
    try {
        fn();
    } catch (e) {
        assert.ok(e instanceof errorClass, `expected ${errorClass.name}, got ${e}`);
        return e;
    }
    assert.fail(`expected ${errorClass.name} to be thrown`);
    return null;
}

test('BugCLI13Test.testCLI13', () => {
    const debugOpt = 'debug';
    OptionBuilder.withArgName(debugOpt);
    OptionBuilder.withDescription('turn on debugging');
    OptionBuilder.withLongOpt(debugOpt);
    OptionBuilder.hasArg();
    const debug = OptionBuilder.create('d');
    const options = new Options();
    options.addOption(debug);
    const commandLine = new PosixParser().parse(options, ['-d', 'true']);
    assert.equal(commandLine.getOptionValueByName(debugOpt), 'true');
    assert.equal(commandLine.getOptionValueChar('d'), 'true');
    assert.ok(commandLine.hasOptionChar('d'));
    assert.ok(commandLine.hasOptionByName(debugOpt));
});

test('BugCLI18Test.testCLI18', () => {
    const options = new Options();
    options.addOption(new Option('a', 'aaa', false, 'aaaaaaa'));
    options.addOption(new Option(null, 'bbb', false, 'bbbbbbb dksh fkshd fkhs dkfhsdk fhskd hksdks dhfowehfsdhfkjshf skfhkshf sf jkshfk sfh skfh skf f'));
    options.addOption(new Option('c', null, false, 'ccccccc'));
    const formatter = new HelpFormatter();
    const out = new StringWriter();
    formatter.printHelpPads(new PrintWriter(out), 80, 'foobar',
        'dsfkfsh kdh hsd hsdh fkshdf ksdh fskdh fsdh fkshfk sfdkjhskjh fkjh fkjsh khsdkj hfskdhf skjdfh ksf khf s',
        options, 2, 2,
        'blort j jgj j jg jhghjghjgjhgjhg jgjhgj jhg jhg hjg jgjhghjg jhg hjg jhgjg jgjhghjg jg jgjhgjgjg jhg jhgjh'
        + '\r\nrarrr', false);
    // the original only checks that the call finishes, as the bug hung
    assert.ok(out.toString().length > 0);
});

test('BugCLI71Test.testBasic', () => {
    const options = new Options();
    const algorithm = new Option('a', 'algo', true, 'the algorithm which it to perform executing');
    algorithm.setArgName('algorithm name');
    options.addOption(algorithm);
    const key = new Option('k', 'key', true, 'the key the setted algorithm uses to process');
    algorithm.setArgName('value');
    options.addOption(key);
    const parser = new PosixParser();
    const line = parser.parse(options, ['-a', 'Caesar', '-k', 'A']);
    assert.equal(line.getOptionValueByName('a'), 'Caesar');
    assert.equal(line.getOptionValueByName('k'), 'A');
});

test('BugCLI71Test.testGetsDefaultIfOptional', () => {
    const options = new Options();
    const algorithm = new Option('a', 'algo', true, 'the algorithm which it to perform executing');
    algorithm.setArgName('algorithm name');
    options.addOption(algorithm);
    const key = new Option('k', 'key', true, 'the key the setted algorithm uses to process');
    algorithm.setArgName('value');
    options.addOption(key);
    const parser = new PosixParser();
    options.getOption('k').setOptionalArg(true);
    const line = parser.parse(options, ['-k', '-a', 'Caesar']);
    assert.equal(line.getOptionValueByName('a'), 'Caesar');
    assert.equal(line.getOptionValueCharDefault('k', 'a'), 'a');
});

test('BugCLI71Test.testLackOfError', () => {
    const options = new Options();
    const algorithm = new Option('a', 'algo', true, 'the algorithm which it to perform executing');
    algorithm.setArgName('algorithm name');
    options.addOption(algorithm);
    const key = new Option('k', 'key', true, 'the key the setted algorithm uses to process');
    algorithm.setArgName('value');
    options.addOption(key);
    const parser = new PosixParser();
    const e = assertThrows(() => parser.parse(options, ['-k', '-a', 'Caesar']), MissingArgumentException);
    assert.equal(e.getOption().getOpt(), 'k', 'option missing an argument');
});

test('BugCLI71Test.testMistakenArgument', () => {
    const options = new Options();
    const algorithm = new Option('a', 'algo', true, 'the algorithm which it to perform executing');
    algorithm.setArgName('algorithm name');
    options.addOption(algorithm);
    const key = new Option('k', 'key', true, 'the key the setted algorithm uses to process');
    algorithm.setArgName('value');
    options.addOption(key);
    const parser = new PosixParser();
    let line = parser.parse(options, ['-a', 'Caesar', '-k', 'A']);
    line = parser.parse(options, ['-a', 'Caesar', '-k', 'a']);
    assert.equal(line.getOptionValueByName('a'), 'Caesar');
    assert.equal(line.getOptionValueByName('k'), 'a');
});

test('BugCLI133Test.testOrder', () => {
    const optionA = new Option('a', 'first');
    const opts = new Options();
    opts.addOption(optionA);
    const posixParser = new PosixParser();
    const line = posixParser.parse(opts, null);
    assert.ok(!line.hasOptionByName(null));
});

test('BugCLI148Test.testWorkaround1', () => {
    const options = new Options();
    options.addOption(OptionBuilder.hasArg().create('t'));
    options.addOption(OptionBuilder.hasArg().create('s'));
    const parser = new PosixParser();
    const commandLine = parser.parse(options, ['-t-something']);
    assert.equal(commandLine.getOptionValueChar('t'), '-something');
});

test('BugCLI148Test.testWorkaround2', () => {
    const options = new Options();
    options.addOption(OptionBuilder.hasArg().create('t'));
    options.addOption(OptionBuilder.hasArg().create('s'));
    const parser = new PosixParser();
    const commandLine = parser.parse(options, ['-t', '"-something"']);
    assert.equal(commandLine.getOptionValueChar('t'), '-something');
});

test('BugCLI162Test.testInfiniteLoop', () => {
    const formatter = new HelpFormatter();
    const sw = new StringWriter();
    const options = new Options();
    options.addOption('h', 'help', false, 'This is a looooong description');
    // used to hang & crash
    formatter.printHelpPads(new PrintWriter(sw), 20, 'app', null, options, DEFAULT_LEFT_PAD,
        DEFAULT_DESC_PAD, null, false);
    const expected = 'usage: app\n'
        + ' -h,--help   This is\n'
        + '             a\n'
        + '             looooon\n'
        + '             g\n'
        + '             descrip\n'
        + '             tion\n';
    assert.equal(sw.toString(), expected);
});

test('BugCLI162Test.testLongLineChunking', () => {
    const formatter = new HelpFormatter();
    const sw = new StringWriter();
    const options = new Options();
    options.addOption('x', 'extralongarg', false,
        'This description has ReallyLongValuesThatAreLongerThanTheWidthOfTheColumns '
        + 'and also other ReallyLongValuesThatAreHugerAndBiggerThanTheWidthOfTheColumnsBob, '
        + 'yes. ');
    formatter.printHelpPads(new PrintWriter(sw), 35, 'org.apache.commons.cli.bug.BugCLI162Test',
        'Header', options, 0, 5, 'Footer', false);
    const expected = 'usage:\n'
        + '       org.apache.commons.cli.bug.B\n'
        + '       ugCLI162Test\n'
        + 'Header\n'
        + '-x,--extralongarg     This\n'
        + '                      description\n'
        + '                      has\n'
        + '                      ReallyLongVal\n'
        + '                      uesThatAreLon\n'
        + '                      gerThanTheWid\n'
        + '                      thOfTheColumn\n'
        + '                      s and also\n'
        + '                      other\n'
        + '                      ReallyLongVal\n'
        + '                      uesThatAreHug\n'
        + '                      erAndBiggerTh\n'
        + '                      anTheWidthOfT\n'
        + '                      heColumnsBob,\n'
        + '                      yes.\n'
        + 'Footer\n';
    assert.equal(sw.toString(), expected, 'Long arguments did not split as expected');
});

test('BugCLI162Test.testLongLineChunkingIndentIgnored', () => {
    const formatter = new HelpFormatter();
    const sw = new StringWriter();
    const options = new Options();
    options.addOption('x', 'extralongarg', false, 'This description is Long.');
    formatter.printHelpPads(new PrintWriter(sw), 22, 'org.apache.commons.cli.bug.BugCLI162Test',
        'Header', options, 0, 5, 'Footer', false);
    const expected = 'usage:\n'
        + '       org.apache.comm\n'
        + '       ons.cli.bug.Bug\n'
        + '       CLI162Test\n'
        + 'Header\n'
        + '-x,--extralongarg\n'
        + ' This description is\n'
        + ' Long.\n'
        + 'Footer\n';
    assert.equal(sw.toString(), expected, 'Long arguments did not split as expected');
});

test('BugCLI162Test.testPrintHelpLongLines', () => {
    const formatter = new HelpFormatter();
    const sw = new StringWriter();

    const OPT = '-';
    const OPT_COLUMN_NAMES = 'l';
    const OPT_CONNECTION = 'c';
    const OPT_DESCRIPTION = 'e';
    const OPT_DRIVER = 'd';
    const OPT_DRIVER_INFO = 'n';
    const OPT_FILE_BINDING = 'b';
    const OPT_FILE_JDBC = 'j';
    const OPT_FILE_SFMD = 'f';
    const OPT_HELP = 'h';
    const OPT_HELP_LONG = 'help';
    const OPT_INTERACTIVE = 'i';
    const OPT_JDBC_TO_SFMD = '2';
    const OPT_JDBC_TO_SFMD_L = 'jdbc2sfmd';
    const OPT_METADATA = 'm';
    const OPT_PARAM_MODES_INT = 'o';
    const OPT_PARAM_MODES_NAME = 'O';
    const OPT_PARAM_NAMES = 'a';
    const OPT_PARAM_TYPES_INT = 'y';
    const OPT_PARAM_TYPES_NAME = 'Y';
    const OPT_PASSWORD = 'p';
    const OPT_PASSWORD_L = 'password';
    const OPT_SQL = 's';
    const OPT_SQL_L = 'sql';
    const OPT_STACK_TRACE = 't';
    const OPT_TIMING = 'g';
    const OPT_TRIM_L = 'trim';
    const OPT_USER = 'u';
    const OPT_WRITE_TO_FILE = 'w';
    const PMODE_IN = 'IN';
    const PMODE_INOUT = 'INOUT';
    const PMODE_OUT = 'OUT';
    const PMODE_UNK = 'Unknown';
    const PMODES = `${PMODE_IN}, ${PMODE_INOUT}, ${PMODE_OUT}, ${PMODE_UNK}`;
    // the original takes these from java.sql.Types and
    // java.sql.ParameterMetaData, whose constants are fixed
    const TYPES_CLASS_NAME = 'java.sql.Types';
    const PARAMETER_MODE_IN = 1;
    const PARAMETER_MODE_INOUT = 2;
    const PARAMETER_MODE_OUT = 4;
    const PARAMETER_MODE_UNKNOWN = 0;

    const commandLineOptions = new Options();
    commandLineOptions.addOption(OPT_HELP, OPT_HELP_LONG, false, 'Prints help and quits');
    commandLineOptions.addOption(OPT_DRIVER, 'driver', true, 'JDBC driver class name');
    commandLineOptions.addOption(OPT_DRIVER_INFO, 'info', false,
        `Prints driver information and properties. If ${OPT}${OPT_CONNECTION} is not specified,`
        + ' all drivers on the classpath are displayed.');
    commandLineOptions.addOption(OPT_CONNECTION, 'url', true, 'Connection URL');
    commandLineOptions.addOption(OPT_USER, 'user', true, 'A database user name');
    commandLineOptions.addOption(OPT_PASSWORD, OPT_PASSWORD_L, true,
        `The database password for the user specified with the ${OPT}${OPT_USER} option.`
        + ' You can obfuscate the password with org.mortbay.jetty.security.Password,'
        + ' see https://docs.codehaus.org/display/JETTY/Securing+Passwords');
    commandLineOptions.addOption(OPT_SQL, OPT_SQL_L, true,
        'Runs SQL or {call stored_procedure(?, ?)} or {?=call function(?, ?)}');
    commandLineOptions.addOption(OPT_FILE_SFMD, 'sfmd', true, 'Writes a SFMD file for the given SQL');
    commandLineOptions.addOption(OPT_FILE_BINDING, 'jdbc', true,
        'Writes a JDBC binding node file for the given SQL');
    commandLineOptions.addOption(OPT_FILE_JDBC, 'node', true,
        'Writes a JDBC node file for the given SQL (internal debugging)');
    commandLineOptions.addOption(OPT_WRITE_TO_FILE, 'outfile', true,
        'Writes the SQL output to the given file');
    commandLineOptions.addOption(OPT_DESCRIPTION, 'description', true,
        `SFMD description. A default description is used if omited. Example: ${OPT}${OPT_DESCRIPTION} "Runs such and such"`);
    commandLineOptions.addOption(OPT_INTERACTIVE, 'interactive', false,
        "Runs in interactive mode, reading and writing from the console, 'go' or '/' sends a statement");
    commandLineOptions.addOption(OPT_TIMING, 'printTiming', false, 'Prints timing information');
    commandLineOptions.addOption(OPT_METADATA, 'printMetaData', false, 'Prints metadata information');
    commandLineOptions.addOption(OPT_STACK_TRACE, 'printStack', false, 'Prints stack traces on errors');
    let option = new Option(OPT_COLUMN_NAMES, 'columnNames', true,
        `Column XML names; default names column labels. Example: ${OPT}${OPT_COLUMN_NAMES} "cname1 cname2"`);
    commandLineOptions.addOption(option);
    option = new Option(OPT_PARAM_NAMES, 'paramNames', true,
        `Parameter XML names; default names are param1, param2, etc. Example: ${OPT}${OPT_PARAM_NAMES} "pname1 pname2"`);
    commandLineOptions.addOption(option);
    //
    const outTypesOptionGroup = new OptionGroup();
    const outTypesOptionGroupDoc
        = `${OPT}${OPT_PARAM_TYPES_INT} and ${OPT}${OPT_PARAM_TYPES_NAME} are mutually exclusive.`;
    option = new Option(OPT_PARAM_TYPES_INT, 'paramTypes', true, `Parameter types from ${TYPES_CLASS_NAME}. `
        + `${outTypesOptionGroupDoc} Example: ${OPT}${OPT_PARAM_TYPES_INT} "-10 12"`);
    commandLineOptions.addOption(option);
    option = new Option(OPT_PARAM_TYPES_NAME, 'paramTypeNames', true, `Parameter ${TYPES_CLASS_NAME} names. `
        + `${outTypesOptionGroupDoc} Example: ${OPT}${OPT_PARAM_TYPES_NAME} "CURSOR VARCHAR"`);
    commandLineOptions.addOption(option);
    commandLineOptions.addOptionGroup(outTypesOptionGroup);
    //
    const modesOptionGroup = new OptionGroup();
    const modesOptionGroupDoc
        = `${OPT}${OPT_PARAM_MODES_INT} and ${OPT}${OPT_PARAM_MODES_NAME} are mutually exclusive.`;
    option = new Option(OPT_PARAM_MODES_INT, 'paramModes', true,
        `Parameters modes (${PARAMETER_MODE_IN}=IN, ${PARAMETER_MODE_INOUT}=INOUT, `
        + `${PARAMETER_MODE_OUT}=OUT, ${PARAMETER_MODE_UNKNOWN}=Unknown). ${modesOptionGroupDoc} `
        + `Example for 2 parameters, OUT and IN: ${OPT}${OPT_PARAM_MODES_INT} "`
        + `${PARAMETER_MODE_OUT} ${PARAMETER_MODE_IN}"`);
    modesOptionGroup.addOption(option);
    option = new Option(OPT_PARAM_MODES_NAME, 'paramModeNames', true,
        `Parameters mode names (${PMODES}). ${modesOptionGroupDoc} `
        + `Example for 2 parameters, OUT and IN: ${OPT}${OPT_PARAM_MODES_NAME} "${PMODE_OUT} ${PMODE_IN}"`);
    modesOptionGroup.addOption(option);
    commandLineOptions.addOptionGroup(modesOptionGroup);
    option = new Option(null, OPT_TRIM_L, true,
        'Trims leading and trailing spaces from all column values. Column XML names can be'
        + ' optionally specified to set which columns to trim.');
    option.setOptionalArg(true);
    commandLineOptions.addOption(option);
    option = new Option(OPT_JDBC_TO_SFMD, OPT_JDBC_TO_SFMD_L, true,
        'Converts the JDBC file in the first argument to an SMFD file specified in the second argument.');
    option.setArgs(2);
    commandLineOptions.addOption(option);

    formatter.printHelpPads(new PrintWriter(sw), DEFAULT_WIDTH,
        'org.apache.commons.cli.bug.BugCLI162Test', null, commandLineOptions, DEFAULT_LEFT_PAD,
        DEFAULT_DESC_PAD, null, false);

    const expected = 'usage: org.apache.commons.cli.bug.BugCLI162Test\n'
        + ' -2,--jdbc2sfmd <arg>        Converts the JDBC file in the first argument\n'
        + '                             to an SMFD file specified in the second\n'
        + '                             argument.\n'
        + ' -a,--paramNames <arg>       Parameter XML names; default names are\n'
        + '                             param1, param2, etc. Example: -a "pname1\n'
        + '                             pname2"\n'
        + ' -b,--jdbc <arg>             Writes a JDBC binding node file for the given\n'
        + '                             SQL\n'
        + ' -c,--url <arg>              Connection URL\n'
        + ' -d,--driver <arg>           JDBC driver class name\n'
        + ' -e,--description <arg>      SFMD description. A default description is\n'
        + '                             used if omited. Example: -e "Runs such and\n'
        + '                             such"\n'
        + ' -f,--sfmd <arg>             Writes a SFMD file for the given SQL\n'
        + ' -g,--printTiming            Prints timing information\n'
        + ' -h,--help                   Prints help and quits\n'
        + " -i,--interactive            Runs in interactive mode, reading and writing\n"
        + "                             from the console, 'go' or '/' sends a\n"
        + '                             statement\n'
        + ' -j,--node <arg>             Writes a JDBC node file for the given SQL\n'
        + '                             (internal debugging)\n'
        + ' -l,--columnNames <arg>      Column XML names; default names column\n'
        + '                             labels. Example: -l "cname1 cname2"\n'
        + ' -m,--printMetaData          Prints metadata information\n'
        + ' -n,--info                   Prints driver information and properties. If\n'
        + '                             -c is not specified, all drivers on the\n'
        + '                             classpath are displayed.\n'
        + ' -o,--paramModes <arg>       Parameters modes (1=IN, 2=INOUT, 4=OUT,\n'
        + '                             0=Unknown). -o and -O are mutually exclusive.\n'
        + '                             Example for 2 parameters, OUT and IN: -o "4\n'
        + '                             1"\n'
        + ' -O,--paramModeNames <arg>   Parameters mode names (IN, INOUT, OUT,\n'
        + '                             Unknown). -o and -O are mutually exclusive.\n'
        + '                             Example for 2 parameters, OUT and IN: -O "OUT\n'
        + '                             IN"\n'
        + ' -p,--password <arg>         The database password for the user specified\n'
        + '                             with the -u option. You can obfuscate the\n'
        + '                             password with\n'
        + '                             org.mortbay.jetty.security.Password, see\n'
        + '                             https://docs.codehaus.org/display/JETTY/Secur\n'
        + '                             ing+Passwords\n'
        + ' -s,--sql <arg>              Runs SQL or {call stored_procedure(?, ?)} or\n'
        + '                             {?=call function(?, ?)}\n'
        + ' -t,--printStack             Prints stack traces on errors\n'
        + '    --trim <arg>             Trims leading and trailing spaces from all\n'
        + '                             column values. Column XML names can be\n'
        + '                             optionally specified to set which columns to\n'
        + '                             trim.\n'
        + ' -u,--user <arg>             A database user name\n'
        + ' -w,--outfile <arg>          Writes the SQL output to the given file\n'
        + ' -y,--paramTypes <arg>       Parameter types from java.sql.Types. -y and\n'
        + '                             -Y are mutually exclusive. Example: -y "-10\n'
        + '                             12"\n'
        + ' -Y,--paramTypeNames <arg>   Parameter java.sql.Types names. -y and -Y are\n'
        + '                             mutually exclusive. Example: -Y "CURSOR\n'
        + '                             VARCHAR"\n';
    assert.equal(sw.toString(), expected);
});

test('BugCLI252Test.testAmbiquousOptionName', () => {
    const options = new Options();
    options.addOption(Option.builder().longOpt('prefix').get());
    options.addOption(Option.builder().longOpt('prefixplusplus').get());
    assertThrows(() => new DefaultParser().parse(options, ['--pref']), AmbiguousOptionException);
});

test('BugCLI252Test.testExactOptionNameMatch', () => {
    const options = new Options();
    options.addOption(Option.builder().longOpt('prefix').get());
    options.addOption(Option.builder().longOpt('prefixplusplus').get());
    new DefaultParser().parse(options, ['--prefix']);
});

test('BugCLI265Test.testShouldParseConcatenatedShortOptions', () => {
    const parser = new DefaultParser();
    const options = new Options()
        .addOption(Option.builder('t1').hasArg().numberOfArgs(1).optionalArg(true).argName('t1_path').get())
        .addOption(Option.builder('a').hasArg(false).get())
        .addOption(Option.builder('b').hasArg(false).get())
        .addOption(Option.builder('last').hasArg(false).get());
    const commandLine = parser.parse(options, ['-t1', '-ab']);
    assert.ok(commandLine.hasOptionByName('t1'));
    assert.equal(commandLine.getOptionValueByName('t1'), null);
    assert.ok(commandLine.hasOptionByName('a'));
    assert.ok(commandLine.hasOptionByName('b'));
    assert.ok(!commandLine.hasOptionByName('last'));
});

test('BugCLI265Test.testShouldParseShortOptionWithoutValue', () => {
    const parser = new DefaultParser();
    const options = new Options()
        .addOption(Option.builder('t1').hasArg().numberOfArgs(1).optionalArg(true).argName('t1_path').get())
        .addOption(Option.builder('a').hasArg(false).get())
        .addOption(Option.builder('b').hasArg(false).get())
        .addOption(Option.builder('last').hasArg(false).get());
    const commandLine = parser.parse(options, ['-t1', '-last']);
    assert.ok(commandLine.hasOptionByName('t1'));
    assert.notEqual(commandLine.getOptionValueByName('t1'), '-last',
        'Second option has been used as value for first option');
    assert.ok(commandLine.hasOptionByName('last'), 'Second option has not been detected');
});

test('BugCLI265Test.testShouldParseShortOptionWithValue', () => {
    const parser = new DefaultParser();
    const options = new Options()
        .addOption(Option.builder('t1').hasArg().numberOfArgs(1).optionalArg(true).argName('t1_path').get())
        .addOption(Option.builder('a').hasArg(false).get())
        .addOption(Option.builder('b').hasArg(false).get())
        .addOption(Option.builder('last').hasArg(false).get());
    const commandLine = parser.parse(options, ['-t1', 'path/to/my/db']);
    assert.equal(commandLine.getOptionValueByName('t1'), 'path/to/my/db');
    assert.ok(!commandLine.hasOptionByName('last'));
});

test('BugCLI266Test.testOptionComparatorDefaultOrder', () => {
    const formatter = new HelpFormatter();
    const options = getBugCLI266Options();
    const sorted = [...options.getOptions()].sort(formatter.getOptionComparator());
    const sortOrder = ['d', 'f', 'h', 'o', 'p', 's', 't', 'w', 'x'];
    sorted.forEach((option, i) => assert.equal(option.getOpt(), sortOrder[i]));
});

test('BugCLI266Test.testOptionComparatorInsertedOrder', () => {
    const options = getBugCLI266Options();
    const insertedOrder = ['h', 'd', 'f', 'x', 's', 'p', 't', 'w', 'o'];
    [...options.getOptions()].forEach((option, i) => assert.equal(option.getOpt(), insertedOrder[i]));
});

/** The options the BugCLI266 tests sort and count. */
function getBugCLI266Options() {
    const options = new Options();
    const help = Option.builder('h')
        .longOpt('help')
        .desc('Prints this help message').get();
    options.addOption(help);
    const optionGroup1 = new OptionGroup();
    const optionGroup2 = new OptionGroup();
    optionGroup1.setRequired(true);
    optionGroup2.setRequired(true);
    optionGroup1.addOption(Option.builder('d')
        .longOpt('db')
        .hasArg()
        .argName('table-name').get());
    optionGroup1.addOption(Option.builder('f')
        .longOpt('flat-file')
        .hasArg()
        .argName('input.csv').get());
    options.addOptionGroup(optionGroup1);
    optionGroup2.addOption(Option.builder('x')
        .hasArg()
        .argName('arg1').get());
    optionGroup2.addOption(Option.builder('s').get());
    optionGroup2.addOption(Option.builder('p')
        .hasArg()
        .argName('arg1').get());
    options.addOptionGroup(optionGroup2);
    const t = Option.builder('t')
        .required()
        .hasArg()
        .argName('file').get();
    const w = Option.builder('w')
        .required()
        .hasArg()
        .argName('word').get();
    const o = Option.builder('o')
        .hasArg()
        .argName('directory').get();
    options.addOption(t);
    options.addOption(w);
    options.addOption(o);
    return options;
}

test('BugCLI312Test.testNoOptionValues', () => {
    const o1 = Option.builder('A').get();
    const o2 = Option.builder().option('D').longOpt('define').numberOfArgs(2).valueSeparator('=').get();
    const options = new Options().addOption(o1).addOption(o2);
    const parser = new DefaultParser();
    assertThrows(() => parser.parse(options, '-D -A'.split(' ')), MissingArgumentException);
});

test('BugCLI312Test.testPropertyStyleOption_withGetOptionProperties', () => {
    const o1 = Option.builder().option('D').longOpt('define').numberOfArgs(2).valueSeparator('=').get();
    const options = new Options();
    options.addOption(o1);
    const parser = new DefaultParser();
    const cl = parser.parse(options, '-Dv -Dw=1 -D x=2 -D y -D z=3 other'.split(' '));
    assert.deepEqual(cl.getOptionValuesChar('D'), ['v', 'w', '1', 'x', '2', 'y', 'z', '3']);
    const properties = cl.getOptionProperties('D');
    assert.equal(properties.getProperty('v'), 'true');
    assert.equal(properties.getProperty('w'), '1');
    assert.equal(properties.getProperty('x'), '2');
    assert.equal(properties.getProperty('y'), 'true');
    assert.equal(properties.getProperty('z'), '3');
    assert.equal(properties.size(), 5);
    assert.equal(cl.getArgList()[0], 'other');
});

test('BugCLI312Test.testPropertyStyleOption_withGetOptions', () => {
    const o1 = Option.builder().option('D').longOpt('define').numberOfArgs(2).valueSeparator('=').get();
    const options = new Options();
    options.addOption(o1);
    const parser = new DefaultParser();
    const cl = parser.parse(options, '-Dv -Dw=1 -D x=2 -D y -D z=3 other'.split(' '));
    assert.deepEqual(cl.getOptionValuesChar('D'), ['v', 'w', '1', 'x', '2', 'y', 'z', '3']);
    let defineOptionsFound = 0;
    for (const o of cl.getOptions()) {
        if (o.getOpt() === 'D') {
            defineOptionsFound++;
            switch (defineOptionsFound) {
                case 1:
                    assert.deepEqual(o.getValues(), ['v']);
                    break;
                case 2:
                    assert.deepEqual(o.getValues(), ['w', '1']);
                    break;
                case 3:
                    assert.deepEqual(o.getValues(), ['x', '2']);
                    break;
                case 4:
                    assert.deepEqual(o.getValues(), ['y']);
                    break;
                case 5:
                    assert.deepEqual(o.getValues(), ['z', '3']);
                    break;
                default:
                    assert.fail(`Didn't expect ${defineOptionsFound} occurrences of -D`);
            }
        }
    }
    assert.equal(cl.getArgList()[0], 'other');
});

test('BugCLI325Test.testCli325', () => {
    const option = Option.builder('x')
        .hasArgs()
        .valueSeparator()
        .desc('Multiple arg option with value separator.').get();
    const args = ['-x', 'A=a', 'B=b'];
    const cmdLine = defaultParserBuilder().get().parse(new Options().addOption(option), args);
    const props = cmdLine.getOptionPropertiesOf(option);
    assert.equal(props.size(), 2);
    assert.equal(props.get('A'), 'a');
    assert.equal(props.get('B'), 'b');
});

test('BugsTest.test11456', () => {
    // POSIX
    let options = new Options();
    options.addOption(OptionBuilder.hasOptionalArg().create('a'));
    options.addOption(OptionBuilder.hasArg().create('b'));
    let args = ['-a', '-bvalue'];
    let parser = new PosixParser();
    let cmd = parser.parse(options, args);
    assert.equal(cmd.getOptionValueChar('b'), 'value');
    // GNU
    options = new Options();
    options.addOption(OptionBuilder.hasOptionalArg().create('a'));
    options.addOption(OptionBuilder.hasArg().create('b'));
    args = ['-a', '-b', 'value'];
    parser = new GnuParser();
    cmd = parser.parse(options, args);
    assert.equal(cmd.getOptionValueChar('b'), 'value');
});

test('BugsTest.test11457', () => {
    const options = new Options();
    options.addOption(OptionBuilder.withLongOpt('verbose').create());
    const args = ['--verbose'];
    const parser = new PosixParser();
    const cmd = parser.parse(options, args);
    assert.ok(cmd.hasOptionByName('verbose'));
});

test('BugsTest.test11458', () => {
    const options = new Options();
    options.addOption(OptionBuilder.withValueSeparator('=').hasArgs().create('D'));
    options.addOption(OptionBuilder.withValueSeparator(':').hasArgs().create('p'));
    const args = ['-DJAVA_HOME=/opt/java', '-pfile1:file2:file3'];
    const parser = new PosixParser();
    const cmd = parser.parse(options, args);
    let values = cmd.getOptionValuesChar('D');
    assert.equal(values[0], 'JAVA_HOME');
    assert.equal(values[1], '/opt/java');
    values = cmd.getOptionValuesChar('p');
    assert.equal(values[0], 'file1');
    assert.equal(values[1], 'file2');
    assert.equal(values[2], 'file3');
    for (const opt of [...cmd.iterator()]) {
        switch (opt.getId()) {
            case 'D'.charCodeAt(0):
                assert.equal(opt.getValue(0), 'JAVA_HOME');
                assert.equal(opt.getValue(1), '/opt/java');
                break;
            case 'p'.charCodeAt(0):
                assert.equal(opt.getValue(0), 'file1');
                assert.equal(opt.getValue(1), 'file2');
                assert.equal(opt.getValue(2), 'file3');
                break;
            default:
                assert.fail('-D option not found');
        }
    }
});

test('BugsTest.test11680', () => {
    const options = new Options();
    const optionF = options.addOption('f', true, 'foobar').getOption('f');
    const optionM = options.addOption('m', true, 'missing').getOption('m');
    const args = ['-f', 'foo'];
    const parser = new PosixParser();
    const cmd = parser.parse(options, args);
    // 1.7.0 API:
    cmd.getOptionValueSupplier(optionF, () => 'default f');
    cmd.getOptionValueSupplier(optionM, () => 'default m');
    // 1.7.0 API:
    cmd.getOptionValueCharSupplier('f', () => 'default f');
    cmd.getOptionValueCharSupplier('m', () => 'default m');
    // 1.5.0 API:
    cmd.getOptionValueDefault(optionF, 'default f');
    cmd.getOptionValueDefault(optionM, 'default m');
    // Original API:
    cmd.getOptionValueByNameDefault('f', 'default f');
    cmd.getOptionValueByNameDefault('m', 'default m');
    //
    assert.equal(cmd.getOptionValueByNameSupplier(null, null), null);
    assert.equal(cmd.getOptionValueByNameSupplier(null, () => 'default'), 'default');
});

test('BugsTest.test12210', () => {
    // create the main options object which will handle the first parameter
    const mainOptions = new Options();
    // There can be 2 main exclusive options: -exec|-rep
    // Therefore, place them in an option group
    let argv = ['-exec', '-exec_opt1', '-exec_opt2'];
    const optionGroup = new OptionGroup();
    optionGroup.addOption(new Option('exec', false, 'description for this option'));
    optionGroup.addOption(new Option('rep', false, 'description for this option'));
    mainOptions.addOptionGroup(optionGroup);
    // for the exec option, there are 2 options...
    const execOptions = new Options();
    execOptions.addOption('exec_opt1', false, ' desc');
    execOptions.addOption('exec_opt2', false, ' desc');
    // similarly, for rep there are 2 options...
    const repOptions = new Options();
    repOptions.addOption('repopto', false, 'desc');
    repOptions.addOption('repoptt', false, 'desc');
    // create the parser
    const parser = new GnuParser();
    // finally, parse the arguments:
    // first parse the main options to see what the user has specified
    // We set stopAtNonOption to true so it does not touch the remaining
    // options
    let cmd = parser.parseWithStop(mainOptions, argv, true);
    // get the remaining options...
    argv = cmd.getArgs();
    if (cmd.hasOptionByName('exec')) {
        cmd = parser.parseWithStop(execOptions, argv, false);
        // process the exec_op1 and exec_opt2...
        assert.ok(cmd.hasOptionByName('exec_opt1'));
        assert.ok(cmd.hasOptionByName('exec_opt2'));
    } else if (cmd.hasOptionByName('rep')) {
        cmd = parser.parse(repOptions, argv);
        // process the rep_op1 and rep_op2...
    } else {
        assert.fail('exec option not found');
    }
});

test('BugsTest.test13425', () => {
    const options = new Options();
    const oldpass = OptionBuilder.withLongOpt('old-password')
        .withDescription('Use this option to specify the old password')
        .hasArg()
        .create('o');
    const newpass = OptionBuilder.withLongOpt('new-password')
        .withDescription('Use this option to specify the new password')
        .hasArg()
        .create('n');
    const args = ['-o', '-n', 'newpassword'];
    options.addOption(oldpass);
    options.addOption(newpass);
    assertThrows(() => new PosixParser().parse(options, args), MissingArgumentException);
});

test('BugsTest.test13666', () => {
    const options = new Options();
    const dirOption = OptionBuilder.withDescription('dir').hasArg().create('d');
    options.addOption(dirOption);
    let text = '';
    const baos = {
        append(text2) { text += text2; return this; },
    };
    const eol = '\n';
    const restore = captureOut(baos);
    try {
        const formatter = new HelpFormatter();
        formatter.printHelp('dir', options);
        assert.equal(text, `usage: dir${eol} -d <arg>   dir${eol}`);
    } finally {
        restore();
    }
});

test('BugsTest.test13666_Builder', () => {
    const options = new Options();
    const dirOption = OptionBuilder.withDescription('dir').hasArg().create('d');
    options.addOption(dirOption);
    const sw = new StringWriter();
    const formatter = deprecatedHelpFormatterBuilder()
        .setPrintWriter(new PrintWriter(sw))
        .get();
    formatter.printHelp('dir', options);
    assert.equal(sw.toString(), 'usage: dir\n -d <arg>   dir\n');
});

test('BugsTest.test13935', () => {
    const directions = new OptionGroup();
    const left = new Option('l', 'left', false, 'go left');
    const right = new Option('r', 'right', false, 'go right');
    const straight = new Option('s', 'straight', false, 'go straight');
    const forward = new Option('f', 'forward', false, 'go forward');
    forward.setRequired(true);
    directions.addOption(left);
    directions.addOption(right);
    directions.setRequired(true);
    const opts = new Options();
    opts.addOptionGroup(directions);
    opts.addOption(straight);
    const parser = new PosixParser();
    assertThrows(() => parser.parse(opts, []), ParseException);
    assertThrows(() => parser.parse(opts, ['-s']), ParseException);
    let args = ['-s', '-l'];
    let line = parser.parse(opts, args);
    assert.notEqual(line, null);
    opts.addOption(forward);
    args = ['-s', '-l', '-f'];
    line = parser.parse(opts, args);
    assert.notEqual(line, null);
});

test('BugsTest.test14786', () => {
    const o = OptionBuilder.isRequired().withDescription('test').create('test');
    const opts = new Options();
    opts.addOption(o);
    opts.addOption(o);
    const parser = new GnuParser();
    const args = ['-test'];
    const line = parser.parse(opts, args);
    assert.ok(line.hasOptionByName('test'));
});

test('BugsTest.test15046', () => {
    const parser = new PosixParser();
    const cliArgs = ['-z', 'c'];
    const options = new Options();
    options.addOption(new Option('z', 'timezone', true, 'affected option'));
    parser.parse(options, cliArgs);
    // now add conflicting option
    options.addOption('c', 'conflict', true, 'conflict option');
    const line = parser.parse(options, cliArgs);
    assert.equal(line.getOptionValueChar('z'), 'c');
    assert.ok(!line.hasOptionByName('c'));
});

test('BugsTest.test15648', () => {
    const parser = new PosixParser();
    const args = ['-m', '"Two Words"'];
    const m = OptionBuilder.hasArgs().create('m');
    const options = new Options();
    options.addOption(m);
    const line = parser.parse(options, args);
    assert.equal(line.getOptionValueByName('m'), 'Two Words');
});

test('BugsTest.test31148', () => {
    const multiArgOption = new Option('o', 'option with multiple args');
    multiArgOption.setArgs(1);
    const options = new Options();
    options.addOption(multiArgOption);
    const parser = new PosixParser();
    const args = [];
    const props = new Properties();
    props.setProperty('o', 'ovalue');
    const cl = parser.parseWithProperties(options, args, props);
    assert.ok(cl.hasOptionChar('o'));
    assert.equal(cl.getOptionValueChar('o'), 'ovalue');
});

/**
 * Captures System.out the way the original's System.setOut does.
 * @param {Object} baos the stream the text is collected in
 * @returns {Function} the function that restores System.out
 */
function captureOut(baos) {
    const savedOut = systemOut;
    setStreams(new PrintStream((s) => baos.append(s)), undefined);
    return () => setStreams(savedOut, undefined);
}
