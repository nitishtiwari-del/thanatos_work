'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { spawn } = require('node:child_process');

const TEMPLATE = path.join(__dirname, '..', 'template.html');

// string.Template's placeholder pattern
const PLACEHOLDER = /\$(?:(\$)|{([A-Za-z_][A-Za-z0-9_]*)}|([A-Za-z_][A-Za-z0-9_]*)|())/g;

/** html.escape(): the five characters Python escapes, ampersand first. */
function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#x27;');
}

/** encode('ascii', 'ignore'): drop every character outside ASCII. */
function toAscii(text) {
  return text.replace(/[^\0-\x7f]/g, '');
}

/** str.replace(): replace every occurrence, taking both sides literally. */
function replaceAll(text, search, replacement) {
  return text.split(search).join(replacement);
}

/** string.Template.substitute() for the report template. */
function substitute(template, mapping) {
  return template.replace(PLACEHOLDER, (match, escaped, braced, named) => {
    if (escaped !== undefined) {
      return '$';
    }
    const key = braced ?? named;
    if (key === undefined) {
      throw new Error(`Invalid placeholder in string: ${match}`);
    }
    if (!(key in mapping)) {
      throw new Error(`KeyError: ${key}`);
    }
    return mapping[key];
  });
}

/**
 * The report entry for one input: a heading with the file, then every
 * endpoint with its context, the endpoint highlighted inside the context.
 */
function fileSection(url, endpoints, indent) {
  const margin = ' '.repeat(indent);
  let output = `\n${margin}<h1>File: <a href="${escapeHtml(url)}" target="_blank" rel="nofollow noopener noreferrer">${escapeHtml(url)}</a></h1>\n${margin}`;

  for (const endpoint of endpoints) {
    const escaped = escapeHtml(endpoint.link);
    const header = `<div><a href='${escapeHtml(escaped)}' class='text'>${escapeHtml(escaped)}`;
    let body = `</a><div class='container'>${escapeHtml(endpoint.context)}</div></div>`;
    body = replaceAll(
      body,
      escaped,
      `<span style='background-color:yellow'>${escaped}</span>`
    );
    output += header + body;
  }

  return output;
}

function openInBrowser(file) {
  const command = process.platform === 'linux' ? 'xdg-open' : 'open';
  try {
    const child = spawn(command, [file], { stdio: 'ignore', detached: true });
    child.on('error', () => {});
    child.unref();
  } catch {
    // opening a browser is best effort
  }
}

/**
 * Save the report as an HTML file and open it in the browser.
 *
 * The original redirects its own standard output to the null device while it
 * saves, so that neither the saved location nor the browser says anything,
 * and it keeps going when saving fails.
 */
function htmlSave(output, content) {
  try {
    const template = fs.readFileSync(TEMPLATE, 'utf8');
    fs.writeFileSync(output, Buffer.from(substitute(template, { content }), 'utf8'));
  } catch (err) {
    process.stderr.write(
      `Output can't be saved in ${output} due to exception: ${err.message}\n`
    );
    return;
  }

  openInBrowser(`file:///${path.resolve(output)}`);
}

module.exports = { escapeHtml, toAscii, fileSection, htmlSave, substitute };
