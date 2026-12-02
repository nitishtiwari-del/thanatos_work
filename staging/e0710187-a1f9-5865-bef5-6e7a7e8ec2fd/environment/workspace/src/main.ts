// Command line front door for tschain.
//
// It reads a validation-scenario stream (one JSON object per non-blank line),
// folds each scenario forward through the whole pinned TypeScript compiler chain,
// and prints one terminal line per surviving field followed by a final
// accumulated-state line. The terminal field line is the field, a space, and the
// compact-JSON terminal state.
//
// Exit contract:
//     0  the stream replayed
//     2  usage error (unknown flag, unknown subcommand)
//     3  a scenario line is not a JSON object; stderr names the one-based line
//     4  input path could not be read
//     5  a migration step named with --apply is out of chain order; stderr names it

import * as fs from 'fs'

import { CHAIN } from './links'
import { Scenario, replay, terminalKeyOrder } from './replay'

interface Options {
  apply: string[]
  format: string
  command: string
  paths: string[]
}

const REQUIRED_FIELDS = ['field', 'scale', 'constraints']

function parseArgs (argv: string[]): Options {
  const opts: Options = { apply: [], format: 'line', command: '', paths: [] }
  let index = 0
  while (index < argv.length) {
    const token = argv[index]
    if (token === '--apply') {
      index += 1
      if (index >= argv.length) {
        process.exit(2)
      }
      opts.apply.push(argv[index])
    } else if (token === '--format') {
      index += 1
      if (index >= argv.length || (argv[index] !== 'line' && argv[index] !== 'json')) {
        process.exit(2)
      }
      opts.format = argv[index]
    } else if (token.indexOf('-') === 0) {
      process.exit(2)
    } else if (opts.command === '') {
      opts.command = token
    } else {
      opts.paths.push(token)
    }
    index += 1
  }
  if (opts.command !== 'replay' && opts.command !== 'links') {
    process.exit(2)
  }
  return opts
}

// A step applied with --apply must name links in CHAIN order. The chain is folded
// forward; naming 5.4 before 4.9 is a step applied out of order, exit 5.
function checkOrder (applied: string[]): string | null {
  let seen = -1
  for (const link of applied) {
    const position = CHAIN.indexOf(link)
    if (position === -1 || position <= seen) {
      return link
    }
    seen = position
  }
  return null
}

function readInput (paths: string[]): string {
  if (paths.length > 0) {
    const chunks: string[] = []
    for (const path of paths) {
      try {
        chunks.push(fs.readFileSync(path, 'utf8'))
      } catch (err) {
        process.stderr.write('tschain: cannot read ' + path + '\n')
        process.exit(4)
      }
    }
    return chunks.join('')
  }
  try {
    return fs.readFileSync(0, 'utf8')
  } catch (err) {
    return ''
  }
}

function parseScenarios (payload: string): Scenario[] {
  const scenarios: Scenario[] = []
  const lines = payload.split('\n')
  for (let offset = 0; offset < lines.length; offset += 1) {
    const raw = lines[offset]
    if (raw.trim().length === 0) {
      continue
    }
    let decoded: unknown
    try {
      decoded = JSON.parse(raw)
    } catch (err) {
      process.stderr.write(
        'tschain: malformed scenario at line ' + (offset + 1) + ': scenario line is not valid json\n'
      )
      process.exit(3)
    }
    if (decoded === null || typeof decoded !== 'object' || Array.isArray(decoded)) {
      process.stderr.write(
        'tschain: malformed scenario at line ' + (offset + 1) + ': scenario line is not an object\n'
      )
      process.exit(3)
    }
    const record = decoded as Record<string, unknown>
    for (const field of REQUIRED_FIELDS) {
      if (!Object.prototype.hasOwnProperty.call(record, field)) {
        process.stderr.write(
          'tschain: malformed scenario at line ' + (offset + 1) + ': missing field ' + field + '\n'
        )
        process.exit(3)
      }
    }
    const rawConstraints = Array.isArray(record.constraints) ? record.constraints : []
    const constraints = rawConstraints.map((entry) => {
      const c = entry as Record<string, unknown>
      return {
        name: String(c.name === undefined ? '' : c.name),
        priority: Number(c.priority === undefined ? 0 : c.priority)
      }
    })
    const rawOver = record.over !== null && typeof record.over === 'object' && !Array.isArray(record.over)
      ? (record.over as Record<string, unknown>)
      : {}
    const over: Record<string, string> = {}
    for (const name of Object.keys(rawOver)) {
      over[name] = String(rawOver[name])
    }
    scenarios.push({
      field: String(record.field),
      hasInitializer: record.hasInitializer === true,
      scale: Number(record.scale),
      constraints,
      over
    })
  }
  return scenarios
}

function fixedScale (value: number): string {
  // Render the scale to one decimal place so a whole value keeps its trailing
  // ".0", matching the source's fixed-point contract.
  return value.toFixed(1)
}

function stateLine (field: string, state: { defined: boolean, scale: number, messages: string[] }): string {
  const body = '{"defined":' + String(state.defined) +
    ',"scale":' + fixedScale(state.scale) +
    ',"messages":' + JSON.stringify(state.messages) + '}'
  return field + ' ' + body
}

function sortedJSON (obj: Record<string, string>): string {
  const keys = Object.keys(obj).sort()
  const parts = keys.map((k) => JSON.stringify(k) + ':' + JSON.stringify(obj[k]))
  return '{' + parts.join(',') + '}'
}

function render (state: { order: string[], terminal: Record<string, { defined: boolean, scale: number, messages: string[] }>, overrides: Record<string, string> }, fmt: string): string {
  const keyOrder = terminalKeyOrder(state.order, state.terminal)
  if (fmt === 'json') {
    const shaped: string[] = []
    for (const key of keyOrder) {
      const st = state.terminal[key]
      shaped.push(JSON.stringify(key) + ':{"defined":' + String(st.defined) +
        ',"scale":' + fixedScale(st.scale) +
        ',"messages":' + JSON.stringify(st.messages) + '}')
    }
    return '{"terminal":{' + shaped.join(',') + '},"overrides":' + sortedJSON(state.overrides) + '}'
  }
  const lines: string[] = []
  for (const key of keyOrder) {
    lines.push(stateLine(key, state.terminal[key]))
  }
  lines.push('overrides=' + sortedJSON(state.overrides))
  return lines.join('\n')
}

function main (): void {
  const argv = process.argv.slice(2)
  const opts = parseArgs(argv)

  if (opts.command === 'links') {
    process.stdout.write(CHAIN.join('\n') + '\n')
    return
  }

  const bad = checkOrder(opts.apply)
  if (bad !== null) {
    process.stderr.write('tschain: migration step out of order at link ' + bad + '\n')
    process.exit(5)
  }

  const payload = readInput(opts.paths)
  const scenarios = parseScenarios(payload)
  const state = replay(scenarios)
  const text = render(state, opts.format)
  process.stdout.write(text.length > 0 ? text + '\n' : '')
}

main()
