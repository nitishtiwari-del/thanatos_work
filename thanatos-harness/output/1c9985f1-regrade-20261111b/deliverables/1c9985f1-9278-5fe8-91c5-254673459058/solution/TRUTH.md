# validator.js 13.15.35, JavaScript to Go: the reference solution

`fix.patch` carries the repository from `validatorjs/validator.js@7a8079709cd4cb27b2a1846e6f6508d68c9d928f` to a
Go module that answers exactly as the original answers, behind the reference command line. It is a projection of
the original, not a rewrite of it: every function, option, locale table and error message is the original's, and
so is every piece of JavaScript the original leans on without saying so.

    181 files changed, 35,494 insertions, 24,663 deletions

    14,458 lines of Go added, of which
       9,818  hand-written library and command code
       3,130  data tables (the locale and code registers, the case mappings, the Unicode property sets)
       1,510  tests
    20,866 lines of test fixture (validator/testdata/upstream.json, the inputs of the JavaScript suite)
    24,663 lines deleted (src/, test/, the npm and browser tooling, the npm and CodeQL workflows)

## Deliverables and what grades them

| Id | Deliverable | Graded by |
| --- | --- | --- |
| D1 | A Go module at the root with `./cmd/validator` that builds offline and never runs Node | precondition of every group (the absent-migration gate), IF-01 |
| D2 | `isIP`, `isIPRange`, `isMACAddress`, `isLatLong`, `isEthereumAddress`, `isBtcAddress` | ip_and_network |
| D3 | `isISO8601`, `isRFC3339` and the code registers | iso8601_and_codes |
| D4 | `isHash`, `isMD5`, `isUUID`, `isULID`, `isMongoId`, `isBase32`, `isBase58`, `isBase64`, `isISRC` | hashes_and_identifiers |
| D5 | `isCreditCard`, `isIBAN`, `isBIC`, `isAbaRouting`, `isISIN`, `isEAN`, `isISBN`, `isISSN`, `isIMEI`, `isISO6346` | cards_and_banking |
| D6 | `isHexColor`, `isRgbColor`, `isHSL`, `isStrongPassword` | colors_and_strength |
| D7 | `isEmail`, `normalizeEmail`, `isMailtoURI` | email_and_normalize |
| D8 | `isURL`, `isFQDN`, `isDataURI`, `isMagnetURI` | url_and_host |
| D9 | `isInt`, `isFloat`, `isNumeric`, `isDivisibleBy`, `isPort`, `toInt`, `toFloat`, `isDecimal`, `isCurrency`, `isHexadecimal`, `isOctal`, `isLuhnNumber` | numbers_and_coercion, decimal_and_currency |
| D10 | `isDate`, `isTime`, `toDate`, `isAfter`, `isBefore` | dates_and_times |
| D11 | `isAlpha`, `isAlphanumeric` and the case and width validators | alpha_and_locales, case_width_and_unicode |
| D12 | `isLength`, `isByteLength`, `isEmpty`, `equals`, `contains`, `matches`, `isIn` and the sanitizers | length_and_matching, sanitizers_and_escapes |
| D13 | `toBoolean`, `isBoolean`, `isJSON`, `isJWT`, `isSlug`, `isLocale`, `isMimeType`, `isSemVer` | booleans_json_and_jwt |
| D14 | `isMobilePhone`, `isPostalCode`, `isPassportNumber`, `isLicensePlate`, `isIdentityCard`, `isTaxID`, `isVAT` | phones_and_postal, identity_cards, tax_and_vat |
| D15 | The command line, the exported lists, `version`, `toString`, the raised errors | library_surface |
| D16 | Library package behind a thin command, the whole surface ported | IF-02, IF-03, IF-05 |
| D17 | Go tests, Go workflow and README, JavaScript removed, licence notice kept | the leftover-JavaScript gate (any `.js`/`.mjs`/`.cjs`, npm or tool manifest, `node_modules` scores 0), IF-01, IF-04, CQ-06, CQ-07 |
| D18 | Idiomatic Go: returned errors, cohesive packages, gofmt, documented exports, no leftovers | CQ-01, CQ-02, CQ-03, CQ-04, CQ-05 |

## What the delivery is

| Path | Contents |
| --- | --- |
| `validator/` | the validators, sanitizers and converters, their options and locale tables, and the exported locale lists, registered in the order the original exports them |
| `jsre/` | the regular expression dialect: a backtracking engine over UTF-16 code units with look-around, back references, the `u` flag, the dialect's case folding, its Unicode property escapes and its error messages |
| `jsstr/` | strings as UTF-16 code units, the Unicode case mappings, and number to string and string to number conversion |
| `jsval/` | the values the library passes around, the date grammar (standard and legacy) with `toISOString`, JSON, and the `merge` helper |
| `cmd/validator/` | the command: it decodes arguments, calls the library and encodes results, and computes nothing itself |
| `README.md`, `.github/workflows/ci.yml` | Go documentation and a Go workflow; the npm, browser and CodeQL ones are gone |
| `LICENSE` | byte for byte as it was; `CHANGELOG.md`, `CONTRIBUTING.md` and `SECURITY.md` kept |

`src/`, `test/`, `build-browser.js`, `package.json`, `bower.json`, `.babelrc`, `.eslintrc.json`, `.nycrc` and
`jsconfig.json` are removed. No JavaScript is left, and nothing in the delivery runs Node.

## Why the port is large

About 6,100 lines of JavaScript become about 10,000 lines of Go because most of what the original relies on is
given to it by its runtime and has to be built here. The parts that are not a translation of a `.js` file:

- **The regular expression dialect** (`jsre`, ~1,900 lines plus 2,100 of generated tables). The standard
  library's regular expressions are a different language: no look-around, no back references, matching over
  UTF-8 bytes, different case folding, no property escapes. Every pattern in the library, and every pattern a
  caller hands to `matches` or to the `ignore` option of `isAlpha`, is read and matched here instead, down to
  the text of each pattern the dialect rejects (`Nothing to repeat`, `Incomplete quantifier`,
  `Invalid quantifier`, `Lone quantifier brackets`, `Invalid property name in character class`, …).
- **The Unicode property escapes** (`jsre/ucdtable.go`, generated; `jsre/ucd.go`). 1,682 names in 363 sets:
  every binary property and alias, the general categories as a lone name and after `General_Category=` or
  `gc=`, and the scripts and script extensions after `Script=`, `sc=`, `Script_Extensions=` or `scx=`. The Go
  standard library has no script-extension table at all, lacks most of the binary properties (`Alphabetic`,
  `Cased`, the `Changes_When_…` family, the `Emoji` family, `Grapheme_Base`, `ID_Start`, …) and the tables it
  does have are of an older version of the standard, so a port that reaches for `unicode.Scripts` is wrong on
  every script added since, on every script extension and on most binary properties. The sets here were swept
  out of the runtime itself, one code point at a time.
- **Numbers** (`jsstr/number.go`). `String(n)` with its exponent thresholds (`1e21`, `1e-7`), its shortest
  round-trip digits, `-0`, `NaN` and `Infinity`; and `Number`, `parseInt` and `parseFloat` over whitespace,
  signs, `0x`/`0b`/`0o`, partial numbers and the empty string.
- **Strings** (`jsstr/string.go`, `jsstr/case.go`, `jsstr/casetable.go`). Length, indexing and slicing counted
  in UTF-16 code units, and `toUpperCase`/`toLowerCase` over the whole of Unicode, including the mappings that
  change length and the final sigma.
- **Dates** (`jsval/dateparse.go`, `jsval/date.go`). The standard grammar and the legacy one the runtime also
  accepts (month names, day names, zone names and abbreviations, offsets of at most four digits, parenthesised
  comments), the clipping of the time value, and `toISOString` with expanded years.
- **Values** (`jsval/value.go`). The difference between an option that is absent, `undefined`, `null` or of the
  wrong type; `merge`; truthiness; the coercions; and the property order an object reports, which is the order
  the command prints.

## The behaviour the fixtures grade

19 groups of 170 cases each, 3,230 in all, recorded from `/opt/validator-ref/cli.mjs` over
`/opt/original/src/index.js` on Node 22.23 when the verifier image was built. A case is one invocation of the
command — usually a `script` run of seven to fifteen operations — and it matches only when the delivery's standard
output, standard error and exit status are equal byte for byte. A group passes only when all 170 of its cases
match, so the behaviour score is the number of whole groups that agree, out of 19.

Each group covers its own feature area (electronic mail and normalization, locators and hosts, network
addresses, numbers, decimals and currency, dates and times, the standard's notation and the code registers,
letters per locale, case and width, length and comparison, the sanitizers, booleans and tokens, hashes and
identifiers, cards and banking, telephone and postal codes, identity cards, taxpayer numbers, colours and
password strength, and the library's own surface). The groups are of two kinds.

- **One core group** — `ip_and_network` — grades those validators on inputs of their own kind, with each
  documented option of the documented type or left out so that its default applies, alone, after the string
  sanitizers (`trim`, `ltrim`, `rtrim`, `escape`, `unescape`, `stripLow`, and `blacklist`/`whitelist` over plain
  character sets) and on inputs joined out of two of their own. It carries none of the cross-cutting pools
  below. A careful port of the original gets it right.
- **Eighteen deep groups** also carry the cross-cutting cases: numbers, Unicode, option defaults and option
  objects of the wrong type, the error texts, and the property escapes of the dialect, which reach the library
  through `matches`, through the `ignore` option of `isAlpha` and `isAlphanumeric`, and through a chain step
  that is one of those. Over half of every deep group's operations are structurally composed — chains of
  sanitizers feeding validators, options nesting arrays and patterns — rather than a single flat call.

## Licence and copyright notices

`fix.patch` adds 37 copyright lines, one on each of 37 Go files, and all of them read
`// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>`. Chris O'Hara is the holder named in the source
repository's own `LICENSE` at the base commit, and the patch leaves that file unchanged. These lines keep the source
repository's MIT notice on code derived from it, as `instruction.md` requires ("Keep the copyright and licence notice
of the library on the Go code ported from it") and as the judge criterion "Licence notice kept" checks. They claim no
third-party copyright. The static QC-19 check compares holders only with the repository owner and name
(`validatorjs`, `validator.js`), so it reports them as unattributable.

## Out of scope

Stated in `instruction.md` and not graded: speed and memory; the shape of the Go API; input that is not valid
UTF-8 or that holds unpaired surrogates; the behaviour of `isIP` and `isEmail` on arguments that are neither
strings nor the documented option objects, beyond the error raised; and two corners of the dialect — the `v`
flag with its set notation, and the properties of strings it adds (`\p{RGI_Emoji}` and its companions). The
delivery rejects the `v` flag as the dialect rejects an unknown one, and the corpus never uses it.

## Checks

    gofmt -l .        clean
    go vet ./...      clean
    go build ./...    clean, standard library only, GOPROXY=off
    go test ./...     all packages pass offline
    3,230 of 3,230 corpus cases match the reference command line, all 19 groups
