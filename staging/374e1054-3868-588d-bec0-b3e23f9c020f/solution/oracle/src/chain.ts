// The pinned Node runtime chain, re-created offline. The links MUST compose in
// the fixed order 10 -> 14 -> 18 -> 20: the terminal state is a function of the
// composition, not of any single link. The link at which each default flips is
// pinned to the source contract, not inferred from the terminal link alone.

export const CHAIN = ['10', '14', '18', '20']

// Node 17 flipped the dns.lookup default from ipv4first to verbatim; in the
// pinned chain the flip lands when the runtime crosses from 14 to 18.
export const VERBATIM_FROM = '18'

// The WHATWG URL parse (strip default port, lowercase host) lands at the 18 link.
export const WHATWG_FROM = '18'

export const DEFAULT_PORT: Record<string, number> = { 'https:': 443, 'http:': 80 }

export interface ChainState {
  verbatim: boolean
  whatwg: boolean
  deprecations: string[]
  ledger: string[]
}

// Fold the full chain left to right and return the composed terminal state plus
// the per-link ledger. A terminal flag is whatever the last link that touched it
// set; composing the links out of order would leave a flag wrong.
export function applyChain (plan: Record<string, unknown>): ChainState {
  const ledger: string[] = []
  let verbatim = false
  let whatwg = false
  const deprecations: string[] = []

  for (const link of CHAIN) {
    if (link >= VERBATIM_FROM) {
      verbatim = true
    }
    if (link >= WHATWG_FROM) {
      whatwg = true
    }
    if (plan.dnsOrder === 'ipv4first' && link >= VERBATIM_FROM) {
      deprecations.push('ipv4first@' + link)
    }
    ledger.push(link + ':' + (verbatim ? 'v' : 'i') + (whatwg ? 'w' : 'l'))
  }

  return { verbatim, whatwg, deprecations, ledger }
}
