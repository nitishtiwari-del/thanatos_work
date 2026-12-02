// The outgoing-header layer, re-created offline. got lowercases every outgoing
// header name and preserves the first-seen insertion order of the set; a later
// entry for the same lowercased name overwrites the value but does NOT move its
// position. A sorted order or a preserved casing both diverge.

export function lowercaseHeaders (pairs: Array<[unknown, unknown]>): Array<[string, string]> {
  const order: string[] = []
  const values: Record<string, string> = Object.create(null)
  for (const pair of pairs) {
    const name = String(pair[0]).toLowerCase()
    if (!Object.prototype.hasOwnProperty.call(values, name)) {
      order.push(name)
    }
    values[name] = String(pair[1])
  }
  const out: Array<[string, string]> = []
  for (const name of order) {
    out.push([name, values[name]])
  }
  return out
}
