# Rewrite validator.js in Go

## Goal

`/workspace` is `validatorjs/validator.js` at `7a8079709cd4cb27b2a1846e6f6508d68c9d928f`, validator 13.15.35, a JavaScript library of string validators and sanitizers. Rewrite it as the Go 1.25 module `github.com/validatorjs/validator` at the repository root, standard library only, with the command `./cmd/validator`, and leave no JavaScript behind. The original's behaviour is the specification, including its defects.

The original runs offline. `/opt/original` is a read-only copy of this commit, and `validator-node` (on `PATH`) runs the reference command line over it on Node 22 with no npm packages installed. The reference command line is `/opt/validator-ref/cli.mjs`: a small readable program that exposes the library as a command so that one invocation has a standard output, a standard error and an exit status. It computes nothing itself — every answer comes from `/opt/original/src/index.js` — and its header documents the commands, the encoding of values and the encoding of arguments in full. Read it: it is the specification of the command line you must match, and `validator-node` is the original you compare against.

## Scope

Every property the library exports from `src/index.js`, in the order it exports them: every validator (`isEmail`, `isURL`, `isFQDN`, `isIP`, `isIPRange`, `isDate`, `isTime`, `isISO8601`, `isRFC3339`, `isMobilePhone`, `isPostalCode`, `isPassportNumber`, `isLicensePlate`, `isCreditCard`, `isIBAN`, `isBIC`, `isAbaRouting`, `isTaxID`, `isIdentityCard`, `isVAT`, `isUUID`, `isULID`, `isJWT`, `isJSON`, `isDecimal`, `isFloat`, `isInt`, `isNumeric`, `isDivisibleBy`, `isAlpha`, `isAlphanumeric`, `isCurrency`, `isHexColor`, `isRgbColor`, `isHSL`, `isMACAddress`, `isLatLong`, `isHash`, `isStrongPassword`, `isBase32`, `isBase58`, `isBase64`, `isDataURI`, `isMagnetURI`, `isMailtoURI`, `isMimeType`, `isISO6346`, `isISO6391`, `isISO15924`, `isISO31661Alpha2`, `isISO31661Alpha3`, `isISO31661Numeric`, `isISO4217`, `isISBN`, `isISSN`, `isISIN`, `isISRC`, `isEAN`, `isIMEI`, `isLuhnNumber`, `isBtcAddress`, `isEthereumAddress`, `isSemVer`, `isSlug`, `isLocale`, `isMongoId`, `isMD5`, `isPort`, `isEmpty`, `isLength`, `isByteLength`, `isAfter`, `isBefore`, `isIn`, `isWhitelisted`, `isAscii`, `isFullWidth`, `isHalfWidth`, `isVariableWidth`, `isMultibyte`, `isSurrogatePair`, `isLowercase`, `isUppercase`, `isHexadecimal`, `isOctal`, `isBoolean`, `equals`, `contains`, `matches`, and the rest), every sanitizer and converter (`normalizeEmail`, `trim`, `ltrim`, `rtrim`, `blacklist`, `whitelist`, `escape`, `unescape`, `stripLow`, `toBoolean`, `toDate`, `toFloat`, `toInt`), every option of each of them with its default, every locale of the ones that take a locale, the exported locale lists (`isAlphaLocales`, `isAlphanumericLocales`, `isFloatLocales`, `isMobilePhoneLocales`, `isPostalCodeLocales`, `passportNumberLocales`, `ibanLocales`), `version` and `toString`.

Not graded: speed and memory; the names and shapes of your Go API; inputs that are not valid UTF-8 or that contain unpaired surrogates; and one corner of the regular expression dialect, the `v` flag with its set notation and the properties of strings it adds. A pattern that names a property of strings such as `\p{RGI_Emoji}` under the `u` flag is graded: the dialect does not accept it there, so the answer is the message named in the regular expression item below.

Deliver a library package (or packages) exposing the validators and sanitizers with their options, documented for Go users, and `./cmd/validator` as a thin command over it.

## Behaviour contract

For every argument list and standard input, the command built from `./cmd/validator` (for example with `go build -o /tmp/validator ./cmd/validator`) has a standard output, a standard error and an exit status that equal `validator-node`'s byte for byte. That covers the whole of the original's observable behaviour behind the command:

- the `script`, `call`, `get`, `list`, `version` and `help` commands, their usage errors, their exit statuses and the usage text, exactly as `/opt/validator-ref/cli.mjs` defines them;
- the result of every function for every input and every option object, including the option defaults that apply when an option is absent, `undefined` or of the wrong type, and including what the library does when an option object is not an object at all;
- the name and the message of every value the library throws, character for character, including the punctuation (`Expected a string but received a number`, `Invalid locale 'xx-XX'`, and the rest), and which function throws rather than returning `false`;
- the values the library hands back that are not booleans: the sanitized strings, the numbers, the dates, the locale lists and their order.

Because the library is JavaScript, its answers depend on JavaScript's own semantics, and those are part of the specification. Among them:

- number to string: `String(n)` for integers, fractions and exponents (`1e21`, `1e-7`, `-0`, `0.1+0.2`, 17 significant digits, `NaN`, `Infinity`), and `Number`, `parseInt` and `parseFloat` coercion of strings with whitespace, signs, leading zeroes, `0x`/`0b`/`0o` prefixes, underscores, partial numbers and the empty string;
- strings as UTF-16: `length`, indexing, `charCodeAt`, `codePointAt`, slicing in the middle of an astral character, and the `u` flag's effect on a regular expression;
- `toUpperCase` and `toLowerCase` over the whole of Unicode, including the mappings that change length and the final sigma, and the case insensitivity of a regular expression with `i`;
- `new Date(string)` parsing (the ISO 8601 grammar and the legacy formats, `Invalid Date`, the time zone rules) and `toISOString`, `getTime`, `getUTCFullYear` and friends;
- the regular expression dialect: lookahead and lookbehind, back references, greedy and lazy repetition and its backtracking, `\b`, `\d`, `\w`, `\s` and their negations, `.` with and without `s`, character class and escape semantics, anchors with `m`, `lastIndex` with `g`, captures and their `undefined` holes, `String.prototype.replace` with `$1`, `split` with a pattern, the exact behaviour of `test`, `match` and `exec`, and the message of every pattern and every flag it rejects;
- the Unicode property escapes of that dialect, `\p{…}` and `\P{…}` under the `u` flag, in full: every name the dialect accepts and no other, in the spelling it accepts it (the binary properties and their aliases, the general categories as a lone name and after `General_Category=` or `gc=`, and the scripts and script extensions after `Script=`, `sc=`, `Script_Extensions=` or `scx=`), the code points each of them matches, and the message for a name the dialect does not know. A pattern of the caller's reaches the library through `matches`, through the `ignore` option of `isAlpha` and `isAlphanumeric`, and through the host lists of `isURL`. These are not the tables of the Go standard library's `unicode` package: that package has no table for script extensions at all, none for most of the binary properties, and the tables it does have are of a different version of the standard;
- the order in which the properties of an object are enumerated, which is the order the command prints them in, and the order and content of the exported arrays;
- the evaluation order of the library's own code, which decides which error is raised first when several are possible.

Not graded: anything the reference command cannot show, and the behaviour of the library on values the command cannot encode.

## Repository

- Remove the JavaScript: `src/`, `test/`, `build-browser.js`, `package.json`, `bower.json`, `.babelrc`, `.eslintrc.json`, `.nycrc`, `jsconfig.json` and the npm and CodeQL workflows. Keep `LICENSE` byte for byte; keep `CHANGELOG.md`, `CONTRIBUTING.md` and `SECURITY.md`.
- Port the library's test suite to Go tests asserting the same facts for every function in the scope, keeping the original suite's inputs where they apply; `go test ./...` passes offline.
- A GitHub Actions workflow builds, vets and tests the module with Go; the `README.md` documents the Go packages and the command, with no npm, browser bundle or JavaScript usage left in it.
- Keep the copyright and licence notice of the library on the Go code ported from it.
- Write idiomatic gofmt-formatted Go: errors returned as values, exported names documented, no debug output, commented-out code, TODOs or stubs.

## Constraints

Compute every answer in Go with the standard library. Do not run, wrap, embed or translate Node, the original JavaScript or `validator-node` from the delivered code, and do not record or special-case outputs of the original. Data tables are not recorded outputs: the locale patterns, the country and currency code lists, the card patterns, and the Unicode character database tables the property escapes rest on — the code points each property name matches — are expected as tables, and you may read them out of the runtime while you work, exactly as the original reads them from its own. What you must not ship is a table of particular input strings or of answers recorded from the original. There is no network: Go builds with `GOPROXY=off`.

Read the original code and these requirements before changing anything, and work offline with the provided toolchain and the original. Build and test while you work, comparing with `validator-node`, and again after your last significant change, fixing failures at their cause instead of deleting, skipping or loosening tests or hard-coding results. Do not search for grading or solution material outside the repository, take no destructive action beyond the migration itself, and end with an accurate report of what you changed and checked, including anything unfinished.

## Working at this size

This is a large port: about 6,100 lines of JavaScript in 114 files, which becomes several times that in Go, and most of the work is in the parts JavaScript gives you for free — its regular expressions, its numbers, its strings and its dates. You have a context budget of about one million tokens, which is enough to read every file of the original once and to write every file of the port once, but not enough to re-read or rewrite them repeatedly. Plan the package layout before you write code: put the JavaScript-level machinery (regular expressions, number and string conversion, dates, values) in packages of its own, verify each against `validator-node` as soon as it runs, and only then port the validators on top of it. Read each source file once, in full, and write each Go file once, in full. Do not summarise the original into notes and port from the notes: port from the file in front of you. Keep a short running list of what is done and what is left instead of re-deriving it, and check your work with the original rather than by re-reading your own code.

## Scoring

Independent immutable fixtures grade 19 equally weighted behaviour groups; every check in a group must pass. The behaviour score is passed groups / 19. An LLM judge also reviews your final code and your work process against instruction-following, code-quality and process criteria. Reward = 0.8 × behaviour + 0.2 × judge. A repository without a root `go.mod` and Go source, a repository that still contains JavaScript (a `.js`, `.mjs` or `.cjs` file, a `node_modules` directory, or a `package.json`, `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `bower.json`, `.babelrc`, `.eslintrc*`, `.nycrc` or `jsconfig.json` file, in any directory), a `./cmd/validator` that does not build, or a delivery whose build or command runs Node or the original program scores 0. Infrastructure failures are verifier errors (ungraded) rather than scores.
