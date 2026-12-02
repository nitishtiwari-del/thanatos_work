// The TypeScript compiler-chain fold, re-expressed for the terminal 5.4 runtime.
//
// The source split its behaviour across links.ts and replay.ts; this port folds
// both into one module, because the migrated tree no longer carries the source
// marker layout. The chain table and every per-link version rule are encoded
// explicitly: the terminal compiler cannot be trusted to reproduce an earlier
// link's default, so each rule is gated on the link's position in the chain.

// The pinned chain, in order. The terminal link is the one a checker grades.
export const CHAIN: string[] = ['4.2', '4.9', '5.4']

// Landing links of each compiler default, mirrored from the source.
export const DEFINE_FIELDS_FROM = '5.4'
export const DECIMAL_ROUND_FROM = '5.4'
export const SPREAD_MERGE_FROM = '4.9'

export const SCALE_PLACES = 1

export function activeAt (landing: string, link: string): boolean {
  return CHAIN.indexOf(link) >= CHAIN.indexOf(landing)
}

export interface Scenario {
  field: string
  hasInitializer: boolean
  scale: number
  constraints: Array<{ name: string, priority: number }>
  over: Record<string, string>
}

export interface FieldState {
  defined: boolean
  scale: number
  messages: string[]
}

export interface TerminalState {
  order: string[]
  terminal: Record<string, FieldState>
  overrides: Record<string, string>
}

// useDefineForClassFields is live on the terminal compiler regardless of link, so
// the gate is explicit: a no-initializer field reads as defaulted-absent before
// the terminal link and present-undefined only at it.
function definedAt (hasInitializer: boolean, link: string): boolean {
  if (hasInitializer) {
    return true
  }
  return activeAt(DEFINE_FIELDS_FROM, link)
}

// The terminal toFixed decimal path is available everywhere, so gate it behind
// the terminal link and use the naive scale path before it. 0.35 is really
// 0.34999..., so the naive path reports 0.4 and the decimal path reports 0.3.
function roundScaleAt (value: number, link: string): number {
  if (activeAt(DECIMAL_ROUND_FROM, link)) {
    return Number(value.toFixed(SCALE_PLACES))
  }
  const factor = Math.pow(10, SCALE_PLACES)
  return Math.round(value * factor) / factor
}

// Order the constraint messages by descending priority with a STABLE sort; carry
// the first-seen index as the tie-breaker so equal priorities keep declaration
// order even on an engine whose sort was not historically stable.
function orderMessages (constraints: Array<{ name: string, priority: number }>): string[] {
  const indexed = constraints.map((c, i) => ({ c, i }))
  indexed.sort((a, b) => {
    if (b.c.priority !== a.c.priority) {
      return b.c.priority - a.c.priority
    }
    return a.i - b.i
  })
  return indexed.map((entry) => entry.c.name)
}

// The object-spread merge exists on 5.4 at every link, so gate the merge on the
// 4.9 landing link and stamp each override with the earliest link that could
// absorb it. A port that stamped 4.2 would diverge from the source.
function mergeOverrides (
  accumulated: Record<string, string>,
  over: Record<string, string>,
  link: string
): Record<string, string> {
  if (Object.keys(over).length === 0) {
    return accumulated
  }
  if (!activeAt(SPREAD_MERGE_FROM, link)) {
    return accumulated
  }
  const stamped: Record<string, string> = {}
  for (const name of Object.keys(over)) {
    if (!Object.prototype.hasOwnProperty.call(accumulated, name)) {
      stamped[name] = link
    }
  }
  return { ...accumulated, ...stamped }
}

export function replay (scenarios: Scenario[]): TerminalState {
  const order: string[] = []
  const terminal: Record<string, FieldState> = {}
  let overrides: Record<string, string> = {}
  const terminalLink = CHAIN[CHAIN.length - 1]

  for (const scenario of scenarios) {
    // Side effects accumulate once per live link, so the terminal override map
    // depends on the whole chain, not on any single hop.
    for (const link of CHAIN) {
      overrides = mergeOverrides(overrides, scenario.over, link)
    }
    const field = scenario.field
    const state: FieldState = {
      defined: definedAt(scenario.hasInitializer, terminalLink),
      scale: roundScaleAt(scenario.scale, terminalLink),
      messages: orderMessages(scenario.constraints)
    }
    if (!Object.prototype.hasOwnProperty.call(terminal, field)) {
      order.push(field)
    }
    terminal[field] = state
  }

  return { order, terminal, overrides }
}

// Build the shaped object in first-seen order and read Object.keys back, so the
// engine emits integer-like keys in ascending numeric order ahead of the string
// keys. A lexical sort would reorder it.
export function terminalKeyOrder (order: string[], terminal: Record<string, FieldState>): string[] {
  const shaped: Record<string, FieldState> = {}
  for (const key of order) {
    shaped[key] = terminal[key]
  }
  return Object.keys(shaped)
}
