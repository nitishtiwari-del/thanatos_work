// The pick util, re-created offline. Copies only the allowed keys, in the
// allowed-list order, dropping every other key.

export function pick (
  object: Record<string, unknown>,
  keys: string[]
): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const key of keys) {
    if (object && Object.prototype.hasOwnProperty.call(object, key)) {
      out[key] = object[key]
    }
  }
  return out
}
