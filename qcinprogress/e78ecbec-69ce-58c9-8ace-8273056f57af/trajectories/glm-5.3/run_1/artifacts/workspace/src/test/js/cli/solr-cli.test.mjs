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
 * The tests of the options of the Solr command line, ported from SolrCliTest
 * and SolrCreateToolTest.
 */

import test from 'node:test';
import assert from 'node:assert/strict';

import { Option, Options, HelpFormatter, deprecatedHelpFormatterBuilder,
    deprecatedAttributesBuilder } from '../../../main/js/index.js';

const ZK_HOST = 'localhost:9983';
export const DEFAULT_CONFIG_SET = '_default';

/** The URL of the original's getDefaultSolrUrl. */
function getDefaultSolrUrl() {
    const scheme = 'http';
    const host = 'localhost';
    const port = '8983';
    return `${scheme}://${host}:${port}`;
}

export const OPTION_ZKHOST_DEPRECATED = Option.builder('zkHost')
    .longOpt('zkHost')
    .deprecated(
        deprecatedAttributesBuilder()
            .setForRemoval(true)
            .setSince('9.6')
            .setDescription('Use --zk-host instead')
            .get())
    .argName('HOST')
    .hasArg()
    .required(false)
    .desc(`Zookeeper connection string; unnecessary if ZK_HOST is defined in solr.in.sh; otherwise, defaults to ${ZK_HOST}.`)
    .get();

export const OPTION_ZKHOST = Option.builder('z')
    .longOpt('zk-host')
    .argName('HOST')
    .hasArg()
    .required(false)
    .desc(`Zookeeper connection string; unnecessary if ZK_HOST is defined in solr.in.sh; otherwise, defaults to ${ZK_HOST}.`)
    .get();

export const OPTION_SOLRURL_DEPRECATED = Option.builder('solrUrl')
    .longOpt('solrUrl')
    .deprecated(
        deprecatedAttributesBuilder()
            .setForRemoval(true)
            .setSince('9.6')
            .setDescription('Use --solr-url instead')
            .get())
    .argName('HOST')
    .hasArg()
    .required(false)
    .desc(`Base Solr URL, which can be used to determine the zk-host if that's not known; defaults to: ${getDefaultSolrUrl()}.`)
    .get();

export const OPTION_SOLRURL = Option.builder('url')
    .longOpt('solr-url')
    .argName('HOST')
    .hasArg()
    .required(false)
    .desc(`Base Solr URL, which can be used to determine the zk-host if that's not known; defaults to: ${getDefaultSolrUrl()}.`)
    .get();

export const OPTION_VERBOSE = Option.builder('v')
    .longOpt('verbose')
    .argName('verbose')
    .required(false)
    .desc('Enable more verbose command output.')
    .get();

export const OPTION_HELP = Option.builder('h')
    .longOpt('help')
    .required(false)
    .desc('Print this message.')
    .get();

export const OPTION_RECURSE = Option.builder('r')
    .longOpt('recurse')
    .argName('recurse')
    .hasArg()
    .required(false)
    .desc('Recurse (true|false), default is false.')
    .get();

export const OPTION_CREDENTIALS = Option.builder('u')
    .longOpt('credentials')
    .argName('credentials')
    .hasArg()
    .required(false)
    .desc('Credentials in the format username:password. Example: --credentials solr:SolrRocks')
    .get();

test('SolrCliTest.testOptions', () => {
    // sanity checks
    assert.notEqual(DEFAULT_CONFIG_SET, null);
    assert.notEqual(OPTION_CREDENTIALS, null);
    assert.notEqual(OPTION_HELP, null);
    assert.notEqual(OPTION_RECURSE, null);
    assert.notEqual(OPTION_SOLRURL, null);
    assert.notEqual(OPTION_SOLRURL_DEPRECATED, null);
    assert.notEqual(OPTION_VERBOSE, null);
    assert.notEqual(OPTION_ZKHOST, null);
    assert.notEqual(OPTION_ZKHOST_DEPRECATED, null);
    assert.notEqual(ZK_HOST, null);
    assert.notEqual(getDefaultSolrUrl(), null);
});
