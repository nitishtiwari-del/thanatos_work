// The DNS and URL resolution layer, re-created offline. resolveAddresses
// reproduces the dns.lookup ordering contract (IPv4-first before the verbatim
// flip, record order after it); normalizeAuthority reproduces the
// url.parse-versus-WHATWG-URL authority contract.

import { DEFAULT_PORT } from './chain'

// Before the verbatim flip, every IPv4 (a record with no ':') is moved ahead of
// every IPv6, preserving relative order within each family. After the flip the
// record order is kept verbatim.
export function resolveAddresses (addresses: string[], verbatim: boolean): string[] {
  if (verbatim) {
    return addresses.slice()
  }
  const v4 = addresses.filter((a) => a.indexOf(':') === -1)
  const v6 = addresses.filter((a) => a.indexOf(':') !== -1)
  return v4.concat(v6)
}

// Under the legacy parse the explicit default port is preserved and the host is
// kept verbatim. Under the WHATWG parse the default port is stripped, the host is
// lowercased, and a single trailing dot is dropped.
export function normalizeAuthority (
  scheme: string,
  host: string,
  port: number | null,
  whatwg: boolean
): string {
  let outHost = host
  let outPort = port
  if (whatwg) {
    outHost = host.toLowerCase()
    if (outHost.length > 1 && outHost.charAt(outHost.length - 1) === '.') {
      outHost = outHost.slice(0, outHost.length - 1)
    }
    if (outPort !== null && DEFAULT_PORT[scheme] === outPort) {
      outPort = null
    }
  }
  return outPort === null ? outHost : outHost + ':' + String(outPort)
}
