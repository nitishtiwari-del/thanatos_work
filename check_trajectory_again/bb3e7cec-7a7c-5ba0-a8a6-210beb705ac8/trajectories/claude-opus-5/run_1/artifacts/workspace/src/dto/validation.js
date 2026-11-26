/**
 * The bean validation constraints used by the DTOs, with the semantics of the Hibernate
 * Validator implementations behind them.
 */

/** `String#trim`: strips every character up to and including U+0020, and nothing above it. */
function javaTrim(value) {
  let start = 0;
  let end = value.length;
  while (start < end && value.charCodeAt(start) <= 0x20) {
    start++;
  }
  while (end > start && value.charCodeAt(end - 1) <= 0x20) {
    end--;
  }
  return value.slice(start, end);
}

/** `@NotBlank`: null is invalid, and so is a value that trims to nothing. */
export function isNotBlank(value) {
  return value !== null && value !== undefined && javaTrim(value).length > 0;
}

/** `@Size`: null is skipped; the length is counted in UTF-16 code units, as in Java. */
export function hasSize(value, { min = 0, max = Number.MAX_SAFE_INTEGER } = {}) {
  if (value === null || value === undefined) {
    return true;
  }
  return value.length >= min && value.length <= max;
}

const LOCAL_PART_ATOM = "[a-z0-9!#$%&'*+/=?^_`{|}~\\u0080-\\uffff-]";
const LOCAL_PART_INSIDE_QUOTES_ATOM =
  "(?:[a-z0-9!#$%&'*.(),<>\\[\\]:;@+/=?^_`{|}~\\u0080-\\uffff -]|\\\\\\\\|\\\\\")";
const LOCAL_PART = `(?:${LOCAL_PART_ATOM}+|"${LOCAL_PART_INSIDE_QUOTES_ATOM}+")(?:\\.(?:${LOCAL_PART_ATOM}+|"${LOCAL_PART_INSIDE_QUOTES_ATOM}+"))*`;
const LOCAL_PART_PATTERN = new RegExp(`^${LOCAL_PART}$`, 'i');
const MAX_LOCAL_PART_LENGTH = 64;

const DOMAIN_CHARS_WITHOUT_DASH = '[a-z0-9\\u00c0-\\uffff]';
const DOMAIN_LABEL = `(?:${DOMAIN_CHARS_WITHOUT_DASH}-*)*${DOMAIN_CHARS_WITHOUT_DASH}+`;
const DOMAIN = `${DOMAIN_LABEL}(?:\\.${DOMAIN_LABEL})*`;
const IP_DOMAIN = '\\[(?:(?:[0-9]{1,3}\\.){3}[0-9]{1,3}|IPv6:[0-9a-f:.]+)\\]';
const DOMAIN_PATTERN = new RegExp(`^(?:${DOMAIN}|${IP_DOMAIN})$`, 'i');
const MAX_DOMAIN_LENGTH = 255;
const MAX_DOMAIN_LABEL_LENGTH = 63;

/**
 * `@Email`: null and the empty string are valid (`@NotBlank` is what rejects those). Otherwise
 * the value is split at its *last* `@`, the local part must match the atom/quoted-string
 * grammar and be at most 64 characters, and the domain must be a valid domain name or a
 * bracketed IP address.
 */
export function isEmail(value) {
  if (value === null || value === undefined || value.length === 0) {
    return true;
  }
  const splitPosition = value.lastIndexOf('@');
  if (splitPosition < 0) {
    return false;
  }
  const localPart = value.slice(0, splitPosition);
  const domainPart = value.slice(splitPosition + 1);

  if (localPart.length > MAX_LOCAL_PART_LENGTH || !LOCAL_PART_PATTERN.test(localPart)) {
    return false;
  }
  if (domainPart.endsWith('.') || !DOMAIN_PATTERN.test(domainPart)) {
    return false;
  }
  if (domainPart.length > MAX_DOMAIN_LENGTH) {
    return false;
  }
  return !domainPart
    .split('.')
    .some((label) => label.length === 0 || label.length > MAX_DOMAIN_LABEL_LENGTH);
}
