// The chain-folding application, re-created offline. observe carries one plan
// through the full ordered chain and returns the terminal observable, or a
// removal marker when the plan requests an option removed at the terminal link.
// Every observable is pinned to the source contract so the two legs agree byte
// for byte.

import { applyChain } from './chain'
import { resolveAddresses, normalizeAuthority } from './resolve'
import { lowercaseHeaders } from './headers'
import { backoffString } from './retry'

// Options the terminal link (Node 20) no longer accepts. Requesting one is a
// REMOVAL, not a deprecation, and exits 3.
const REMOVED_AT_TERMINAL: Record<string, boolean> = { rejectUnauthorizedFalse: true }

export interface Observable {
  removed?: string
  authority?: string
  resolved?: string[]
  headers?: Array<[string, string]>
  backoff?: string
  verbatim?: boolean
  deprecations?: string[]
  ledger?: string[]
}

function defaultPortFor (scheme: string): number {
  if (scheme === 'http:') {
    return 80
  }
  return 443
}

export function observe (plan: Record<string, unknown>): Observable {
  const state = applyChain(plan)

  for (const key of Object.keys(plan)) {
    if (Object.prototype.hasOwnProperty.call(REMOVED_AT_TERMINAL, key)) {
      return { removed: key }
    }
  }

  const scheme = plan.scheme === undefined ? 'https:' : String(plan.scheme)
  const host = plan.host === undefined ? 'EXAMPLE.com' : String(plan.host)
  const port = plan.port === undefined ? defaultPortFor(scheme) : Number(plan.port)
  const authority = normalizeAuthority(scheme, host, port, state.whatwg)

  const addresses = Array.isArray(plan.addresses) ? (plan.addresses as unknown[]).map(String) : []
  const resolved = resolveAddresses(addresses, state.verbatim)

  const headerPairs = Array.isArray(plan.headers) ? (plan.headers as Array<[unknown, unknown]>) : []
  const headers = lowercaseHeaders(headerPairs)

  const attempt = plan.attempt === undefined ? 1 : Number(plan.attempt)
  const backoff = backoffString(attempt)

  return {
    authority,
    resolved,
    headers,
    backoff,
    verbatim: state.verbatim,
    deprecations: state.deprecations,
    ledger: state.ledger
  }
}

export const CHAIN_LINE = '10,14,18,20'
