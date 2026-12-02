// The pinned Node runtime chain, re-created faithfully and offline.
//
// got v11.8.2 declares a Node 10 floor and is carried across 10 -> 14 -> 18 ->
// 20. Each link flips a different runtime default. The flips, the link they land
// at, and the order the links compose in are the observable contract: a reader
// cannot infer from the statement that the dns verbatim default flips at the
// 14->18 link rather than at the floor.

'use strict';

// The ordered chain. The links MUST compose in this order: the terminal state
// is a function of the composition, not of any single link.
const CHAIN = ['10', '14', '18', '20'];

// The link at which dns.lookup stops ordering IPv4 first and keeps the record
// order (verbatim). Node 17 flipped this default; in the pinned chain it lands
// when the runtime crosses from 14 to 18.
const VERBATIM_FROM = '18';

// The link at which the request URL stops being parsed by the legacy url.parse
// (which preserves the default port and the host verbatim) and starts being
// parsed by the WHATWG URL (which strips the default port and lowercases the
// host). In the pinned chain the WHATWG parse lands at the 18 link.
const WHATWG_FROM = '18';

const DEFAULT_PORT = { 'https:': 443, 'http:': 80 };

// Apply the full chain to a plan and return the composed terminal state plus the
// per-link ledger. Links are folded left to right; a terminal flag is whatever
// the last link that touched it set.
function applyChain(plan) {
  const ledger = [];
  let verbatim = false;
  let whatwg = false;
  const deprecations = [];

  for (const link of CHAIN) {
    if (link >= VERBATIM_FROM) {
      verbatim = true;
    }
    if (link >= WHATWG_FROM) {
      whatwg = true;
    }
    // Requesting the legacy ipv4first order explicitly is DEPRECATED (not
    // removed) once verbatim is the default: it warns but is still honoured.
    if (plan.dnsOrder === 'ipv4first' && link >= VERBATIM_FROM) {
      deprecations.push('ipv4first@' + link);
    }
    ledger.push(link + ':' + (verbatim ? 'v' : 'i') + (whatwg ? 'w' : 'l'));
  }

  return { verbatim, whatwg, deprecations, ledger };
}

module.exports = { CHAIN, VERBATIM_FROM, WHATWG_FROM, DEFAULT_PORT, applyChain };
