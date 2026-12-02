#!/usr/bin/env node
'use strict'

// Command line front door for pinolog.
//
// Exit contract:
//     0  success
//     2  usage error (unknown flag, bad --redact, unknown level name)
//     3  malformed record; stderr names the one-based line number
//     4  input path could not be read

const fs = require('fs')
const { levelValue } = require('../lib/levels')
const { shape } = require('../lib/record')

const USAGE = 'pinolog [--bind K=V]... [--redact PATH]... <emit|count> [PATH]'

function parseArgs (argv) {
  const opts = { binds: [], redact: [], command: '', path: '' }
  let i = 0
  while (i < argv.length) {
    const token = argv[i]
    if (token === '--bind') {
      i += 1
      if (i >= argv.length || argv[i].indexOf('=') === -1) {
        process.exit(2)
      }
      const eq = argv[i].indexOf('=')
      opts.binds.push([argv[i].slice(0, eq), argv[i].slice(eq + 1)])
    } else if (token === '--redact') {
      i += 1
      if (i >= argv.length) {
        process.exit(2)
      }
      opts.redact.push(argv[i])
    } else if (token.startsWith('-')) {
      process.exit(2)
    } else if (!opts.command) {
      opts.command = token
    } else {
      opts.path = token
    }
    i += 1
  }
  if (opts.command !== 'emit' && opts.command !== 'count') {
    process.exit(2)
  }
  return opts
}

function readPayload (path) {
  if (path) {
    try {
      return fs.readFileSync(path, 'utf8')
    } catch (err) {
      process.stderr.write('pinolog: cannot read ' + path + '\n')
      process.exit(4)
    }
  }
  try {
    return fs.readFileSync(0, 'utf8')
  } catch (err) {
    return ''
  }
}

function buildBindings (binds) {
  // First-seen insertion order, exactly as the object literal would preserve it.
  const bindings = {}
  for (const pair of binds) {
    bindings[pair[0]] = pair[1]
  }
  return bindings
}

function main () {
  const opts = parseArgs(process.argv.slice(2))
  const payload = readPayload(opts.path)
  const bindings = buildBindings(opts.binds)

  const events = []
  const lines = payload.split('\n')
  for (let offset = 0; offset < lines.length; offset += 1) {
    const raw = lines[offset]
    const lineNumber = offset + 1
    if (raw.trim() === '') {
      continue
    }
    let parsed
    try {
      parsed = JSON.parse(raw)
    } catch (err) {
      process.stderr.write('pinolog: malformed record at line ' + lineNumber + ': not valid json\n')
      process.exit(3)
    }
    if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
      process.stderr.write('pinolog: malformed record at line ' + lineNumber + ': record is not an object\n')
      process.exit(3)
    }
    if (typeof parsed.level !== 'string' || levelValue(parsed.level) === null) {
      process.stderr.write('pinolog: malformed record at line ' + lineNumber + ': unknown level\n')
      process.exit(3)
    }
    if (typeof parsed.msg !== 'string') {
      process.stderr.write('pinolog: malformed record at line ' + lineNumber + ': missing field msg\n')
      process.exit(3)
    }
    const elapsed = Object.prototype.hasOwnProperty.call(parsed, 'elapsed') ? parsed.elapsed : 0
    events.push({ level: parsed.level, msg: parsed.msg, elapsed: elapsed })
  }

  if (opts.command === 'count') {
    process.stdout.write(String(events.length) + '\n')
    return 0
  }

  const out = []
  for (const event of events) {
    const record = shape(event, bindings, opts.redact)
    out.push(JSON.stringify(record))
  }
  process.stdout.write(out.length ? out.join('\n') + '\n' : '')
  return 0
}

main()
