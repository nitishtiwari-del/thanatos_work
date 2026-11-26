/**
 * Media type parsing and content negotiation, following Spring's `MediaType` and
 * `AbstractMessageConverterMethodProcessor`.
 */

/** Thrown for a syntactically invalid media type, like Spring's `InvalidMediaTypeException`. */
export class InvalidMediaTypeError extends Error {}

const TOKEN = /^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/;

export const ALL = Object.freeze({ type: '*', subtype: '*', quality: 1, parameters: {} });
export const APPLICATION_JSON = Object.freeze({
  type: 'application',
  subtype: 'json',
  quality: 1,
  parameters: {},
});
export const APPLICATION_JSON_PLUS = Object.freeze({
  type: 'application',
  subtype: '*+json',
  quality: 1,
  parameters: {},
});
export const TEXT_PLAIN = Object.freeze({
  type: 'text',
  subtype: 'plain',
  quality: 1,
  parameters: {},
});

export function parseMediaType(text) {
  const parts = text.split(';');
  const fullType = parts[0].trim().toLowerCase();
  if (fullType.length === 0) {
    throw new InvalidMediaTypeError(`'${text}': must not be empty`);
  }
  // Spring treats a bare "*" as "*/*".
  const normalized = fullType === '*' ? '*/*' : fullType;
  const slash = normalized.indexOf('/');
  if (slash === -1) {
    throw new InvalidMediaTypeError(`'${text}': does not contain '/'`);
  }
  const type = normalized.slice(0, slash);
  const subtype = normalized.slice(slash + 1);
  if (type.length === 0 || subtype.length === 0) {
    throw new InvalidMediaTypeError(`'${text}': type or subtype is empty`);
  }
  if (type === '*' && subtype !== '*') {
    throw new InvalidMediaTypeError(`'${text}': wildcard type is only allowed in '*/*'`);
  }
  if (!checkToken(type) || !checkToken(subtype.startsWith('*+') ? subtype.slice(2) : subtype)) {
    throw new InvalidMediaTypeError(`'${text}': invalid token`);
  }

  const parameters = {};
  for (const parameter of parts.slice(1)) {
    const separator = parameter.indexOf('=');
    if (separator === -1) {
      if (parameter.trim().length === 0) {
        continue;
      }
      throw new InvalidMediaTypeError(`'${text}': invalid parameter`);
    }
    const name = parameter.slice(0, separator).trim().toLowerCase();
    const value = parameter.slice(separator + 1).trim();
    parameters[name] = value.startsWith('"') && value.endsWith('"') ? value.slice(1, -1) : value;
  }

  let quality = 1;
  if (parameters.q !== undefined) {
    quality = Number.parseFloat(parameters.q);
    if (!(quality >= 0 && quality <= 1)) {
      throw new InvalidMediaTypeError(`'${text}': invalid quality value`);
    }
  }
  return { type, subtype, quality, parameters };
}

function checkToken(value) {
  return value === '*' || TOKEN.test(value);
}

export function formatMediaType(mediaType) {
  const parameters = Object.entries(mediaType.parameters ?? {})
    .map(([name, value]) => `;${name}=${value}`)
    .join('');
  return `${mediaType.type}/${mediaType.subtype}${parameters}`;
}

export function isConcrete(mediaType) {
  return mediaType.type !== '*' && !mediaType.subtype.includes('*');
}

export function isCompatibleWith(left, right) {
  if (left.type === '*' || right.type === '*') {
    return true;
  }
  if (left.type !== right.type) {
    return false;
  }
  if (left.subtype === right.subtype) {
    return true;
  }
  if (left.subtype === '*' || right.subtype === '*') {
    return true;
  }
  const leftSuffix = left.subtype.indexOf('+');
  const rightSuffix = right.subtype.indexOf('+');
  if (leftSuffix !== -1 || rightSuffix !== -1) {
    const leftBase = leftSuffix === -1 ? left.subtype : left.subtype.slice(0, leftSuffix);
    const leftType = leftSuffix === -1 ? left.subtype : left.subtype.slice(leftSuffix + 1);
    const rightBase = rightSuffix === -1 ? right.subtype : right.subtype.slice(0, rightSuffix);
    const rightType = rightSuffix === -1 ? right.subtype : right.subtype.slice(rightSuffix + 1);
    if (leftType === rightType && (leftBase === '*' || rightBase === '*')) {
      return true;
    }
  }
  return false;
}

/** A subtype of `*` or of the `*+suffix` form, which Spring also counts as a wildcard. */
function isWildcardSubtype(mediaType) {
  return mediaType.subtype === '*' || mediaType.subtype.startsWith('*+');
}

/** Spring's `MediaType.SPECIFICITY_COMPARATOR`: concrete types sort before wildcards. */
function compareSpecificity(left, right) {
  if (left.type === '*' && right.type !== '*') return 1;
  if (right.type === '*' && left.type !== '*') return -1;
  if (left.type !== right.type) return 0;
  if (isWildcardSubtype(left) && !isWildcardSubtype(right)) return 1;
  if (isWildcardSubtype(right) && !isWildcardSubtype(left)) return -1;
  return 0;
}

/**
 * Parses an `Accept` header. A missing or blank header is `*&#47;*`.
 *
 * @throws {InvalidMediaTypeError} for a header Spring cannot parse, which surfaces as a
 *         "not acceptable" condition
 */
export function parseAccept(header) {
  if (header === undefined || header === null || header.trim().length === 0) {
    return [ALL];
  }
  const types = splitMediaTypes(header).map(parseMediaType);
  return types.sort((left, right) => {
    const bySpecificity = compareSpecificity(left, right);
    return bySpecificity !== 0 ? bySpecificity : right.quality - left.quality;
  });
}

/** Splits on commas that are not inside a quoted parameter value. */
function splitMediaTypes(header) {
  const result = [];
  let current = '';
  let quoted = false;
  for (const char of header) {
    if (char === '"') {
      quoted = !quoted;
    }
    if (char === ',' && !quoted) {
      result.push(current);
      current = '';
    } else {
      current += char;
    }
  }
  result.push(current);
  return result.filter((entry) => entry.trim().length > 0);
}

/**
 * Picks the media type to write, given the acceptable types from the request and the types the
 * handler and the message converters can produce. Returns `null` when nothing is acceptable.
 */
export function selectMediaType(acceptableTypes, producibleTypes) {
  const candidates = [];
  for (const acceptable of acceptableTypes) {
    // A quality value only orders the candidates here; even `q=0` is treated as a request for
    // that type, as the content negotiation of the original did.
    for (const producible of producibleTypes) {
      if (isCompatibleWith(acceptable, producible)) {
        const withQuality = { ...producible, quality: acceptable.quality };
        candidates.push(
          compareSpecificity(acceptable, withQuality) <= 0 ? acceptable : withQuality,
        );
      }
    }
  }
  candidates.sort((left, right) => {
    const bySpecificity = compareSpecificity(left, right);
    return bySpecificity !== 0 ? bySpecificity : right.quality - left.quality;
  });
  for (const candidate of candidates) {
    if (isConcrete(candidate)) {
      return { type: candidate.type, subtype: candidate.subtype, parameters: {} };
    }
  }
  return null;
}

/**
 * Whether Jackson's message converter would read a body of this content type. Reading uses
 * `MediaType#includes` rather than compatibility, so a wildcard content type is not readable.
 */
export function isReadableJson(contentType) {
  if (contentType.type !== 'application') {
    return false;
  }
  return contentType.subtype === 'json' || contentType.subtype.endsWith('+json');
}
