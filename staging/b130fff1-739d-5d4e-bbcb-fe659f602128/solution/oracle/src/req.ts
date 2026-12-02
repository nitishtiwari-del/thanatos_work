// Version requirements and the match rule, following Cargo's interpretation.
//
// Only the operators the tool exercises are implemented: exact (=), greater
// (>), greater-or-equal (>=), less (<), less-or-equal (<=) and the bare caret
// default. The prerelease-admission rule is the subtle, non-obvious part: a
// version carrying a prerelease matches only when some comparator shares its
// exact major.minor.patch and itself carries a nonempty prerelease.

import { comparePre } from './identifier'
import { ParseError, Version, parseVersion } from './version'

type Op = 'exact' | 'greater' | 'greaterEq' | 'less' | 'lessEq' | 'caret'

interface Comparator {
  op: Op
  major: bigint
  minor: bigint
  patch: bigint
  pre: string
}

export interface VersionReq {
  comparators: Comparator[]
}

function parseComparator (text: string): Comparator {
  let op: Op
  let rest: string
  if (text.startsWith('>=')) {
    op = 'greaterEq'
    rest = text.slice(2)
  } else if (text.startsWith('<=')) {
    op = 'lessEq'
    rest = text.slice(2)
  } else if (text.startsWith('>')) {
    op = 'greater'
    rest = text.slice(1)
  } else if (text.startsWith('<')) {
    op = 'less'
    rest = text.slice(1)
  } else if (text.startsWith('=')) {
    op = 'exact'
    rest = text.slice(1)
  } else if (text.startsWith('^')) {
    op = 'caret'
    rest = text.slice(1)
  } else {
    op = 'caret'
    rest = text
  }
  const version = parseVersion(rest.trim())
  // Build metadata on a comparator is syntactically permitted but ignored; the
  // comparator keeps only the prerelease.
  return { op, major: version.major, minor: version.minor, patch: version.patch, pre: version.pre }
}

export function parseReq (text: string): VersionReq {
  const trimmed = text.trim()
  if (trimmed.length === 0) {
    throw new ParseError('empty version requirement')
  }
  const comparators: Comparator[] = []
  for (const piece of trimmed.split(',')) {
    comparators.push(parseComparator(piece.trim()))
  }
  return { comparators }
}

function compareBigint (a: bigint, b: bigint): number {
  if (a === b) {
    return 0
  }
  return a < b ? -1 : 1
}

function cmpCore (cmp: Comparator, ver: Version): number {
  let ordering = compareBigint(ver.major, cmp.major)
  if (ordering !== 0) {
    return ordering
  }
  ordering = compareBigint(ver.minor, cmp.minor)
  if (ordering !== 0) {
    return ordering
  }
  ordering = compareBigint(ver.patch, cmp.patch)
  if (ordering !== 0) {
    return ordering
  }
  return comparePre(ver.pre, cmp.pre)
}

function matchesCaret (cmp: Comparator, ver: Version): boolean {
  if (ver.major !== cmp.major) {
    return false
  }
  if (cmp.major > 0n) {
    return cmpCore(cmp, ver) >= 0
  }
  if (ver.minor !== cmp.minor) {
    return false
  }
  if (cmp.minor > 0n) {
    return cmpCore(cmp, ver) >= 0
  }
  if (ver.patch !== cmp.patch) {
    return false
  }
  return cmpCore(cmp, ver) >= 0
}

function matchesImpl (cmp: Comparator, ver: Version): boolean {
  switch (cmp.op) {
    case 'exact':
      return cmpCore(cmp, ver) === 0
    case 'greater':
      return cmpCore(cmp, ver) > 0
    case 'greaterEq':
      return cmpCore(cmp, ver) >= 0
    case 'less':
      return cmpCore(cmp, ver) < 0
    case 'lessEq':
      return cmpCore(cmp, ver) <= 0
    case 'caret':
      return matchesCaret(cmp, ver)
  }
}

function preIsCompatible (cmp: Comparator, ver: Version): boolean {
  return cmp.major === ver.major &&
    cmp.minor === ver.minor &&
    cmp.patch === ver.patch &&
    cmp.pre.length > 0
}

// Cargo's match rule: every comparator must match, and a prereleased version is
// admitted only when at least one comparator shares its exact major.minor.patch
// and carries a nonempty prerelease.
export function reqMatches (req: VersionReq, version: Version): boolean {
  for (const cmp of req.comparators) {
    if (!matchesImpl(cmp, version)) {
      return false
    }
  }
  if (version.pre.length === 0) {
    return true
  }
  for (const cmp of req.comparators) {
    if (preIsCompatible(cmp, version)) {
      return true
    }
  }
  return false
}
