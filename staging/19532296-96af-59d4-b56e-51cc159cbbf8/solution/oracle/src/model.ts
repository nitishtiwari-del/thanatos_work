// The Fastify-side model layer, re-creating the Mongoose toJSON and paginate
// plugins offline. The toJSON key order and the paginate defaults are the
// observable contract, pinned to the Express source, not a Fastify default.

// Declared field order, mirrored from the source schema. Rendered output keeps
// this order after id, which the transform places first.
export const FIELDS = ['name', 'email', 'role']
export const PRIVATE = ['password']

export interface StoredDoc {
  _id: number
  __v: number
  name: string
  email: string
  role: string
  password: string
  [key: string]: unknown
}

// Reproduce the Mongoose toJSON plugin: rename _id to id (placed FIRST), drop
// __v, strip every private field, keep the remaining declared key order. A
// Fastify serialiser over the raw document would leak _id, __v and password.
export function render (doc: StoredDoc): Record<string, unknown> {
  const out: Record<string, unknown> = { id: doc._id }
  for (const key of Object.keys(doc)) {
    if (key === '_id' || key === '__v') {
      continue
    }
    if (PRIVATE.indexOf(key) !== -1) {
      continue
    }
    out[key] = doc[key]
  }
  return out
}

export interface Page {
  results: Array<Record<string, unknown>>
  page: number
  limit: number
  totalPages: number
  totalResults: number
}

// Reproduce the paginate plugin: limit defaults to 10, page to 1, totalPages is
// Math.ceil(total / limit), the page sits under the key "results".
export function paginate (rows: Array<Record<string, unknown>>, limit: number, page: number): Page {
  const effectiveLimit = limit && limit > 0 ? limit : 10
  const effectivePage = page && page > 0 ? page : 1
  const skip = (effectivePage - 1) * effectiveLimit
  const totalResults = rows.length
  const totalPages = effectiveLimit > 0 ? Math.ceil(totalResults / effectiveLimit) : 0
  const results = rows.slice(skip, skip + effectiveLimit)
  return { results, page: effectivePage, limit: effectiveLimit, totalPages, totalResults }
}
