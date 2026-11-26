const WINDOWS = process.platform === 'win32';
const SEPARATOR = WINDOWS ? '\\' : '/';

function isSeparator(char) {
  return char === '/' || (WINDOWS && char === '\\');
}

function prefixLength(path) {
  if (WINDOWS && /^[A-Za-z]:/.test(path)) {
    return 2;
  }
  return 0;
}

/** The components of a path, the way Rust's `Path::components` yields them. */
function components(path) {
  const parts = [];
  const prefix = prefixLength(path);
  let index = prefix;
  if (prefix > 0) {
    parts.push({ type: 'prefix', start: 0 });
  }
  if (isSeparator(path[index])) {
    parts.push({ type: 'root', start: index });
    while (isSeparator(path[index])) {
      index += 1;
    }
  }
  const hasRoot = parts.some((part) => part.type === 'root');
  let first = true;
  while (index < path.length) {
    let end = index;
    while (end < path.length && !isSeparator(path[end])) {
      end += 1;
    }
    const text = path.slice(index, end);
    if (text === '.') {
      // `.` is normalised away unless it starts a relative path.
      if (first && !hasRoot) {
        parts.push({ type: 'current', start: index });
      }
    } else if (text !== '') {
      parts.push({ type: text === '..' ? 'parent' : 'normal', start: index });
    }
    if (text !== '') {
      first = false;
    }
    index = end;
    while (index < path.length && isSeparator(path[index])) {
      index += 1;
    }
  }
  return parts;
}

/** Whether a path is absolute, as Rust's `Path::is_absolute` judges it. */
export function isAbsolutePath(path) {
  if (WINDOWS) {
    return prefixLength(path) > 0 && isSeparator(path[prefixLength(path)]);
  }
  return isSeparator(path[0]);
}

/**
 * The parent of a path, following Rust's `Path::parent`: `null` for a path that
 * is only a root or a prefix, and the empty path for a bare file name.
 */
export function parentOf(path) {
  const parts = components(path);
  if (parts.length === 0) {
    return null;
  }
  const last = parts[parts.length - 1];
  if (last.type === 'root' || last.type === 'prefix') {
    return null;
  }
  let text = path.slice(0, last.start);
  while (text.length > 1 && isSeparator(text[text.length - 1])) {
    text = text.slice(0, -1);
  }
  return text;
}

/** Append a path component the way Rust's `PathBuf::push` does. */
export function joinPath(base, part) {
  if (isAbsolutePath(part) || (WINDOWS && prefixLength(part) > 0)) {
    return part;
  }
  if (base === '') {
    return part;
  }
  if (isSeparator(base[base.length - 1])) {
    return base + part;
  }
  return base + SEPARATOR + part;
}

const ESCAPES = {
  '\0': '\\0',
  '\t': '\\t',
  '\r': '\\r',
  '\n': '\\n',
  '\\': '\\\\',
  '"': '\\"',
};

const UNPRINTABLE = /^[\p{Cc}\p{Cf}\p{Cs}\p{Co}\p{Cn}\p{Zl}\p{Zp}\p{Zs}]$/u;

/** Render a string the way Rust's `{:?}` formatting does. */
export function rustDebugString(text) {
  let out = '"';
  for (const char of text) {
    if (ESCAPES[char] !== undefined) {
      out += ESCAPES[char];
    } else if (char !== ' ' && UNPRINTABLE.test(char)) {
      out += `\\u{${char.codePointAt(0).toString(16)}}`;
    } else {
      out += char;
    }
  }
  return `${out}"`;
}
