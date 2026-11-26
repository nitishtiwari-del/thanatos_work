import { parse } from 'fast-querystring';

/**
 * Query string parser used by the application.
 *
 * It is intentionally flat: `a=1&a=2` yields an array, and bracket notation is
 * not expanded into nested objects.
 */
export function parseQueryString(queryString: string): Record<string, unknown> {
  if (typeof queryString !== 'string' || queryString.length === 0) {
    return {};
  }
  return parse(queryString);
}
