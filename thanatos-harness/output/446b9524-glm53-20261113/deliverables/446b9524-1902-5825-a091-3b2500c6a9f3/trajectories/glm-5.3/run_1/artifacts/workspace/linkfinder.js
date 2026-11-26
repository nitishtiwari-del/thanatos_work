#!/usr/bin/env node
'use strict';
/*
 * LinkFinder - a Node.js port of the original Python 3 tool by Gerben_Javado.
 *
 * The program finds endpoints in JavaScript files and either lists them on
 * the command line or writes an HTML report.  Every observable behaviour of
 * the original is reproduced here, including its messages and errors.
 */

const fs = require('fs');
const os = require('os');
const path = require('path');
const { spawn } = require('child_process');

const { PyError, print, printErr, writeSync, asciiIgnore, htmlEscape,
  pyRepr, pyInt, decodeUtf8Replace, codePointMap, suppressPrint,
  restorePrint } = require('./lib/pycompat');
const { ArgumentParser } = require('./lib/pyargparse');
const { compile, VERBOSE } = require('./lib/pyre');
const { gzipRead } = require('./lib/pygzip');
const pyurllib = require('./lib/pyurllib');
const { fromstring } = require('./lib/pyxml');
const { b64decode } = require('./lib/pybase64');
const { glob } = require('./lib/pyglob');
const { Template } = require('./lib/pytemplate');
const beautify = require('js-beautify');

// The regex used, verbatim from the original tool.
const REGEX_STR = `

  (?:"|')                               # Start newline delimiter

  (
    ((?:[a-zA-Z]{1,10}://|//)           # Match a scheme [a-Z]*1-10 or //
    [^"'/]{1,}\\.                        # Match a domainname (any character + dot)
    [a-zA-Z]{2,}[^"']{0,})              # The domainextension and/or path

    |

    ((?:/|\\.\\./|\\./)                    # Start with /,../,./
    [^"'><,;| *()(%%$^/\\\\\\[\\]]          # Next character can't be...
    [^"'><,;|()]{1,})                   # Rest of the characters can't be

    |

    ([a-zA-Z0-9_\\-/]{1,}/               # Relative endpoint with /
    [a-zA-Z0-9_\\-/.]{1,}                # Resource name
    \\.(?:[a-zA-Z]{1,4}|action)          # Rest + extension (length 1-4 or action)
    (?:[\\?|#][^"|']{0,}|))              # ? or # mark with parameters

    |

    ([a-zA-Z0-9_\\-/]{1,}/               # REST API (no extension) with /
    [a-zA-Z0-9_\\-/]{3,}                 # Proper REST endpoints usually have 3+ chars
    (?:[\\?|#][^"|']{0,}|))              # ? or # mark with parameters

    |

    ([a-zA-Z0-9_\\-]{1,}                 # filename
    \\.(?:php|asp|aspx|jsp|json|
         action|html|js|txt|xml)        # . + extension
    (?:[\\?|#][^"|']{0,}|))              # ? or # mark with parameters

  )

  (?:"|')                               # End newline delimiter

`;

const CONTEXT_DELIMITER_STR = '\n';

// The parsed command line, used by the helpers below like the original's
// globals.
let args = null;

/** The original's parser_error(): print the usage line and exit. */
function parserError(errmsg) {
  print('Usage: python ' + process.argv[1] + " [Options] use -h for help");
  print('Error: ' + errmsg);
  process.exit(0);
}

/** os.path.abspath() for the paths the tool builds. */
function abspath(p) {
  if (p === '') {
    return process.cwd() + '/';
  }
  if (p[0] === '/') {
    return path.normalize(p);
  }
  return path.normalize(path.join(process.cwd(), p));
}

/** os.path.exists() */
function exists(p) {
  try {
    fs.accessSync(p);
    return true;
  } catch (e) {
    return false;
  }
}

/** os.path.isfile() */
function isfile(p) {
  try {
    return fs.statSync(p).isFile();
  } catch (e) {
    return false;
  }
}

/**
 * Parse Input.  Returns the list of URLs (or Burp items) to process.
 */
function parserInput(input) {
  // Method 1 - URL
  for (const prefix of ['http://', 'https://', 'file://', 'ftp://', 'ftps://']) {
    if (input.startsWith(prefix)) {
      return [input];
    }
  }

  // Method 2 - URL Inspector Firefox
  if (input.startsWith('view-source:')) {
    return [input.slice(12)];
  }

  // Method 3 - Burp file
  if (args.burp) {
    const jsfiles = [];
    const text = readTextFile(args.input);
    const items = fromstring(text);
    for (const item of items.children) {
      // item.find('response').text - the lookups fail exactly like the
      // original's when the elements are missing.
      const js = decodeUtf8Replace(b64decode(elementText(item, 'response')));
      jsfiles.push({ js, url: elementText(item, 'url') });
    }
    return jsfiles;
  }

  // Method 4 - Folder with a wildcard
  if (input.indexOf('*') !== -1) {
    const paths = glob(abspath(input));
    const filePaths = paths.filter((p) => isfile(p));
    const result = filePaths.map((p) => 'file://' + p);
    if (result.length === 0) {
      parserError('Input with wildcard does         not match any files.');
    }
    return result;
  }

  // Method 5 - Local file
  const p = 'file://' + abspath(input);
  if (!exists(input)) {
    parserError('file could not be found (maybe you forgot to add http/https).');
  }
  return [p];
}

/** item.find(name).text with CPython's AttributeError on a missing element. */
function elementText(item, name) {
  const element = item.find(name);
  if (element === null) {
    throw new PyError('AttributeError',
      "'NoneType' object has no attribute 'text'");
  }
  return element.text;
}

/**
 * Read a file like Python's open(path, "r").read(): text mode with the
 * locale's default encoding (UTF-8 here) and universal newlines.
 */
function readTextFile(filename) {
  let buffer;
  try {
    buffer = fs.readFileSync(filename);
  } catch (e) {
    throw mapFileError(e, filename);
  }
  // Universal newlines: \r\n and \r become \n.
  const text = decodeText(buffer, filename);
  return text.replace(/\r\n?/g, '\n');
}

/** Decode with UTF-8, reporting UnicodeDecodeError like CPython. */
function decodeText(buffer, filename) {
  const { decodeUtf8Strict } = require('./lib/pycompat');
  return decodeUtf8Strict(buffer);
}

/** Map a Node file error to the CPython exception the original would raise. */
function mapFileError(e, filename) {
  if (e.code === 'ENOENT') {
    return new PyError('FileNotFoundError',
      "[Errno 2] No such file or directory: '" + filename + "'");
  }
  if (e.code === 'EISDIR') {
    return new PyError('IsADirectoryError',
      "[Errno 21] Is a directory: '" + filename + "'");
  }
  if (e.code === 'EACCES') {
    return new PyError('PermissionError',
      "[Errno 13] Permission denied: '" + filename + "'");
  }
  return new PyError('OSError', e.message);
}

/**
 * Send requests with Requests - the original's send_request().
 */
async function sendRequest(url) {
  const q = new pyurllib.Request(url);

  q.addHeader('User-Agent', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) ' +
    '        AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.36');
  q.addHeader('Accept', 'text/html,        ' +
    'application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8');
  q.addHeader('Accept-Language', 'en-US,en;q=0.8');
  q.addHeader('Accept-Encoding', 'gzip');
  q.addHeader('Cookie', args.cookies);

  let response;
  try {
    response = await pyurllib.opener(q, { timeout: args.timeout });
  } catch (e) {
    // The original retries once with a fresh SSL context.
    response = await pyurllib.opener(q, { timeout: args.timeout });
  }

  let data;
  if (response.info().get('Content-Encoding') === 'gzip') {
    data = gzipRead(await response.read());
  } else if (response.info().get('Content-Encoding') === 'deflate') {
    const raw = await response.read();
    throw new PyError('AttributeError', "'bytes' object has no attribute 'read'");
  } else {
    data = await response.read();
  }

  return decodeUtf8Replace(data);
}

/**
 * Parse Input
 * list_matches:       list of tuple (link, start_index, end_index)
 * content:            content to search for the context
 * include_delimiter   Set 1 to include delimiter in context
 */
function getContext(listMatches, content, includeDelimiter, contextDelimiterStr) {
  const items = [];
  const delimiter = contextDelimiterStr === undefined ? '\n' : contextDelimiterStr;
  const delimiterLen = delimiter.length;
  const contentMaxIndex = content.length - 1;

  for (const m of listMatches) {
    const matchStr = m[0];
    const matchStart = m[1];
    const matchEnd = m[2];
    let contextStartIndex = matchStart;
    let contextEndIndex = matchEnd;

    while (content[contextStartIndex] !== delimiter && contextStartIndex > 0) {
      contextStartIndex--;
    }

    while (content[contextEndIndex] !== delimiter && contextEndIndex < contentMaxIndex) {
      contextEndIndex++;
    }

    let context;
    if (includeDelimiter) {
      context = content.slice(contextStartIndex, contextEndIndex);
    } else {
      context = content.slice(contextStartIndex + delimiterLen, contextEndIndex);
    }

    items.push({ link: matchStr, context });
  }

  return items;
}

/**
 * Parse Input
 * content:    string of content to be searched
 * regex_str:  string of regex (The link should be in the group(1))
 * mode:       mode of parsing. Set 1 to include surrounding contexts in the result
 * more_regex: string of regex to filter the result
 * no_dup:     remove duplicated link (context is NOT counted)
 */
function parserFile(content, regexStr, mode, moreRegex, noDup) {
  if (noDup === undefined) noDup = true;
  if (mode === undefined) mode = 1;

  if (mode === 1) {
    // Beautify
    if (content.length > 1000000) {
      content = content.replace(/;/g, ';\r\n').replace(/,/g, ',\r\n');
    } else {
      content = beautify(content);
    }
  }

  const regex = compile(regexStr, VERBOSE);

  let items;
  if (mode === 1) {
    const allMatches = [];
    for (const m of regex.finditer(content)) {
      allMatches.push([m.group(1), m.start(), m.end()]);
    }
    items = getContext(allMatches, content, false, CONTEXT_DELIMITER_STR);
  } else {
    items = [];
    for (const m of regex.finditer(content)) {
      items.push({ link: m.group(1) });
    }
  }

  if (noDup) {
    // Remove duplication
    const allLinks = new Set();
    const noDupItems = [];
    for (const item of items) {
      if (!allLinks.has(item.link)) {
        allLinks.add(item.link);
        noDupItems.push(item);
      }
    }
    items = noDupItems;
  }

  // Match Regex
  const filteredItems = [];
  for (const item of items) {
    // Remove other capture groups from regex results
    if (moreRegex) {
      if (reSearch(moreRegex, item.link) !== null) {
        filteredItems.push(item);
      }
    } else {
      filteredItems.push(item);
    }
  }

  return filteredItems;
}

/** re.search(pattern, string). */
function reSearch(pattern, string) {
  return compile(pattern).search(string);
}

/** Output to CLI */
function cliOutput(endpoints) {
  for (const endpoint of endpoints) {
    print(decodeUtf8Replace(Buffer.from(asciiIgnore(htmlEscape(endpoint.link)), 'utf8')));
  }
}

/**
 * Save as HTML file and open in the browser.
 */
function htmlSave(html) {
  // The original closes fd 1 and opens /dev/null over it, so that every
  // print() in this function goes to /dev/null; print() is redirected the
  // same way here.  The status lines are silenced either way.
  const nullFd = fs.openSync('/dev/null', 'r+');
  const previous = suppressPrint(nullFd);
  try {
    const template = new Template(readTextFile(path.join(__dirname, 'template.html')));
    const text = template.substitute({ content: html });
    fs.writeFileSync(args.output, Buffer.from(text, 'utf8'));

    print('URL to access output: file://' + abspath(args.output));
    const file = 'file:///' + abspath(args.output);
    // On Linux the original calls xdg-open; a failure is only reported to
    // the silenced stdout, so it is swallowed here as well.
    try {
      const child = spawn('xdg-open', [file], { stdio: 'ignore', detached: true });
      // Python's subprocess.call reports the failure through the except
      // branch; an unhandled 'error' event would kill the process instead.
      child.on('error', () => {});
      child.unref();
    } catch (e) {
      /* the original prints the failure to /dev/null */
    }
  } catch (e) {
    print("Output can't be saved in " + args.output +
      '             due to exception: ' + e.message);
  } finally {
    fs.closeSync(nullFd);
    restorePrint(previous);
  }
}

/**
 * check_url() from the original: keep the endpoints pointing at .js files.
 */
function checkUrl(url) {
  const nopelist = ['node_modules', 'jquery.js'];
  if (url.slice(-3) === '.js') {
    const words = url.split('/');
    for (const word of words) {
      if (nopelist.indexOf(word) !== -1) {
        return false;
      }
    }
    if (url.slice(0, 2) === '//') {
      url = 'https:' + url;
    }
    if (url.slice(0, 4) !== 'http') {
      if (url.slice(0, 1) === '/') {
        url = args.input + url;
      } else {
        url = args.input + '/' + url;
      }
    }
    return url;
  }
  return false;
}

/**
 * Report a fatal error the way CPython does: the last line of the traceback
 * on standard error and exit status 1.
 */
function fatal(e) {
  const line = e instanceof PyError
    ? e.pyLine()
    : (e.pyName !== undefined ? e.pyName + ': ' + e.message : String(e));
  printErr('Traceback (most recent call last):\n');
  printErr('linkfinder: <module>\n');
  printErr(line + '\n');
  process.exit(1);
}

async function main() {
  // Parse command line
  const parser = new ArgumentParser();
  parser.addArgument(['-d', '--domain'], {
    help: 'Input a domain to recursively parse all javascript located in a page',
    action: 'store_true',
  });
  parser.addArgument(['-i', '--input'], {
    help: "Input a: URL, file or folder.                         For folders a wildcard can be used (e.g. '/*.js').",
    required: true, action: 'store',
  });
  parser.addArgument(['-o', '--output'], {
    help: 'Where to save the file,                         including file name. Default: output.html',
    action: 'store', default: 'output.html',
  });
  parser.addArgument(['-r', '--regex'], {
    help: 'RegEx for filtering purposes                         against found endpoint (e.g. ^/api/)',
    action: 'store',
  });
  parser.addArgument(['-b', '--burp'], {
    help: '',
    action: 'store_true',
  });
  parser.addArgument(['-c', '--cookies'], {
    help: 'Add cookies for authenticated JS files',
    action: 'store', default: '',
  });
  const defaultTimeout = 10;
  parser.addArgument(['-t', '--timeout'], {
    help: 'How many seconds to wait for the server to send data before giving up (default: ' + defaultTimeout + ' seconds)',
    default: defaultTimeout, type: pyInt, metavar: '<seconds>',
  });
  args = parser.parseArgs(process.argv.slice(2));

  if (args.input.slice(-1) === '/') {
    args.input = args.input.slice(0, -1);
  }

  let mode = 1;
  if (args.output === 'cli') {
    mode = 0;
  }

  // Convert input to URLs or JS files
  const urls = parserInput(args.input);

  // Convert URLs to JS
  let output = '';
  for (let url of urls) {
    let file;
    if (!args.burp) {
      try {
        file = await sendRequest(url);
      } catch (e) {
        parserError('invalid input defined or SSL error: ' + e.message);
      }
    } else {
      file = url.js;
      url = url.url;
    }

    const endpoints = parserFile(file, REGEX_STR, mode, args.regex);
    if (args.domain) {
      for (const endpoint of endpoints) {
        const escaped = decodeUtf8Replace(
          Buffer.from(asciiIgnore(htmlEscape(endpoint.link)), 'utf8'));
        const url2 = checkUrl(escaped);
        if (url2 === false) {
          continue;
        }
        print('Running against: ' + url2);
        print('');
        try {
          const file2 = await sendRequest(url2);
          const newEndpoints = parserFile(file2, REGEX_STR, mode, args.regex);
          if (args.output === 'cli') {
            cliOutput(newEndpoints);
          } else {
            const escapedUrl2 = htmlEscape(url2);
            output += '\n                        <h1>File: <a href="' + escapedUrl2 +
              '" target="_blank" rel="nofollow noopener noreferrer">' + escapedUrl2 + '</a></h1>\n                        ';

            for (const endpoint2 of newEndpoints) {
              const escapedLink = htmlEscape(endpoint2.link);
              const header = "<div><a href='" + htmlEscape(escapedLink) +
                "' class='text'>" + htmlEscape(escapedLink);
              let body = "</a><div class='container'>" + htmlEscape(endpoint2.context) + '</div></div>';
              body = replaceAll(body, escapedLink,
                "<span style='background-color:yellow'>" + escapedLink + '</span>');
              output += header + body;
            }
          }
        } catch (e) {
          print('Invalid input defined or SSL error for: ' + url2);
          continue;
        }
      }
    }

    if (args.output === 'cli') {
      cliOutput(endpoints);
    } else {
      output += '\n                <h1>File: <a href="' + htmlEscape(url) +
        '" target="_blank" rel="nofollow noopener noreferrer">' + htmlEscape(url) + '</a></h1>\n                ';

      for (const endpoint of endpoints) {
        const escapedLink = htmlEscape(endpoint.link);
        const header = "<div><a href='" + htmlEscape(escapedLink) +
          "' class='text'>" + htmlEscape(escapedLink);
        let body = "</a><div class='container'>" + htmlEscape(endpoint.context) + '</div></div>';
        body = replaceAll(body, escapedLink,
          "<span style='background-color:yellow'>" + escapedLink + '</span>');
        output += header + body;
      }
    }
  }

  if (args.output !== 'cli') {
    htmlSave(output);
  }
}

/** Python's str.replace(a, b): a literal replace of every occurrence. */
function replaceAll(text, find, replacement) {
  return text.split(find).join(replacement);
}

// The parser and its pattern are part of the tool's behaviour, and the test
// suite exercises them the way the original's pytest suite did.
module.exports = {
  regex_str: REGEX_STR,
  parser_file: parserFile,
};

if (require.main === module) {
  main().catch((e) => {
    fatal(e);
  });
}
