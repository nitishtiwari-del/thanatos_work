// The TypeScript compiler-chain link table, re-created faithfully and offline.
//
// The chain is 4.2 -> 4.9 -> 5.4. Each link carries the compiler-version default
// that is observable at that compiler and that differs from an adjacent link.
// The link order is load-bearing: a scenario is folded forward through the links
// in THIS order, with the prior link's output as the next link's input, so an
// effect introduced at one link compounds into every later link.

// The pinned chain, in order. The terminal link is the one a checker grades.
export const CHAIN: string[] = ['4.2', '4.9', '5.4']

// The link at which each compiler default lands. A default is ACTIVE at a link if
// the link's version is at or past the landing link in CHAIN order.
export const DEFINE_FIELDS_FROM = '5.4'   // useDefineForClassFields default true from the ES2022-target link
export const DECIMAL_ROUND_FROM = '5.4'   // terminal link rounds the true decimal expansion
export const SPREAD_MERGE_FROM = '4.9'    // group overrides are absorbed from the 4.9 link onward

// The constraint scale is reported to one decimal place.
export const SCALE_PLACES = 1

export function indexOf (link: string): number {
  return CHAIN.indexOf(link)
}

// True when a default that lands at ``landing`` is active at ``link``.
export function activeAt (landing: string, link: string): boolean {
  return indexOf(link) >= indexOf(landing)
}
