// Dot-separated prerelease and build-metadata identifiers and their SemVer
// total order. The numeric-versus-alphanumeric rule here is the observable
// contract of every comparison the tool emits, not an implementation detail.

// A segment made only of ASCII digits is numeric; anything containing a letter
// or a hyphen is alphanumeric. The distinction drives the ordering: a numeric
// segment is always less than an alphanumeric one, numeric segments compare by
// bigint value, alphanumeric segments compare by raw code unit.
type Segment =
  | { kind: 'numeric'; value: bigint }
  | { kind: 'alpha'; value: string }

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

function parseSegment (text: string): Segment {
  if (isAllDigits(text)) {
    // The parser rejects a leading zero before a segment is ever built, so a
    // BigInt of the digits is total here.
    return { kind: 'numeric', value: BigInt(text) }
  }
  return { kind: 'alpha', value: text }
}

// Compare two strings by raw UTF-16 code unit, matching Rust's byte comparison
// for the ASCII-only identifier alphabet.
function compareCodeUnits (a: string, b: string): number {
  const len = Math.min(a.length, b.length)
  for (let i = 0; i < len; i += 1) {
    const x = a.charCodeAt(i)
    const y = b.charCodeAt(i)
    if (x !== y) {
      return x < y ? -1 : 1
    }
  }
  if (a.length === b.length) {
    return 0
  }
  return a.length < b.length ? -1 : 1
}

function compareSegment (a: Segment, b: Segment): number {
  if (a.kind === 'numeric' && b.kind === 'numeric') {
    if (a.value === b.value) {
      return 0
    }
    return a.value < b.value ? -1 : 1
  }
  if (a.kind === 'alpha' && b.kind === 'alpha') {
    return compareCodeUnits(a.value, b.value)
  }
  // Any numeric identifier is always less than any non-numeric one.
  return a.kind === 'numeric' ? -1 : 1
}

// Compare two prerelease strings under the SemVer rule. An empty prerelease is
// the ordinary release and is GREATER than any nonempty prerelease. Otherwise
// the dot-separated segments compare left to right, and a prefix is less than
// the longer string it prefixes.
export function comparePre (a: string, b: string): number {
  const aEmpty = a.length === 0
  const bEmpty = b.length === 0
  if (aEmpty && bEmpty) {
    return 0
  }
  if (aEmpty) {
    return 1
  }
  if (bEmpty) {
    return -1
  }
  const left = a.split('.')
  const right = b.split('.')
  const len = Math.min(left.length, right.length)
  for (let i = 0; i < len; i += 1) {
    const ordering = compareSegment(parseSegment(left[i]), parseSegment(right[i]))
    if (ordering !== 0) {
      return ordering
    }
  }
  if (left.length === right.length) {
    return 0
  }
  // A shorter prerelease is less than a longer one that extends it.
  return left.length < right.length ? -1 : 1
}
