// Command line front door for apireplay, ported onto the Fastify app. The
// behaviour, envelope, status and persisted-state line are pinned to the
// Express source contract.
//
// Exit contract:
//     0  the stream replayed
//     2  usage error (unknown flag, unknown subcommand)
//     3  a request line is not a JSON object; stderr names the one-based line
//     4  input path could not be read

import * as fs from 'fs'

import { ROUTES, Response, Store, dispatch } from './app'

interface Options {
  base: string
  format: string
  command: string
  paths: string[]
}

function parseArgs (argv: string[]): Options {
  const opts: Options = { base: '', format: 'line', command: '', paths: [] }
  let index = 0
  while (index < argv.length) {
    const token = argv[index]
    if (token === '--base') {
      index += 1
      if (index >= argv.length) {
        process.exit(2)
      }
      opts.base = argv[index]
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
  if (opts.command !== 'replay' && opts.command !== 'routes') {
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
        process.stderr.write('apireplay: cannot read ' + path + '\n')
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

interface ParsedRequest {
  method: string
  path: string
  query: Record<string, unknown>
  body: unknown
}

function parseRequests (payload: string, base: string): ParsedRequest[] {
  const requests: ParsedRequest[] = []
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
        'apireplay: malformed request at line ' + (offset + 1) + ': request line is not valid json\n'
      )
      process.exit(3)
    }
    if (decoded === null || typeof decoded !== 'object' || Array.isArray(decoded)) {
      process.stderr.write(
        'apireplay: malformed request at line ' + (offset + 1) + ': request line is not an object\n'
      )
      process.exit(3)
    }
    const record = decoded as Record<string, unknown>
    const method = String(record.method === undefined ? 'GET' : record.method)
    const path = base + String(record.path === undefined ? '/' : record.path)
    const query = record.query === undefined ? {} : record.query
    const body = record.body === undefined ? {} : record.body
    requests.push({
      method,
      path,
      query: query !== null && typeof query === 'object' && !Array.isArray(query)
        ? (query as Record<string, unknown>)
        : {},
      body
    })
  }
  return requests
}

function render (response: Response, fmt: string): string {
  const body = JSON.stringify(response.body)
  if (fmt === 'json') {
    const envelope: Record<string, unknown> = { status: response.status, body: response.body }
    if (response.allow !== null) {
      envelope.allow = response.allow
    }
    return JSON.stringify(envelope)
  }
  let line = String(response.status) + ' ' + body
  if (response.allow !== null) {
    line += ' allow=' + response.allow
  }
  return line
}

function main (): void {
  const argv = process.argv.slice(2)
  const opts = parseArgs(argv)

  if (opts.command === 'routes') {
    const names = Object.keys(ROUTES).sort()
    process.stdout.write(names.length > 0 ? names.join('\n') + '\n' : '')
    return
  }

  const payload = readInput(opts.paths)
  const requests = parseRequests(payload, opts.base)

  const store = new Store()
  const out: string[] = []
  for (const request of requests) {
    if (request.body === null || typeof request.body !== 'object' || Array.isArray(request.body)) {
      out.push(render(new Response(400, { code: 400, message: 'JSON parse error.' }), opts.format))
      continue
    }
    const response = dispatch(
      store,
      request.method,
      request.path,
      request.query,
      request.body as Record<string, unknown>
    )
    out.push(render(response, opts.format))
  }

  out.push('persisted=' + String(store.count()))
  process.stdout.write(out.length > 0 ? out.join('\n') + '\n' : '')
}

main()
