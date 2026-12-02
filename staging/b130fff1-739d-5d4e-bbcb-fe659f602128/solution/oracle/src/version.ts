// The Version value, its parser, and the precedence comparison.
//
// Major, minor and patch are bigint, so the whole unsigned 64-bit range round
// trips through a parse and a render. Build metadata is parsed and preserved
// for display but is IGNORED by precedence: two versions differing only in
// build metadata compare equal.

import { comparePre } from './identifier'

export class ParseError extends Error {}

export interface Version {
  major: bigint
  minor: bigint
  patch: bigint
  pre: string
  build: string
}

const U64_MAX = (1n << 64n) - 1n

function fail (reason: string): never {
  throw new ParseError(reason)
}

function isAllDigits (text: string): boolean {
  if (text.length === 0) {
    return false
  }
  for (let i = 0; i < text.length; i += 1) {
    const code = text.charCodeAt(i)
    if (code < 0x30 || code > 0x39) {
      return false
    }
  }
  return true
}

function isAlphanumericOrHyphen (text: string): boolean {
  for (let i = 0; i < text.length; i += 1) {
    const code = text.charCodeAt(i)
    const digit = code >= 0x30 && code <= 0x39
    const upper = code >= 0x41 && code <= 0x5a
    const lower = code >= 0x61 && code <= 0x7a
    const hyphen = code === 0x2d
    if (!(digit || upper || lower || hyphen)) {
      return false
    }
  }
  return true
}

// Parse a u64 numeric component as bigint, rejecting a leading zero, empty
// input and anything beyond u64::MAX.
function parseNumeric (text: string, field: string): bigint {
  if (text.length === 0) {
    fail('empty ' + field + ' version number')
  }
  if (!isAllDigits(text)) {
    fail('unexpected character in ' + field + ' version number')
  }
  if (text.length > 1 && text.startsWith('0')) {
    fail('invalid leading zero in ' + field + ' version number')
  }
  const value = BigInt(text)
  if (value > U64_MAX) {
    fail('value of ' + field + ' version number exceeds u64::MAX')
  }
  return value
}

function validatePre (text: string): void {
  for (const segment of text.split('.')) {
    if (segment.length === 0) {
      fail('empty identifier segment in pre-release identifier')
    }
    if (!isAlphanumericOrHyphen(segment)) {
      fail('unexpected character in pre-release identifier')
    }
    if (isAllDigits(segment) && segment.length > 1 && segment.startsWith('0')) {
      fail('invalid leading zero in pre-release identifier')
    }
  }
}

function validateBuild (text: string): void {
  for (const segment of text.split('.')) {
    if (segment.length === 0) {
      fail('empty identifier segment in build metadata')
    }
    if (!isAlphanumericOrHyphen(segment)) {
      fail('unexpected character in build metadata')
    }
  }
}

export function parseVersion (text: string): Version {
  if (text.length === 0) {
    fail('empty string, expected a semver version')
  }
  const plus = text.indexOf('+')
  let rest = text
  let build = ''
  if (plus !== -1) {
    rest = text.slice(0, plus)
    build = text.slice(plus + 1)
    if (build.length === 0) {
      fail('empty identifier segment in build metadata')
    }
  }
  const hyphen = rest.indexOf('-')
  let core = rest
  let pre = ''
  if (hyphen !== -1) {
    core = rest.slice(0, hyphen)
    pre = rest.slice(hyphen + 1)
    if (pre.length === 0) {
      fail('empty identifier segment in pre-release identifier')
    }
  }
  const numbers = core.split('.')
  if (numbers.length < 2) {
    fail('unexpected end of input while parsing minor version number')
  }
  if (numbers.length < 3) {
    fail('unexpected end of input while parsing patch version number')
  }
  if (numbers.length > 3) {
    fail('unexpected character after patch version number')
  }
  const major = parseNumeric(numbers[0], 'major')
  const minor = parseNumeric(numbers[1], 'minor')
  const patch = parseNumeric(numbers[2], 'patch')
  if (pre.length > 0) {
    validatePre(pre)
  }
  if (build.length > 0) {
    validateBuild(build)
  }
  return { major, minor, patch, pre, build }
}

// Render the canonical string with bigint components, so no Number round trip
// can lose precision on a large value.
export function renderVersion (version: Version): string {
  let out = version.major.toString() + '.' + version.minor.toString() + '.' + version.patch.toString()
  if (version.pre.length > 0) {
    out += '-' + version.pre
  }
  if (version.build.length > 0) {
    out += '+' + version.build
  }
  return out
}

function compareBigint (a: bigint, b: bigint): number {
  if (a === b) {
    return 0
  }
  return a < b ? -1 : 1
}

// SemVer precedence: compare the numbers, then the prerelease. Build metadata
// plays no part, so two versions differing only in build metadata are Equal.
export function cmpPrecedence (a: Version, b: Version): number {
  let ordering = compareBigint(a.major, b.major)
  if (ordering !== 0) {
    return ordering
  }
  ordering = compareBigint(a.minor, b.minor)
  if (ordering !== 0) {
    return ordering
  }
  ordering = compareBigint(a.patch, b.patch)
  if (ordering !== 0) {
    return ordering
  }
  return comparePre(a.pre, b.pre)
}
