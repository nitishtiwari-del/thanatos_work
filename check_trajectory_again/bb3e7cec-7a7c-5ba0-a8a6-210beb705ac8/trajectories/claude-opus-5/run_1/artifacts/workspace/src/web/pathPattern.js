/**
 * The subset of Spring's `PathPattern` this application needs: literal segments, a `{name}`
 * capture and a trailing `**`.
 *
 * Matching happens on the parsed path, so a pattern is matched against percent-decoded segments
 * with their path parameters already stripped. There is no trailing-slash tolerance and no
 * collapsing of repeated slashes: `/users/me/` and `/users//me` do not match `/users/me`,
 * because the extra (empty) segment has nothing to match against.
 */

export function compilePathPattern(pattern) {
  const elements = pattern
    .slice(1)
    .split('/')
    .map((element) => {
      if (element === '**') {
        return { kind: 'rest' };
      }
      if (element.startsWith('{') && element.endsWith('}')) {
        return { kind: 'capture', name: element.slice(1, -1) };
      }
      return { kind: 'literal', value: element };
    });
  return { pattern, elements, hasCapture: elements.some((element) => element.kind === 'capture') };
}

/** Returns the captured variables, or `null` when the pattern does not match. */
export function matchPathPattern(compiled, segments) {
  const variables = {};
  const { elements } = compiled;
  for (let index = 0; index < elements.length; index++) {
    const element = elements[index];
    if (element.kind === 'rest') {
      // `**` matches every remaining segment, including none at all.
      return variables;
    }
    if (index >= segments.length) {
      return null;
    }
    const segment = segments[index];
    if (element.kind === 'literal') {
      if (segment !== element.value) {
        return null;
      }
    } else if (segment.length === 0) {
      // A capture needs something to capture.
      return null;
    } else {
      variables[element.name] = segment;
    }
  }
  return elements.length === segments.length ? variables : null;
}

/** True when any of the compiled patterns matches. */
export function matchesAny(patterns, segments) {
  return patterns.some((pattern) => matchPathPattern(pattern, segments) !== null);
}
