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
 * Appends XHTML formatted text to an Appendable: the port of the example
 * XhtmlHelpAppendable. The original escapes the text with the
 * StringEscapeUtils.escapeHtml4 of commons-text; the entities it looks up are
 * the named ones of HTML 4.0, and every other character passes through.
 */

import { FilterHelpAppendable } from '../../../main/js/help/filter-help-appendable.js';
import { IllegalArgumentException } from '../../../main/js/java/errors.js';

/** The named entities of the basic Latin characters escapeHtml4 looks up. */
const BASIC_ESCAPE = new Map([
    ['"', '&quot;'],
    ['&', '&amp;'],
    ['<', '&lt;'],
    ['>', '&gt;'],
]);

/** The named entities of the ISO 8859-1 characters escapeHtml4 looks up. */
const ISO8859_1_ESCAPE = new Map([
    ['\u00a0', '&nbsp;'],
    ['\u00a1', '&iexcl;'],
    ['\u00a2', '&cent;'],
    ['\u00a3', '&pound;'],
    ['\u00a4', '&curren;'],
    ['\u00a5', '&yen;'],
    ['\u00a6', '&brvbar;'],
    ['\u00a7', '&sect;'],
    ['\u00a8', '&uml;'],
    ['\u00a9', '&copy;'],
    ['\u00aa', '&ordf;'],
    ['\u00ab', '&laquo;'],
    ['\u00ac', '&not;'],
    ['\u00ad', '&shy;'],
    ['\u00ae', '&reg;'],
    ['\u00af', '&macr;'],
    ['\u00b0', '&deg;'],
    ['\u00b1', '&plusmn;'],
    ['\u00b2', '&sup2;'],
    ['\u00b3', '&sup3;'],
    ['\u00b4', '&acute;'],
    ['\u00b5', '&micro;'],
    ['\u00b6', '&para;'],
    ['\u00b7', '&middot;'],
    ['\u00b8', '&cedil;'],
    ['\u00b9', '&sup1;'],
    ['\u00ba', '&ordm;'],
    ['\u00bb', '&raquo;'],
    ['\u00bc', '&frac14;'],
    ['\u00bd', '&frac12;'],
    ['\u00be', '&frac34;'],
    ['\u00bf', '&iquest;'],
    ['\u00c0', '&Agrave;'],
    ['\u00c1', '&Aacute;'],
    ['\u00c2', '&Acirc;'],
    ['\u00c3', '&Atilde;'],
    ['\u00c4', '&Auml;'],
    ['\u00c5', '&Aring;'],
    ['\u00c6', '&AElig;'],
    ['\u00c7', '&Ccedil;'],
    ['\u00c8', '&Egrave;'],
    ['\u00c9', '&Eacute;'],
    ['\u00ca', '&Ecirc;'],
    ['\u00cb', '&Euml;'],
    ['\u00cc', '&Igrave;'],
    ['\u00cd', '&Iacute;'],
    ['\u00ce', '&Icirc;'],
    ['\u00cf', '&Iuml;'],
    ['\u00d0', '&ETH;'],
    ['\u00d1', '&Ntilde;'],
    ['\u00d2', '&Ograve;'],
    ['\u00d3', '&Oacute;'],
    ['\u00d4', '&Ocirc;'],
    ['\u00d5', '&Otilde;'],
    ['\u00d6', '&Ouml;'],
    ['\u00d7', '&times;'],
    ['\u00d8', '&Oslash;'],
    ['\u00d9', '&Ugrave;'],
    ['\u00da', '&Uacute;'],
    ['\u00db', '&Ucirc;'],
    ['\u00dc', '&Uuml;'],
    ['\u00dd', '&Yacute;'],
    ['\u00de', '&THORN;'],
    ['\u00df', '&szlig;'],
    ['\u00e0', '&agrave;'],
    ['\u00e1', '&aacute;'],
    ['\u00e2', '&acirc;'],
    ['\u00e3', '&atilde;'],
    ['\u00e4', '&auml;'],
    ['\u00e5', '&aring;'],
    ['\u00e6', '&aelig;'],
    ['\u00e7', '&ccedil;'],
    ['\u00e8', '&egrave;'],
    ['\u00e9', '&eacute;'],
    ['\u00ea', '&ecirc;'],
    ['\u00eb', '&euml;'],
    ['\u00ec', '&igrave;'],
    ['\u00ed', '&iacute;'],
    ['\u00ee', '&icirc;'],
    ['\u00ef', '&iuml;'],
    ['\u00f0', '&eth;'],
    ['\u00f1', '&ntilde;'],
    ['\u00f2', '&ograve;'],
    ['\u00f3', '&oacute;'],
    ['\u00f4', '&ocirc;'],
    ['\u00f5', '&otilde;'],
    ['\u00f6', '&ouml;'],
    ['\u00f7', '&divide;'],
    ['\u00f8', '&oslash;'],
    ['\u00f9', '&ugrave;'],
    ['\u00fa', '&uacute;'],
    ['\u00fb', '&ucirc;'],
    ['\u00fc', '&uuml;'],
    ['\u00fd', '&yacute;'],
    ['\u00fe', '&thorn;'],
    ['\u00ff', '&yuml;'],
]);

/** The named entities of the extended characters escapeHtml4 looks up. */
const HTML40_EXTENDED_ESCAPE = new Map([
    ['\u2002', '&ensp;'],
    ['\u2003', '&emsp;'],
    ['\u2009', '&thinsp;'],
    ['\u200c', '&zwnj;'],
    ['\u200d', '&zwj;'],
    ['\u200e', '&lrm;'],
    ['\u200f', '&rlm;'],
    ['\u2013', '&ndash;'],
    ['\u2014', '&mdash;'],
    ['\u2018', '&lsquo;'],
    ['\u2019', '&rsquo;'],
    ['\u201a', '&sbquo;'],
    ['\u201c', '&ldquo;'],
    ['\u201d', '&rdquo;'],
    ['\u201e', '&bdquo;'],
    ['\u2020', '&dagger;'],
    ['\u2021', '&Dagger;'],
    ['\u2022', '&bull;'],
    ['\u2026', '&hellip;'],
    ['\u2030', '&permil;'],
    ['\u2032', '&prime;'],
    ['\u2033', '&Prime;'],
    ['\u2039', '&lsaquo;'],
    ['\u203a', '&rsaquo;'],
    ['\u203e', '&oline;'],
    ['\u2044', '&frasl;'],
    ['\u20ac', '&euro;'],
    ['\u2111', '&image;'],
    ['\u2118', '&weierp;'],
    ['\u211c', '&real;'],
    ['\u2122', '&trade;'],
    ['\u2135', '&alefsym;'],
    ['\u2190', '&larr;'],
    ['\u2191', '&uarr;'],
    ['\u2192', '&rarr;'],
    ['\u2193', '&darr;'],
    ['\u2194', '&harr;'],
    ['\u21b5', '&crarr;'],
    ['\u21d0', '&lArr;'],
    ['\u21d1', '&uArr;'],
    ['\u21d2', '&rArr;'],
    ['\u21d3', '&dArr;'],
    ['\u21d4', '&hArr;'],
    ['\u2200', '&forall;'],
    ['\u2202', '&part;'],
    ['\u2203', '&exist;'],
    ['\u2205', '&empty;'],
    ['\u2207', '&nabla;'],
    ['\u2208', '&isin;'],
    ['\u2209', '&notin;'],
    ['\u220b', '&ni;'],
    ['\u220f', '&prod;'],
    ['\u2211', '&sum;'],
    ['\u2212', '&minus;'],
    ['\u2217', '&lowast;'],
    ['\u221a', '&radic;'],
    ['\u221d', '&prop;'],
    ['\u221e', '&infin;'],
    ['\u2220', '&ang;'],
    ['\u2227', '&and;'],
    ['\u2228', '&or;'],
    ['\u2229', '&cap;'],
    ['\u222a', '&cup;'],
    ['\u222b', '&int;'],
    ['\u2234', '&there4;'],
    ['\u223c', '&sim;'],
    ['\u2245', '&cong;'],
    ['\u2248', '&asymp;'],
    ['\u2260', '&ne;'],
    ['\u2261', '&equiv;'],
    ['\u2264', '&le;'],
    ['\u2265', '&ge;'],
    ['\u2282', '&sub;'],
    ['\u2283', '&sup;'],
    ['\u2284', '&nsub;'],
    ['\u2286', '&sube;'],
    ['\u2287', '&supe;'],
    ['\u2295', '&oplus;'],
    ['\u2297', '&otimes;'],
    ['\u22a5', '&perp;'],
    ['\u22c5', '&sdot;'],
    ['\u2308', '&lceil;'],
    ['\u2309', '&rceil;'],
    ['\u230a', '&lfloor;'],
    ['\u230b', '&rfloor;'],
    ['\u2329', '&lang;'],
    ['\u232a', '&rang;'],
    ['\u25ca', '&loz;'],
    ['\u2660', '&spades;'],
    ['\u2663', '&clubs;'],
    ['\u2665', '&hearts;'],
    ['\u2666', '&diams;'],
    ['\u0391', '&Alpha;'],
    ['\u0392', '&Beta;'],
    ['\u0393', '&Gamma;'],
    ['\u0394', '&Delta;'],
    ['\u0395', '&Epsilon;'],
    ['\u0396', '&Zeta;'],
    ['\u0397', '&Eta;'],
    ['\u0398', '&Theta;'],
    ['\u0399', '&Iota;'],
    ['\u039a', '&Kappa;'],
    ['\u039b', '&Lambda;'],
    ['\u039c', '&Mu;'],
    ['\u039d', '&Nu;'],
    ['\u039e', '&Xi;'],
    ['\u039f', '&Omicron;'],
    ['\u03a0', '&Pi;'],
    ['\u03a1', '&Rho;'],
    ['\u03a3', '&Sigma;'],
    ['\u03a4', '&Tau;'],
    ['\u03a5', '&Upsilon;'],
    ['\u03a6', '&Phi;'],
    ['\u03a7', '&Chi;'],
    ['\u03a8', '&Psi;'],
    ['\u03a9', '&Omega;'],
    ['\u03b1', '&alpha;'],
    ['\u03b2', '&beta;'],
    ['\u03b3', '&gamma;'],
    ['\u03b4', '&delta;'],
    ['\u03b5', '&epsilon;'],
    ['\u03b6', '&zeta;'],
    ['\u03b7', '&eta;'],
    ['\u03b8', '&theta;'],
    ['\u03b9', '&iota;'],
    ['\u03ba', '&kappa;'],
    ['\u03bb', '&lambda;'],
    ['\u03bc', '&mu;'],
    ['\u03bd', '&nu;'],
    ['\u03be', '&xi;'],
    ['\u03bf', '&omicron;'],
    ['\u03c0', '&pi;'],
    ['\u03c1', '&rho;'],
    ['\u03c2', '&sigmaf;'],
    ['\u03c3', '&sigma;'],
    ['\u03c4', '&tau;'],
    ['\u03c5', '&upsilon;'],
    ['\u03c6', '&phi;'],
    ['\u03c7', '&chi;'],
    ['\u03c8', '&psi;'],
    ['\u03c9', '&omega;'],
    ['\u03d1', '&thetasym;'],
    ['\u03d2', '&upsih;'],
    ['\u03d6', '&piv;'],
]);

/** The entities escapeHtml4 looks a character up in, the original's three tables. */
const ESCAPE_HTML4 = new Map([...BASIC_ESCAPE, ...ISO8859_1_ESCAPE, ...HTML40_EXTENDED_ESCAPE]);

/**
 * Escapes the text with the named entities of HTML 4.0, the way the original's
 * StringEscapeUtils.escapeHtml4 does: every character the tables name is
 * replaced by its entity, every other character passes through.
 * @param {?string} text the text
 * @returns {string} the escaped text
 */
export function escapeHtml4(text) {
    let result = '';
    for (const ch of String(text === null || text === undefined ? '' : text)) {
        result += ESCAPE_HTML4.get(ch) === undefined ? ch : ESCAPE_HTML4.get(ch);
    }
    return result;
}

/** The line separator of the platform the original runs on. */
const LINE_SEPARATOR = '\n';

/**
 * Appends XHTML formatted text to an Appendable.
 */
export class XhtmlHelpAppendable extends FilterHelpAppendable {
    /**
     * Constructs an appendable filter built on top of the specified underlying
     * appendable.
     * @param {Object} output the underlying appendable the text goes to
     */
    constructor(output) {
        super(output);
    }

    /**
     * Appends a header.
     * @param {number} level the level of the header
     * @param {?string} text the text of the header
     * @returns {XhtmlHelpAppendable} this instance
     */
    appendHeader(level, text) {
        if (text !== null && text !== undefined && text.length !== 0) {
            if (level < 1) {
                throw new IllegalArgumentException('level must be at least 1');
            }
            this.appendFormat(`<h${level}>${escapeHtml4(text)}</h${level}>${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a list.
     * @param {boolean} ordered whether the list is ordered
     * @param {?string[]} list the entries of the list
     * @returns {XhtmlHelpAppendable} this instance
     */
    appendList(ordered, list) {
        if (list !== null && list !== undefined) {
            const tag = ordered ? 'o' : 'u';
            this.appendFormat(`<${tag}l>${LINE_SEPARATOR}`, []);
            for (const line of list) {
                const entry = line === null || line === undefined ? '' : line;
                this.appendFormat(`  <li>${escapeHtml4(entry)}</li>${LINE_SEPARATOR}`, []);
            }
            this.appendFormat(`</${tag}l>${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a paragraph.
     * @param {?string} paragraph the paragraph
     * @returns {XhtmlHelpAppendable} this instance
     */
    appendParagraph(paragraph) {
        if (paragraph !== null && paragraph !== undefined && paragraph.length !== 0) {
            this.appendFormat(`<p>${escapeHtml4(paragraph)}</p>${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a table.
     * @param {?Object} table the table definition
     * @returns {XhtmlHelpAppendable} this instance
     */
    appendTable(table) {
        if (table !== null && table !== undefined) {
            this.appendFormat(`<table class='commons_cli_table'>${LINE_SEPARATOR}`, []);
            const caption = table.caption();
            if (caption !== null && caption !== undefined && caption.length !== 0) {
                this.appendFormat(`  <caption>${escapeHtml4(caption)}</caption>${LINE_SEPARATOR}`, []);
            }
            // write the headers
            const headers = table.headers();
            if (headers.length !== 0) {
                this.appendFormat(`  <tr>${LINE_SEPARATOR}`, []);
                for (const header of headers) {
                    this.appendFormat(`    <th>${escapeHtml4(header)}</th>${LINE_SEPARATOR}`, []);
                }
                this.appendFormat(`  </tr>${LINE_SEPARATOR}`, []);
            }
            // write the data
            for (const row of table.rows()) {
                this.appendFormat(`  <tr>${LINE_SEPARATOR}`, []);
                for (const column of row) {
                    this.appendFormat(`    <td>${escapeHtml4(column)}</td>${LINE_SEPARATOR}`, []);
                }
                this.appendFormat(`  </tr>${LINE_SEPARATOR}`, []);
            }
            this.appendFormat(`</table>${LINE_SEPARATOR}`, []);
        }
        return this;
    }

    /**
     * Appends a title.
     * @param {?string} title the title
     * @returns {XhtmlHelpAppendable} this instance
     */
    appendTitle(title) {
        if (title !== null && title !== undefined && title.length !== 0) {
            this.appendFormat(`<span class='commons_cli_title'>${escapeHtml4(title)}</span>`
                + `${LINE_SEPARATOR}`, []);
        }
        return this;
    }
}
