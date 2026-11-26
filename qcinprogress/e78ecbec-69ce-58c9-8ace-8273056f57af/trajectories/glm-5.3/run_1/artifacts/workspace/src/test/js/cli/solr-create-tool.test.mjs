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
 * The tests of the help of the Solr create tool, ported from
 * SolrCreateToolTest, over the options SolrCliTest declares.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { HelpFormatter, Option, Options, deprecatedHelpFormatterBuilder } from '../../../main/js/index.js';
import { PrintWriter, StringWriter } from '../../../main/js/java/io.js';
import {
    OPTION_ZKHOST,
    OPTION_SOLRURL,
    OPTION_ZKHOST_DEPRECATED,
    OPTION_CREDENTIALS,
    DEFAULT_CONFIG_SET,
} from './solr-cli.test.mjs';

/** The options of the create tool of the original. */
function getOptions() {
    return [
        OPTION_ZKHOST,
        OPTION_SOLRURL,
        OPTION_ZKHOST_DEPRECATED,
        OPTION_SOLRURL,
        Option.builder('c')
            .longOpt('name')
            .argName('NAME')
            .hasArg()
            .required(true)
            .desc('Name of collection or core to create.')
            .get(),
        Option.builder('s')
            .longOpt('shards')
            .argName('#')
            .hasArg()
            .required(false)
            .desc('Number of shards; default is 1.')
            .get(),
        Option.builder('rf')
            .longOpt('replication-factor')
            .argName('#')
            .hasArg()
            .required(false)
            .desc('Number of copies of each document across the collection (replicas per shard); default is 1.')
            .get(),
        Option.builder('d')
            .longOpt('confdir')
            .argName('NAME')
            .hasArg()
            .required(false)
            .desc(`Configuration directory to copy when creating the new collection; default is ${DEFAULT_CONFIG_SET}.`)
            .get(),
        Option.builder('n')
            .longOpt('confname')
            .argName('NAME')
            .hasArg()
            .required(false)
            .desc('Configuration name; default is the collection name.')
            .get(),
        OPTION_CREDENTIALS,
    ];
}

/** Prints the help of the options the way the original's tool does. */
function printHelp(formatter) {
    const options = new Options();
    for (const option of getOptions()) {
        options.addOption(option);
    }
    const cmdLineSyntax = 'org.apache.commons.cli.SolrCreateToolTest';
    const out = new StringWriter();
    const pw = new PrintWriter(out);
    formatter.printHelpPads(pw, formatter.getWidth(), cmdLineSyntax, null, options,
        formatter.getLeftPadding(), formatter.getDescPadding(), null, false);
    pw.flush();
    const actual = out.toString();
    assert.ok(actual.includes('-z,--zk-host <HOST>              Zookeeper connection string; unnecessary'));
    return actual;
}

test('testHelpFormatter', () => {
    const formatter = new HelpFormatter();
    const actual = printHelp(formatter);
    assert.ok(!actual.includes('Deprecated'));
});

test('testHelpFormatterDeprecated', () => {
    const formatter = deprecatedHelpFormatterBuilder().setShowDeprecated(true).get();
    const actual = printHelp(formatter);
    assert.ok(actual.includes('-zkHost,--zkHost <HOST>          [Deprecated] Zookeeper connection'));
});
