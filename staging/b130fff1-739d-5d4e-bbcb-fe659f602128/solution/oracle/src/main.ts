// Command line front door for semverkit, ported from src/main.rs.
//
// Exit contract:
//     0  success
//     2  usage error (unknown flag, unknown subcommand, wrong arity)
//     3  malformed version or requirement; stderr names the offending input
//     4  input path could not be read

import * as fs from 'fs'

import { ParseError, Version, cmpPrecedence, parseVersion, renderVersion } from './version'
import { parseReq, reqMatches } from './req'

interface Options {
  command: string
  args: string[]
  path: string
}

function parseArgs (argv: string[]): Options {
  const opts: Options = { command: '', args: [], path: '' }
  let i = 0
  while (i < argv.length) {
    const token = argv[i]
    if (token === '--path') {
      i += 1
      if (i >= argv.length) {
        process.exit(2)
      }
      opts.path = argv[i]
    } else if (token.startsWith('--')) {
      process.exit(2)
    } else if (opts.command === '') {
      opts.command = token
    } else {
      opts.args.push(token)
    }
    i += 1
  }
  if (opts.command !== 'parse' && opts.command !== 'compare' && opts.command !== 'match' && opts.command !== 'sort') {
    process.exit(2)
  }
  return opts
}

function readStdin (): string {
  try {
    return fs.readFileSync(0, 'utf8')
  } catch (err) {
    return ''
  }
}

function readPath (path: string): string {
  try {
    return fs.readFileSync(path, 'utf8')
  } catch (err) {
    process.stderr.write('semverkit: cannot read ' + path + '\n')
    process.exit(4)
  }
}

function linesOf (payload: string): string[] {
  return payload
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0)
}

function parseOrDie (text: string): Version {
  try {
    return parseVersion(text)
  } catch (err) {
    const reason = err instanceof ParseError ? err.message : String(err)
    process.stderr.write('semverkit: invalid version ' + text + ': ' + reason + '\n')
    process.exit(3)
  }
}

function main (): void {
  const argv = process.argv.slice(2)
  const opts = parseArgs(argv)
  const payload = opts.path === '' ? readStdin() : readPath(opts.path)
  const lines = linesOf(payload)

  if (opts.command === 'parse') {
    let out = ''
    for (const line of lines) {
      out += renderVersion(parseOrDie(line)) + '\n'
    }
    process.stdout.write(out)
    return
  }

  if (opts.command === 'compare') {
    if (lines.length !== 2) {
      process.stderr.write('semverkit: compare needs exactly two versions\n')
      process.exit(2)
    }
    const left = parseOrDie(lines[0])
    const right = parseOrDie(lines[1])
    const ordering = cmpPrecedence(left, right)
    const token = ordering < 0 ? '-1' : ordering > 0 ? '1' : '0'
    process.stdout.write(token + '\n')
    return
  }

  if (opts.command === 'match') {
    if (opts.args.length !== 1) {
      process.stderr.write('semverkit: match needs exactly one requirement argument\n')
      process.exit(2)
    }
    let req
    try {
      req = parseReq(opts.args[0])
    } catch (err) {
      const reason = err instanceof ParseError ? err.message : String(err)
      process.stderr.write('semverkit: invalid requirement ' + opts.args[0] + ': ' + reason + '\n')
      process.exit(3)
    }
    let out = ''
    for (const line of lines) {
      out += (reqMatches(req, parseOrDie(line)) ? 'true' : 'false') + '\n'
    }
    process.stdout.write(out)
    return
  }

  // sort: stable ascending by precedence, keeping build-metadata-only ties in
  // first-seen order. Array.prototype.sort is stable in Node 20.
  const versions = lines.map((line) => parseOrDie(line))
  versions.sort((a, b) => cmpPrecedence(a, b))
  let out = ''
  for (const version of versions) {
    out += renderVersion(version) + '\n'
  }
  process.stdout.write(out)
}

main()
