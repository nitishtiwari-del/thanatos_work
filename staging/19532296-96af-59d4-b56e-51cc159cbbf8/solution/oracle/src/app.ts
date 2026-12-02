// The Fastify 4 application, re-created offline. The router registration, the
// custom notFoundHandler and the custom errorHandler are the Fastify-shaped
// surface; every observable is pinned to the Express source contract so the two
// legs agree byte for byte.

import { StoredDoc, render, paginate } from './model'
import { validateCreateUser } from './validation'
import { pick } from './pick'

// Permitted methods per route. Express 4 has NO method-not-allowed branch, so
// the port suppresses Fastify's 405 and routes an unlisted method to 404.
export const ROUTES: Record<string, string[]> = {
  '/v1/users': ['GET', 'POST']
}

class ApiError extends Error {
  statusCode: number
  constructor (statusCode: number, message: string) {
    super(message)
    this.statusCode = statusCode
  }
}

export class Response {
  status: number
  body: Record<string, unknown>
  allow: string | null
  constructor (status: number, body: Record<string, unknown>, allow?: string) {
    this.status = status
    this.body = body
    this.allow = allow === undefined ? null : allow
  }
}

export class Store {
  rows: StoredDoc[]
  private nextId: number
  private emails: Record<string, boolean>

  constructor () {
    this.rows = []
    this.nextId = 1
    this.emails = Object.create(null)
  }

  count (): number {
    return this.rows.length
  }

  isEmailTaken (email: string): boolean {
    return Object.prototype.hasOwnProperty.call(this.emails, email)
  }

  // The service-level guard runs BEFORE any id is consumed, so a duplicate
  // leaves the persisted count unchanged, matching the Express service.
  create (cleaned: Record<string, unknown>): StoredDoc {
    const email = String(cleaned.email)
    if (this.isEmailTaken(email)) {
      throw new ApiError(400, 'Email already taken')
    }
    const doc: StoredDoc = {
      _id: this.nextId,
      __v: 0,
      name: String(cleaned.name),
      email,
      role: cleaned.role === undefined ? 'user' : String(cleaned.role),
      password: String(cleaned.password)
    }
    this.nextId += 1
    this.emails[email] = true
    this.rows.push(doc)
    return doc
  }

  list (): Array<Record<string, unknown>> {
    return this.rows.map((doc) => render(doc))
  }
}

// The custom errorHandler envelope: flat {code,message}, never the Fastify
// statusCode/error/message triple.
function errorResponse (statusCode: number, message: string): Response {
  return new Response(statusCode, { code: statusCode, message })
}

export function dispatch (
  store: Store,
  method: string,
  path: string,
  query: Record<string, unknown>,
  body: Record<string, unknown>
): Response {
  if (!Object.prototype.hasOwnProperty.call(ROUTES, path)) {
    return errorResponse(404, 'Not found')
  }

  const allowed = ROUTES[path]
  if (allowed.indexOf(method) === -1) {
    // Suppress Fastify's 405: Express 4 falls through to 404 with no Allow.
    return errorResponse(404, 'Not found')
  }

  if (method === 'GET') {
    const options = pick(query, ['role', 'sortBy', 'limit', 'page'])
    const limit = options.limit !== undefined ? parseInt(String(options.limit), 10) : 0
    const page = options.page !== undefined ? parseInt(String(options.page), 10) : 0
    let rows = store.list()
    if (options.role !== undefined) {
      rows = rows.filter((row) => row.role === options.role)
    }
    return new Response(200, paginate(rows, limit, page) as unknown as Record<string, unknown>)
  }

  // POST /v1/users
  const details = validateCreateUser(body)
  if (details.length > 0) {
    return errorResponse(400, details.join(', '))
  }

  try {
    const doc = store.create(body)
    return new Response(201, render(doc))
  } catch (err) {
    if (err instanceof ApiError) {
      return errorResponse(err.statusCode, err.message)
    }
    return errorResponse(500, 'Internal Server Error')
  }
}
