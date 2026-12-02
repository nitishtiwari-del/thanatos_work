// The retry-backoff layer, re-created offline. The retry delay is
// 1000 * 2 ** (attempt - 1) milliseconds, reported as a fixed-point string with
// ONE decimal place, so a whole value keeps its trailing .0 where JSON.stringify
// would render a bare integer.

export function backoffString (attempt: number): string {
  const ms = 1000 * Math.pow(2, attempt - 1)
  return ms.toFixed(1)
}
