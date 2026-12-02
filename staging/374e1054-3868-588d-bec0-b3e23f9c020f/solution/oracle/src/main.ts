// Command line front door for gotchain, ported onto the Node 20 terminal link.
// The behaviour, authority, resolved order, backoff, ledger line and exit
// contract are pinned to the source contract.
//
// Exit contract:
//     0  the stream replayed (a deprecated option warns on stderr, still exits 0)
//     2  usage error (unknown flag, unknown subcommand) or a malformed plan line
//     3  a plan requests an option REMOVED at the terminal link; stderr names it
//     4  input path could not be read

import * as fs from 'fs'

import { observe, Observable, CHAIN_LINE } from './app'

interface Options {
  format: string
  command: string
  paths: string[]
}

function parseArgs (argv: string[]): Options {
  const opts: Options = { format: 'line', command: '', paths: [] }
  let index = 0
  while (index < argv.length) {
    const token = argv[index]
    if (token === '--format') {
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
  if (opts.command !== 'replay' && opts.command !== 'chain') {
    process.exit(2)
  }
  return opts
}

function readInput (paths: string[]): string {
  if (paths.length > 0) {
    const chunks: string[] = []
    for (const path of paths) {
      try {
        chunks.push(fs.readFileSync(path, 'utf8'))
      } catch (err) {
        process.stderr.write('gotchain: cannot read ' + path + '\n')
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

function parsePlans (payload: string): Array<Record<string, unknown>> {
  const plans: Array<Record<string, unknown>> = []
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
        'gotchain: malformed plan at line ' + (offset + 1) + ': plan line is not valid json\n'
      )
      process.exit(2)
    }
    if (decoded === null || typeof decoded !== 'object' || Array.isArray(decoded)) {
      process.stderr.write(
        'gotchain: malformed plan at line ' + (offset + 1) + ': plan line is not an object\n'
      )
      process.exit(2)
    }
    plans.push(decoded as Record<string, unknown>)
  }
  return plans
}

function renderLine (obs: Observable): string {
  const headerText = (obs.headers as Array<[string, string]>).map((h) => h[0] + '=' + h[1]).join(',')
  return (
    'authority=' + obs.authority
    + ' resolved=' + (obs.resolved as string[]).join(',')
    + ' headers=' + headerText
    + ' backoff=' + obs.backoff
  )
}

function main (): void {
  const argv = process.argv.slice(2)
  const opts = parseArgs(argv)

  if (opts.command === 'chain') {
    process.stdout.write(CHAIN_LINE + '\n')
    return
  }

  const payload = readInput(opts.paths)
  const plans = parsePlans(payload)

  const out: string[] = []
  let lastLedger: string[] | null = null
  for (const plan of plans) {
    const obs = observe(plan)
    if (obs.removed !== undefined) {
      process.stderr.write('gotchain: option removed at terminal link: ' + obs.removed + '\n')
      process.exit(3)
    }
    for (const dep of (obs.deprecations as string[])) {
      process.stderr.write('gotchain: deprecated option honoured: ' + dep + '\n')
    }
    if (opts.format === 'json') {
      out.push(JSON.stringify({
        authority: obs.authority,
        resolved: obs.resolved,
        headers: obs.headers,
        backoff: obs.backoff
      }))
    } else {
      out.push(renderLine(obs))
    }
    lastLedger = obs.ledger as string[]
  }

  const ledgerText = lastLedger === null ? 'none' : lastLedger.join('|')
  out.push('ledger=' + ledgerText)
  process.stdout.write(out.length > 0 ? out.join('\n') + '\n' : '')
}

main()
