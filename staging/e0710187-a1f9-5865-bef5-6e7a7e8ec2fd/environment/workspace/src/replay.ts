// Fold a validation scenario forward through the whole TypeScript compiler chain.
//
// The replayer applies one link at a time, in CHAIN order, carrying the prior
// link's output into the next link. The terminal state after 5.4 is the graded
// value; no single link's intermediate state is reported.

import {
  CHAIN,
  DEFINE_FIELDS_FROM,
  DECIMAL_ROUND_FROM,
  SPREAD_MERGE_FROM,
  SCALE_PLACES,
  activeAt
} from './links'

export interface Scenario {
  field: string
  // Whether the decorated class field carries an initializer in the scenario.
  // A field with no initializer is observable only through the define-fields
  // flip at the terminal link.
  hasInitializer: boolean
  // The raw numeric scale boundary a @Max-style constraint reports.
  scale: number
  // Equal-and-unequal-priority constraint names, in first-seen declaration order.
  constraints: Array<{ name: string, priority: number }>
  // Per-scenario group overrides absorbed only from the spread-merge link.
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

// Under useDefineForClassFields a field with no initializer becomes an own
// property set to undefined, so a presence check that reads own-properties sees
// it present. Before the define link the field stays absent and the presence
// check falls through to the prototype default.
function definedAt (hasInitializer: boolean, link: string): boolean {
  if (hasInitializer) {
    return true
  }
  return activeAt(DEFINE_FIELDS_FROM, link)
}

// The floor links scale-and-round with the naive float64 path; the terminal link
// rounds the true decimal expansion half-to-even. 0.35 is really 0.34999..., so
// the naive path reports 0.4 and the decimal path reports 0.3.
function roundScaleAt (value: number, link: string): number {
  if (activeAt(DECIMAL_ROUND_FROM, link)) {
    return Number(value.toFixed(SCALE_PLACES))
  }
  const factor = Math.pow(10, SCALE_PLACES)
  return Math.round(value * factor) / factor
}

// Order the constraint messages by descending priority with a STABLE sort, so
// two constraints of equal priority keep first-seen declaration order.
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

// Merge a link's group overrides into the accumulated map, stamped with the link.
// The object-spread merge is only taken from the 4.9 link, so a scenario's
// overrides cannot be absorbed at the 4.2 floor at all; the earliest link that
// can absorb them is 4.9. Each override value is replaced by the link at which it
// was first absorbed, so the terminal map records 4.9 for an override live from
// the floor, never 4.2. A port that merges at every link would stamp 4.2, which
// is the observable divergence. A key already present keeps its earliest stamp.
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
    // depends on the WHOLE chain, not on any single hop.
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

// Render the terminal error map in the engine's own key order: integer-like keys
// ascend numerically ahead of every string key, which keep first-seen insertion
// order. Building the object in this order and reading Object.keys back is how
// the source observes the engine rule; a lexical sort would reorder it.
export function terminalKeyOrder (order: string[], terminal: Record<string, FieldState>): string[] {
  const shaped: Record<string, FieldState> = {}
  for (const key of order) {
    shaped[key] = terminal[key]
  }
  return Object.keys(shaped)
}
